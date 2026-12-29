//go:build !arm64 && !amd64

package p184

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p183"
	"unsafe"
)

func Fn86(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, h, i, b, j, k, l, n, o, p, q, r, e, s, f int32
	var t, u, c int32
	g = m.G0
	d = g - 16
	m.G0 = d
	if uint32(l1-1) < 4 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	o = Fn11595(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = o
a:
	m.G0 = d + 16
	return c
c:
	q = Fn11544(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = Fn11286(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	f = l0 - 8
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t == 0 {
		c = e
		goto a
	}
	Fn161(m, f, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = e
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+228))
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	b = Fn11547(m, l0, d+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if b == 0 {
		c = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		c = b
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if l&64 != 0 {
		c = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
	c = b
	goto a
b:
	return 0
}
func Fn229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, c, b, l, n, o, p, q, r, s, d, e, t, u, f int32
	var g, v, w, x, y, h, i, z int32
	_ = q
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = c - 32
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c-28)))
	q = Fn9574(m, l1, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = s - 8
	e = Fn324(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, e, u, int32(224))
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if g != 0 {
		goto d
	}
	h = f
e:
	i = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if i != 0 {
		goto f
	}
g:
	return
b:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn151(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
d:
	v = Fn9499(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = v
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	h = y
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = i
	goto g
}
func Fn263(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, l, n, o, d, p, q, r, s int32
	var e, t, u int32
	_, _, _, _ = h, k, p, t
	f = m.G0
	b = f - 16
	m.G0 = b
	switch l0 - 10 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 4, 5, 6, 7:
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l0) <= 17 {
		goto f
	}
	e = 8866808
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	t = Fn10008(m, r, 0, 8572759, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l0) <= 17 {
		goto h
	}
	d = 8866808
i:
	p = Fn9987(m, n, d, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	c = 0
	k = Fn10008(m, j, c, 8633463, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
c:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn9987(m, g, 9231871, 0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	return
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[1])))
	d = o
	goto i
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[1])))
	e = s
	goto g
}
func Fn281(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	n := m.M
	var a, b, c, k, d, f, g, h, i int64
	var j, e, l int32
	a = base.I64_rem_s(l0, int64(100))
	b = base.I64_rem_s(l0, int64(400))
	if l0&3 == 0 {
		goto b
	}
c:
	e = 9367408
a:
	c = 7
	k = int64(*(*int32)(unsafe.Add(n, uint32(e+base.I32_wrap_i64(l1)<<2))))
	d = 63
	f = a>>(uint(d)%64)&100 + a
	l = base.I32_div_u_s(base.I32_wrap_i64(b>>(uint(d)%64)&400+b)&65535, int32(100))
	g = base.I64_rem_s(k+(l2+f+int64(uint64(f)>>2)-base.I64_extend_i32_u(l<<1))+6, c)
	h = g>>(uint(d)%64)&c + g
	if h == 0 {
		goto d
	}
	i = h
e:
	return i
b:
	j = 9367344
	if a != 0 {
		e = j
		goto a
	}
	if b == 0 {
		e = j
		goto a
	}
	goto c
d:
	i = c
	goto e
}
func Fn339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, i, r, j, s, k, h, l, n, o, p int32
	var q int32
	b = Fn28022(m, l0)
	a = m.M
	c = Fn28022(m, l1)
	a = m.M
	if l0 == l1 {
		goto b
	}
	if uint32(b) < uint32(c) {
		goto c
	}
	d = c
d:
	if 2 < uint32(d) {
		goto e
	}
	e = d
f:
	if e == 0 {
		goto a
	}
	f = l0
	g = l1
	i = e
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[3]))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[3]))))
	if j == k {
		goto h
	}
	return j - k
b:
	return 0
a:
	n = 2
	if uint32(n) < uint32(b) {
		goto i
	}
	o = b
j:
	p = 2
	if uint32(p) < uint32(c) {
		goto k
	}
	q = c
l:
	return o - q
c:
	d = b
	goto d
e:
	e = 2
	goto f
h:
	h = 1
	l = i - h
	if l != 0 {
		f = f + h
		g = g + h
		i = l
		goto g
	}
	goto a
i:
	o = n
	goto j
k:
	q = p
	goto l
}
func Fn376(m *base.Module, l0 int32) {
	a := m.M
	var d, b, f, e, g, h, i, j, k int32
	var c int64
	d = m.G0
	b = d + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn8929(m, 0, 2, 8580673, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	g = Fn12689(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn11522(m, i, d+-56)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	return
}
func Fn443(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l int32
	c = m.G0
	b = c + -64
	m.G0 = b
	Fn7601(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8447144
	Fn7603(m, 2, c+-16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn15869(m, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8671362
	Fn7603(m, 2, c+-32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9173917
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8671421
	Fn7603(m, 2, c+-48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25528960
	*(*int32)(unsafe.Add(a, uint32(b))) = 8766490
	Fn7603(m, 2, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9033(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b - -64
		return
	}
a:
	return
}
func Fn559(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, n, b, o, p, i, q, d, r, e, c, s, j, t, k, f int32
	var u, v, w, x, y, z, l, A, g int32
	_, _ = v, y
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	i = Fn14623(m, o, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if i == 0 {
		g = h
		goto b
	}
	d = b + 12
	if d != 0 {
		goto c
	}
	e = 0
d:
	if e != 0 {
		goto e
	}
	c = 0
f:
	if c == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	j = s
h:
	if c == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = t
j:
	f = Fn14546(m, 23349020, l0, d, j, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto m
	}
	Fn14619(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = h
b:
	m.G0 = b + 16
	return g
a:
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = r
	goto d
e:
	c = e + 8
	goto f
g:
	j = 0
	goto h
i:
	k = 0
	goto j
k:
	v = Fn15030(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14621(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn15031(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
m:
	g = l
	goto b
}
func Fn560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, n, b, o, p, i, q, d, r, e, c, s, j, t, k, f int32
	var u, v, w, x, y, z, l, A, g int32
	_, _ = v, y
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	i = Fn14623(m, o, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if i == 0 {
		g = h
		goto b
	}
	d = b + 12
	if d != 0 {
		goto c
	}
	e = 0
d:
	if e != 0 {
		goto e
	}
	c = 0
f:
	if c == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	j = s
h:
	if c == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = t
j:
	f = Fn14566(m, l0, l1, 23349020, d, j, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto m
	}
	Fn14619(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = h
b:
	m.G0 = b + 16
	return g
a:
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = r
	goto d
e:
	c = e + 8
	goto f
g:
	j = 0
	goto h
i:
	k = 0
	goto j
k:
	v = Fn15030(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14621(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn15031(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
m:
	g = l
	goto b
}
func Fn574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, C, s, g, h, t, X, Y, D, E, F, l, n, Z, aa, ab int32
	var G, H, ac, c, i, ad, I, J, u, d, v, e, w, ae, af, x int32
	var K, L, N, o, p, ag, ah, ai, O, P, Q, y, R, S, z, T int32
	var A, j, k, B, aj, ak, U, V, W, q, r, al, am, an, ao, f int32
	b = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if C == b {
		l = l1
		n = b
		goto b
	}
	s = l0 + 1
	g = l1
	h = C
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t == 0 {
		goto i
	}
	if h == t {
		goto e
	}
	X = Fn27873(m, h)
	a = m.M
	Y = Fn27873(m, t)
	a = m.M
	if X == Y {
		goto e
	}
	l = g
	n = h
b:
	Z = Fn27873(m, n)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ab = Fn27873(m, aa)
	a = m.M
	if Z-ab == 0 {
		goto j
	}
	G = 42
	H = Fn28014(m, l1, G)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ac == G {
		goto k
	}
	c = 0
l:
	if c == 0 {
		f = b
		goto a
	}
	i = c - l1
	ad = Fn28008(m, l1, 46, i)
	a = m.M
	if ad != 0 {
		f = b
		goto a
	}
	if l1 != c {
		goto m
	}
n:
	P = c + 1
	Q = Fn28022(m, P)
	a = m.M
	y = Fn28022(m, l0)
	a = m.M
	R = Q + i
	if uint32(y) < uint32(R) {
		f = b
		goto a
	}
	S = l0 + y - Q
	z = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if T == z {
		q = S
		r = z
		goto c
	}
	A = c + 2
	j = S
	k = T
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if B == 0 {
		goto p
	}
	if k == B {
		goto f
	}
	aj = Fn27873(m, k)
	a = m.M
	ak = Fn27873(m, B)
	a = m.M
	if aj == ak {
		goto f
	}
	q = j
	r = k
c:
	al = Fn27873(m, r)
	a = m.M
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	an = Fn27873(m, am)
	a = m.M
	if al-an != 0 {
		f = b
		goto a
	}
	ao = Fn28008(m, l0+i, 46, y-R)
	a = m.M
	f = base.B2i32(ao == 0)
a:
	return f
q:
	l = E
	n = b
	goto b
i:
	l = g
	n = h
	goto b
e:
	D = 1
	E = g + D
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if F != 0 {
		s = s + D
		g = E
		h = F
		goto h
	}
	goto q
j:
	return 1
k:
	c = H
	goto l
m:
	if i == 0 {
		goto r
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 0 {
		goto s
	}
	N = l1
t:
	o = N
	p = 0
d:
	ag = Fn27873(m, p)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ai = Fn27873(m, ah)
	a = m.M
	O = ag - ai
u:
	if O != 0 {
		f = b
		goto a
	}
	goto n
r:
	O = 0
	goto u
s:
	J = 1
	u = l0 + J
	d = l1
	v = i - J
	e = I
v:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if w == 0 {
		o = d
		p = e
		goto d
	}
	if v == 0 {
		o = d
		p = e
		goto d
	}
	if e != w {
		goto w
	}
x:
	x = 1
	K = d + x
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if L != 0 {
		u = u + x
		d = K
		v = v - x
		e = L
		goto v
	}
	N = K
	goto t
w:
	ae = Fn27873(m, e)
	a = m.M
	af = Fn27873(m, w)
	a = m.M
	if ae != af {
		o = d
		p = e
		goto d
	}
	goto x
g:
	q = V
	r = z
	goto c
p:
	q = j
	r = k
	goto c
f:
	U = 1
	V = j + U
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if W != 0 {
		A = A + U
		j = V
		k = W
		goto o
	}
	goto g
	goto g
}
func Fn606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, f, a, c, g, j, k, l, d, h, i int32
	e = l0 + 1
	if l1-e < 2 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	a = l0
	c = e
d:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	switch g - 91 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto a
	default:
	}
b:
	if f == g {
		goto g
	}
c:
	d = c
h:
	h = 1
	i = d + h
	if h < l1-i {
		a = d
		c = i
		goto d
	}
a:
	return 0
i:
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	return 1
e:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if k == f {
		goto a
	}
	goto b
f:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if j&254 != 92 {
		goto b
	}
	d = a + 2
	goto h
g:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if l == 93 {
		goto i
	}
	goto c
	goto c
}
func Fn688(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, b, i, c, j, d, k, e, l, n, o int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto b
	}
	Fn11320(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[7]))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	if e != 0 {
		goto i
	}
j:
	Fn11320(m, 25533152)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = m.G0
	m.G0 = o + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	Fn622(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 0
	goto d
e:
	Fn622(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 0
	goto f
g:
	Fn622(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	goto h
i:
	Fn627(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	goto j
}
func Fn704(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, c, i, j, k, d, e, l, n, o, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	j = Fn9565(m, i, 8990918, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-68)))
	if d == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c-72))))
	if n != 1 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if o != 0 {
		goto e
	}
	f = 255
f:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
a:
	m.G0 = b + 16
	return
b:
	return
c:
	e = 0
	Fn11878(m, e, 8916504, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
e:
	f = -1
	goto f
}
func Fn758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, c, j, k, e, d, l, n, o, p, q, f, r, s, t int32
	var u, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if i&1 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(k) < uint32(e+l2) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = Fn20138(m, n, l1, l2, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = q + l2
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(r) <= uint32(f) {
		goto e
	}
	g = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	h = l2
g:
	return h
b:
	c = 0
	Fn697(m, c, c, 8402708, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return -1
	}
a:
	return 0
c:
	d = 0
	Fn697(m, d, d, 9131481, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return -1
d:
	h = -1
	goto g
e:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	t = s | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = u
	goto f
}
func Fn841(m *base.Module, l0 int32) {
	a := m.M
	var b, h, i, c, j, k, d, l, n int32
	var e, f, g int64
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	b = Fn9441(m, 24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(i)
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, _consts[11])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	c = Fn9441(m, 24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, _consts[12])) = c
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	d = Fn9441(m, 24)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		g = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = g
		*(*int64)(unsafe.Add(a, uint32(d)+12)) = g
		*(*int32)(unsafe.Add(a, _consts[13])) = d
		n = 2
		*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 20
		return
	}
a:
	return
}
func Fn974(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, d, k, b, l, n, e, f, g, c, h, i, o int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 1 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if n == 6 {
		goto d
	}
	Fn975(m, l0+48, l1, 603, 1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
c:
	d = 1
	Fn9529(m, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	c = g
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(uint32(h-48) < 10)|base.B2i32(uint32(h|32-97) < 26) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	g = e + 16
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
h:
	i = c + 1
	if uint32(i) < uint32(g+f) {
		c = i
		goto g
	}
	goto b
	goto b
}
func Fn977(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, l, b, n, o, e, f, g, c, h, i, j, p int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 1 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o == 6 {
		goto d
	}
	j = 0
	Fn975(m, l0+48, l1, 605, j, j)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
c:
	d = 1
	Fn9529(m, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	c = g
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(h == 127)|base.B2i32(uint32(h) < 32) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	g = e + 16
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
h:
	i = c + 1
	if uint32(i) < uint32(g+f) {
		c = i
		goto g
	}
	goto b
	goto b
}
func Fn982(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, n, b, o, p, e, f, g, c, h, q, i, j, k, r int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 1 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 6 {
		goto d
	}
	k = 0
	Fn975(m, l0+48, l1, 610, k, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
c:
	d = 1
	Fn9529(m, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	c = g
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(h-33) <= 93 {
		goto h
	}
	i = 0
i:
	if i != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	g = e + 16
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
h:
	q = Fn27863(m, h)
	a = m.M
	i = base.B2i32(q == 0)
	goto i
j:
	j = c + 1
	if uint32(j) < uint32(g+f) {
		c = j
		goto g
	}
	goto b
	goto b
}
func Fn985(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, d, k, b, l, n, e, f, g, c, h, i, o int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 1 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if n == 6 {
		goto d
	}
	Fn975(m, l0+48, l1, 613, 1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
c:
	d = 1
	Fn9529(m, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	c = g
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(uint32(h-48) < 10)|base.B2i32(uint32(h|32-97) < 6) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	g = e + 16
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
h:
	i = c + 1
	if uint32(i) < uint32(g+f) {
		c = i
		goto g
	}
	goto b
	goto b
}
func Fn1190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, j, d, k, f, b, c, l, h, i, n int32
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	d = j
a:
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	return 0
b:
	Fn1206(m, 11, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return -1
	}
d:
	return 0
c:
	b = Fn28022(m, f)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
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
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(i)
	return i
e:
	base.MemoryCopy(m, h, f, b)
	goto f
}
func Fn1193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, j, d, k, f, b, c, l, h, i, n int32
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	d = j
a:
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	return 0
b:
	Fn1206(m, 11, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return -1
	}
d:
	return 0
c:
	b = Fn28022(m, f)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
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
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(i)
	return i
e:
	base.MemoryCopy(m, h, f, b)
	goto f
}
func Fn1194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, j, d, k, f, b, c, l, h, i, n int32
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	d = j
a:
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	return 0
b:
	Fn1206(m, 11, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return -1
	}
d:
	return 0
c:
	b = Fn28022(m, f)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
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
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(i)
	return i
e:
	base.MemoryCopy(m, h, f, b)
	goto f
}
func Fn1248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, e, k, l, n, o, p, q, r, s int32
	var f int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	i = Fn9565(m, h, 8580701, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = c - 16
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = Fn1223(m, d, o, p, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	f = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
b:
	m.G0 = b + 32
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn11878(m, 0, 9036108, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	f = 3
	goto e
}
func Fn1283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, j, b, k, l, f, c, d, n, h, i int32
	e = 0
	if l0 == e {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		b = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	b = j
a:
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if l == 3 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
b:
	Fn1206(m, 11, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return -1
	}
e:
	return 0
f:
	c = Fn28022(m, f)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(i)
	return i
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if f != 0 {
		goto f
	}
	goto d
g:
	base.MemoryCopy(m, h, f, c)
	goto h
}
func Fn1284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, j, b, k, l, g, c, d, n, h, i int32
	e = 0
	if l0 == e {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		b = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	b = j
a:
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if l != 3 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = Fn28022(m, g)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(i)
	return i
b:
	Fn1206(m, 11, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return -1
	}
d:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
e:
	base.MemoryCopy(m, h, g, c)
	goto f
}
func Fn1350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, b, h, c, i, j, k, l, n, d, o int32
	if l2 == 0 {
		goto c
	}
	b = Fn9490(m, l2&-8+24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	c = b + 16
	if l2 != 0 {
		goto d
	}
e:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+c))) = uint8(i)
	j = Fn1348(m, l0, b, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	d = n - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	return j
c:
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	f = Fn1348(m, l0, e, l3)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
d:
	base.MemoryCopy(m, c, l1, l2)
	goto e
}
func Fn1386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, k, d, l, h, f, b, c, n, i, j int32
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	d = k
a:
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if h == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if f == 0 {
		goto b
	}
	b = Fn28022(m, f)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	i = c + 16
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b+i))) = uint8(j)
	return j
c:
	Fn1206(m, 11, 1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return -1
	}
d:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
e:
	base.MemoryCopy(m, i, f, b)
	goto f
}
func Fn1556(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, g, a, h, i, j, k, l, c, n, o, p, q, f, r, s int32
	var d int32
	_, _ = i, n
	e = 0
	g = m.G0
	a = g - 80
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if h == e {
		d = e
		goto b
	}
	i = Fn9116(m, a+16, 50, 8472840, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn12546(m, l0, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	c = 1
d:
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	n = Fn9116(m, a+16, 50, 8950991, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn12546(m, l0, a+16)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	f = c + 1
	if f != 1001 {
		c = f
		goto d
	}
	d = 0
b:
	m.G0 = a + 80
	return d
a:
	return 0
c:
	r = Fn12471(m, l0, l1, a+16)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
	goto b
}
func Fn1594(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, e, p, f, q, c, r, g, h, s, t, i, j, k int32
	var l, u, v, n, w, x int32
	d = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != e {
		goto c
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 4 {
		goto d
	}
	h = 1
	s = Fn9553(m, c, b+12, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	i = c
	j = 9
	k = h
f:
	l = 0
	Fn9530(m, j, k, l, l, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn1588(m, w-72, l1, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = v
	goto b
c:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		i = d
		j = e
		k = d
		goto f
	}
a:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	n = g
	goto b
}
func Fn1751(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, c, g, h, i, j, d, k, l, n, o, p, q int32
	_, _, _ = i, l, o
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if f&1 == 0 {
		goto c
	}
d:
	m.G0 = b + 16
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k == 0 {
		goto b
	}
	l = Fn1750(m, l0, 9300121, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = Fn1748(m, l0, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q | 1
	goto d
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9443(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	i = Fn1750(m, l0, 9158324, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto f
	}
a:
	return
}
func Fn1806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	b = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if b != 0 {
		goto b
	}
c:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if d != 0 {
		goto d
	}
e:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if f != 0 {
		goto f
	}
g:
	h = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if h != 0 {
		goto h
	}
i:
	j = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if j != 0 {
		goto j
	}
k:
	return 0
b:
	Fn11805(m, 25537904)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		*(*int32)(unsafe.Add(a, _consts[15])) = 0
		goto c
	}
a:
	return 0
d:
	Fn11805(m, 25537888)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 0
	goto e
f:
	Fn11805(m, 25537920)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	goto g
h:
	Fn11805(m, 25537952)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	goto i
j:
	Fn11805(m, 25537936)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 0
	goto k
}
func Fn1908(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, k, t, c, u, g, b, v, w, d, x, l, y, h, i, n int32
	var o, p, e, q, f, r, z, j, A, B, C int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 1 {
		goto d
	}
	g = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[20]))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 8 {
		goto e
	}
	j = b
f:
	if j == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn9530(m, 3, 1, B+16, 0, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
d:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
e:
	if b == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	d = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if d == b {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if x&1 != 0 {
		goto h
	}
	p = d
i:
	e = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = base.B2i32(e == b)
	if e == b {
		f = q
		goto c
	}
	if e != 0 {
		p = e
		goto i
	}
	f = q
c:
	r = f
j:
	if r != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[20]))
	j = z
	goto f
h:
	l = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if l == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+288))
	h = y
	i = l - 1
l:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	o = base.B2i32(n == b)
	if n == b {
		f = o
		goto c
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto l
	}
	f = o
	goto c
k:
	r = 0
	goto j
g:
	Fn9530(m, 9, 1, 0, 18, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
}
func Fn2015(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c float64
	b = base.F64_mul(l0, l0)
	a = base.F64_abs(l0)
	if base.F64_lt(a, float64(1)) != 0 {
		return base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_mul(b, base.F64_sub(float64(2), l1))), base.F64_mul(b, base.F64_sub(float64(3), l1))), float64(1))
	}
	if base.F64_lt(a, float64(2)) != 0 {
		c = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, base.F64_mul(b, base.F64_neg(l1))), base.F64_mul(b, base.F64_mul(l1, float64(5)))), base.F64_mul(a, base.F64_mul(l1, float64(-8)))), base.F64_mul(l1, float64(4)))
	} else {
		c = float64(0)
	}
	return c
}
func Fn2017(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a float64
	b = float64(0)
	if base.F64_lt(l0, float64(-1)) != 0 {
		a = b
		goto a
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		goto b
	}
	if base.F64_lt(l0, float64(1)) == 0 {
		a = b
		goto a
	}
	a = base.F64_add(base.F64_mul(l0, base.F64_mul(l0, base.F64_mul(base.F64_add(base.F64_add(l0, l0), float64(-3)), float64(0.9200000166893005)))), float64(1))
a:
	return a
b:
	return base.F64_add(base.F64_mul(l0, base.F64_mul(l0, base.F64_mul(base.F64_sub(float64(-3), base.F64_add(l0, l0)), float64(0.9200000166893005)))), float64(1))
}
func Fn2110(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	_, _, _, _, _, _, _ = c, e, g, i, k, n, p
	b = *(*int32)(unsafe.Add(a, _consts[21]))
	switch l0 - 3 {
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
b:
	n = Fn28034(m, b, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn27955(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
g:
	k = Fn27978(m, 9298159, 10, 1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
f:
	i = Fn27978(m, 9297683, 9, 1, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
e:
	g = Fn27978(m, 9298487, 11, 1, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
d:
	e = Fn27978(m, 9298182, 12, 1, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto b
c:
	c = Fn27978(m, 9297433, 10, 1, b)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto b
	}
a:
	return
}
func Fn2312(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, d, a, e, f, g, h, i, j, k, l, n, o int32
	c = 0
	d = m.G0
	a = d - 48
	m.G0 = a
	*(*uint8)(unsafe.Add(b, uint32(a)+27)) = uint8(c)
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a + 27
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 40
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 32
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 36
	f = Fn9565(m, e, 8990888, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = a + 48
	return
a:
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(a)+44))
	i = *(*int32)(unsafe.Add(b, uint32(a)+40))
	j = *(*int32)(unsafe.Add(b, uint32(a)+32))
	k = *(*int32)(unsafe.Add(b, uint32(a)+36))
	l = *(*int32)(unsafe.Add(b, uint32(a)+28))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+27)))
	Fn2313(m, l1, h, i, j, k, l, n, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2314(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, d, a, e, f, g, h, i, j, k, l, n, o int32
	c = 0
	d = m.G0
	a = d - 48
	m.G0 = a
	*(*uint8)(unsafe.Add(b, uint32(a)+27)) = uint8(c)
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a + 27
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 40
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 32
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 36
	f = Fn9565(m, e, 8990888, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
b:
	m.G0 = a + 48
	return
a:
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(a)+44))
	i = *(*int32)(unsafe.Add(b, uint32(a)+40))
	j = *(*int32)(unsafe.Add(b, uint32(a)+32))
	k = *(*int32)(unsafe.Add(b, uint32(a)+36))
	l = *(*int32)(unsafe.Add(b, uint32(a)+28))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+27)))
	Fn2313(m, l1, h, i, j, k, l, n, 1)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2385(m *base.Module, l0 int32) {
	a := m.M
	var d, b, g, h, e, i, c, j, k, f, l int32
	if l0 == 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == d {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = h - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
a:
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[23]))
	if c != 0 {
		goto e
	}
f:
	return
c:
	return
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if j&64 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto d
	}
	Fn9443(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[23])) = 0
	goto f
}
func Fn2565(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, c, h, d, e, i, j, k, l, f, n int32
	g = m.G0
	b = g - 32
	m.G0 = b
	c = Fn10026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l1 != 0 {
		goto c
	}
	d = 9357320
d:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if l1 != 0 {
		goto e
	}
	e = 9357320
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn11878(m, i, 8558711, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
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
	m.G0 = b + 32
	return
a:
	return
c:
	d = 9287909
	goto d
e:
	e = l1
	goto f
}
func Fn2704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, e, l, n, f, o, p, q, r, g, d, b, s int32
	var t, u, v, c, w int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j != 8 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k != 8 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if n == p {
		goto d
	}
b:
	q = Fn11590(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	c = q
a:
	w = m.G0
	m.G0 = w + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = 32
	d = *(*int32)(unsafe.Add(a, uint32(f-g)))
	b = *(*int32)(unsafe.Add(a, uint32(e-g)))
	if b == 0 {
		goto f
	}
	if d == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		c = u ^ 1
		goto a
	}
e:
	return 0
f:
	c = base.B2i32(d != b)
	goto a
g:
	c = 1
	goto a
}
func Fn2723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, b, j, k, d, l, e, n, c, o, f, p int32
	Fn2376(m, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2376(m, b-40)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b-32)))
	if k == 0 {
		goto c
	}
	e = b - 16
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if n == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b-24)))
	o = *(*int32)(unsafe.Add(a, uint32(b-20)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if f&65280 != 0 {
		goto e
	}
f:
	return
a:
	return
b:
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
c:
	d = 0
	Fn11878(m, d, 8586591, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	goto f
}
func Fn2755(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, n, f, g, h, o, i, j, p, e, c, q, r, s, t int32
	var k int32
	var u, v, l int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d <= 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(n+d<<1-2))))
	if 55295 < uint32(f) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = f
	g = d - 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	e = g
	c = b
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if e <= q {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	s = *(*int32)(unsafe.Add(a, uint32(r)+40))
	v = m.T0[s].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = v
e:
	k = base.I32_wrap_i64(l)
f:
	return k
a:
	h = Fn26983(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = h
	i = -1
	if h == i {
		k = i
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = *(*int32)(unsafe.Add(a, uint32(j)+40))
	e = p
	c = j
	goto c
b:
	return 0
d:
	u = *(*int64)(unsafe.Add(a, uint32(c)+32))
	l = u + base.I64_extend_i32_u(e)
	goto e
}
func Fn2756(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, n, o, f, g, h, p, i, j, q, e, c, r, s, t int32
	var u, k int32
	var v, w, l int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if n <= d {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(o+d<<1))))
	if 55295 < uint32(f) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = f
	g = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	e = g
	c = b
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if e <= r {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	t = *(*int32)(unsafe.Add(a, uint32(s)+40))
	w = m.T0[t].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	l = w
e:
	k = base.I32_wrap_i64(l)
f:
	return k
a:
	h = Fn26982(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = h
	i = -1
	if h == i {
		k = i
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = *(*int32)(unsafe.Add(a, uint32(j)+40))
	e = q
	c = j
	goto c
b:
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(c)+32))
	l = v + base.I64_extend_i32_u(e)
	goto e
}
func Fn2830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, d, b, l, n, e, o, p, f, g, q, r, h, i, s int32
	var j int32
	if l2 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn9472(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn11466(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d - 16
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 20845904
	f = d - 8
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+88))
	r = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(q)>>28))+uint32(_consts[25]))))
	h = r
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(base.B2i32(h == 2))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+108))
	j = s
f:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	return b
b:
	c = 0
	Fn11878(m, c, 8871591, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
c:
	h = -1
	goto d
e:
	j = 0
	goto f
}
func Fn2857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, l, b, n, e, o, f, p, d, q, r, g, s, t, h, i int32
	var j, k, u int32
	c = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	Fn2376(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != e {
		goto c
	}
	d = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 4 {
		goto d
	}
	g = 1
	s = Fn9553(m, d, b+12, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	h = d
	i = 9
	j = g
e:
	k = 0
	Fn9530(m, i, j, k, k, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto f
c:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = c
	i = e
	j = c
	goto e
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	goto b
}
func Fn3044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, b, i, j, c, d, e, k, g, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	b = Fn2968(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	} else {
	}
	if b == 0 {
		j = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
		return 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(d)+12))
		if e != 0 {
			*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = k
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = b
		g = c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 2136
	return 0
}
func Fn3129(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, e, h, i, j, k, c, d int32
	_ = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+80))
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e != 0 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l0 == j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k != l0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if d != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
f:
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	return
b:
	h = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = c
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	goto h
}
func Fn3144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, s, t, u, v, w, x, i, y, z, j, k, c, l, n int32
	var A, B, o, p, e, C, D, E, F, f, g, q, b, G, H, r int32
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+96))
	if l1 == d {
		f = d
		goto a
	}
	if l2 == 0 {
		f = d
		goto a
	}
	u = 20861600
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[26]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[26]))))
	y = *(*int32)(unsafe.Add(a, _consts[27]))
	z = base.I32_rem_u_s(w*(i*i)+l2, y)
	j = z << 4
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	if k == 0 {
		goto b
	}
	c = j + 20861616
	l = k
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l2 == n {
		goto e
	}
	if uint32(l2) < uint32(n) {
		goto b
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = B << 4
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	if p != 0 {
		c = u + o
		l = p
		goto d
	}
b:
	e = 0
g:
	if e != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[30]))
	E = Fn2979(m, t, D, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto i
	}
	f = E
a:
	g = f
j:
	if g == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b = h
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == G {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == H {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r != 0 {
		b = r
		goto k
	}
c:
	return 0
e:
	A = Fn3006(m, l, l1, l2)
	a = m.M
	if A == 0 {
		goto f
	}
	e = c
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = C
	goto j
i:
	return 0
l:
	return b
m:
	return b
}
func Fn3152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, c, i, b, j, f, g, k, l, n, o, p, q, r, s int32
	var t, d int32
	var u int64
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = Fn2987(m, i, 68)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 7
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	g = 60
	k = *(*int32)(unsafe.Add(a, uint32(f)+88))
	l = Fn3002(m, b+g, l1+g, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn3131(m, b, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	d = b
c:
	m.G0 = c + 16
	return d
a:
	return 0
d:
	d = e
	goto c
b:
	u = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+88))
	Fn3132(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2997(m, c+8, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = e
	goto c
}
func Fn3414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, f, c, d, g, b, i, e, j int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h == 45 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(f) < uint32(c+1) {
		goto b
	}
	e = c
c:
	j = 33
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2554
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e + 1
	return l1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2559
	return l1 + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = f - d + 4097
	b = Fn3535(m, d, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b + g
	e = b + (c - d)
	goto c
e:
	return 0
}
func Fn3444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, f, c, d, g, b, i, e, j int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h == 93 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(f) < uint32(c+1) {
		goto b
	}
	e = c
c:
	j = 93
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2588
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e + 1
	return l1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2590
	return l1 + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = f - d + 4097
	b = Fn3535(m, d, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b + g
	e = b + (c - d)
	goto c
e:
	return 0
}
func Fn3464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, i, j, k, l, n, o, p, q, d, e, r, s, c int32
	var f int32
	if l1 != l2 {
		goto b
	}
	f = l1
c:
	return f
b:
	b = l1
d:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))))
	if h == 255 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(d) <= 1114111 {
		goto f
	}
g:
	c = b + 1
	if c != l2 {
		b = c
		goto d
	}
	f = c
	goto c
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j == 59 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, n, b, 28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn3466(m, l0, b, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return p
h:
	k = Fn3466(m, l0, b+1, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
f:
	e = d << 4
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[31]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e | s
	goto g
}
func Fn3582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, j, b, k, g, h, d, l, n, o, p, q, r, s, i int32
	var t, u, c int32
	e = 0
	f = 25634244
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(e)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if k != 0 {
		c = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	if l1 != 0 {
		goto c
	}
	g = b + 11
d:
	if l1 != 0 {
		goto e
	}
	h = 0
f:
	d = Fn3562(m, f, l0, 0, g, h, 17, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != b+12 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	o = Fn2991(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = o
	q = *(*int32)(unsafe.Add(a, _consts[33]))
	r = Fn3544(m, q, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = r
	i = *(*int32)(unsafe.Add(a, _consts[34]))
	if i == 0 {
		c = d
		goto b
	}
	t = Fn3537(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = t
	c = d
b:
	m.G0 = b + 32
	return c
c:
	g = l1
	goto d
e:
	h = l2
	goto f
a:
	return 0
}
func Fn3627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, i, c, j, d, k, e, l, f, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn3696(m, 7, l1+16, g, l4, 22731904, 4, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c = Fn3696(m, 7, l2+16, i, l4, 22731904, 4, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = Fn3624(m, b, c, 22731904, l3, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e&64 != 0 {
		goto b
	}
	if e&128 != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 == 0 {
		goto d
	}
e:
	return d
a:
	return 0
c:
	Fn28045(m, b)
	a = m.M
	goto b
d:
	if f&128 != 0 {
		goto f
	}
	Fn9443(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto e
f:
	Fn28045(m, c)
	a = m.M
	return d
}
func Fn3692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, c, i, j, b, k, d, e, l, n, f, g, o int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[35]))
	j = *(*int32)(unsafe.Add(a, _consts[36]))
	b = Fn3936(m, l2, l3, l5, l4, i, j, c+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	e = Fn9490(m, d+1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = n + 1
	if f != 0 {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g&64 != 0 {
		goto b
	}
	if g&128 != 0 {
		goto e
	}
	Fn9443(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return l3
a:
	return 0
c:
	base.MemoryCopy(m, e, b+16, f)
	goto d
e:
	Fn28045(m, b)
	a = m.M
	goto b
}
func Fn3732(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e, b, f, g, h int32
	if uint32(l0-10434) <= 281 {
		goto a
	}
	h = 0
b:
	return h
a:
	if base.B2i32(l0 != 10596)&base.B2i32(9 < uint32(l0-10598)) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = 0
	b = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[37]))))
	if 57344 < uint32(b) {
		goto d
	}
	f = b
e:
	if 61440 < uint32(b) {
		goto f
	}
	g = f
g:
	h = g
	goto b
c:
	a = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[37]))))
	if 57344 < uint32(a) {
		goto h
	}
	d = a
i:
	if 61440 < uint32(a) {
		goto j
	}
	e = d
k:
	*(*int32)(unsafe.Add(c, uint32(l1))) = e
	return 8419
h:
	d = a | 983040
	goto i
j:
	e = a | 65536
	goto k
d:
	f = b | 983040
	goto e
f:
	g = b | 65536
	goto g
}
func Fn4091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, c, d, e, j, k, l, n, f, g, o, p, h, q, r, s int32
	var t, b int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(n) <= 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+96))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	b = 0
a:
	m.G0 = c + 16
	return b
c:
	e = -1
	if l2 != 0 {
		b = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	Fn11878(m, 0, 8916315, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		b = e
		goto a
	}
b:
	return 0
d:
	f = -1
	if l2 != 0 {
		b = f
		goto a
	}
	g = 0
	Fn11878(m, g, 8479556, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = f
	goto a
}
func Fn4092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, c, d, e, j, k, l, n, f, g, o, p, h, q, r, s int32
	var t, b int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(n) <= 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+100))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	b = 0
a:
	m.G0 = c + 16
	return b
c:
	e = -1
	if l2 != 0 {
		b = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	Fn11878(m, 0, 8916315, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		b = e
		goto a
	}
b:
	return 0
d:
	f = -1
	if l2 != 0 {
		b = f
		goto a
	}
	g = 0
	Fn11878(m, g, 8479556, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = f
	goto a
}
func Fn4111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, g, c, h, k, l, n, e, o, i, f, p, d int32
	j = m.G0
	b = j - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
c:
	h = -1
	if l2 != 0 {
		d = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn11878(m, 0, 8916315, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	d = h
a:
	m.G0 = b + 16
	return d
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	f = 0
	if i&65280 == f {
		d = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	d = f
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != 0 {
		goto e
	}
	goto c
d:
	return 0
}
func Fn4112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, g, c, h, k, l, n, e, o, i, f, p, d int32
	j = m.G0
	b = j - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
c:
	h = -1
	if l2 != 0 {
		d = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn11878(m, 0, 8916315, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	d = h
a:
	m.G0 = b + 16
	return d
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	f = 0
	if i&65280 == f {
		d = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	d = f
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != 0 {
		goto e
	}
	goto c
d:
	return 0
}
func Fn4126(m *base.Module, l0 int32) {
	a := m.M
	var e, c, b, j, k, l, d, n, o, f, p, q, g, h, i, r int32
	var s int32
	e = l0 - 8
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != 0 {
		goto d
	}
	i = c
e:
	Fn9443(m, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	Fn11604(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto h
	}
i:
	Fn9443(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == g {
		goto b
	}
	i = h
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn3953(m, b, 0, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto g
	}
a:
	return
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto i
}
func Fn4128(m *base.Module, l0 int32) {
	a := m.M
	var j, k, e, c, b, d, l, n, o, p, f, q, g, r, s, h int32
	var i, t, u, v int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto e
	}
	e = l0 - 8
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != 0 {
		goto f
	}
	i = c
g:
	Fn9443(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	Fn11604(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = m.G0
	m.G0 = v + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+48))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	f = 0
	Fn8929(m, f, 2, 8467451, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g != 0 {
		goto h
	}
d:
	Fn9443(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto b
	}
	i = h
	goto g
a:
	return
h:
	Fn9443(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, c, g, d, b, h, i int32
	if uint32(l0) < 2097152 {
		goto b
	}
	if l0&2097151 != 0 {
		goto b
	}
	e = Fn12007(m, l0, 262177)
	a = m.M
	if e != -1 {
		c = e
		goto c
	}
b:
	f = Fn12007(m, l0, 33)
	a = m.M
	if f != -1 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 8631182
	return 0
c:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	d = base.I32_wrap_i64(base.I64_extend_i32_u(g) * base.I64_extend_i32_u(int32(20)))
	b = Fn28044(m, d)
	a = m.M
	if b == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if h&3 == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), d)
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
		*(*int32)(unsafe.Add(a, uint32(b))) = b + 4
		return 1
	}
	i = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if l0 != i {
		goto d
	}
	Fn28045(m, c-24)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 8964387
	return 0
d:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	goto e
}
func Fn4153(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, x, h, y, z, d, A, e, B, C, o, k, p, D, q, E int32
	var F, r, G, H, s, f, I, l, t, J, K, u, L, N, v, n int32
	var j, O, w, P, g, Q, R, S, T, U, b int32
	var i int64
	c = 0
	x = m.G0
	h = x - 48
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		b = c
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 6 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == 0 {
		b = c
		goto a
	}
	e = Fn4248(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[39]))
	o = C + 24
	k = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p == k {
		goto e
	}
	q = p
f:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, _consts[40]))
	r = F ^ q
	G = *(*int32)(unsafe.Add(a, uint32(o)+12))
	H = base.I32_rem_u_s(r, G)
	s = *(*int32)(unsafe.Add(a, uint32(E+H<<2)))
	if s == 0 {
		n = k
		goto c
	}
	f = s
g:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I != r {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e != l {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if L != 1 {
		n = u
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = N
j:
	if j == 0 {
		b = c
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+264)))
	if O != 0 {
		b = c
		goto a
	}
	w = 1
	P = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if P != w {
		b = w
		goto a
	}
	g = h + 8
	i = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(g))) = i
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	S = Fn4247(m, j, h+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Fn11770(m, h+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	b = base.B2i32(S == 0)
a:
	m.G0 = h + 48
	return b
b:
	return 0
e:
	D = Fn11774(m, e)
	a = m.M
	q = D
	goto f
c:
	j = n
	goto j
m:
	n = k
	goto c
d:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if v != 0 {
		f = v
		goto g
	}
	goto m
h:
	t = *(*int32)(unsafe.Add(a, uint32(l)+12))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != J {
		goto d
	}
	K = Fn28009(m, l+16, e+16, t)
	a = m.M
	if K != 0 {
		goto d
	}
	goto i
k:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
	goto l
}
func Fn4306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, e, p, f, q, c, r, g, h, s, t, i, j, k int32
	var l, u, n, v int32
	d = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != e {
		goto c
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 4 {
		goto d
	}
	g = 1
	h = b + 12
	s = Fn9553(m, c, h, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		n = h
		goto b
	}
	i = c
	j = 9
	k = g
e:
	l = 0
	Fn9530(m, j, k, l, l, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto f
c:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		i = d
		j = e
		k = d
		goto e
	}
a:
	return
d:
	n = c
	goto b
}
func Fn4307(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, e, p, f, q, c, r, g, h, s, t, i, j, k int32
	var l, u, n, v int32
	d = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != e {
		goto c
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 4 {
		goto d
	}
	g = 1
	h = b + 12
	s = Fn9553(m, c, h, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		n = h
		goto b
	}
	i = c
	j = 9
	k = g
e:
	l = 0
	Fn9530(m, j, k, l, l, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v & 127
	goto f
c:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		i = d
		j = e
		k = d
		goto e
	}
a:
	return
d:
	n = c
	goto b
}
func Fn4363(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, d, h, b, l, n, i, o, p, c, j, q, k, r int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
e:
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 == f {
		goto e
	}
	if 0 < f {
		goto f
	}
	k = e
g:
	Fn9443(m, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto d
f:
	g = e
	d = f
	h = 0
h:
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == 0 {
		c = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if l&64 != 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	i = n - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		c = d
		goto a
	}
	Fn9443(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = p
a:
	j = h + 1
	if j < c {
		g = g + 12
		d = c
		h = j
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = q
	goto g
b:
	return
}
func Fn4430(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, c, g, h, i, j, d, k, l, n, o, p int32
	_ = i
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto c
	}
d:
	p = m.G0
	m.G0 = p + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != 0 {
		goto g
	}
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if n&1 != 0 {
		goto i
	}
	Fn9443(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto d
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		goto f
	}
a:
	return
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if k&1 != 0 {
		goto k
	}
	Fn9443(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto h
k:
	Fn28045(m, d)
	a = m.M
	goto l
i:
	Fn28045(m, b)
	a = m.M
	goto j
}
func Fn4515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, c, j, k, d, e, l, n, o, p, q, f, r, s, t int32
	var u, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if i&1 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(k) < uint32(d+l2) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = Fn20138(m, n, l1, l2, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = q + l2
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(r) <= uint32(f) {
		goto e
	}
	g = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	h = l2
g:
	return h
b:
	c = 0
	Fn8929(m, c, 2, 8402708, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return -1
	}
a:
	return 0
c:
	e = 0
	Fn8929(m, e, 2, 9131481, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return -1
d:
	h = -1
	goto g
e:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	t = s | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = u
	goto f
}
func Fn4545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c, h, f, i, j, k, l, n, o, p, q, r, s int32
	var t, g int32
	_, _ = n, q
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == 0 {
		goto a
	}
	e = 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if c&e != 0 {
		goto d
	}
	if c&2 != 0 {
		goto a
	}
	f = Fn19972(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	switch f - 100 {
	case 0:
		g = e
		goto e
	case 1:
		goto f
	default:
	}
	if f == 1 {
		goto g
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4517(m, s, l0, 8977132, 233)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	g = 0
e:
	return g
d:
	h = c & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	return 1
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	k = j | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = Fn19974(m, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	return 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = Fn19974(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, c, j, k, b, l, d, n, o, e, p, f, q, r, s int32
	var t, g, u, v int32
	_, _, _ = n, q, u
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	b = *(*int32)(unsafe.Add(a, uint32(c-k)))
	if b == 0 {
		goto c
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	if e&8 != 0 {
		goto d
	}
	if e&1 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[42]))
	g = 0
	u = Fn10008(m, t, g, 8930860, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
b:
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[42]))
	d = 0
	n = Fn10008(m, l, d, 8491104, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[42]))
	f = 0
	q = Fn10008(m, p, f, 9127557, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	return
}
func Fn4821(m *base.Module, l0 int32) {
	a := m.M
	var b, i, d, e, f, c, g, j, k, l, n, o, h, p, q, r int32
	var s, t, u, v int32
	_ = n
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	if i&1 != 0 {
		goto c
	}
	d = 1
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if e <= d {
		goto d
	}
	f = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f - 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if c == j {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if c == k {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c == l {
		goto b
	}
	n = Fn9235(m, c, 3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+106)))
	if p&32 == 0 {
		goto c
	}
	Fn4819(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9443(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn4818(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn9443(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
d:
	f = d
	goto e
a:
	return
}
func Fn4825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, c, d, e, i, j, k, l, b, n, f, o int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l2 != 0 {
		goto a
	}
	c = 0
b:
	if c != 0 {
		goto c
	}
	d = g
d:
	if d == 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if f&65280 != 0 {
		goto f
	}
g:
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	c = h
	goto b
c:
	d = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8044(m, l1, e+16, i, l2, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, _consts[43]))
	if k == 0 {
		goto i
	}
	Fn11805(m, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
		return -1
	}
h:
	return 0
i:
	return 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	goto g
}
func Fn4828(m *base.Module, l0 int32) {
	a := m.M
	var h, e, i, b, j, c, d, k, f, l, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if h != 0 {
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto c
	}
d:
	return
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	goto b
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j&64 != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn9490(m, c&-8+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto g
	}
h:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(l)
	g = d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	goto d
e:
	g = b
	goto i
f:
	return
g:
	base.MemoryCopy(m, f, b+16, c)
	goto h
}
func Fn5019(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, h, i, j, b, d, k, l, n, e, o, p, q int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if i == 8 {
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = c + 16
	return
e:
	Fn9528(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto c
	}
a:
	return
g:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if d&1 == 0 {
		goto c
	}
	if d&2 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto b
	}
	l = Fn5451(m, b, 9352140, 17)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 0 {
		goto b
	}
	e = Fn5463(m, b, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	Fn9443(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	Fn5551(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if b != 0 {
		goto g
	}
	goto d
	goto d
}
func Fn5250(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, e, b, k, l, n, d, f, o, p, g, q, r, h, s, i int32
	var c int32
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	d = 2
	if l == 8 {
		f = l0 + e
	} else {
		f = 0
	}
	o = Fn9566(m, k, f, 9069318, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		return
	}
	if o == -1 {
		c = d
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)+12))
		q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
		if q != 8 {
			c = d
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(g)))
			h = *(*int32)(unsafe.Add(a, uint32(r-8)))
			if h == 0 {
				c = d
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(h)+64))
				if 0 < s {
					i = 3
				} else {
					i = 2
				}
				c = i
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	m.G0 = b + 16
	return
}
func Fn5393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, c, C, D, E, l, F, n, G, o, p, f, H, I, q int32
	var i, d, J, r, e, j, s, K, L, N, t, O, u, P, v, w int32
	var g, Q, R, x, k, h, S, T, y, z, U, A int32
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch B - 4 {
	case 0:
		goto i
	default:
	case 3:
		goto j
	}
a:
	z = 0
	Fn8929(m, z, 2, 8784426, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	A = -1
k:
	return A
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = y
	return 0
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C&4 != 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n+(G|c)<<2)))
	if o == -1 {
		i = c
		goto b
	}
	p = o
m:
	f = p + n
	H = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if H != c {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if I != 0 {
		goto e
	}
	d = f
f:
	if d != 0 {
		goto n
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 1
	s = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if K&4 != 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u+(P|j)<<2)))
	if v == -1 {
		k = s
		goto c
	}
	w = v
q:
	g = w + u
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Q != j {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if R != 0 {
		goto g
	}
	h = g
h:
	if h == 0 {
		A = 0
		goto k
	}
	S = Fn11668(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(S)
	return 0
b:
	d = i
	goto f
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(c) < uint32(D) {
		goto r
	}
s:
	d = 0
	goto f
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = E + 0
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F != 0 {
		i = l
		goto b
	}
	goto s
t:
	i = c
	goto b
e:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != -1 {
		p = q
		goto m
	}
	goto t
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J != 4 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = r
	goto o
c:
	h = k
	goto h
p:
	L = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(j) < uint32(L) {
		goto u
	}
v:
	h = 0
	goto h
u:
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = N + 16
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if O != 0 {
		k = t
		goto c
	}
	goto v
w:
	k = s
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x != -1 {
		w = x
		goto q
	}
	goto w
d:
	return 0
}
func Fn5426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, n, f, o, p, c, b, g, h, q, e, i, j, r, s int32
	var t, u, k float64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = Fn9498(m, 1, l<<2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f != 0 {
		goto b
	}
	j = 0
c:
	Fn5446(m, l0, d, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = 0
	b = p
	g = f
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if h != 0 {
		goto e
	}
	e = c
f:
	i = g - 1
	if i != 0 {
		c = e
		b = b + (o<<1&8 ^ 24)
		g = i
		goto d
	}
	j = e << 2
	goto c
e:
	if h == 5 {
		goto g
	}
	u = Fn11654(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	k = u
h:
	*(*float32)(unsafe.Add(a, uint32(d+c<<2))) = base.F32_demote_f64(k)
	e = c + 1
	goto f
g:
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	k = t
	goto h
}
func Fn5486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, g, p, ap, q, I, h, aq, J, r, c, b, s, i, ar, K int32
	var f, L, d, as, N, O, j, P, t, u, at, au, Q, k, R, av int32
	var v, S, T, U, V, w, aw, W, ax, X, l, Y, x, y, ay, az int32
	var Z, n, aa, aA, z, ab, ac, ad, ae, A, aB, af, aC, ag, ah, B int32
	var ai, C, D, aD, aj, o, ak, al, E, aE, aF, F, am, an, G, aG int32
	var ao, aH, e, aI, aJ, aK int32
	H = l1 + 16
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	if p == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = ap + g
	I = 1
	h = Fn9498(m, q+I, I)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	r = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if r != 0 {
		goto h
	}
i:
	if g == 0 {
		c = h
		b = q
		goto d
	}
	base.MemoryCopy(m, h+r, H, g)
	c = h
	b = q
d:
	if l3 != 0 {
		goto j
	}
k:
	Fn5446(m, l0, c, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	if p != 0 {
		goto l
	}
e:
	return
g:
	c = H
	b = g
	goto d
c:
	return
h:
	base.MemoryCopy(m, h, J+16, r)
	goto i
j:
	s = 0
	if b <= s {
		f = s
		goto f
	}
	i = s
m:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	if ar == 123 {
		f = i
		goto f
	}
	K = i + 1
	if b != K {
		i = K
		goto m
	}
n:
	if b <= 0 {
		goto o
	}
	O = 0
	if b != 1 {
		goto p
	}
	V = c
	w = O
q:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = 8
	ax = int32(*(*uint16)(unsafe.Add(a, uint32((aw^int32(uint32(w&65280)>>(uint(W)%32)))<<1)+uint32(_consts[45]))))
	e = ax ^ w<<(uint(W)%32)
a:
	aI = e & 16383
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(aI)
	goto k
r:
	if d <= 0 {
		goto s
	}
	ag = c + f
	ah = 0
	if d != 1 {
		goto t
	}
	an = ag
	G = ah
u:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	ao = 8
	aH = int32(*(*uint16)(unsafe.Add(a, uint32((aG^int32(uint32(G&65280)>>(uint(ao)%32)))<<1)+uint32(_consts[45]))))
	e = aH ^ G<<(uint(ao)%32)
	goto a
b:
	if b <= 0 {
		goto v
	}
	X = 0
	if b != 1 {
		goto w
	}
	ae = c
	A = X
x:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = 8
	aC = int32(*(*uint16)(unsafe.Add(a, uint32((aB^int32(uint32(A&65280)>>(uint(af)%32)))<<1)+uint32(_consts[45]))))
	e = aC ^ A<<(uint(af)%32)
	goto a
y:
	if f^-1+b == d {
		goto b
	}
	if d != 0 {
		goto r
	}
	goto b
f:
	if b == f {
		goto n
	}
	L = f + 1
	if b <= L {
		goto b
	}
	d = 0
z:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d+(c+L)))))
	if as == 125 {
		goto y
	}
	N = d + 1
	if f^-1+b != N {
		d = N
		goto z
	}
	goto b
o:
	e = 0
	goto a
p:
	j = c
	P = b & 2147483646
	t = O
A:
	u = 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j+u))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	Q = 65280
	k = 8
	R = int32(*(*uint16)(unsafe.Add(a, uint32((au^int32(uint32(t&Q)>>(uint(k)%32)))<<(uint(u)%32))+uint32(_consts[45]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32((at^int32(uint32((R^t<<(uint(k)%32))&Q)>>(uint(k)%32)))<<(uint(u)%32))+uint32(_consts[45]))))
	v = av ^ R<<(uint(k)%32)
	S = 2
	T = j + S
	U = P - S
	if U != 0 {
		j = T
		P = U
		t = v
		goto A
	}
	if b&1 == 0 {
		e = v
		goto a
	}
	V = T
	w = v
	goto q
v:
	e = 0
	goto a
w:
	l = c
	Y = b & 2147483646
	x = X
B:
	y = 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l+y))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Z = 65280
	n = 8
	aa = int32(*(*uint16)(unsafe.Add(a, uint32((az^int32(uint32(x&Z)>>(uint(n)%32)))<<(uint(y)%32))+uint32(_consts[45]))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32((ay^int32(uint32((aa^x<<(uint(n)%32))&Z)>>(uint(n)%32)))<<(uint(y)%32))+uint32(_consts[45]))))
	z = aA ^ aa<<(uint(n)%32)
	ab = 2
	ac = l + ab
	ad = Y - ab
	if ad != 0 {
		l = ac
		Y = ad
		x = z
		goto B
	}
	if b&1 == 0 {
		e = z
		goto a
	}
	ae = ac
	A = z
	goto x
s:
	e = 0
	goto a
t:
	B = ag
	ai = d & 2147483646
	C = ah
C:
	D = 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(B+D))))
	aj = 65280
	o = 8
	ak = int32(*(*uint16)(unsafe.Add(a, uint32((aD^int32(uint32(C&aj)>>(uint(o)%32)))<<(uint(D)%32))+uint32(_consts[45]))))
	al = 2
	E = B + al
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((ak^C<<(uint(o)%32))&aj)>>(uint(o)%32))^aE)<<(uint(D)%32))+uint32(_consts[45]))))
	F = aF ^ ak<<(uint(o)%32)
	am = ai - al
	if am != 0 {
		B = E
		ai = am
		C = F
		goto C
	}
	if d&1 == 0 {
		e = F
		goto a
	}
	an = E
	G = F
	goto u
l:
	Fn9443(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn5504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, h, i, j, d, k, l, n, o, p, q, r, e int32
	var s int64
	_ = o
	f = m.G0
	b = f - 32
	m.G0 = b
	if l4 == 0 {
		goto c
	}
	q = Fn5459(m, b, l1, l2, l3, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
b:
	m.G0 = b + 32
	return e
c:
	c = Fn5463(m, l2, b+28)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5464(m, l2, c, h, b+8)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
e:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if k == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = Fn11309(m, n, b+8)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		e = d
		goto b
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = -1
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	e = d
	goto b
}
func Fn5505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, g, h, c, i, j, k, l, d, n, o, p, q, r, e int32
	var s int64
	_ = q
	f = m.G0
	b = f - 32
	m.G0 = b
	if l4 == -559038242 {
		goto c
	}
	c = Fn5463(m, l2, b+28)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5464(m, l2, c, j, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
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
	e = d
b:
	m.G0 = b + 32
	return e
c:
	g = Fn5468(m, b, l1, l2, l3, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		e = g
		goto b
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = -1
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	e = d
	goto b
}
func Fn5548(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, l, n, o, d, f, p, g, b, h, q, r, c, i, s int32
	var t, u, j int32
	e = 0
	if l0 == e {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k != 7 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f != 0 {
		goto e
	}
a:
	return
c:
	n = Fn9271(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		goto d
	}
f:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = f
	b = p
	h = e
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q&4 != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = r
	i = b + 24
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9273(m, t, 8703260, c+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto f
	}
b:
	j = g - 1
	if j != 0 {
		g = j
		b = i
		h = c
		goto g
	}
	goto a
h:
	c = h
	i = b + 16
	goto i
}
func Fn5930(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e, j, k, l, n, o, p, q, r, s, t, f, g int32
	var h, u, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	if d != 0 {
		goto b
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+120)) = uint16(i)
	return i
b:
	c = l0 + 16
	b = d
d:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k)+120)))
	if l == 1 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		b = h
		goto d
	}
	goto c
e:
	n = *(*int32)(unsafe.Add(a, uint32(c+base.I32_extend16_s(e)<<2)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = Fn5915(m, o, 9352140, 17)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	t = *(*int32)(unsafe.Add(a, uint32(c+s<<2)))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+120)) = uint16(g)
	*(*uint8)(unsafe.Add(a, uint32(f)+69)) = uint8(g)
	goto f
a:
	return 0
g:
	Fn5926(m, l0, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return -1
}
func Fn5963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, e, h, i, j, k, l, d, n, o, p, q, r, f, s int32
	var t, b int32
	var u, v int64
	c = -1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[47])))
	if g != 42 {
		b = c
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[48])))
	if u != 2 {
		b = c
		goto a
	}
	e = l1 + 83024
	h = Fn5917(m, l1, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[47])))
	if j != 36 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[49])))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[48])))
	d = Fn5457(m, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if d == 0 {
		b = c
		goto a
	}
	v = Fn28004(m, d, 0, 10)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = v
	Fn9443(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = Fn5917(m, l1, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q < 0 {
		b = c
		goto a
	}
	if 3 < uint32(l2) {
		b = c
		goto a
	}
	f = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[50])))
	Fn5940(m, l0, l1, 1, s, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = f
a:
	return b
b:
	return 0
}
func Fn5965(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var j, b, g, c, d, k, l, n, o, p, q, r, h, e int32
	var f, i int64
	j = m.G0
	b = j - 32
	m.G0 = b
	g = -1
	if base.I32_wrap_i64(l2)&1 != 0 {
		e = g
		goto b
	}
	if l2 != 0 {
		goto c
	}
d:
	e = 0
b:
	m.G0 = b + 32
	return e
c:
	c = 0
	f = 0
e:
	d = Fn5463(m, l0, b+28)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		e = g
		goto b
	}
	if f&1 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5464(m, l0, d, l, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn28022(m, c)
	a = m.M
	Fn9584(m, l1, c, o, b+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = c
g:
	i = f + 1
	if l2 != i {
		c = h
		f = i
		goto e
	}
	goto d
a:
	return 0
f:
	h = d
	goto g
}
func Fn6026(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, b, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	return
a:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[43]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	Fn11878(m, e, 8491231, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[51]))
	if i == j {
		goto d
	}
	goto g
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6030(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, b, d, j, k, e, l, f, n, g, o, p, q, h, r int32
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if b == c {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto c
	}
d:
	g = 2
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if p == 2 {
		goto f
	}
	h = c
g:
	Fn6031(m, l0, l1, o, 0, f, g, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
h:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[43]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	Fn11878(m, e, 8491231, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	if j == k {
		goto h
	}
	goto j
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n&12582912 != 4194304 {
		g = 4
		goto e
	}
	goto d
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = q
	goto g
}
func Fn6058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l, e, n, f, o, p int32
	var q int64
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if c == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if o&33554431 == 0 {
		goto e
	}
	q = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn6059(m, b+8, l1, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.G0 = b + 16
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
	d = *(*int32)(unsafe.Add(a, _consts[43]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	Fn11878(m, e, 8491231, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, _consts[51]))
	if k == l {
		goto a
	}
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn6077(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, b, e, l, n, f, o, c, g, p, h, d int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c&2097152 != 0 {
		goto d
	}
	g = 2
	if c&31457279 == 0 {
		d = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		d = g
		goto a
	}
	if c&32768 != 0 {
		goto e
	}
	h = 3
f:
	d = h
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
g:
	return
b:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
h:
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[43]))
	if e != 0 {
		goto i
	}
j:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	return
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[51]))
	if l == n {
		goto g
	}
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
e:
	h = 2
	goto f
}
func Fn6139(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, c, d, i, j, e, k, l, b, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	return
a:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[43]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	Fn11878(m, e, 8491231, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[51]))
	if i == j {
		goto d
	}
	goto g
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)+320))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, c, d, j, k, e, l, f, b, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if c == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	return
c:
	Fn9528(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
f:
	return
b:
	return
d:
	d = *(*int32)(unsafe.Add(a, _consts[43]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	Fn11878(m, e, 8491231, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	if j == k {
		goto b
	}
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, e, f, j, k, g, l, b, n, c, o, p, h, q int32
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if e == d {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if o == 2 {
		goto d
	}
	h = d
e:
	Fn6031(m, l0, l1, n, 0, c, 8, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	return
b:
	f = *(*int32)(unsafe.Add(a, _consts[43]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	if j == k {
		goto f
	}
	goto h
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+320))
	h = p
	goto e
}
func Fn6222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, d, e, k, l, f, n, c, o, p int32
	var q int64
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if d == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = b + 16
	return
d:
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto a
	}
c:
	return
e:
	e = *(*int32)(unsafe.Add(a, _consts[43]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[51]))
	if k == l {
		goto a
	}
	goto h
i:
	q = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn6059(m, b+8, l1, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o&33554431 != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn6338(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, h, i, j, k, c, l, n, o, b, p, q, d, r int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if i == 10 {
		goto e
	}
f:
	c = 0
	Fn8929(m, c, 2, 8665938, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	r = m.G0
	m.G0 = r + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9528(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q&64 != 0 {
		goto i
	}
	d = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	goto b
k:
	n = *(*int32)(unsafe.Add(a, _consts[54]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = m.T0[o].(func(*base.Module) int32)(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	goto g
e:
	j = *(*int32)(unsafe.Add(a, _consts[53]))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if k == 7 {
		goto k
	}
	goto f
i:
	d = 6
	goto j
}
func Fn6368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c, k, l int32
	if l5 != 16 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if d&1 == 0 {
		goto b
	}
	b = 0
	Fn11878(m, b, 8689981, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return -1
b:
	f = *(*int32)(unsafe.Add(a, _consts[55]))
	if f == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if h&1 == 0 {
		goto c
	}
	Fn6320(m, 8462171)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return -1
	}
a:
	return 0
d:
	Fn6322(m, 2, 8776889)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return -1
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn11427(m, l1, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if !(c < 0) {
		*(*int32)(unsafe.Add(a, uint32(l2+l3))) = c
		return 0
	}
	Fn8929(m, 8394303, 2, 9212380, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return -1
}
func Fn6369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c, k, l int32
	if l5 != 16 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if d&1 == 0 {
		goto b
	}
	b = 0
	Fn11878(m, b, 8689981, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return -1
b:
	f = *(*int32)(unsafe.Add(a, _consts[55]))
	if f == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if h&1 == 0 {
		goto c
	}
	Fn6320(m, 8462171)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return -1
	}
a:
	return 0
d:
	Fn6322(m, 2, 8776889)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return -1
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn11427(m, l1, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if !(c <= 0) {
		*(*int32)(unsafe.Add(a, uint32(l2+l3))) = c
		return 0
	}
	Fn8929(m, 8588370, 2, 9213263, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return -1
}
func Fn6376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, d, l, n, o, p, q, e, f, r, s, c, g, t, u, h int32
	var i, v, w, b, j, x int32
	if l5 != 16 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if k&1 == 0 {
		goto c
	}
	d = 0
	Fn11878(m, d, 8689981, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	return -1
c:
	n = *(*int32)(unsafe.Add(a, _consts[55]))
	if n == 2 {
		goto g
	}
	if l5 == 8 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if p&1 == 0 {
		goto d
	}
	Fn6320(m, 8462171)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return -1
	}
b:
	return 0
g:
	Fn6322(m, 2, 8776889)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	return -1
d:
	if l1 == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 4 {
		goto i
	}
	c = e
j:
	if c == 3 {
		goto k
	}
	h = c
l:
	if h != 2 {
		goto e
	}
	i = 2
	v = Fn11678(m, l1+16, i, 8673838, i)
	a = m.M
	if v != 0 {
		goto e
	}
	b = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(l2+l3))) = uint8(b)
	j = 0
	if b == j {
		goto m
	}
f:
	return j
h:
	b = 0
	goto a
i:
	f = 4
	r = Fn11678(m, l1+16, f, 8780740, f)
	a = m.M
	if r != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		c = s
		goto j
	}
	b = 1
	goto a
e:
	w = Fn27994(m, l1+16)
	a = m.M
	b = base.B2i32(w != 0)
	goto a
k:
	g = 3
	t = Fn11678(m, l1+16, g, 8537989, g)
	a = m.M
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		h = u
		goto l
	}
	b = 1
	goto a
m:
	Fn8929(m, 8660018, 8192, 8912131, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn6378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, d, k, l, n, o, p, e, f, q, r, c, g, s, t, h int32
	var i, u, v, b, w int32
	if l5 != 16 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if j&1 == 0 {
		goto c
	}
	d = 0
	Fn11878(m, d, 8689981, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, _consts[55]))
	if l == 2 {
		goto g
	}
	if l5 == 8 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if o&1 == 0 {
		goto d
	}
	Fn6320(m, 8462171)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return -1
	}
b:
	return 0
g:
	Fn6322(m, 2, 8776889)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	return -1
d:
	if l1 == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 4 {
		goto i
	}
	c = e
j:
	if c == 3 {
		goto k
	}
	h = c
l:
	if h != 2 {
		goto e
	}
	i = 2
	u = Fn11678(m, l1+16, i, 8673838, i)
	a = m.M
	if u != 0 {
		goto e
	}
	b = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(l2+l3))) = uint8(b)
	if b != 0 {
		goto m
	}
f:
	return 0
h:
	b = 0
	goto a
i:
	f = 4
	q = Fn11678(m, l1+16, f, 8780740, f)
	a = m.M
	if q != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		c = r
		goto j
	}
	b = 1
	goto a
e:
	v = Fn27994(m, l1+16)
	a = m.M
	b = base.B2i32(v != 0)
	goto a
k:
	g = 3
	s = Fn11678(m, l1+16, g, 8537989, g)
	a = m.M
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		h = t
		goto l
	}
	b = 1
	goto a
m:
	Fn8929(m, 8660018, 8192, 8912555, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn6383(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, i, c, j, k, f, l, d, n, o, g, p, q, h int32
	_ = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e != -1 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	Fn9443(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	return h
d:
	i = Fn12030(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	goto e
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if j&64 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto g
a:
	return 0
}
func Fn6428(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, e, f, o, g, p, c, h, i, j, q, d, k, r, b int32
	var s int32
	var t int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 0 {
		goto c
	}
	c = e - 40
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h&65280 == 0 {
		b = c
		goto a
	}
	if h&255 == 10 {
		goto d
	}
	d = c
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
	b = d
a:
	t = *(*int64)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	return
b:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
f:
	return
c:
	g = 0
	Fn11878(m, g, 8923019, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if q == 0 {
		b = j
		goto a
	}
	d = j
	goto e
}
func Fn6431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, n, d, e, f, o, g, c, p, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b-32))))
	if k != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
d:
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(b-40)))
	d = *(*int32)(unsafe.Add(a, uint32(n-72)))
	if d != 0 {
		goto f
	}
g:
	f = 0
	Fn11878(m, f, 8895068, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(b-44)))
	if l != 3 {
		goto e
	}
	goto c
h:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto h
	}
	goto g
i:
	c = g
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p == 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h != 0 {
		c = h
		goto k
	}
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn6432(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, c, f, n, o, d, g, h, i, p, e, j, q, b, r int32
	var s int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = c - 32
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c-44)))
	if o == 3 {
		goto a
	}
	d = c - 40
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g&65280 == 0 {
		b = d
		goto b
	}
	if g&255 == 10 {
		goto d
	}
	e = d
e:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
	b = e
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
a:
	return
c:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = h + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if p == 0 {
		b = i
		goto b
	}
	e = i
	goto e
}
func Fn6467(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, g, o, p, h, i, f, j, k, l, b, c, q, n, r, d int32
	e = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if o == 0 {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+32))
	h = *(*int32)(unsafe.Add(a, uint32(p-72)))
	if h == 0 {
		d = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f == 0 {
		goto b
	}
	j = Fn28022(m, f)
	a = m.M
	k = 0
	if k < j {
		goto c
	}
	l = k
d:
	b = l
e:
	c = Fn9490(m, b&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	n = c + 16
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b+n))) = uint8(r)
	d = 262
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	return
b:
	b = 0
	goto e
c:
	l = j
	goto d
f:
	return
g:
	base.MemoryCopy(m, n, f, b)
	goto h
}
func Fn6588(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, c, B, g, j, C, k int32
	var l, d, D, h, e, n, i, o, p, f, E, q, r, F, G, H int32
	var I int64
	_ = G
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	v = Fn9565(m, t, 8556841, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = A - 256
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	g = base.I32_wrap_i64(I)
	j = c + 228
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if C != 0 {
		goto d
	}
	l = 0
e:
	if g != 0 {
		goto f
	}
g:
	if l == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[59]))
	G = Fn9987(m, F, 8591181, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	x = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn6481(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
d:
	Fn27435(m, c)
	a = m.M
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c+224))) = k
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(k)
	l = -1
	goto e
f:
	d = c + 224
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	h = D
	e = 0
h:
	if h == 168 {
		goto i
	}
	i = h
j:
	o = 168 - i
	p = g - e
	if uint32(o) < uint32(p) {
		goto k
	}
	f = p
l:
	Fn27436(m, c, B+e, i, f)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	q = E + f
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	r = f + e
	if uint32(r) < uint32(g) {
		h = q
		e = r
		goto h
	}
	goto g
i:
	Fn27435(m, c)
	a = m.M
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	i = n
	goto j
k:
	f = o
	goto l
}
func Fn6592(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, c, B, g, j, C, k int32
	var l, d, D, h, e, n, i, o, p, f, E, q, r, F, G, H int32
	var I int64
	_ = G
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	v = Fn9565(m, t, 8556841, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = A - 256
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	g = base.I32_wrap_i64(I)
	j = c + 228
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if C != 0 {
		goto d
	}
	l = 0
e:
	if g != 0 {
		goto f
	}
g:
	if l == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[59]))
	G = Fn9987(m, F, 8591181, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	x = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn6481(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
d:
	Fn27435(m, c)
	a = m.M
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c+224))) = k
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(k)
	l = -1
	goto e
f:
	d = c + 224
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	h = D
	e = 0
h:
	if h == 136 {
		goto i
	}
	i = h
j:
	o = 136 - i
	p = g - e
	if uint32(o) < uint32(p) {
		goto k
	}
	f = p
l:
	Fn27436(m, c, B+e, i, f)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	q = E + f
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	r = f + e
	if uint32(r) < uint32(g) {
		h = q
		e = r
		goto h
	}
	goto g
i:
	Fn27435(m, c)
	a = m.M
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	i = n
	goto j
k:
	f = o
	goto l
}
func Fn6632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, c, l, d, n, e, f, o, g, h, i, j, p, q, r int32
	var s, t int32
	k = m.G0
	b = k - 16
	m.G0 = b
	c = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != c {
		goto b
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o == 8 {
		goto c
	}
	g = 18
	h = f
	i = 9
	j = 1
d:
	Fn9530(m, i, j, 0, g, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = Fn11854(m, 32, 9211220, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	goto e
b:
	d = 1
	Fn9529(m, d, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = 0
		g = e
		h = 0
		i = c
		j = e
		goto d
	}
a:
	return
}
func Fn6646(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, b, e, f, d, g, h, i, k, l, n, o, p int32
	j = m.G0
	c = j - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(b-32)))
	if e&33554432 != 0 {
		goto b
	}
	h = b
	i = e
c:
	if i&16777216 == 0 {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	Fn11878(m, 0, 8945992, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	return
b:
	f = b
g:
	d = *(*int32)(unsafe.Add(a, uint32(f-56)))
	g = *(*int32)(unsafe.Add(a, uint32(d-32)))
	if g&33554432 != 0 {
		f = d
		goto g
	}
	h = d
	i = g
	goto c
h:
	Fn6645(m, 1, b, 0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h-48))))
	if k != 8 {
		goto h
	}
	goto e
a:
	return
}
func Fn6698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, j, d, k, l, n, o, p, q, c int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0-32))))
	if f&2 == 0 {
		goto a
	}
	g = Fn11592(m, l0, l1, 2, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto a
	}
	if l3 != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if i != 0 {
		c = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j&64 != 0 {
		goto f
	}
	d = 262
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n = Fn6643(m, l0-56, l, b, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = n
c:
	m.G0 = b + 16
	return c
a:
	p = Fn11572(m, l0, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = p
		goto c
	}
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto e
f:
	d = 6
	goto g
}
func Fn6720(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, d, j, e, k, f, b, c, l, g, n int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(d-4128)))
	if j == 0 {
		goto c
	}
	f = d - 4104
	b = Fn28022(m, f)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(n)
	return
b:
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
c:
	e = 0
	Fn11878(m, e, 8895340, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
d:
	base.MemoryCopy(m, g, f, b)
	goto e
}
func Fn6725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, f, g, h, i, b, j, k, l int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(c-4148)))
	switch f {
	case 0, 2:
		goto a
	case 1:
		goto d
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	return
c:
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
e:
	return
a:
	b = *(*int32)(unsafe.Add(a, uint32(c-4152)))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j&64 != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	return
d:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c-4104))))
	if g == 0 {
		goto b
	}
	h = Fn6726(m, c-4168)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, h, c, i, j, k, l, n, e, o, p, q, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if d != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
c:
	f = 0
d:
	m.G0 = b + 16
	return f
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 0
	Fn10039(m, d, l0, h, b, c, c, c, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch j {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
	l = Fn11642(m, b, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Fn11805(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	f = -1
	goto d
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	e = k
	goto g
}
func Fn6841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, b, n, d, f, g, h, o, e, i, p, c, q int32
	var r int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l-20)))
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
b:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
	return
e:
	d = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&65280 == 0 {
		c = d
		goto a
	}
	if f&255 == 10 {
		goto f
	}
	e = d
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	c = e
a:
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l1))) = r
	return
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if n != 0 {
		goto e
	}
	goto d
f:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	h = g + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if o == 0 {
		c = h
		goto a
	}
	e = h
	goto g
}
func Fn6850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, d, b, k, e, l, n, o, c, p, q, f, g, r int32
	var s, t int32
	var u int64
	h = 25639280
	i = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[62])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (r - g) >> 4
	s = Fn11544(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	return s
a:
	b = d
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if k != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		b = f
		goto d
	}
	goto b
e:
	e = *(*int32)(unsafe.Add(a, _consts[62]))
	l = *(*int32)(unsafe.Add(a, _consts[63]))
	if e == l {
		goto g
	}
	c = e
h:
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = q + 16
	goto f
g:
	Fn11225(m, h)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[62]))
		c = o
		goto h
	}
c:
	return 0
}
func Fn6931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, h, c, i, j, k, l, n, e, o, p, q, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if d != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
c:
	f = 0
d:
	m.G0 = b + 16
	return f
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 0
	Fn10039(m, d, l0, h, b, c, c, c, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch j {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
	l = Fn11642(m, b, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Fn11805(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	f = -1
	goto d
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	e = k
	goto g
}
func Fn6981(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, l, d, b, n, e, o, f, p, g, c, q, h, r int32
	var s, t int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto e
	}
	d = l0 + 16
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if n == -1 {
		goto f
	}
	f = b - 120
	Fn6976(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b-56))) = g
	c = *(*int32)(unsafe.Add(a, uint32(b-96)))
	if c == g {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+64))
	h = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if h == 0 {
		goto c
	}
	m.T0[h].(func(*base.Module, int32))(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	Fn6982(m, d, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = m.G0
	m.G0 = t + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
f:
	e = 0
	Fn11878(m, e, 8923822, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7004(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, k, b, l, d, n, e, o, f, c, p, g, q, r int32
	var s, t int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if l == -1 {
		goto f
	}
	e = b - 120
	Fn6976(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b-56))) = f
	c = *(*int32)(unsafe.Add(a, uint32(b-96)))
	if c == f {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if g == 0 {
		goto c
	}
	m.T0[g].(func(*base.Module, int32))(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(b-40)))
	Fn7005(m, e, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = m.G0
	m.G0 = t + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
f:
	d = 0
	Fn11878(m, d, 8923822, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7011(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, k, b, l, d, n, e, o, f, c, p, g, q, r int32
	var s, t, u int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if l == -1 {
		goto f
	}
	e = b - 120
	Fn6976(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b-56))) = f
	c = *(*int32)(unsafe.Add(a, uint32(b-96)))
	if c == f {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if g == 0 {
		goto c
	}
	m.T0[g].(func(*base.Module, int32))(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(b-16)))
	Fn11323(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn7012(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = m.G0
	m.G0 = u + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
f:
	d = 0
	Fn11878(m, d, 8923822, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7023(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, c, h, d, i, j, k, l, n, o, p, q, r int32
	_ = o
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if h == -1 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c-39))))
	if j&1 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c-16)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
a:
	m.G0 = b + 16
	return
c:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	return
d:
	d = 0
	Fn11878(m, d, 8923822, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	o = Fn10008(m, n, 0, 9231555, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, c, n, f, o, d, g, h, i, p, e, j, q, b, r int32
	var s int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if n == -1 {
		goto c
	}
	d = c - 40
	g = *(*int32)(unsafe.Add(a, uint32(c-32)))
	if g&65280 == 0 {
		b = d
		goto a
	}
	if g&255 == 10 {
		goto d
	}
	e = d
e:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
	b = e
a:
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	return
b:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
f:
	return
c:
	f = 0
	Fn11878(m, f, 8923822, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = h + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if p == 0 {
		b = i
		goto a
	}
	e = i
	goto e
}
func Fn7052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, g, l, c, n, o, d, p, q, e, r, s, f int32
	var t, u, v, w, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if l&4 == 0 {
		e = g
		goto b
	}
	c = Fn9474(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, c, o, int32(156))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		e = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	e = c
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = 0
	Fn10039(m, e, r, s, b, f, f, k, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn11668(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = b + 16
	if u != 0 {
		goto c
	}
	h = 2
d:
	return h
a:
	return 0
c:
	h = 0
	goto d
}
func Fn7075(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, d, l, e, f, n, g, h, i, j, o, p, q, b, r int32
	var s, t int32
	c = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != c {
		goto b
	}
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if n == 8 {
		goto c
	}
	g = 1
	h = 9
	i = f
	j = 18
d:
	Fn9530(m, h, g, 0, j, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = Fn11854(m, 32, 9211220, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = b + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	return
b:
	d = 1
	Fn9529(m, d, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		e = 0
		g = e
		h = c
		i = 0
		j = e
		goto d
	}
a:
	return
}
func Fn7147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, u, h, v, i, j, w, x, k, l, n, o, p int32
	var q, r int32
	var s, t, y, b, c float64
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == d {
		goto b
	}
	s = Fn11789(m, e+16, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i == 0 {
		goto c
	}
	j = i
	t = s
d:
	y = Fn11789(m, j+16, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = t
	c = y
e:
	if base.F64_lt(b, c) != 0 {
		goto f
	}
	k = 1
g:
	if base.F64_ne(b, c) != 0 {
		goto h
	}
	l = 0
i:
	n = l
j:
	o = d - n
	if o != 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = base.B2i32(uint32(q) < uint32(p)) - base.B2i32(uint32(p) < uint32(q))
l:
	return r
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = s
	c = base.F64_convert_i32_s(x)
	goto e
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g != 0 {
		j = g
		t = base.F64_convert_i32_s(f)
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u < f {
		goto m
	}
	h = -1
n:
	n = h
	goto j
m:
	h = 1
	goto n
a:
	return 0
f:
	k = -1
	goto g
h:
	l = k
	goto i
k:
	r = o
	goto l
}
func Fn7377(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, h, z, i, A, B, j, C, c, d, e, k, l int32
	var D, E, F, n, G, f, o, p, q, r, H, g, s, I, t, J int32
	var u, K, v, L, N int32
	_ = L
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+56)))
	if z != 9 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[64]))
	j = *(*int32)(unsafe.Add(a, uint32(h)+48))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if B != C {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t)+84)))
	if J&64 == 0 {
		goto h
	}
	v = 0
	L = Fn9253(m, t, v, v)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
e:
	Fn9528(m)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto a
	}
b:
	return
f:
	i = 0
	Fn11878(m, i, 8919494, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
g:
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[65]))
	if d == c {
		g = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k == 1 {
		r = e
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if D&252 == 204 {
		goto i
	}
	f = e
	o = k
j:
	switch o - 1 {
	case 0:
		r = f
		goto d
	case 1:
		goto k
	default:
		g = c
	}
c:
	s = g
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn11880(m, 8916905, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
d:
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = H + 16
	goto c
k:
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p != 0 {
		goto m
	}
	q = 8676233
n:
	s = q
	goto l
i:
	E = *(*int32)(unsafe.Add(a, _consts[66]))
	F = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = *(*int32)(unsafe.Add(a, uint32(E+F<<2)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	f = n
	o = G
	goto j
m:
	q = p + 16
	goto n
h:
	u = 0
	Fn11878(m, u, 8919494, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7381(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, e, g, n, o, h, f, c, d, p, i, q int32
	j = m.G0
	b = j - 4096
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[67]))
	if b == 0 {
		goto d
	}
	n = Fn28022(m, e)
	a = m.M
	if 4096 < uint32(n+1) {
		goto e
	}
	o = Fn28016(m, b, e)
	a = m.M
	h = o
f:
	f = h
a:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 4096
	return
c:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
h:
	return
d:
	g = Fn28018(m, e)
	a = m.M
	if g != 0 {
		h = g
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 48
	f = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[38])) = 68
	f = 0
	goto a
g:
	c = Fn28022(m, b)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(q)
	goto b
i:
	base.MemoryCopy(m, i, b, c)
	goto j
}
func Fn7405(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, h, i, j, k, c, d, l, n, o, p int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, _consts[68]))
	if b == g {
		goto d
	}
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if h != 0 {
		goto f
	}
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if j != 0 {
		goto h
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto j
	}
k:
	Fn9443(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = m.G0
	m.G0 = p + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	goto e
f:
	Fn11805(m, b+8)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		goto g
	}
a:
	return
h:
	Fn11805(m, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto i
j:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d != 0 {
		goto l
	}
b:
	Fn9443(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto k
l:
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7465(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 1, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7467(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 2, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7468(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 3, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 4, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7470(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 5, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7471(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 6, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7472(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 7, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7473(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 8, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7474(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 9, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7475(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 10, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7476(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 11, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7477(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 12, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 13, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 14, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 15, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7481(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 16, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7482(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, q, j, r, b, s, k, l, t, n, c, o, u, v, e int32
	var f, g, h, w, p, x int32
	d = 0
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != i {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		c = n
		goto c
	}
	p = 0
f:
	Fn7464(m, p, 17, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9530(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = d
		f = i
		g = d
		h = d
		goto b
	}
a:
	return
c:
	o = 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn28022(m, c+o)
	a = m.M
	if u == v {
		p = c
		goto f
	}
	e = b
	f = 9
	g = o
	h = 1
	goto b
e:
	k = 1
	l = Fn9547(m, b, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto c
	}
	e = b
	f = 9
	g = 16
	h = k
	goto b
}
func Fn7624(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, g, b, h, i, j, d, k, l, e, n, o, p, q, r int32
	var s int32
	_, _ = i, r
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Fn9134(m, f, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+136))
	i = Fn11319(m, h, base.I32_rotl(l1, int32(29)))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+136))
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto b
	}
	Fn11320(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+136))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if n&1 != 0 {
		goto c
	}
	Fn9443(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
b:
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = -4294967296
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+32)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Fn11319(m, q, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
c:
	Fn28045(m, e)
	a = m.M
	goto d
}
func Fn7650(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, T, b, U, l, V, p, h, n, W, q, X, Y, r, i, s int32
	var Z, f, g, t, aa, o, u, v, ab, w, ac, x, y, z, j, A int32
	var k, B, C, D, E, F, G, c, d, H, I, J, K, L, N, O int32
	var P, Q int32
	var e, ad, ae, af, ag, ah, ai, aj, ak, al, am, R int64
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9490(m, (S-int32(uint32(T^-1)>>30)&1)<<4+104)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	l = b + 56
	Fn11602(m, l, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == p {
		goto a
	}
	n = b + 88
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if W&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[69]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+q)))
	r = Y
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	s = i + h<<4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Z != 1 {
		goto e
	}
	z = h & 3
	if z != 0 {
		goto f
	}
	F = n
	G = i
g:
	if uint32((h-1)&268435455) < 3 {
		goto a
	}
	c = F
	d = G
h:
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ag
	H = 24
	ah = *(*int64)(unsafe.Add(a, uint32(d+H)))
	*(*int64)(unsafe.Add(a, uint32(c+H))) = ah
	I = 16
	ai = *(*int64)(unsafe.Add(a, uint32(d+I)))
	*(*int64)(unsafe.Add(a, uint32(c+I))) = ai
	J = 40
	aj = *(*int64)(unsafe.Add(a, uint32(d+J)))
	*(*int64)(unsafe.Add(a, uint32(c+J))) = aj
	K = 32
	ak = *(*int64)(unsafe.Add(a, uint32(d+K)))
	*(*int64)(unsafe.Add(a, uint32(c+K))) = ak
	L = 48
	al = *(*int64)(unsafe.Add(a, uint32(d+L)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = al
	N = 56
	am = *(*int64)(unsafe.Add(a, uint32(d+N)))
	*(*int64)(unsafe.Add(a, uint32(c+N))) = am
	O = -64
	P = d - O
	if P != s {
		c = c - O
		d = P
		goto h
	}
a:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	return l
b:
	return 0
c:
	r = l0 + 32
	goto d
e:
	f = n
	g = i
i:
	t = 4
	aa = *(*int32)(unsafe.Add(a, uint32(g+t)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(g+u)))
	*(*int32)(unsafe.Add(a, uint32(f+u))) = v
	*(*int32)(unsafe.Add(a, uint32(f+t))) = aa
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if v&65280 != 0 {
		goto j
	}
k:
	w = 12
	ac = *(*int32)(unsafe.Add(a, uint32(g+w)))
	*(*int32)(unsafe.Add(a, uint32(f+w))) = ac
	x = 16
	y = g + x
	if y != s {
		f = f + x
		g = y
		goto i
	}
	goto a
j:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	goto k
f:
	j = n
	A = z
	k = i
l:
	ad = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ae
	B = 16
	C = j + B
	D = k + B
	E = A - 1
	if E != 0 {
		j = C
		A = E
		k = D
		goto l
	}
	F = C
	G = D
	goto g
}
func Fn7746(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c int32
	var k, l, n int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	b = Fn9107(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[70]))
	if g != -1 {
		goto d
	}
e:
	if b != 0 {
		goto f
	}
	i = Fn12060(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[70])) = i
	j = Fn12061(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[71])) = j
a:
	c = *(*int32)(unsafe.Add(a, _consts[72]))
	if c < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return
b:
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[71]))
	if h != -1 {
		goto a
	}
	goto e
f:
	k = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, _consts[70])) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*uint32)(unsafe.Add(a, _consts[73])) = uint32(l)
	n = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, _consts[72])) = n
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn8120(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, c, j, e, k, l, d, n, o, p, q, r, s int32
	var t, u, v, f int32
	_ = t
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c-4)))
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(c-8)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&64 != 0 {
		goto e
	}
	f = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
b:
	m.G0 = b + 16
	return
c:
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[74]))
	if o != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = *(*int32)(unsafe.Add(a, _consts[75]))
	t = Fn10008(m, s, 0, 8757965, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	Fn9518(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	f = 6
	goto f
}
func Fn8121(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, c, i, j, k, d, l, n, o, p, q, r, s int32
	var t, u, e int32
	_ = s
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(c-4)))
	j = *(*int32)(unsafe.Add(a, uint32(c-8)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, i, 2, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&64 != 0 {
		goto e
	}
	e = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
b:
	m.G0 = b + 16
	return
c:
	Fn9528(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[74]))
	if n != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, _consts[75]))
	s = Fn10008(m, r, 0, 8757965, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	Fn9518(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	e = 6
	goto f
}
func Fn8131(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, h, i, j, b, k, c, l, n, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	d = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h-4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	switch j - d {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		b = 9179055
		goto a
	case 3:
		goto e
	case 4:
		goto f
	default:
		e = d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	return
b:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
h:
	return
a:
	k = *(*int32)(unsafe.Add(a, _consts[76]))
	c = Fn9977(m, k, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	e = 776
	goto g
d:
	b = 8780835
	goto a
f:
	b = 8392137
	goto a
c:
	b = 8676034
	goto a
e:
	b = 9167998
	goto a
}
func Fn8133(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, c, i, j, k, d, l, n, o, p, q, r, s int32
	var t, u, e int32
	_ = s
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(c-4)))
	j = *(*int32)(unsafe.Add(a, uint32(c-8)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, i, 1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&64 != 0 {
		goto e
	}
	e = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
b:
	m.G0 = b + 16
	return
c:
	Fn9528(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[74]))
	if n != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, _consts[75]))
	s = Fn10008(m, r, 0, 8757965, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	Fn9518(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	e = 6
	goto f
}
func Fn8156(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, i, b, j, k, l, n, d, o, p, e, q, r, s int32
	var t, u, f, v int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(c)+252))
	b = m.T0[i].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	l = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = m.T0[n].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b-4))) = d
	Fn11608(m, b, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = b
e:
	v = m.G0
	m.G0 = v + 32
	return f
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	e = p - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r&-1008 != 0 {
		goto b
	}
	Fn11215(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	Fn9518(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	goto e
f:
	Fn11600(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, z, A, n, c, B, o, g, p, d, h, e, q, r, i, C int32
	var j, D, s, t, E, u, k, v, w, l, F, f, G, x, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto c
	}
	y = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y
	return 0
c:
	if l1 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9490(m, n&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	o = 16
	g = c + o
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto g
	}
	l = g
h:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l - g
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if G&64 != 0 {
		goto i
	}
	x = 262
j:
	y = x
	goto d
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		f = b
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	f = b
	goto b
f:
	return 0
g:
	d = b + o
	h = p
	e = g
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	r = h - 1
	if uint32(r) < 2 {
		goto a
	}
	if q != 37 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	C = Fn27872(m, i)
	a = m.M
	if C == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	D = Fn27872(m, j)
	a = m.M
	if D == 0 {
		goto a
	}
	s = 6
	t = 9
	E = int32(uint32(j)>>(uint(s)%32))*t + (j&15 | (int32(uint32(i)>>(uint(s)%32))*t+i)<<4)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	u = d + 2
	k = h - 3
l:
	v = 1
	w = e + v
	if k != 0 {
		d = u + v
		h = k
		e = w
		goto k
	}
	l = w
	goto h
a:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	u = d
	k = r
	goto l
i:
	x = 6
	goto j
}
func Fn8223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, z, A, n, c, B, o, g, p, d, h, e, q, r, i, C int32
	var j, D, s, t, E, u, k, v, w, l, F, f, G, x, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto c
	}
	y = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y
	return 0
c:
	if l1 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9490(m, n&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	o = 16
	g = c + o
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto g
	}
	l = g
h:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l - g
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if G&64 != 0 {
		goto i
	}
	x = 262
j:
	y = x
	goto d
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		f = b
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	f = b
	goto b
f:
	return 0
g:
	d = b + o
	h = p
	e = g
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	r = h - 1
	if uint32(r) < 2 {
		goto a
	}
	if q != 37 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	C = Fn27872(m, i)
	a = m.M
	if C == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	D = Fn27872(m, j)
	a = m.M
	if D == 0 {
		goto a
	}
	s = 6
	t = 9
	E = int32(uint32(j)>>(uint(s)%32))*t + (j&15 | (int32(uint32(i)>>(uint(s)%32))*t+i)<<4)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	u = d + 2
	k = h - 3
l:
	v = 1
	w = e + v
	if k != 0 {
		d = u + v
		h = k
		e = w
		goto k
	}
	l = w
	goto h
a:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	u = d
	k = r
	goto l
i:
	x = 6
	goto j
}
func Fn8224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, z, A, n, c, B, o, g, p, d, h, e, q, r, i, C int32
	var j, D, s, t, E, u, k, v, w, l, F, f, G, x, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto c
	}
	y = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y
	return 0
c:
	if l1 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9490(m, n&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	o = 16
	g = c + o
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto g
	}
	l = g
h:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l - g
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if G&64 != 0 {
		goto i
	}
	x = 262
j:
	y = x
	goto d
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		f = b
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	f = b
	goto b
f:
	return 0
g:
	d = b + o
	h = p
	e = g
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	r = h - 1
	if uint32(r) < 2 {
		goto a
	}
	if q != 37 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	C = Fn27872(m, i)
	a = m.M
	if C == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	D = Fn27872(m, j)
	a = m.M
	if D == 0 {
		goto a
	}
	s = 6
	t = 9
	E = int32(uint32(j)>>(uint(s)%32))*t + (j&15 | (int32(uint32(i)>>(uint(s)%32))*t+i)<<4)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	u = d + 2
	k = h - 3
l:
	v = 1
	w = e + v
	if k != 0 {
		d = u + v
		h = k
		e = w
		goto k
	}
	l = w
	goto h
a:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	u = d
	k = r
	goto l
i:
	x = 6
	goto j
}
func Fn8225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, z, A, n, c, B, o, g, p, d, h, e, q, r, i, C int32
	var j, D, s, t, E, u, k, v, w, l, F, f, G, x, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto c
	}
	y = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y
	return 0
c:
	if l1 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9490(m, n&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	o = 16
	g = c + o
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto g
	}
	l = g
h:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l - g
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if G&64 != 0 {
		goto i
	}
	x = 262
j:
	y = x
	goto d
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		f = b
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	f = b
	goto b
f:
	return 0
g:
	d = b + o
	h = p
	e = g
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	r = h - 1
	if uint32(r) < 2 {
		goto a
	}
	if q != 37 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	C = Fn27872(m, i)
	a = m.M
	if C == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	D = Fn27872(m, j)
	a = m.M
	if D == 0 {
		goto a
	}
	s = 6
	t = 9
	E = int32(uint32(j)>>(uint(s)%32))*t + (j&15 | (int32(uint32(i)>>(uint(s)%32))*t+i)<<4)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	u = d + 2
	k = h - 3
l:
	v = 1
	w = e + v
	if k != 0 {
		d = u + v
		h = k
		e = w
		goto k
	}
	l = w
	goto h
a:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	u = d
	k = r
	goto l
i:
	x = 6
	goto j
}
func Fn8227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, z, A, n, c, B, o, g, p, d, h, e, q, r, i, C int32
	var j, D, s, t, E, u, k, v, w, l, F, f, G, x, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto c
	}
	y = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y
	return 0
c:
	if l1 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9490(m, n&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	o = 16
	g = c + o
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto g
	}
	l = g
h:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l - g
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if G&64 != 0 {
		goto i
	}
	x = 262
j:
	y = x
	goto d
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		f = b
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	f = b
	goto b
f:
	return 0
g:
	d = b + o
	h = p
	e = g
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	r = h - 1
	if uint32(r) < 2 {
		goto a
	}
	if q != 37 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	C = Fn27872(m, i)
	a = m.M
	if C == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	D = Fn27872(m, j)
	a = m.M
	if D == 0 {
		goto a
	}
	s = 6
	t = 9
	E = int32(uint32(j)>>(uint(s)%32))*t + (j&15 | (int32(uint32(i)>>(uint(s)%32))*t+i)<<4)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	u = d + 2
	k = h - 3
l:
	v = 1
	w = e + v
	if k != 0 {
		d = u + v
		h = k
		e = w
		goto k
	}
	l = w
	goto h
a:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	u = d
	k = r
	goto l
i:
	x = 6
	goto j
}
func Fn8228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, z, A, n, c, B, o, g, p, d, h, e, q, r, i, C int32
	var j, D, s, t, E, u, k, v, w, l, F, f, G, x, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b != 0 {
		goto c
	}
	y = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y
	return 0
c:
	if l1 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9490(m, n&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	o = 16
	g = c + o
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto g
	}
	l = g
h:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l - g
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if G&64 != 0 {
		goto i
	}
	x = 262
j:
	y = x
	goto d
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		f = b
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	f = b
	goto b
f:
	return 0
g:
	d = b + o
	h = p
	e = g
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	r = h - 1
	if uint32(r) < 2 {
		goto a
	}
	if q != 37 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	C = Fn27872(m, i)
	a = m.M
	if C == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	D = Fn27872(m, j)
	a = m.M
	if D == 0 {
		goto a
	}
	s = 6
	t = 9
	E = int32(uint32(j)>>(uint(s)%32))*t + (j&15 | (int32(uint32(i)>>(uint(s)%32))*t+i)<<4)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	u = d + 2
	k = h - 3
l:
	v = 1
	w = e + v
	if k != 0 {
		d = u + v
		h = k
		e = w
		goto k
	}
	l = w
	goto h
a:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	u = d
	k = r
	goto l
i:
	x = 6
	goto j
}
func Fn8229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, z, A, n, c, B, o, g, p, d, h, e, q, r, i, C int32
	var j, D, s, t, E, u, k, v, w, l, F, f, G, x, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b != 0 {
		goto c
	}
	y = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y
	return 0
c:
	if l1 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9490(m, n&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	o = 16
	g = c + o
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto g
	}
	l = g
h:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l - g
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if G&64 != 0 {
		goto i
	}
	x = 262
j:
	y = x
	goto d
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		f = b
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	f = b
	goto b
f:
	return 0
g:
	d = b + o
	h = p
	e = g
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	r = h - 1
	if uint32(r) < 2 {
		goto a
	}
	if q != 37 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	C = Fn27872(m, i)
	a = m.M
	if C == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	D = Fn27872(m, j)
	a = m.M
	if D == 0 {
		goto a
	}
	s = 6
	t = 9
	E = int32(uint32(j)>>(uint(s)%32))*t + (j&15 | (int32(uint32(i)>>(uint(s)%32))*t+i)<<4)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	u = d + 2
	k = h - 3
l:
	v = 1
	w = e + v
	if k != 0 {
		d = u + v
		h = k
		e = w
		goto k
	}
	l = w
	goto h
a:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	u = d
	k = r
	goto l
i:
	x = 6
	goto j
}
func Fn8267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, e, b, f, c int32
	a = l1
a:
	if uint32(l2) <= uint32(a) {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	switch e - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto c
	default:
		c = a
	}
d:
	return c
e:
	c = 0
	goto d
b:
	return l2
c:
	b = Fn8277(m, l0, a, l2, l3)
	d = m.M
	f = m.ExcPending
	if f != 0 {
		goto f
	}
	if b != 0 {
		a = b
		goto a
	}
	goto e
f:
	return 0
}
func Fn8331(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, h, i, c, j, k, e, l, n, o int32
	var f int64
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn8330(m, l0, b+28, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[43]))
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+270)))
	if j == 1 {
		goto c
	}
	Fn8328(m, c+72, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 6518
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9628(m, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn11878(m, e, 8754565, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8332(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, h, i, c, j, k, e, l, n, o int32
	var f int64
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn8330(m, l0, b+28, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[43]))
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+270)))
	if j == 1 {
		goto c
	}
	Fn8328(m, c+92, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = 6519
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9628(m, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn11878(m, e, 8754565, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8333(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, h, i, c, j, k, e, l, n, o int32
	var f int64
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn8330(m, l0, b+28, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[43]))
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+270)))
	if j == 1 {
		goto c
	}
	Fn8328(m, c+112, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 6520
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9628(m, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn11878(m, e, 8754565, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8334(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, h, i, c, j, k, e, l, n, o int32
	var f int64
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn8330(m, l0, b+28, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[43]))
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+270)))
	if j == 1 {
		goto c
	}
	Fn8328(m, c+132, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 6521
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9628(m, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn11878(m, e, 8754565, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, j, k, d, l, e, n, b, f, o, p, q, r, s, t int32
	var u, g, h int32
	_ = t
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	j = Fn11544(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn11286(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[77]))
	if e != 0 {
		goto d
	}
b:
	m.G0 = c + 16
	return d
a:
	return 0
d:
	n = *(*int32)(unsafe.Add(a, _consts[78]))
	b = n
	f = e * 24
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+20)))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = Fn8409(m, l0-16, q, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	t = Fn11293(m, d, p, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	g = 24
	h = f - g
	if h != 0 {
		b = b + g
		f = h
		goto e
	}
	goto b
	goto b
}
func Fn8563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, d, k, l, b, h, i, j int32
	var n, o int64
	c = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if c != 0 {
		goto b
	}
	e = 0
c:
	if l0 != 0 {
		goto d
	}
	f = 0
e:
	if c != 0 {
		goto f
	}
	g = l1
g:
	d = Fn9491(m, l0+f, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	l = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if l != 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[81]))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 69 {
		goto i
	}
j:
	o = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o + base.I64_extend_i32_u(l1)
a:
	if c != 0 {
		goto k
	}
	i = 0
l:
	if d != 0 {
		goto m
	}
	j = 0
n:
	return d + j
b:
	e = -8
	goto c
d:
	f = e
	goto e
f:
	g = l1 + 8
	goto g
h:
	return 0
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n + 1
	if h == 70 {
		goto a
	}
	goto j
k:
	i = 8
	goto l
m:
	j = i
	goto n
}
func Fn8584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, e int32
	f = l1
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+76))
	i = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(f)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	o = *(*int32)(unsafe.Add(a, uint32(n)+180))
	d = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, 27, b+14, 2, 0, l0+692, j, k, l, o, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	e = d
c:
	m.G0 = b + 16
	return e
a:
	return 0
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	t = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, q, 5, 0, 27, 1, r, s, l0+120)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
	goto c
}
func Fn8590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, j, k, l, n, o, d, p, q, r, s int32
	var t, u, e int32
	f = l1
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+76))
	i = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	o = *(*int32)(unsafe.Add(a, uint32(n)+180))
	d = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, 7, b+15, 1, 0, l0+692, j, k, l, o, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	e = d
c:
	m.G0 = b + 16
	return e
a:
	return 0
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	t = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, q, 4, 0, 7, 1, r, s, l0+120)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
	goto c
}
func Fn8598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, i, j, k, l, n, d, o, p, q, r, s int32
	var t, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+76))
	h = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	n = *(*int32)(unsafe.Add(a, uint32(l)+180))
	d = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, 26, b+12, 4, 0, l0+692, i, j, k, n, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	e = d
c:
	m.G0 = b + 16
	return e
a:
	return 0
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	s = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, p, 4, 0, 26, 1, q, r, l0+120)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto c
}
func Fn8607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bF, f, w, al, aQ, am, aR, J, aS, an, ao, K, aT, aU, ap, aV int32
	var L, aW, g, b, h, x, bG, N, O, aq, ar, aX, as, aY, aZ, at int32
	var y, z, A, n, o, p, P, Q, a0, a1, au, a2, a3, a4, R, S int32
	var bH, bI, av, a5, a6, aw, a7, T, a8, a9, ax, ba, U, bb, ay, az int32
	var bc, V, bd, be, i, c, j, B, bJ, W, X, aA, aB, bf, aC, bg int32
	var bh, aD, C, D, E, q, r, s, Y, Z, bi, bj, aE, bk, bl, bm int32
	var aa, ab, bK, bL, d, aF, bn, bo, aG, bp, ac, bq, br, aH, aI, ad int32
	var bs, aJ, aK, bt, ae, bu, bv, k, e, l, F, bM, af, ag, aL, aM int32
	var bw, aN, bx, by, aO, G, H, I, t, u, v, ah, ai, bz, bA, aP int32
	var bB, bC, bD, aj, ak, bN, bO, bP, bE, bQ, bR, bS, bT, bU int32
	_, _, _ = bI, bL, bO
	bF = m.G0
	f = bF - 16
	m.G0 = f
	if l1 != 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	m.T0[bT].(func(*base.Module, int32))(m, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto g
	}
n:
	m.G0 = f + 16
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	w = l0 + 513
	al = 5
	if (w^l2)&3 != 0 {
		goto p
	}
	if l2&3 == 0 {
		goto q
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aQ)
	if aQ == 0 {
		goto r
	}
	am = l0 + 514
	aR = 4
	J = l2 + 1
	if J&3 == 0 {
		g = am
		b = J
		h = aR
		x = 1
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(aS)
	if aS == 0 {
		n = am
		o = J
		p = aR
		goto a
	}
	an = l0 + 515
	ao = 3
	K = l2 + 2
	if K&ao == 0 {
		g = an
		b = K
		h = ao
		x = 1
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(aT)
	if aT == 0 {
		n = an
		o = K
		p = ao
		goto a
	}
	aU = 3
	ap = l0 + 516
	aV = 2
	L = l2 + aU
	if L&aU == 0 {
		g = ap
		b = L
		h = aV
		x = 1
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(aW)
	if aW == 0 {
		n = ap
		o = L
		p = aV
		goto a
	}
	g = l0 + 517
	b = l2 + 4
	h = 1
	x = 1
d:
	if x == 0 {
		R = g
		S = b
		goto h
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bG == 0 {
		y = g
		z = b
		A = h
		goto i
	}
	if uint32(h) < 4 {
		y = g
		z = b
		A = h
		goto i
	}
	N = g
	O = b
	aq = h
s:
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	aX = -2139062144
	if (16843008-ar|ar)&aX != aX {
		n = N
		o = O
		p = aq
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ar
	as = 4
	aY = N + as
	aZ = O + as
	at = aq - as
	if 3 < uint32(at) {
		N = aY
		O = aZ
		aq = at
		goto s
	}
	y = aY
	z = aZ
	A = at
i:
	if A == 0 {
		R = y
		S = z
		goto h
	}
	n = y
	o = z
	p = A
a:
	P = n
	Q = o
	a0 = p
t:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(a1)
	if a1 == 0 {
		R = P
		S = Q
		goto h
	}
	au = 1
	a2 = P + au
	a3 = Q + au
	a4 = a0 - au
	if a4 != 0 {
		P = a2
		Q = a3
		a0 = a4
		goto t
	}
	R = a2
	S = a3
h:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bH)
	bI = Fn28022(m, S)
	a = m.M
	av = 512
	if (l0^l3)&3 != 0 {
		goto u
	}
	if l3&3 == 0 {
		goto v
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a5)
	if a5 == 0 {
		goto w
	}
	a6 = 1
	aw = l0 + a6
	a7 = 511
	T = l3 + a6
	if T&3 == 0 {
		i = aw
		c = T
		j = a7
		B = 1
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(a8)
	if a8 == 0 {
		q = aw
		r = T
		s = a7
		goto b
	}
	a9 = 2
	ax = l0 + a9
	ba = 510
	U = l3 + a9
	if U&3 == 0 {
		i = ax
		c = U
		j = ba
		B = 1
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bb)
	if bb == 0 {
		q = ax
		r = U
		s = ba
		goto b
	}
	ay = 3
	az = l0 + ay
	bc = 509
	V = l3 + ay
	if V&ay == 0 {
		i = az
		c = V
		j = bc
		B = 1
		goto e
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bd)
	if bd == 0 {
		q = az
		r = V
		s = bc
		goto b
	}
	be = 4
	i = l0 + be
	c = l3 + be
	j = 508
	B = 1
e:
	if B == 0 {
		aa = i
		ab = c
		goto j
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bJ == 0 {
		C = i
		D = c
		E = j
		goto k
	}
	if uint32(j) < 4 {
		C = i
		D = c
		E = j
		goto k
	}
	W = i
	X = c
	aA = j
x:
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	bf = -2139062144
	if (16843008-aB|aB)&bf != bf {
		q = W
		r = X
		s = aA
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB
	aC = 4
	bg = W + aC
	bh = X + aC
	aD = aA - aC
	if 3 < uint32(aD) {
		W = bg
		X = bh
		aA = aD
		goto x
	}
	C = bg
	D = bh
	E = aD
k:
	if E == 0 {
		aa = C
		ab = D
		goto j
	}
	q = C
	r = D
	s = E
b:
	Y = q
	Z = r
	bi = s
y:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bj)
	if bj == 0 {
		aa = Y
		ab = Z
		goto j
	}
	aE = 1
	bk = Y + aE
	bl = Z + aE
	bm = bi - aE
	if bm != 0 {
		Y = bk
		Z = bl
		bi = bm
		goto y
	}
	aa = bk
	ab = bl
j:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bK)
	bL = Fn28022(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	d = f | 4
	aF = 5
	if (d^l2)&3 != 0 {
		goto z
	}
	if l2&3 == 0 {
		goto A
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bn)
	if bn == 0 {
		goto B
	}
	bo = 1
	aG = d + bo
	bp = 4
	ac = l2 + bo
	if ac&3 == 0 {
		k = aG
		e = ac
		l = bp
		F = 1
		goto f
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bq)
	if bq == 0 {
		t = aG
		u = ac
		v = bp
		goto c
	}
	br = 2
	aH = d + br
	aI = 3
	ad = l2 + br
	if ad&aI == 0 {
		k = aH
		e = ad
		l = aI
		F = 1
		goto f
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bs)
	if bs == 0 {
		t = aH
		u = ad
		v = aI
		goto c
	}
	aJ = 3
	aK = d + aJ
	bt = 2
	ae = l2 + aJ
	if ae&aJ == 0 {
		k = aK
		e = ae
		l = bt
		F = 1
		goto f
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bu)
	if bu == 0 {
		t = aK
		u = ae
		v = bt
		goto c
	}
	bv = 4
	k = d + bv
	e = l2 + bv
	l = 1
	F = 1
f:
	if F == 0 {
		aj = k
		ak = e
		goto l
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bM == 0 {
		G = k
		H = e
		I = l
		goto m
	}
	if uint32(l) < 4 {
		G = k
		H = e
		I = l
		goto m
	}
	af = k
	ag = e
	aL = l
C:
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	bw = -2139062144
	if (16843008-aM|aM)&bw != bw {
		t = af
		u = ag
		v = aL
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aM
	aN = 4
	bx = af + aN
	by = ag + aN
	aO = aL - aN
	if 3 < uint32(aO) {
		af = bx
		ag = by
		aL = aO
		goto C
	}
	G = bx
	H = by
	I = aO
m:
	if I == 0 {
		aj = G
		ak = H
		goto l
	}
	t = G
	u = H
	v = I
c:
	ah = t
	ai = u
	bz = v
D:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bA)
	if bA == 0 {
		aj = ah
		ak = ai
		goto l
	}
	aP = 1
	bB = ah + aP
	bC = ai + aP
	bD = bz - aP
	if bD != 0 {
		ah = bB
		ai = bC
		bz = bD
		goto D
	}
	aj = bB
	ak = bC
l:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bN)
	bO = Fn28022(m, ak)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, _consts[82]))
	bE = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, l3, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE == 0 {
		goto n
	}
	Fn11522(m, l0+524, f)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto g
	}
	goto n
p:
	y = w
	z = l2
	A = al
	goto i
q:
	g = w
	b = l2
	h = al
	x = 1
	goto d
r:
	n = w
	o = l2
	p = al
	goto a
u:
	C = l0
	D = l3
	E = av
	goto k
v:
	i = l0
	c = l3
	j = av
	B = 1
	goto e
w:
	q = l0
	r = l3
	s = av
	goto b
z:
	G = d
	H = l2
	I = aF
	goto m
A:
	k = d
	e = l2
	l = aF
	F = 1
	goto f
B:
	t = d
	u = l2
	v = aF
	goto c
g:
	return
}
func Fn8690(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, i, j, k, b, l, n, o, c, p, q, d, r, s int32
	var t, u, e, v int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[83]))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	k = *(*int32)(unsafe.Add(a, _consts[84]))
	b = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, 1, h<<2+12, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+856))
	q = *(*int32)(unsafe.Add(a, uint32(p)+164))
	d = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.T0[t].(func(*base.Module, int32))(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	e = 0
e:
	v = m.G0
	m.G0 = v + 32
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
func Fn8693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, i, e, f, j, b, k, d, l, n, o, p, q, r int32
	var s int32
	c = l0
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[83]))
	e = i << 2
	f = (e + 12) & -8
	j = *(*int32)(unsafe.Add(a, _consts[84]))
	b = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, 1, f+e+128, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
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
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(c)
	d = b + f
	*(*uint8)(unsafe.Add(a, uint32(d)+53)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	l = *(*int32)(unsafe.Add(a, _consts[85]))
	n = m.T0[l].(func(*base.Module) int32)(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.MemoryCopy(m, d+56, n, int32(72))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+56))
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, b, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8724(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, d, g, h, i, j, k, e, l int32
	_, _ = h, j
	f = m.G0
	b = f - 32
	m.G0 = b
	if l0 != 0 {
		goto a
	}
b:
	j = 25635364
	k = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = k + 1
c:
	m.G0 = b + 32
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn8929(m, 0, e, 8955201, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	goto c
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 2 {
		goto d
	}
	g = Fn28022(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	h = Fn11300(m, 25635320, c, g, b+16)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
e:
	return
}
func Fn8788(m *base.Module, l0 int32) {
	a := m.M
	var d, i, j, b, e, k, c, f, l, n, g, o, p, h, q, r int32
	var s, t, u, v, w int32
	d = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < d {
		goto c
	}
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+164))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = m.G0
	m.G0 = w + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		goto f
	}
	h = e
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+136))
	m.T0[r].(func(*base.Module, int32, int32))(m, l0, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto e
f:
	c = 0
	f = d
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11805(m, l+c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(g) < uint32(o) {
		c = c + 24
		f = g
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = p
	goto g
a:
	return
}
func Fn8916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, f, g, l, c, d, n, h, o, p, e int32
	i = Fn8909(m, l0, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		e = 0
		goto b
	}
	b = Fn27962(m, l0, 8623239)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l1 == 0 {
		e = b
		goto b
	}
	if b == 0 {
		e = b
		goto b
	}
	f = 0
	g = Fn8908(m, l0, f, f, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == 0 {
		e = b
		goto b
	}
	c = Fn28022(m, g)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(o)
	Fn9443(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = b
b:
	return e
a:
	return 0
c:
	base.MemoryCopy(m, h, g, c)
	goto d
}
func Fn8999(m *base.Module, l0 int32) {
	a := m.M
	var d, b, h, c, i, e, j, k, f, g int32
	d = *(*int32)(unsafe.Add(a, _consts[86]))
	if d == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if b != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	f = k
	g = 6
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = Fn9490(m, b&-8+24)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if b != 0 {
		goto e
	}
f:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(j)
	f = c
	g = 262
	goto c
d:
	return
e:
	base.MemoryCopy(m, e, h, b)
	goto f
}
func Fn9025(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q int32
	_ = p
	d = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	g = Fn9565(m, f, 8990918, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[86]))
	if c == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if k == 1 {
		goto d
	}
	p = Fn9027(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	i = Fn11261(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
d:
	l = Fn11261(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	Fn11760(m, 1, 7150, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, h, i, j, f, k, g, l, e, c, n, o, p, q, r, s int32
	var b int32
	if l2 != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
	d = 9219063
h:
	if l0 == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if h == 0 {
		goto c
	}
	if l3&4 != 0 {
		goto i
	}
j:
	f = Fn9052(m, l0, d, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != -1 {
		b = f
		goto b
	}
	if l3&2 != 0 {
		goto c
	}
	g = 0
	Fn8929(m, g, 8, 8395786, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	e = -1
	c = Fn9050(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		b = e
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if o == 0 {
		b = e
		goto b
	}
	if l3&1 != 0 {
		goto k
	}
d:
	r = Fn9052(m, c, d, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = r
b:
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto f
g:
	d = l1
	goto h
i:
	i = Fn8912(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		b = -1
		goto b
	}
	goto j
a:
	return 0
k:
	p = Fn8912(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		b = e
		goto b
	}
	goto d
	goto d
}
func Fn9252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, c, h, d, i, j, e, k, l, n, o, p, q, f, r int32
	var s, t int32
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	c = Fn11851(m, b+12, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	return
a:
	return
c:
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l != 0 {
		goto f
	}
	p = Fn9244(m, l0, d, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
g:
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = r | -2147483648
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	e = 0
	Fn9221(m, l0, e, 8, e, 13, 8837410, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
f:
	n = Fn9236(m, l0, d, c, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
	goto g
}
func Fn9350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, e, C, q, d, h, f, D, i, j, c, r, k, s, l, t int32
	var n, u, v, w, o, E, x, p, y, z, g, F, b, G, H, I int32
	var J, K, A int32
	_, _ = H, J
	B = m.G0
	e = B - 16
	m.G0 = e
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C == 6 {
		goto d
	}
	A = -1
e:
	m.G0 = e + 16
	return A
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < h {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h <= 47 {
		goto f
	}
g:
	i = d + 16
	j = e + 12
	c = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = base.B2i32(r == 45)
	s = i + k
	l = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(l == 48)&base.B2i32(2 <= uint32(f)) != 0 {
		b = c
		goto a
	}
	t = f - k
	if 10 < t {
		b = c
		goto a
	}
	if base.B2i32(t == 10)&base.B2i32(51 <= l) != 0 {
		b = c
		goto a
	}
	n = l - 48
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	if r == 45 {
		goto h
	}
	u = 1
i:
	if f != u {
		goto j
	}
	g = n
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if F == 45 {
		goto l
	}
	if g < 0 {
		b = c
		goto a
	}
m:
	b = 1
a:
	if b == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = Fn11319(m, q, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
n:
	A = 0
	goto e
b:
	J = Fn11316(m, q, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	goto n
f:
	if h != 45 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((D-58)&255) < 246 {
		goto b
	}
	goto g
h:
	u = 2
	goto i
j:
	v = k ^ -1 + f
	w = n
	o = s + 1
o:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = (E - 48) & 255
	if 9 < uint32(x) {
		b = c
		goto a
	}
	p = w*10 + x
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	y = 1
	z = v - y
	if z != 0 {
		v = z
		w = p
		o = o + y
		goto o
	}
	g = p
	goto k
l:
	if g-1 < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0 - g
	goto m
c:
	return 0
}
func Fn9366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, r, s, b, t, u, c, v, d, i, w, j, k, x, y, e int32
	var z, A, f, B, g, l, C, D, n, E, o, F, p, G, q, H int32
	h = 0
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < h {
		goto b
	}
	b = l0 + l3<<2
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == -1 {
		goto c
	}
d:
	H = m.G0
	m.G0 = H + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	c = u + l3*56
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	goto d
e:
	d = 0
	i = h
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(w+d)))
	k = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < k {
		goto h
	}
	e = l0 + j<<2
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z == -1 {
		goto i
	}
j:
	F = m.G0
	m.G0 = F + 32
	p = i + 1
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(p) < uint32(G) {
		d = d + 4
		i = p
		goto g
	}
	goto f
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = -2
	f = A + j*56
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if B != 0 {
		goto k
	}
a:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	goto j
k:
	g = 0
	l = k
l:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(C+g)))
	Fn9366(m, l0, l1, l2, D)
	a = m.M
	n = l + 1
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(n) < uint32(E) {
		g = g + 4
		l = n
		goto l
	}
	goto a
	goto a
}
func Fn9415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, v, w, x, g, y, e, k, z, A, h, B, l, c, C int32
	var D, E, F, G, H, I, n, d, o, p, J, i, q, K, L, b int32
	var r, f, N, s, O, j int32
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	switch t {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
a:
	j = 0
d:
	return j
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f == 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if N&16 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s&2 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch O&15 - 1 {
	case 0:
		j = f
		goto d
	default:
		goto a
	case 2:
		goto h
	}
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if u&2 != 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = w + x<<4
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if y != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if l0 == 0 {
		goto e
	}
	k = Fn11331(m, l0+204, e)
	a = m.M
	if k == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	r = z
k:
	return r
i:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = v
	goto j
e:
	A = *(*int32)(unsafe.Add(a, _consts[87]))
	h = Fn11331(m, A, e)
	a = m.M
	if h == 0 {
		goto c
	}
	if l1 != 0 {
		goto l
	}
	l = 0
m:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if C&4 != 0 {
		goto n
	}
o:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I != 2 {
		b = c
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if n == 0 {
		goto c
	}
	if n == l {
		b = c
		goto b
	}
c:
	d = 0
	if l1 == d {
		b = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o == 0 {
		b = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	J = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J != i {
		b = d
		goto b
	}
	q = 16
	K = Fn11678(m, p+q, i, e+q, i)
	a = m.M
	if K != 0 {
		b = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = L
b:
	r = b
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	l = B
	goto m
n:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if D&16 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[89]))
	F = *(*int32)(unsafe.Add(a, _consts[90]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = base.I32_div_s(h-G, int32(24))
	if uint32(H) < uint32(E) {
		b = c
		goto b
	}
	goto o
h:
	if s&32 != 0 {
		j = f
		goto d
	}
	goto a
	goto a
}
func Fn9488(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, i, c, j, d, k, l int32
	b = *(*int32)(unsafe.Add(a, _consts[91]))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if b == h {
		goto c
	}
	Fn9440(m, 8904480)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+212))
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
d:
	Fn9440(m, 9239617)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i - 160
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if l0 == c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = j ^ (l0 + 156 ^ (int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(d)%32)) ^ base.I32_rotr(c, d)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	return
}
func Fn9581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, n, o, f, A, g, d, p, h, q, i, r, j, s int32
	var t, u, k, B, v, l, w, x, e, C, c, D, E, F, G, H int32
	_, _ = E, G
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if z&64 != 0 {
		goto d
	}
	n = 262
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < f {
		goto b
	}
	if f <= 47 {
		goto f
	}
g:
	g = b + 28
	d = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = base.B2i32(p == 45)
	q = l1 + h
	i = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(i == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		c = d
		goto a
	}
	r = l2 - h
	if 10 < r {
		c = d
		goto a
	}
	if base.B2i32(r == 10)&base.B2i32(51 <= i) != 0 {
		c = d
		goto a
	}
	j = i - 48
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if p == 45 {
		goto h
	}
	s = 1
i:
	if l2 != s {
		goto j
	}
	e = j
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if C == 45 {
		goto l
	}
	if e < 0 {
		c = d
		goto a
	}
m:
	c = 1
a:
	if c == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = Fn11310(m, o, D, b+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
n:
	m.G0 = b + 32
	return
d:
	n = 6
	goto e
b:
	G = Fn11300(m, o, l1, l2, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto n
f:
	if f != 45 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((A-58)&255) < 246 {
		goto b
	}
	goto g
h:
	s = 2
	goto i
j:
	t = h ^ -1 + l2
	u = j
	k = q + 1
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = (B - 48) & 255
	if 9 < uint32(v) {
		c = d
		goto a
	}
	l = u*10 + v
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	w = 1
	x = t - w
	if x != 0 {
		t = x
		u = l
		k = k + w
		goto o
	}
	e = l
	goto k
l:
	if e-1 < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0 - e
	goto m
c:
	return
}
func Fn9610(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, s, j, d, k, e, c, b, t, l, n, f, g, u, v int32
	var o, p, w, x, y, z, q, r int32
	_ = x
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == h {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[92]))
	if l2 != 0 {
		goto d
	}
	j = s
e:
	d = l0
	k = i
	e = h
f:
	if base.B2i32(base.B2i32(l1 == -1) == 0)&base.B2i32(l1 <= e) != 0 {
		goto b
	}
	c = Fn28022(m, k)
	a = m.M
	b = Fn9490(m, c&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	l = b + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != 0 {
		goto g
	}
c:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l+c))) = uint8(w)
	x = Fn11316(m, j, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = d + 32
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		d = q
		k = r
		e = e + 1
		goto f
	}
b:
	return
d:
	j = l2
	goto e
a:
	return
g:
	f = n
	g = l
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[93]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(v)
	o = 1
	p = f + o
	if uint32(p) < uint32(n+c) {
		f = p
		g = g + o
		goto h
	}
	goto c
	goto c
}
func Fn9633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, b, f, k, g, d, l, n, o, p, h, i int32
	var q, j int64
	c = 0
	e = *(*int32)(unsafe.Add(a, _consts[65]))
	if e == c {
		d = c
		goto a
	}
	b = e
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k == 1 {
		goto b
	}
	d = b
a:
	l = Fn9564(m, l0, c, d, 0, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		goto e
	}
	i = -1
f:
	return i
g:
	d = 0
	goto a
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g != 0 {
		b = g
		goto c
	}
	goto g
d:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 48
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = o
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = q
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = j
	i = h
	goto f
}
func Fn9680(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, d, g, e, h, i, f, b, l, c, j, n int32
	k = l0
	d = *(*int32)(unsafe.Add(a, _consts[94]))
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
	b = Fn9490(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[94])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	c = b + 16
e:
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(j)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	n = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	return c
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 32
	c = e
	goto e
b:
	f = h
	goto c
d:
	return 0
}
func Fn9701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, g, e, n, f, o, p, h, q, i, j, k, r, s int32
	var t, u, l int32
	_ = o
	if l4 != 0 {
		goto b
	}
c:
	return
b:
	b = l1 + 12
	c = 0
d:
	if c != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9694(m, l0, t, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = c + 1
	if l4 != l {
		b = b + 4
		c = l
		goto d
	}
	goto c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = g + 2
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(n) {
		i = d
		j = e
		k = g
		goto h
	}
	f = e
i:
	o = Fn11745(m, l0, f, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = h
	j = f
	k = q
h:
	r = 8236
	*(*uint16)(unsafe.Add(a, uint32(i+k)+16)) = uint16(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	goto f
g:
	f = 2
	goto i
a:
	return
}
func Fn9851(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, l, n, f, o, p, g, q, z, r, h, s, d, e, A int32
	var t, B, C, u, i, v, j, k, c, D, E, w, F, G, x, H int32
	var I int32
	var J int64
	y = m.G0
	b = y - 32
	m.G0 = b
	l = 1
	n = l2 & l
	if n != 0 {
		goto f
	}
	f = l
g:
	if n != 0 {
		goto h
	}
	o = 25638348
i:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	g = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, uint32(g+(q|z)<<2)))
	if r == -1 {
		goto j
	}
	h = r + g
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s == l0 {
		j = h
		goto b
	}
	d = h
	e = s
k:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A != q {
		goto a
	}
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != B {
		goto a
	}
	C = Fn28009(m, e+16, l0+16, t)
	a = m.M
	if C == 0 {
		j = d
		goto b
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == -1 {
		goto l
	}
	i = u + g
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if v != l0 {
		d = i
		e = v
		goto k
	}
	j = i
b:
	k = j
c:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if D != 2 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if E == 0 {
		goto d
	}
	if l1 != 0 {
		goto m
	}
	w = c
n:
	F = *(*int32)(unsafe.Add(a, uint32(w)+8))
	J = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	Fn11874(m, f, 9241995, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = 64
	goto g
d:
	if l1 != 0 {
		goto o
	}
	x = c
p:
	H = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	Fn11874(m, f, 9257863, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o = 25637648
	goto i
j:
	k = 0
	goto c
l:
	k = 0
	goto c
m:
	w = l1
	goto n
e:
	return
o:
	x = l1
	goto p
}
func Fn9942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, d, k, l, e, n, o, f, p, q, c, r int32
	_ = n
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 1 {
		c = -1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[96]))
	if uint32(b) <= uint32(i) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[97]))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn9910(m, b+8, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9911(m, j, b+8, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l2 == 18 {
		goto d
	}
	f = 0
	p = Fn9906(m, l0, 51, b+8, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l2
	c = f
b:
	m.G0 = b + 32
	return c
c:
	Fn9882(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	e = 0
	n = Fn9906(m, l0, 52, b+8, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = e
	goto b
}
func Fn10072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, d, g, i, j, k, l, n, o, f, p, q, r, e int32
	var s int64
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if int32(uint32(d)>>(uint(g)%32))&c != 0 {
		e = c
		goto a
	}
	if d&29360128 == 0 {
		f = d
		goto c
	}
	if g != 8 {
		f = d
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	s = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	l = Fn10073(m, i, b+8, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = o
c:
	p = Fn10064(m, f, l1, l2, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		e = c
		goto a
	}
	Fn10074(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = 0
a:
	m.G0 = b + 16
	return e
b:
	return 0
}
func Fn10081(m *base.Module) {
	a := m.M
	var f, b, g, h, e, c, i, j, d, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[43]))
	if g == 0 {
		goto d
	}
e:
	m.G0 = b + 16
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[65]))
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if uint32(c) <= 92 {
		goto f
	}
	switch c - 93 {
	case 0, 3:
		goto a
	case 1, 2:
		goto b
	default:
	}
	d = 8508204
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn11878(m, 0, 8580673, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	goto e
h:
	d = 8508252
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[98])))
	d = j
	goto c
f:
	switch c - 84 {
	case 0, 3:
		goto a
	case 1, 2:
		goto b
	default:
		goto h
	}
g:
	return
}
func Fn10111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, h, f, n, o, b, g, i, j, p, q, c, d, k, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto b
	}
	l = l1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	return
b:
	h = 1
	if e&h == 0 {
		goto d
	}
	b = e & -2
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != i {
		c = b
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g << 1
	j = Fn9491(m, b, g<<3+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	c = j
	d = q
a:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d + k
	*(*int32)(unsafe.Add(a, uint32(c+d<<2)+8)) = l1
	l = c | k
	goto c
d:
	f = Fn9464(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int64)(unsafe.Add(a, uint32(f))) = 17179869185
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
		c = f
		d = h
		goto a
	}
e:
	return
}
func Fn10149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, n, b, o, d, p, e, q, r, s, c, t int32
	var f, u, g, v, w, x int32
	_ = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = Fn11664(m, l0+h, l0+i, l0+j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if o == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = p - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	g = u - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	return x + 28
a:
	return 0
}
func Fn10194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, n, b, o, d, p, e, q, r, s, c, t int32
	var f, u, g, v, w, x int32
	_ = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = Fn11662(m, l0+h, l0+i, l0+j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if o == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = p - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	g = u - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	return x + 28
a:
	return 0
}
func Fn10207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, n, b, o, d, p, e, q, r, s, c, t int32
	var f, u, g, v, w, x int32
	_ = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = Fn11667(m, l0+h, l0+i, l0+j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if o == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = p - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	g = u - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	return x + 28
a:
	return 0
}
func Fn10354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, c, g, d, h, i, e, j, k, l, n, o, p, q, r int32
	var s, t int32
	var u int64
	_, _ = h, k
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if c != 8 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if g != 6 {
		goto b
	}
	d = l0 + 8
	h = Fn11677(m, d, d, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	e = l0 + 8
	j = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[99])))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, b, e, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p = Fn10106(m, l0, b, int32(uint32(o)>>31))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	Fn11805(m, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
d:
	Fn11805(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	goto c
}
func Fn10413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, e, k, l, f, n, b, o, p, g, q, r, c, s, h int32
	var t, i, u, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + d
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k == 0 {
		goto c
	}
	f = e
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o == 12 {
		goto e
	}
	g = b
f:
	Fn10397(m, l0+j, f, g, l1, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if s == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	return w + 56
c:
	Fn10105(m, d, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		f = 25638056
		goto d
	}
a:
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	g = p
	goto f
}
func Fn10422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, e, c, f, l, n, g, h, i, o, d, p, q int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k == 4 {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		c = e + 1
		if c < e {
			f = 5
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
			*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
			g = 0
			h = 1105199104
			i = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			l = *(*int32)(unsafe.Add(a, uint32(b)+4))
			n = *(*int32)(unsafe.Add(a, uint32(b)+8))
			g = c
			h = l
			i = n
		}
		o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		d = l0 + o
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(d))) = g
		return l1 + 28
	}
	p = Fn10421(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	return p
}
func Fn10428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, e, c, f, l, n, g, h, i, o, d, p, q int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k == 4 {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		c = e - 1
		if e <= c {
			f = 5
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
			*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
			g = 2097152
			h = -1042284544
			i = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			l = *(*int32)(unsafe.Add(a, uint32(b)+4))
			n = *(*int32)(unsafe.Add(a, uint32(b)+8))
			g = c
			h = l
			i = n
		}
		o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		d = l0 + o
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(d))) = g
		return l1 + 28
	}
	p = Fn10427(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	return p
}
func Fn10477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, i, b, j, k, l, n, o, p, q, c, r, e, s, f int32
	var t, u, v, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j == 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = Fn11655(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(d+p<<2))) = n
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = v
d:
	return g + 28
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d+k<<2))) = l
	g = l1
	goto d
a:
	return 0
}
func Fn10659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, b, l, d, n, e, o, p, q, c, r, f, s int32
	var g, t, u, v int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10655(m, l0+h, l0+i, 2, l1, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	return v + 28
a:
	return 0
}
func Fn10770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, l, e, n, o, b, p, f, q, g, r, s, t, c, u int32
	var h, v, i, j, w, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l != 6 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn10769(m, r, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if u == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto a
	}
	j = c
d:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return y
c:
	e = 0
	Fn11878(m, e, 8758102, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g == 0 {
		j = b
		goto d
	}
	goto a
b:
	return 0
}
func Fn10816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, d, c, j, k, l, e, n, o, f, p int32
	var q, r int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = g + h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 10 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = c
a:
	return l1 + 28
b:
	q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	e = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if o == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	goto a
c:
	Fn9486(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
	return 0
}
func Fn10843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, t, b, u, d, e, k, v, w, x, f, y, l, g, h int32
	var z, n, i, A, o, B, p, C, q, D, r, E, F, G, j int32
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 7 {
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if C == 0 {
		j = l1
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	r = D - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		j = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
f:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = G
a:
	return j + 28
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b != -1 {
		goto h
	}
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if A == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p == 0 {
		goto f
	}
	goto b
h:
	u = *(*int32)(unsafe.Add(a, _consts[100]))
	d = u + b*12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 4294967293 < uint32(e-1) {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if k == 255 {
		goto c
	}
	v = k - 1
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(v)
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b != w {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, _consts[101]))
	if x-1 == b {
		goto l
	}
m:
	goto i
j:
	Fn11284(m, b)
	a = m.M
	goto k
l:
	f = 0
	if b == f {
		i = f
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[100]))
	l = 12
	g = b
	h = y + b*l - l
n:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z != 0 {
		goto o
	}
	n = g - 1
	if n != 0 {
		g = n
		h = h - 12
		goto n
	}
	i = f
d:
	*(*int32)(unsafe.Add(a, _consts[101])) = i
	goto m
o:
	i = g
	goto d
g:
	return 0
}
func Fn10896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, x, y, n, o, z, b, e, p, A, q, f, r, c, d, B int32
	var s, C, D, t, g, u, h, i, j, E, F, G, H, v, I, J int32
	var K, k, L, N, w, O, P int32
	l = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(x+y)))
	if n == l {
		goto d
	}
	w = n
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O))) = w
	return l1 + 28
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	return P
d:
	o = *(*int32)(unsafe.Add(a, _consts[90]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(z)))
	e = *(*int32)(unsafe.Add(a, uint32(o)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = *(*int32)(unsafe.Add(a, uint32(e+(p|A)<<2)))
	if q == -1 {
		goto g
	}
	f = q + e
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if r == b {
		h = f
		goto b
	}
	c = f
	d = r
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B != p {
		goto a
	}
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != C {
		goto a
	}
	D = Fn28009(m, d+16, b+16, s)
	a = m.M
	if D == 0 {
		h = c
		goto b
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == -1 {
		goto i
	}
	g = t + e
	u = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if u != b {
		c = g
		d = u
		goto h
	}
	h = g
b:
	i = h
c:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if E&8 == 0 {
		goto j
	}
	k = j
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(L+N))) = k
	w = k
	goto e
g:
	i = 0
	goto c
i:
	i = 0
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if F == 1 {
		goto l
	}
	v = l
m:
	I = Fn11385(m, j, v, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, _consts[43]))
	if K != 0 {
		goto f
	}
	k = I
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	v = H
	goto m
n:
	return 0
}
func Fn10918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, e, b, n, f, o, p, g, q, h, r, i, j, s int32
	var t, d int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	d = l1
a:
	return d + 28
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == e {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 26 {
		goto e
	}
	i = b
	j = g
f:
	if j&-1008 != 0 {
		goto b
	}
	Fn11215(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = t
	goto a
d:
	Fn11804(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = p
		goto a
	}
g:
	return 0
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if q&2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = h
	j = r
	goto f
}
func Fn10973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, n, b, o, d, p, e, q, r, s, c, t int32
	var f, u, g, v, w, x int32
	_ = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = Fn11684(m, l0+h, l0+i, l0+j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if o == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = p - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	g = u - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	return x + 28
a:
	return 0
}
func Fn11042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, c, b, i, j, e, k, f, l, g, n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.G0
	c = h - 16
	m.G0 = c
	b = Fn10027(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	if j != 0 {
		goto c
	}
	e = 8653374
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	Fn11880(m, 8642187, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	g = l - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto e
	}
	Fn9443(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	return o
a:
	return 0
c:
	e = 8880734
	goto d
e:
	Fn28045(m, b)
	a = m.M
	goto b
}
func Fn11216(m *base.Module) {
	a := m.M
	var b, f, g, h, i, j, e, c, d, k, l int32
	b = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint32(b) < 1073741824 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if f&1 != 0 {
		goto a
	}
	Fn11872(m, 2, 9345990, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = 1
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(h)
	i = 257
	*(*uint16)(unsafe.Add(a, _consts[105])) = uint16(i)
	return
a:
	j = *(*int32)(unsafe.Add(a, _consts[103]))
	e = 131072
	if uint32(b) < uint32(e) {
		goto c
	}
	c = b + e
d:
	if 1073741824 <= uint32(c) {
		goto e
	}
	d = c
f:
	k = Fn9497(m, j, d<<2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[102])) = d
		*(*int32)(unsafe.Add(a, _consts[103])) = k
		return
	}
b:
	return
c:
	c = b << 1
	goto d
e:
	d = 1073741824
	goto f
}
func Fn11406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, g, h, i, j, d, b, e, k int32
	if !(3 <= uint32(l1-270)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 273 - l1
		return
	}
	c = l3&-8 + 24
	f = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if f == 1 {
		goto a
	}
	i = Fn9490(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = 22
	b = i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = b + 16
	if l3 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+e))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	return
a:
	g = Fn9441(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		d = 150
		b = g
		goto c
	}
b:
	return
d:
	base.MemoryCopy(m, e, l2, l3)
	goto e
}
func Fn11456(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, k, c, b, e, l, n, o, p, f, q, r, s, d int32
	var t, u, v, w, g, x int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if b == 0 {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if n != 0 {
		d = b
		goto c
	}
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if f == 0 {
		d = b
		goto c
	}
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[43]))
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d = s
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)+64))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
	g = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	x = m.G0
	m.G0 = x + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
f:
	e = 0
	Fn11878(m, e, 8895155, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
g:
	g = 2
	goto h
}
func Fn11581(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, c, d, e, f, g, l, h, n, i, j, o int32
	k = m.G0
	b = k - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c&4 != 0 {
		d = 8789122
	} else {
		d = 8907126
	}
	if c&1 != 0 {
		e = 8970458
	} else {
		e = d
	}
	f = 9357320
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(g)+4))
		h = l + 16
	} else {
		h = f
	}
	if l2 != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		i = 9294284
		j = n + 16
	} else {
		i = 8817037
		j = f
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11878(m, 0, 8559533, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn11657(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, g, b, h, e, i, j, k, l, f, n, c, o, p int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 == l1 {
		goto c
	}
	f = Fn11286(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	c = f
b:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn11330(m, c, o, 1894, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == g {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(h) < 2 {
		goto e
	}
	e = Fn11286(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j&64 != 0 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k - 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = l
	goto b
e:
	c = b
	goto b
a:
	return
}
func Fn11715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e, h, p, i, q, j, f, k, g, l, n, o int32
	if l0 == l2 {
		goto b
	}
	if uint32(l1) < uint32(l3) {
		goto c
	}
	b = l3
d:
	if uint32(l4) < uint32(b) {
		goto e
	}
	c = b
f:
	if c == 0 {
		goto a
	}
	d = l0
	e = l2
	h = c
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[93]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[93]))))
	if i == j {
		goto h
	}
	return i - j
b:
	return 0
a:
	if uint32(l4) < uint32(l3) {
		goto i
	}
	g = l3
j:
	if uint32(l1) < uint32(g) {
		goto k
	}
	l = 1
l:
	if uint32(l4) < uint32(l1) {
		goto m
	}
	n = l1
n:
	if n != g {
		goto o
	}
	o = 0
p:
	return o
c:
	b = l1
	goto d
e:
	c = l4
	goto f
h:
	f = 1
	k = h - f
	if k != 0 {
		d = d + f
		e = e + f
		h = k
		goto g
	}
	goto a
i:
	g = l4
	goto j
k:
	l = -1
	goto l
m:
	n = l4
	goto n
o:
	o = l
	goto p
}
func Fn11806(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, b, k, c, l, n, o, d, p, e, q, f, g, r int32
	var s int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if j == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	c = k - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == 26 {
		goto d
	}
	f = b
	g = d
e:
	if g&-1008 != 0 {
		goto a
	}
	Fn11215(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
a:
	s = m.G0
	m.G0 = s + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l&15<<2)+uint32(_consts[107])))
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
f:
	return
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if p&2 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = e
	g = q
	goto e
}
func Fn11810(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, b, k, d, c, l, n, o, p, e, q, f, g, r int32
	var s, t int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if j == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	d = k - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == 0 {
		goto d
	}
	if c == 26 {
		goto e
	}
	f = b
	g = c
f:
	if g&-1008 != 0 {
		goto a
	}
	Fn11215(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	Fn9486(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
g:
	t = m.G0
	m.G0 = t + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(c&15<<2)+uint32(_consts[107])))
	m.T0[l].(func(*base.Module, int32))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn9486(m, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto g
	}
b:
	return
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if p&2 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = e
	g = q
	goto f
}
func Fn12015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, d, n, f, g, h, o, e, b, p, q, r, i, j, s, k int32
	var c int32
	l = m.G0
	d = l - 160
	m.G0 = d
	if l0 < 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[108]))
	if n <= l0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[109]))
	if f == 0 {
		goto f
	}
	g = f + l0*20
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= h {
		e = h
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o != 1 {
		e = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 8
	e = -1
c:
	b = e
b:
	if b < 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[110]))
	if b < p {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[38])) = 57
	c = -1
a:
	m.G0 = d + 160
	return c
d:
	b = l0
	goto b
e:
	b = l0
	goto b
f:
	b = l0
	goto b
g:
	c = -1
	goto a
j:
	i = -1
	j = Fn12014(m, l1, l2, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto k
	}
	if j < 0 {
		c = i
		goto a
	}
	k = m.Gophper.Sock_bind(m, b, d, j)
	a = m.M
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = k
	c = i
	goto a
h:
	q = *(*int32)(unsafe.Add(a, _consts[111]))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+b*12))))
	if r != 0 {
		goto j
	}
	goto i
k:
	return 0
l:
	c = 0
	goto a
}
func Fn12047(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, d, e, f, k, b, l, c, g, h int32
	i = base.B2i32(l0 < 0)
	if l0 < 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[108]))
	if j <= l0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[109]))
	if d == 0 {
		goto c
	}
	e = d + l0*20
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 <= f {
		b = f
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k != 1 {
		b = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 8
	return -1
a:
	l = m.Wasi_snapshot_preview1.Fd_sync(m, b)
	a = m.M
	c = l & 65535
	if c != 0 {
		goto d
	}
	h = 0
e:
	return h
b:
	if i == 0 {
		b = l0
		goto a
	}
	return -1
c:
	b = l0
	goto a
d:
	if c == 76 {
		goto f
	}
	g = c
g:
	*(*int32)(unsafe.Add(a, _consts[38])) = g
	h = -1
	goto e
f:
	g = 28
	goto g
}
func Fn12052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, k, l, d, e, n, f, g, c, h int32
	var i int64
	if l1 < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != j {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto c
	}
	d = 8
d:
	e = Fn28047(m, l, d*24)
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = n
	g = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	c = g + f*24
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	return h
a:
	return 8
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = b
	g = k
	goto f
c:
	d = b << 1
	goto d
e:
	return 48
}
func Fn12059(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, j, b, f, k, l, c, d, g, h, i int32
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	f = Fn12053(m, b+8, l0, e, e, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	if f == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		for {
			c = 0
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
			d = m.Gophper.Proc_wait(m, l, c, b+12)
			a = m.M
			if c <= d {
				g = *(*int32)(unsafe.Add(a, uint32(b)+12))
				h = g & 127
				if h != 0 {
					i = h | 128
				} else {
					i = int32(uint32(g)>>8) & 255
				}
				Fn27787(m, i)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, _consts[38])) = 0 - d
				if d == -27 {
					continue
				}
				Fn27787(m, 127)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[38])) = f
		m.G0 = b + 16
		return
	}
}
func Fn12072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, f, d, g, k, l, h, e, n, o, c, p, q, r int32
	var s int32
	var t int64
	_ = n
	i = m.G0
	b = i - 8208
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j == 47 {
		c = l0
		goto a
	}
	f = b + 4112
	d = *(*int32)(unsafe.Add(a, _consts[67]))
	if f == 0 {
		goto c
	}
	k = Fn28022(m, d)
	a = m.M
	if 4096 < uint32(k+1) {
		goto d
	}
	l = Fn28016(m, f, d)
	a = m.M
	h = l
e:
	e = h
b:
	if e == 0 {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 4112
	n = Fn27984(m, b+16, 4096, 8562068, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	c = b + 16
a:
	p = Fn28022(m, c)
	a = m.M
	q = m.Gophper.Path_stat(m, c, p, l2, b+4112)
	a = m.M
	if q == 0 {
		goto g
	}
h:
	m.G0 = b + 8208
	return
c:
	g = Fn28018(m, d)
	a = m.M
	if g != 0 {
		h = g
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 48
	e = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, _consts[38])) = 68
	e = 0
	goto b
f:
	return
g:
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = t
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = r | s&61440
	goto h
}
func Fn12144(m *base.Module, l0 int32) {
	a := m.M
	var c, d, i, j int64
	var k, b, e, f, l, g, h, n, o, p, q int32
	c = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	e = l0 - 48
	d = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = c
	if d != c {
		goto b
	}
c:
	f = l0 - 24
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	h = l0 - 8
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	i = *(*int64)(unsafe.Add(a, uint32(l0-32)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	j = *(*int64)(unsafe.Add(a, uint32(l0-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	Fn11805(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn11604(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = b + 32
	return
b:
	m.Gophper.Obj_release(m, d)
	a = m.M
	goto c
a:
	return
}
func Fn12199(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, i, b, j, k, c, l, n, o, p, e, f, q int32
	d = 0
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < d {
		goto c
	}
	if l0 == -1 {
		e = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[114]))
	b = m.T0[i].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967294
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	k = *(*int32)(unsafe.Add(a, _consts[114]))
	c = m.T0[k].(func(*base.Module, int32) int32)(m, l0+1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(p)
	e = b
b:
	f = e
e:
	q = m.G0
	m.G0 = q + 32
	return f
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	n = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	goto e
}
func Fn12213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, i, j, e, k, l, n, f, o, p, g, h, q, c int32
	d = 0
	if l1 == d {
		c = d
		goto a
	}
	b = Fn28022(m, l1)
	a = m.M
	if l0 == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if i&7 != 0 {
		goto c
	}
	if b == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(j-e) < uint32(b) {
		goto d
	}
	f = e
e:
	if b != 0 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = p + b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(q+g))) = uint8(h)
	c = h
a:
	return c
b:
	return -1
c:
	return -1
d:
	k = Fn12205(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto h
	}
	if k < 0 {
		c = -1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = n
	goto e
h:
	return 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, o+f, l1, b)
	goto g
}
func Fn12218(m *base.Module) int32 {
	a := m.M
	var g, h, b, i, e, j, k, c, l, d int32
	var f int64
	_, _ = j, k
	Fn12462(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[114]))
	b = m.T0[h].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	return b
a:
	return 0
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	j = 25697496
	k = 25697492
	c = *(*int32)(unsafe.Add(a, _consts[116]))
	l = *(*int32)(unsafe.Add(a, _consts[117]))
	d = c ^ l
	*(*int32)(unsafe.Add(a, _consts[117])) = base.I32_rotl(d, int32(13))
	*(*int32)(unsafe.Add(a, _consts[116])) = d<<9 ^ base.I32_rotl(c, int32(26)) ^ d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (c*-957401248 | int32(uint32(c*-1640531525)>>27)) * 5
	goto c
}
func Fn12220(m *base.Module, l0 int32) {
	a := m.M
	var i, j, c, d, e, k, f, l, n, g, b, h, o, p, q, r int32
	var s int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		goto i
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = m.G0
	m.G0 = s + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn12220(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto f
	}
a:
	return
g:
	l = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[l].(func(*base.Module, int32))(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto h
i:
	b = g
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[o].(func(*base.Module, int32))(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h != 0 {
		b = h
		goto j
	}
	goto c
	goto c
}
func Fn12234(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, I, t, i, j, u, J, v, d, w, k, l, x, K, y, e int32
	var z, n, o, A, L, B, f, C, p, q, D, N, E, g, F, r int32
	var s, G, O, H, h, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch I - 97 {
	case 0:
		goto g
	default:
		c = b
	case 6:
		goto h
	case 11:
		goto i
	case 16:
		goto j
	}
a:
	return c
j:
	F = 8454078
	if l0 == F {
		goto k
	}
	if l0 == 0 {
		goto l
	}
	r = l0
	s = F
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if G != O {
		goto n
	}
	H = 1
	if G != 0 {
		r = r + H
		s = s + H
		goto m
	}
	h = 1
b:
	if h == 0 {
		c = b
		goto a
	}
	c = 25498320
	goto a
g:
	z = 8628297
	if l0 == z {
		goto o
	}
	if l0 == 0 {
		goto p
	}
	n = l0
	o = z
q:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A != L {
		goto r
	}
	B = 1
	if A != 0 {
		n = n + B
		o = o + B
		goto q
	}
	f = 1
c:
	if f != 0 {
		goto s
	}
	C = 8523330
	if l0 == C {
		goto t
	}
	if l0 == 0 {
		goto u
	}
	p = l0
	q = C
v:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if D != N {
		goto w
	}
	E = 1
	if D != 0 {
		p = p + E
		q = q + E
		goto v
	}
	g = 1
d:
	if g == 0 {
		c = b
		goto a
	}
	return 25498240
h:
	w = 8479061
	if l0 == w {
		goto x
	}
	if l0 == 0 {
		goto y
	}
	k = l0
	l = w
z:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if x != K {
		goto A
	}
	y = 1
	if x != 0 {
		k = k + y
		l = l + y
		goto z
	}
	e = 1
e:
	if e == 0 {
		c = b
		goto a
	}
	return 25498080
i:
	t = 8473308
	if l0 == t {
		goto B
	}
	if l0 == 0 {
		goto C
	}
	i = l0
	j = t
D:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u != J {
		goto E
	}
	v = 1
	if u != 0 {
		i = i + v
		j = j + v
		goto D
	}
	d = 1
f:
	if d == 0 {
		c = b
		goto a
	}
	return 25498000
B:
	d = 1
	goto f
C:
	d = 0
	goto f
E:
	d = 0
	goto f
x:
	e = 1
	goto e
y:
	e = 0
	goto e
A:
	e = 0
	goto e
o:
	f = 1
	goto c
p:
	f = 0
	goto c
r:
	f = 0
	goto c
s:
	return 25498160
t:
	g = 1
	goto d
u:
	g = 0
	goto d
w:
	g = 0
	goto d
k:
	h = 1
	goto b
l:
	h = 0
	goto b
n:
	h = 0
	goto b
}
func Fn12248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, h, e, i, j, d, k, l, f, g, n, o, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h&2 != 0 {
		goto c
	}
	if c != 0 {
		goto d
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	return -1
a:
	return b & (b >> 31)
e:
	n = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = n
	goto a
c:
	if c != 0 {
		goto e
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, j, l1, l2, l3, l4, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if l5 == 0 {
		b = d
		goto a
	}
	if d != 0 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l != i {
		goto f
	}
	f = 0
g:
	b = f
	goto a
b:
	return 0
f:
	f = -2
	goto g
}
func Fn12379(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, d, b, e, f, g int32
	if l0 == 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h != 0 {
		if l0 == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l1 & 74000869
			c = l1 & 256
			*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(c)>>8) == 0)
			if c != 0 {
				i = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*int32)(unsafe.Add(a, uint32(i)+72)) = 8834
			} else {
			}
			if l1&524288 == 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l0)+296))
				if d == 0 {
				} else {
					Fn12222(m, d, 0)
					a = m.M
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
		}
		return
	}
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = l1 & b
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l1 & 133921791
	e = int32(uint32(l1) >> (uint(b) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e & b
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = int32(uint32(l1)>>7) & b
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = int32(uint32(l1)>>4) & b
	f = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = e&6 | int32(uint32(l1)>>24)&f
	g = l1 ^ -1
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = int32(uint32(g)>>12) & b
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = int32(uint32(g)>>(uint(f)%32)) & b
	return
}
func Fn12392(m *base.Module, l0 int32, l1 int32) {
	d := m.M
	var h, b, i, f, e, g, a, c, j int32
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 != 0 {
		goto e
	}
f:
	m.G0 = b + 16
	return
e:
	switch l1 - 1524 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto b
	case 19:
		e = 2
		goto c
	default:
	}
	if l1 != 1500 {
		goto b
	}
g:
	i = *(*int32)(unsafe.Add(d, uint32(l0)+104))
	if i != 0 {
		goto h
	}
	f = 1
i:
	e = f
c:
	switch l1 - 1 {
	case 0:
		goto j
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		g = 8783152
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	case 20:
		goto u
	case 22:
		goto v
	case 23:
		goto w
	case 24:
		goto x
	case 31:
		goto y
	case 32:
		goto z
	case 33:
		goto A
	case 35, 36:
		goto B
	case 37:
		goto C
	case 38:
		goto D
	case 42:
		goto E
	case 43:
		goto F
	case 45:
		goto G
	case 47:
		goto H
	case 48:
		goto I
	case 49:
		goto J
	case 50:
		goto K
	case 51:
		goto L
	case 53:
		goto M
	case 54:
		goto N
	case 55:
		goto O
	case 56:
		goto P
	case 58:
		goto Q
	case 59:
		goto R
	case 60:
		goto S
	case 61:
		goto T
	case 63:
		goto U
	case 66:
		goto V
	case 68:
		goto W
	case 69:
		goto X
	case 70:
		goto Y
	case 72:
		goto Z
	case 73:
		goto aa
	case 74:
		goto ab
	case 77:
		goto ac
	case 78:
		goto ad
	case 79:
		goto ae
	case 80:
		goto af
	case 81:
		goto ag
	case 82:
		goto ah
	case 83:
		goto ai
	case 84:
		goto aj
	case 85:
		goto ak
	case 87:
		goto al
	case 88:
		goto am
	case 91:
		goto an
	case 94:
		goto ao
	case 95:
		goto ap
	case 109:
		goto aq
	case 113:
		goto ar
	case 114:
		goto d
	case 115:
		goto as
	case 116:
		goto at
	case 117:
		goto au
	default:
	}
	switch l1 - 1500 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	case 4:
		goto az
	case 5:
		goto aA
	case 6:
		goto aB
	case 7:
		goto aC
	case 8:
		goto aD
	case 9:
		goto aE
	case 10:
		goto aF
	case 11:
		goto aG
	case 12:
		goto aH
	case 13:
		goto aI
	case 14:
		goto aJ
	case 15:
		goto d
	case 16:
		goto aK
	case 17:
		goto aL
	case 18:
		goto aM
	case 19:
		goto aN
	case 20:
		goto aO
	case 21:
		goto aP
	case 22:
		goto aQ
	case 23:
		goto aR
	case 24:
		goto aS
	case 25:
		goto aT
	case 26:
		goto aU
	case 27:
		goto aV
	case 28:
		goto aW
	case 29:
		goto aX
	case 30:
		goto aY
	case 31:
		goto aZ
	case 32:
		goto a0
	case 33:
		goto a1
	case 34:
		goto a2
	case 35:
		goto a3
	case 36:
		goto a4
	case 37:
		goto a5
	case 38:
		goto a6
	case 39:
		goto a7
	case 40:
		goto a8
	case 41:
		goto a9
	case 42:
		goto ba
	case 43:
		goto bb
	case 44:
		goto bc
	case 45:
		goto bd
	case 46:
		goto be
	case 47:
		goto bf
	case 48:
		goto bg
	case 49:
		goto bh
	case 50:
		goto bi
	case 51:
		goto bj
	case 52:
		goto bk
	case 53:
		goto bl
	case 54:
		goto bm
	case 55:
		goto bn
	case 56:
		goto bo
	case 57:
		goto bp
	default:
	}
k:
	g = 8849150
n:
	a = g
a:
	c = 0
	*(*int32)(unsafe.Add(d, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(d, uint32(b))) = a
	Fn12393(m, l0, 8, l1, e, c, c, c, c, 9315432, b)
	d = m.M
	j = m.ExcPending
	if j != 0 {
		goto bq
	}
	goto f
b:
	e = 3
	goto c
h:
	f = 2
	goto i
bp:
	a = 8705372
	goto a
bo:
	a = 8403390
	goto a
bn:
	a = 8797792
	goto a
bm:
	a = 8797866
	goto a
bl:
	a = 8720747
	goto a
bk:
	a = 8914424
	goto a
bj:
	a = 8908609
	goto a
bi:
	a = 8484656
	goto a
bh:
	a = 8591578
	goto a
bg:
	a = 8711045
	goto a
bf:
	a = 8436836
	goto a
be:
	a = 8591656
	goto a
bd:
	a = 8591383
	goto a
bc:
	a = 8589915
	goto a
bb:
	a = 8392765
	goto a
ba:
	a = 8722360
	goto a
a9:
	a = 8438022
	goto a
a8:
	a = 8511833
	goto a
a7:
	a = 8723254
	goto a
a6:
	a = 8698931
	goto a
a5:
	a = 8844622
	goto a
a4:
	a = 8817127
	goto a
a3:
	a = 8899119
	goto a
a2:
	a = 8510796
	goto a
a1:
	a = 8660561
	goto a
a0:
	a = 8903238
	goto a
aZ:
	a = 8391061
	goto a
aY:
	a = 8396221
	goto a
aX:
	a = 8905222
	goto a
aW:
	a = 8873814
	goto a
aV:
	a = 8875556
	goto a
aU:
	a = 8839939
	goto a
aT:
	a = 8589450
	goto a
aS:
	a = 8395835
	goto a
aR:
	a = 8873838
	goto a
aQ:
	a = 8698858
	goto a
aP:
	a = 8751694
	goto a
aO:
	a = 8736943
	goto a
aN:
	a = 8533830
	goto a
aM:
	a = 8547924
	goto a
aL:
	a = 8396347
	goto a
aK:
	a = 8589069
	goto a
aJ:
	a = 8712721
	goto a
aI:
	a = 8510709
	goto a
aH:
	a = 8845017
	goto a
aG:
	a = 8510917
	goto a
aF:
	a = 8501176
	goto a
aE:
	a = 8590756
	goto a
aD:
	a = 8935961
	goto a
aC:
	a = 8543838
	goto a
aB:
	a = 8929153
	goto a
aA:
	a = 8394606
	goto a
az:
	a = 8849449
	goto a
ay:
	a = 8583321
	goto a
ax:
	a = 8839376
	goto a
aw:
	a = 8931064
	goto a
av:
	a = 8592838
	goto a
q:
	a = 8602389
	goto a
y:
	a = 8763428
	goto a
at:
	a = 8392796
	goto a
as:
	a = 8552143
	goto a
d:
	a = 8464349
	goto a
ar:
	a = 8936248
	goto a
af:
	a = 8763089
	goto a
aq:
	a = 8751793
	goto a
ap:
	a = 8670256
	goto a
ak:
	a = 8721832
	goto a
aj:
	a = 8937337
	goto a
m:
	a = 8464831
	goto a
l:
	a = 8391081
	goto a
ac:
	a = 9266922
	goto a
ad:
	a = 8827326
	goto a
z:
	a = 9287843
	goto a
A:
	a = 9272893
	goto a
ab:
	a = 9270200
	goto a
aa:
	a = 8881637
	goto a
S:
	a = 8908880
	goto a
v:
	a = 9270217
	goto a
ag:
	a = 8818044
	goto a
P:
	a = 8908325
	goto a
O:
	a = 8918549
	goto a
Q:
	a = 8916617
	goto a
ao:
	a = 8907959
	goto a
R:
	a = 8481290
	goto a
au:
	a = 8481430
	goto a
ah:
	a = 8908250
	goto a
Z:
	a = 9270187
	goto a
u:
	a = 8481369
	goto a
N:
	a = 8908404
	goto a
M:
	a = 8908442
	goto a
W:
	a = 8908287
	goto a
L:
	a = 8908364
	goto a
K:
	a = 8661045
	goto a
V:
	a = 8661005
	goto a
J:
	a = 8660963
	goto a
an:
	a = 8896529
	goto a
ai:
	a = 8918363
	goto a
I:
	a = 8661506
	goto a
H:
	a = 8807457
	goto a
U:
	a = 8827872
	goto a
G:
	a = 8826295
	goto a
ae:
	a = 9236958
	goto a
Y:
	a = 8753954
	goto a
X:
	a = 8754105
	goto a
T:
	a = 8460419
	goto a
F:
	a = 8908507
	goto a
E:
	a = 8908477
	goto a
C:
	a = 8539076
	goto a
D:
	a = 8908583
	goto a
al:
	a = 8481327
	goto a
B:
	a = 8908554
	goto a
am:
	a = 8626875
	goto a
x:
	a = 9270242
	goto a
w:
	a = 8826919
	goto a
t:
	a = 8746451
	goto a
s:
	a = 8746413
	goto a
r:
	a = 8464776
	goto a
j:
	a = 8591181
	goto a
p:
	a = 8784159
	goto a
o:
	a = 8783187
	goto a
bq:
	return
}
func Fn12483(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, i, a, j, d, e, k, l, n, f, g, o, p, h int32
	c = 0
	i = *(*int32)(unsafe.Add(b, _consts[114]))
	a = m.T0[i].(func(*base.Module, int32) int32)(m, 96)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	h = c
c:
	return h
a:
	return 0
b:
	base.MemoryFill(m, a, int32(0), int32(96))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 9
	if l0 != 0 {
		goto d
	}
	d = 9212236
e:
	e = Fn12689(m, d)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = e
	if e != 0 {
		goto f
	}
	f = c
	g = 25498400
g:
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	m.T0[o].(func(*base.Module, int32))(m, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = f
	goto c
d:
	d = l0
	goto e
f:
	*(*int64)(unsafe.Add(b, uint32(a)+36)) = -1
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = 137438953472
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = 1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = a
	l = *(*int32)(unsafe.Add(b, _consts[118]))
	if l == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(b, _consts[119]))
	if n == 0 {
		goto i
	}
	f = a
	g = 25697604
	goto g
h:
	return a
i:
	return a
}
func Fn12535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, d, r, k, f, b, g, h, l, s, n, c, o, e, p, q int32
	var i int32
	j = 0
	if l0 == l1 {
		goto e
	}
	d = l0
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch r - 1 {
	case 0:
		goto g
	default:
	case 4, 16:
		goto h
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if e != l1 {
		goto i
	}
	p = 0
j:
	if p != 0 {
		d = e
		goto f
	}
	if e != l1 {
		goto k
	}
	q = 1
l:
	return q
e:
	return 1
b:
	return i
h:
	i = -1
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if k == 0 {
		goto c
	}
	f = k
m:
	b = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l2|b == 0 {
		i = j
		goto b
	}
	if l2 == 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	if b == l2 {
		goto n
	}
	if b == 0 {
		goto o
	}
	if l2 == 0 {
		goto p
	}
	g = b
	h = l2
q:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if l != s {
		goto r
	}
	n = 1
	if l != 0 {
		g = g + n
		h = h + n
		goto q
	}
	c = 1
a:
	if c != 0 {
		i = j
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		f = o
		goto m
	}
	goto c
n:
	c = 1
	goto a
o:
	c = 0
	goto a
p:
	c = 0
	goto a
r:
	c = 0
	goto a
i:
	p = e
	goto j
k:
	q = -1
	goto l
}
func Fn12549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, t, k, e, f, g, h, l, u, n, d, o, i, p, v, q int32
	var w, r, x, s, y, j, z, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t != 1 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if p == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = Fn12631(m, p, v, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if q == 0 {
		goto g
	}
	j = q
h:
	z = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if z != 0 {
		b = j
		goto a
	}
c:
	b = 0
a:
	return b
e:
	e = k
i:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == l1 {
		goto j
	}
	if f == 0 {
		goto k
	}
	if l1 == 0 {
		goto l
	}
	g = f
	h = l1
m:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if l != u {
		goto n
	}
	n = 1
	if l != 0 {
		g = g + n
		h = h + n
		goto m
	}
	d = 1
b:
	if d != 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o != 0 {
		e = o
		goto i
	}
	goto f
j:
	d = 1
	goto b
k:
	d = 0
	goto b
l:
	d = 0
	goto b
n:
	d = 0
	goto b
o:
	return e
d:
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if r == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = Fn12631(m, r, x, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if s == 0 {
		goto c
	}
	j = s
	goto h
}
func Fn12558(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, q, h, r, b, i, j, k, c, l, d, s, n, o, e, p int32
	var t, f, u, v int32
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 8 < uint32(g) {
		goto a
	}
	if int32(1)<<(uint(g)%32)&408 == 0 {
		goto a
	}
	if l1 == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = Fn12702(m, q, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		goto b
	}
	if b == l0+44 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		f = b
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if j == 0 {
		f = b
		goto d
	}
	k = -1
	if b == 0 {
		e = k
		goto e
	}
	c = j
h:
	if c == 0 {
		e = k
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l != 0 {
		goto i
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if o != 0 {
		c = o
		goto h
	}
	e = 0
e:
	p = e
j:
	if p != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = t
d:
	u = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[u].(func(*base.Module, int32))(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
a:
	return
g:
	return
c:
	return
i:
	d = l
k:
	if uint32(b) < uint32(d+20) {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(uint32(s) < uint32(b)) {
		p = 1
		goto j
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != 0 {
		d = n
		goto k
	}
	goto f
	goto f
}
func Fn12742(m *base.Module) int32 {
	b := m.M
	var e, a, f, c, g, h, i, j, d int32
	e = *(*int32)(unsafe.Add(b, _consts[114]))
	a = m.T0[e].(func(*base.Module, int32) int32)(m, 96)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	d = 0
c:
	return d
a:
	return 0
b:
	c = 0
	base.MemoryFill(m, a+16, c, int32(76))
	*(*int64)(unsafe.Add(b, uint32(a))) = 55834574848
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = 1
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = 160
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = 1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = a
	g = *(*int32)(unsafe.Add(b, _consts[118]))
	if g == c {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, _consts[119]))
	if h == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, _consts[119]))
	m.T0[i].(func(*base.Module, int32))(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = a
	goto c
d:
	return a
e:
	return a
}
func Fn12795(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, f, E, o, p, q, r, g, F, c, s, t, u, v int32
	var w, G, h, e, i, x, y, z, A, H, j, d, B, C, I, J int32
	var K, L, D, k int32
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = n
	f = n
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o = E - 9
	if 23 < uint32(o) {
		goto c
	}
	if int32(1)<<(uint(o)%32)&8388627 == 0 {
		goto c
	}
	p = 1
	q = b + p
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	b = q
	f = f + p
	goto e
f:
	r = 50000
	g = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	s = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if s < g {
		goto g
	}
	u = s & 255
	if g == u {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	v = u
h:
	w = 0
	G = Fn12326(m, v, w)
	a = m.M
	if G == 0 {
		d = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(r) < uint32(h) {
		goto d
	}
	e = b + h
	i = r - h
i:
	x = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	z = Fn12706(m, e, c+12)
	a = m.M
	if z < 0 {
		d = e
		goto a
	}
	A = z
k:
	H = Fn12325(m, A, w)
	a = m.M
	if H == 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(i) < uint32(j) {
		goto d
	}
	e = e + j
	i = i - j
	goto i
c:
	goto f
b:
	return k
l:
	if d == 0 {
		k = l
		goto b
	}
	if b == d {
		k = l
		goto b
	}
	B = d - f
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C != 0 {
		goto m
	}
	K = Fn12688(m, b, B)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto n
	}
	D = K
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = D
	goto b
a:
	m.G0 = c + 16
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	t = Fn12706(m, b, c+12)
	a = m.M
	if 0 <= t {
		v = t
		goto h
	}
	d = b
	goto a
d:
	d = 0
	goto a
j:
	y = x & 255
	if g == y {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	A = y
	goto k
m:
	I = Fn12225(m, C, b, B)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		D = I
		goto o
	}
n:
	return 0
}
func Fn12809(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, e, j, k, b, l, c, n, f, o, d, p, q, g, r int32
	var s int32
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch h - 9 {
	case 0, 4:
		goto c
	default:
	case 6, 7, 8:
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	b = Fn12530(m, l2, k, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = 0
	Fn12787(m, l1, q, b, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn12477(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	e = 0
	Fn12787(m, l1, i, l2, e, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
e:
	if l0 == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto g
	}
	d = 0
	Fn12269(m, d, d, d, 1, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return
f:
	c = 0
	Fn12269(m, c, c, c, 1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
g:
	Fn12391(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12823(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, p, i, j, q, k, c, r, l, n, s, t int32
	var u, o, d int32
	e = 0
	if l0 == e {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b == 0 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if f != 0 {
		goto d
	}
	g = b
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch h - 1 {
	case 0:
		goto f
	case 1, 17:
		d = 2
		goto a
	case 2:
		goto g
	case 3, 4, 5, 6, 7, 10, 11:
		goto h
	case 8, 12:
		goto i
	case 9, 13:
		goto j
	case 14, 15, 16, 18, 19:
		goto k
	default:
	}
c:
	d = -1
a:
	return d
k:
	return 0
j:
	return 10
i:
	return 9
h:
	return h
g:
	if b == 0 {
		goto b
	}
	j = 1
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(j) < uint32(q-3) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if k == 0 {
		l = j
		goto l
	}
	c = k
m:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch r {
	case 0:
		goto n
	default:
	case 9, 10, 13, 32:
		goto o
	}
b:
	l = 0
l:
	n = l
p:
	if n == 0 {
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	t = Fn12537(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto r
	}
	if t != 0 {
		goto s
	}
	o = 13
t:
	return o
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if (p-2)&-3 != 0 {
		goto u
	}
	i = 15
v:
	return i
d:
	g = f
	goto e
u:
	i = 1
	goto v
n:
	n = 1
	goto p
o:
	c = c + 1
	goto m
q:
	return 3
r:
	return 0
s:
	o = 14
	goto t
}
func Fn12980(m *base.Module, l0 int32) {
	a := m.M
	var b, e, j, k, c, f, l, n, g, d, h, o, p, i, q, r int32
	var s, t int32
	if l0 != 0 {
		goto d
	}
e:
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = e
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto f
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i != 0 {
		goto i
	}
c:
	s = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto e
	}
a:
	return
g:
	d = g
j:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[o].(func(*base.Module, int32))(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto j
	}
	goto h
i:
	q = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[q].(func(*base.Module, int32))(m, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, s, t, ah, bu, ai, r, u, bv, v, w, x, aj, bw, ak, l int32
	var n, g, al, am, an, ao, ap, aq, y, ar, as, z, at, au, A, av int32
	var aw, ax, ay, B, C, D, E, az, aA, F, aB, aC, aD, b, aE, G int32
	var aF, bx, by, bz, bA, bB, bC, aG, H, I, aH, bD, c, aI, bE, aJ int32
	var o, k, h, aK, aL, aM, aN, aO, aP, J, aQ, aR, K, aS, aT, L int32
	var aU, aV, aW, aX, N, O, P, Q, aY, aZ, R, a0, a1, a2, d, a3 int32
	var S, a4, bF, bG, bH, bI, bJ, bK, a5, T, U, a6, bL, e, bM, p int32
	var i, a7, a8, a9, ba, bb, bc, V, bd, be, W, bf, bg, X, bh, bi int32
	var bj, bk, Y, Z, aa, ab, bl, bm, ac, bn, bo, bp, f, bq, ad, br int32
	var bN, bO, bP, bQ, bR, bS, bs, ae, af, bt, bT, j, q int32
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		goto m
	}
	ag = 9003429
	if l2 == ag {
		goto r
	}
	if l2 == 0 {
		goto s
	}
	s = l2
	t = ag
t:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ah != bu {
		goto u
	}
	ai = 1
	if ah != 0 {
		s = s + ai
		t = t + ai
		goto t
	}
	r = 1
f:
	if r == 0 {
		goto m
	}
	u = Fn13162(m, l1, l2)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto v
	}
	if l0 == 0 {
		q = u
		goto d
	}
	if u != 0 {
		q = u
		goto d
	}
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 == v {
		goto x
	}
	if l2 == 0 {
		goto y
	}
	if v == 0 {
		goto z
	}
	w = l2
	x = v
A:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aj != bw {
		goto B
	}
	ak = 1
	if aj != 0 {
		w = w + ak
		x = x + ak
		goto A
	}
	l = 1
e:
	if l != 0 {
		goto C
	}
D:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aI == 0 {
		goto E
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = bE
F:
	if aJ < 2 {
		goto G
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l2 != 0 {
		goto H
	}
	k = 9274019
I:
	h = 0
	if o == h {
		e = h
		goto a
	}
	if k == 0 {
		e = h
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aK == 0 {
		e = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aM = base.I32_rotl(aL, int32(15))
	aN = aL ^ 15104
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aO != 0 {
		goto J
	}
	L = aN
	aU = aM
K:
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = L * 81
	aX = 7
	N = 5
	O = base.I32_rotl(aW+base.I32_rotl(aU+L*9, aX)*N, aX) * N
	P = O ^ aW + base.I32_rotl(O, int32(14))
	Q = P ^ O + base.I32_rotl(P, int32(26))
	aY = Q ^ P + base.I32_rotl(Q, N)
	aZ = aY ^ Q + base.I32_rotl(aY, int32(24))
	R = aK - 1
	a0 = aZ & R
	a1 = aV + a0*20
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == 0 {
		e = h
		goto a
	}
	d = a1
	a3 = a2
	S = 0
L:
	if a3 != aZ|-2147483648 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bF == 0 {
		goto h
	}
	if k != a4 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bG != 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bH == 0 {
		goto n
	}
h:
	bI = Fn28015(m, a4, k)
	a = m.M
	if bI != 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bJ != 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bK == 0 {
		goto n
	}
g:
	a5 = S + (a0 + 1)
	if a5&R != 0 {
		goto M
	}
	T = aV
N:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == 0 {
		e = h
		goto a
	}
	a6 = S + 1
	if uint32(a6) <= uint32((a5-U)&R) {
		d = T
		a3 = U
		S = a6
		goto L
	}
	e = h
a:
	if e == 0 {
		q = 0
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+52))
	p = *(*int32)(unsafe.Add(a, uint32(bM)+28))
	i = 0
	if p == i {
		j = i
		goto b
	}
	if l1 == 0 {
		j = i
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a7 == 0 {
		j = i
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a9 = base.I32_rotl(a8, int32(15))
	ba = a8 ^ 15104
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bb != 0 {
		goto O
	}
	X = ba
	bh = a9
P:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	bj = X * 81
	bk = 7
	Y = 5
	Z = base.I32_rotl(bj+base.I32_rotl(bh+X*9, bk)*Y, bk) * Y
	aa = Z ^ bj + base.I32_rotl(Z, int32(14))
	ab = aa ^ Z + base.I32_rotl(aa, int32(26))
	bl = ab ^ aa + base.I32_rotl(ab, Y)
	bm = bl ^ ab + base.I32_rotl(bl, int32(24))
	ac = a7 - 1
	bn = bm & ac
	bo = bi + bn*20
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp == 0 {
		j = i
		goto b
	}
	f = bo
	bq = bp
	ad = 0
Q:
	if bq != bm|-2147483648 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bN == 0 {
		goto j
	}
	if l1 != br {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bO != 0 {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bP == 0 {
		goto o
	}
j:
	bQ = Fn28015(m, br, l1)
	a = m.M
	if bQ != 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bR != 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bS == 0 {
		goto o
	}
i:
	bs = ad + (bn + 1)
	if bs&ac != 0 {
		goto R
	}
	ae = bi
S:
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		j = i
		goto b
	}
	bt = ad + 1
	if uint32(bt) <= uint32((bs-af)&ac) {
		f = ae
		bq = af
		ad = bt
		goto Q
	}
	j = i
b:
	q = j
d:
	return q
q:
	return 0
m:
	if l0 != 0 {
		goto w
	}
	return 0
r:
	r = 1
	goto f
s:
	r = 0
	goto f
u:
	r = 0
	goto f
v:
	return 0
x:
	l = 1
	goto e
y:
	l = 0
	goto e
z:
	l = 0
	goto e
B:
	l = 0
	goto e
C:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = 0
	if n == g {
		c = g
		goto c
	}
	if l1 == 0 {
		c = g
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if al == 0 {
		c = g
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+16))
	an = base.I32_rotl(am, int32(15))
	ao = am ^ 15104
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ap != 0 {
		goto T
	}
	A = ao
	av = an
U:
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = A * 81
	ay = 7
	B = 5
	C = base.I32_rotl(ax+base.I32_rotl(av+A*9, ay)*B, ay) * B
	D = C ^ ax + base.I32_rotl(C, int32(14))
	E = D ^ C + base.I32_rotl(D, int32(26))
	az = E ^ D + base.I32_rotl(E, B)
	aA = az ^ E + base.I32_rotl(az, int32(24))
	F = al - 1
	aB = aA & F
	aC = aw + aB*20
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		c = g
		goto c
	}
	b = aC
	aE = aD
	G = 0
V:
	if aE != aA|-2147483648 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bx == 0 {
		goto l
	}
	if l1 != aF {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if by != 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bz == 0 {
		goto p
	}
l:
	bA = Fn28015(m, aF, l1)
	a = m.M
	if bA != 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bB != 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bC == 0 {
		goto p
	}
k:
	aG = G + (aB + 1)
	if aG&F != 0 {
		goto W
	}
	H = aw
X:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		c = g
		goto c
	}
	aH = G + 1
	if uint32(aH) <= uint32((aG-I)&F) {
		b = H
		aE = I
		G = aH
		goto V
	}
	c = g
c:
	if c != 0 {
		q = c
		goto d
	}
	goto D
T:
	aq = ap
	y = l1 + 1
	ar = ao
	as = an
Y:
	z = (ar + aq&255) * 9
	at = base.I32_rotl(z+as, int32(7)) * 5
	au = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if au != 0 {
		aq = au
		y = y + 1
		ar = z
		as = at
		goto Y
	}
	A = z
	av = at
	goto U
Z:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = bD
	goto c
p:
	goto Z
W:
	H = b + 20
	goto X
E:
	aJ = -1
	goto F
G:
	return 0
H:
	k = l2
	goto I
J:
	aP = aO
	J = k + 1
	aQ = aN
	aR = aM
aa:
	K = (aQ + aP&255) * 9
	aS = base.I32_rotl(K+aR, int32(7)) * 5
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aT != 0 {
		aP = aT
		J = J + 1
		aQ = K
		aR = aS
		goto aa
	}
	L = K
	aU = aS
	goto K
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = bL
	goto a
n:
	goto ab
M:
	T = d + 20
	goto N
O:
	bc = bb
	V = l1 + 1
	bd = ba
	be = a9
ac:
	W = (bd + bc&255) * 9
	bf = base.I32_rotl(W+be, int32(7)) * 5
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bg != 0 {
		bc = bg
		V = V + 1
		bd = W
		be = bf
		goto ac
	}
	X = W
	bh = bf
	goto P
ad:
	bT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	j = bT
	goto b
o:
	goto ad
R:
	ae = f + 20
	goto S
}
func Fn13101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, K, L, b, N, O, P, s, t, j, k, u, Q, v, d, w int32
	var l, n, x, R, y, e, z, o, p, A, S, B, f, C, D, q int32
	var r, E, T, F, g, G, c, U, V, W, H, I, X, Y, J, Z int32
	var h int32
	i = Fn12552(m, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b = Fn12225(m, L, i, -1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[O].(func(*base.Module, int32))(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	s = 1
	t = 8780740
	if b == t {
		goto k
	}
	if b == 0 {
		goto l
	}
	j = b
	k = t
m:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u != Q {
		goto n
	}
	v = 1
	if u != 0 {
		j = j + v
		k = k + v
		goto m
	}
	d = 1
c:
	if d != 0 {
		h = s
		goto d
	}
	w = 8800673
	if b == w {
		goto o
	}
	if b == 0 {
		goto p
	}
	l = b
	n = w
q:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x != R {
		goto r
	}
	y = 1
	if x != 0 {
		l = l + y
		n = n + y
		goto q
	}
	e = 1
e:
	if e != 0 {
		goto s
	}
	z = 9207755
	if b == z {
		goto t
	}
	if b == 0 {
		goto u
	}
	o = b
	p = z
v:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if A != S {
		goto w
	}
	B = 1
	if A != 0 {
		o = o + B
		p = p + B
		goto v
	}
	f = 1
f:
	if f != 0 {
		h = s
		goto d
	}
	C = 0
	D = 9213763
	if b == D {
		goto x
	}
	if b == 0 {
		goto y
	}
	q = b
	r = D
z:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if E != T {
		goto A
	}
	F = 1
	if E != 0 {
		q = q + F
		r = r + F
		goto z
	}
	g = 1
g:
	if g != 0 {
		h = C
		goto d
	}
	if l1 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if G == 0 {
		goto b
	}
	c = G
B:
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if U != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = Fn12692(m, V, l2)
	a = m.M
	if W == 0 {
		goto h
	}
	I = c
C:
	X = Fn13157(m, 15)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	J = 0
	Fn13017(m, l0, 1714, I, X, J, b, J)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = C
d:
	return h
a:
	return 0
i:
	return 0
j:
	return 0
k:
	d = 1
	goto c
l:
	d = 0
	goto c
n:
	d = 0
	goto c
o:
	e = 1
	goto e
p:
	e = 0
	goto e
r:
	e = 0
	goto e
s:
	return 0
t:
	f = 1
	goto f
u:
	f = 0
	goto f
w:
	f = 0
	goto f
x:
	g = 1
	goto g
y:
	g = 0
	goto g
A:
	g = 0
	goto g
b:
	I = 0
	goto C
h:
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if H != 0 {
		c = H
		goto B
	}
	goto b
	goto b
}
func Fn13349(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, o, p, g, q, r, h, i, s, t, u, v, j int32
	var k, l, c, w, x, y, z, A, B, n, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	if d == 16 {
		goto b
	}
	if d < 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))))
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	j = v - 8
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = j
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(k) < uint32(l) {
		goto e
	}
	c = l
f:
	if c == 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + c
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B - c
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n - c
	if n != c {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
a:
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + f
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))))
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(p)
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + f
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))))
	*(*uint8)(unsafe.Add(a, uint32(g+q))) = uint8(r)
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = uint16(h)
	j = h
	goto d
e:
	c = k
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, w, x, c)
	goto h
}
func Fn13425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, j, i, k, l, n, b, c, o, p, d, q, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if f == 0 {
		goto d
	}
	l = Fn15090(m, f, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = 1
		goto c
	}
	b = 786691
	c = 70
b:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8987940, c, 8973574)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 80, b, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = d
c:
	return e
d:
	if l2 < 0 {
		goto e
	}
	g = 786691
	h = 64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	i = Fn14309(m, j, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if i <= 0 {
		b = g
		c = h
		goto b
	}
	if i != l2 {
		b = g
		c = h
		goto b
	}
	e = 1
	goto c
e:
	b = 237
	c = 59
	goto b
a:
	return 0
}
func Fn13468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, l, e, n, g, b, c, o, p, q, d, h, r, i, s, j int32
	var t, u, k, v, w, x int32
	if l0 != 0 {
		goto d
	}
	f = l1 + 216
e:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = n
h:
	if g <= 0 {
		goto c
	}
	b = 0
i:
	c = 0
	if l2 == c {
		d = c
		goto b
	}
	if b < 0 {
		d = c
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o <= b {
		d = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p+b<<2)))
	d = q
b:
	h = Fn13737(m, l0, l1, d, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 1 {
		goto j
	}
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8976676, 311, 8676420)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 20, h, k, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
d:
	f = l0 + 1784
	goto e
f:
	return 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn16595(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	return 1
g:
	g = -1
	goto h
a:
	return 0
j:
	i = b + 1
	if l2 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = s
l:
	if i < j {
		b = i
		goto i
	}
	goto c
k:
	j = -1
	goto l
}
func Fn13473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, e, f, l, c, d, n, b, g, o, p, h int32
	if l0 == 0 {
		goto a
	}
	switch l1 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
a:
	return 0
b:
	if uint32(d) <= uint32(c) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = n + c*20
	g = d - c
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 1
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = 0
	d = l
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = base.I32_div_s(i-j, int32(20))
	e = k + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(e) < uint32(f) {
		c = e
		d = f
		goto b
	}
	goto a
c:
	h = g - 1
	if h != 0 {
		b = b + 20
		g = h
		goto f
	}
	goto a
	goto a
}
func Fn13478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, r, b, c, s, l, e, t, u, v, f, g, h, n, o, p int32
	var i, q, j, d, w, x, y, z int32
	k = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = Fn17053(m, l0, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = -2
	e = Fn17053(m, l1, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c < 0 {
		d = l
		goto b
	}
	if e < 0 {
		d = l
		goto b
	}
	if c != e {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = 0
	if c == f {
		j = f
		goto c
	}
	g = u
	h = v
	n = c
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o == p {
		goto f
	}
	j = o - p
c:
	d = j
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, w, 8976676, 754)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, y, 8976676, 755)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 16
		return d
	}
a:
	return 0
d:
	d = c - e
	goto b
f:
	i = 1
	q = n - i
	if q != 0 {
		g = g + i
		h = h + i
		n = q
		goto e
	}
	j = f
	goto c
}
func Fn13536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, g, e, h, i, j, k, l, n, o, p, d int32
	c = 0
	f = m.G0
	b = f - 816
	m.G0 = b
	if l0 == c {
		d = c
		goto a
	}
	if 32 < uint32(l2) {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
	e = l0
c:
	if e == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if l2 != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)+2596))
	j = *(*int32)(unsafe.Add(a, uint32(i)+604))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k == 1) == 0 {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+2596))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	o = Fn15805(m, n, b+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	d = base.B2i32(o != 0)
a:
	m.G0 = b + 816
	return d
b:
	e = 0
	goto c
d:
	base.MemoryCopy(m, b+596, l1, l2)
	goto e
f:
	return 0
}
func Fn13556(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, d, b, j, f, g, k, l, n, o, p, q, r, s, t int32
	var u, c, e, v int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	d = -1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch k {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		c = d
	}
a:
	e = c
b:
	v = m.G0
	m.G0 = v + 32
	return e
d:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	c = t
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, g, f, b+4100)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	e = q
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, g, f, b+4100)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = n
		goto b
	}
c:
	return 0
}
func Fn13602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, s, t, u, f, v, g, h, k, w, x, y, d, b, l int32
	var n, z, A, B, C, o, i, j, p, D, E, F, e, q, G int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto b
	}
	c = Fn16511(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8988676, 6627, 8508708)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 20, 524303, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	q = f
g:
	Fn14721(m, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return -1
b:
	g = 0
	if l1 == g {
		d = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		d = g
		goto c
	}
	k = h - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.B2i32(w != 0) | base.B2i32(h < 3)
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x+k<<2)))
	d = y
c:
	if d == 0 {
		goto h
	}
	b = d
	l = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	n = l2 - 1
	if uint32(n) <= 2 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = Fn16524(m, A, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		q = b
		goto g
	}
	o = l + 1
	i = 0
	if l1 == i {
		e = i
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		e = i
		goto d
	}
	p = j - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.B2i32(D != 0) | base.B2i32(j < 3)
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E+p<<2)))
	e = F
d:
	if e != 0 {
		b = e
		l = o
		goto i
	}
	return o
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9096
	goto f
h:
	return 0
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[123]))))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto k
}
func Fn13627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, b, p, g, h, i, d, q, r, e, j, k, l, f, s int32
	var n, t, u int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		i = g
		d = h
		goto b
	}
	e = g
	j = 0
	k = 0
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if l != 0 {
		n = l
		goto c
	}
	f = Fn16920(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = f
	if f != 0 {
		n = f
		goto c
	}
	return 0
a:
	return 1
b:
	q = *(*int32)(unsafe.Add(a, uint32(d)+672))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = i
	j = q
	k = r
	goto g
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+216))
	i = o
	d = c
	goto b
f:
	return 0
c:
	if l1 == 0 {
		goto a
	}
	t = Fn16907(m, n, l1, k, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	if t != 0 {
		goto a
	}
	return 0
d:
	return 0
}
func Fn13628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, b, p, g, h, i, d, q, r, e, j, k, l, f, s int32
	var n, t, u int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		i = g
		d = h
		goto b
	}
	e = g
	j = 0
	k = 0
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if l != 0 {
		n = l
		goto c
	}
	f = Fn16920(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = f
	if f != 0 {
		n = f
		goto c
	}
	return 0
a:
	return 1
b:
	q = *(*int32)(unsafe.Add(a, uint32(d)+672))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = i
	j = q
	k = r
	goto g
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+216))
	i = o
	d = c
	goto b
f:
	return 0
c:
	if l1 == 0 {
		goto a
	}
	t = Fn16909(m, n, l1, k, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	if t != 0 {
		goto a
	}
	return 0
d:
	return 0
}
func Fn13630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, b, p, g, h, i, d, q, r, e, j, k, l, f, s int32
	var n, t, u int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		i = g
		d = h
		goto b
	}
	e = g
	j = 0
	k = 0
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if l != 0 {
		n = l
		goto c
	}
	f = Fn16920(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = f
	if f != 0 {
		n = f
		goto c
	}
	return 0
a:
	return 1
b:
	q = *(*int32)(unsafe.Add(a, uint32(d)+672))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = i
	j = q
	k = r
	goto g
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+216))
	i = o
	d = c
	goto b
f:
	return 0
c:
	if l1 == 0 {
		goto a
	}
	t = Fn16907(m, n, l1, k, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	if t != 0 {
		goto a
	}
	return 0
d:
	return 0
}
func Fn13631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, b, p, g, h, i, d, q, r, e, j, k, l, f, s int32
	var n, t, u int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		i = g
		d = h
		goto b
	}
	e = g
	j = 0
	k = 0
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if l != 0 {
		n = l
		goto c
	}
	f = Fn16920(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = f
	if f != 0 {
		n = f
		goto c
	}
	return 0
a:
	return 1
b:
	q = *(*int32)(unsafe.Add(a, uint32(d)+672))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = i
	j = q
	k = r
	goto g
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+216))
	i = o
	d = c
	goto b
f:
	return 0
c:
	if l1 == 0 {
		goto a
	}
	t = Fn16909(m, n, l1, k, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	if t != 0 {
		goto a
	}
	return 0
d:
	return 0
}
func Fn13654(m *base.Module) int32 {
	b := m.M
	var f, g, a, h, i, j, k, l, n int32
	var c, d, e int64
	f = Fn13512(m, 2097152)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	a = Fn15906(m, 808, 8978366, 108)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = 304000000000
	*(*int32)(unsafe.Add(b, uint32(a)+680)) = 1
	i = 255
	*(*uint8)(unsafe.Add(b, uint32(a)+768)) = uint8(i)
	c = Fn16118(m)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+800)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	d = c + 304000000000
	if uint64(d) < uint64(c) {
		goto c
	}
	e = d
d:
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = e
	k = Fn15876(m, 2, a, a+728)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto e
	}
	Fn15908(m, a, 8978366, 125)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 0
a:
	return 0
c:
	e = -1
	goto d
e:
	return a
}
func Fn13693(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, b, c, f, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	switch e&3 - 1 {
	case 0:
		*(*int32)(unsafe.Add(a, uint32(l1))) = 23323624
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		return
	case 1:
		*(*int32)(unsafe.Add(a, uint32(l1))) = 23323626
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		return
	case 2:
		*(*int32)(unsafe.Add(a, uint32(l1))) = 23323624
		*(*int32)(unsafe.Add(a, uint32(l2))) = 2
		return
	default:
		b = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
		if b == 0 {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			f = *(*int32)(unsafe.Add(a, uint32(c)+400))
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			g = *(*int32)(unsafe.Add(a, uint32(c)+396))
			*(*int32)(unsafe.Add(a, uint32(l2))) = g
			return
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		h = *(*int32)(unsafe.Add(a, uint32(l0)+2156))
		*(*int32)(unsafe.Add(a, uint32(l2))) = h
		return
	}
}
func Fn13720(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, i, d, j, k, l, c, n, e, o, p, f, q, r int32
	var s, t int32
	b = Fn15906(m, 8, 8989007, 5000)
	a = m.M
	g = m.ExcPending
	if g != 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if i == 0 {
		goto b
	}
	d = Fn15782(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d == 0 {
		goto c
	}
	return b
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15554(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15565(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15908(m, b, 8989007, 5021)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
c:
	f = 0
	goto d
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	c = Fn15563(m, k, 9130039, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	e = Fn15553(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e == 0 {
		f = c
		goto d
	}
	Fn15565(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return b
}
func Fn13721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, c, f, l, d, n, o, g, p, q, h, r, s, t int32
	var u, v, w, e int32
	var i, x, y int64
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto a
	}
	c = b + 32
	f = 9172866
	l = Fn28022(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8445663
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	x = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = y
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 32
	p = Fn15557(m, o, l1, g, b+g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		goto a
	}
	e = 1
c:
	m.G0 = b + 80
	return e
a:
	h = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == h {
		e = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = Fn15572(m, 9172866)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = Fn15778(m, s, l1, 32, t)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		e = v
		goto c
	}
b:
	return 0
}
func Fn13914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, h, i, b, j, k, l, n, o, p, q, r, s, c, t int32
	var d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2620))
	if f == 0 {
		goto e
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
	b = Fn13848(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if uint32(b) < 2 {
		e = b
		goto c
	}
b:
	k = Fn15949(m, l1, 49, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	n = Fn15938(m, l1, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	p = Fn15939(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
d:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1569, 8734422)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 0
	Fn13998(m, l0, 80, 786691, c, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
e:
	return 2
c:
	return e
a:
	return 0
f:
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2616)) = d
	e = d
	goto c
}
func Fn13959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, h, i, j, d, k, l, n, o, p, q, r, e, s int32
	var f int32
	b = l1
	*(*uint16)(unsafe.Add(a, uint32(l0)+936)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+930)) = uint16(b)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(g)+724)) = b
	c = Fn13454(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = c
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = Fn13740(m, c, l, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= 0 {
		goto c
	}
	f = 1
d:
	return f
a:
	return 0
b:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8979220, 637, 8624591)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 80, 314, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
c:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8979220, 644, 8624591)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn13998(m, l0, 47, 108, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	goto d
}
func Fn13966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, b, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+900))
	if c == 0 {
		goto c
	}
	d = Fn15949(m, l1, 65281, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = Fn15938(m, l1, 2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	h = Fn15938(m, l1, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	k = Fn15951(m, l1, l0+764, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+896))
	o = Fn15951(m, l1, l0+832, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = Fn15939(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = Fn15939(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	return 1
c:
	return 2
b:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1598, 8791884)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 80, 786691, b, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
a:
	return 0
}
func Fn13976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, d, h, e, f, i, j, k, l, n, o, b, p, c int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2228))
	if g == 0 {
		c = 2
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	h = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if h != 64 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+2228)) = 0
	return 2
b:
	return c
c:
	i = Fn15949(m, l1, 22, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
d:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1898, 8693926)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 80, 786691, b, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = b
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if base.I32_popcnt(e) != 1 {
		goto c
	}
	f = base.I32_ctz(e)
	if 23 < uint32(f) {
		goto c
	}
	if int32(1)<<(uint(f)%32)&12846084 == 0 {
		goto c
	}
	goto f
a:
	return 0
g:
	k = Fn15949(m, l1, 0, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = 1
		goto b
	}
	goto d
	goto d
}
func Fn13986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, l, n, c, o, p, q, r, s, t int32
	var b, u, d int32
	var v int64
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2282)))
	if e == 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2283)))
	if g == 1 {
		goto d
	}
e:
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2282)) = uint16(i)
	return 2
c:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2283)) = uint8(f)
	return 2
f:
	j = Fn15949(m, l1, 20, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = Fn15938(m, l1, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	c = 1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2282)))
	o = Fn15949(m, l1, v, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = Fn15939(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = c
		goto g
	}
b:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2404, 8808848)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 80, 786691, b, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = b
g:
	return d
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124])))
	if h != 0 {
		goto f
	}
	goto e
a:
	return 0
}
func Fn14017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, i, e, j, k, c, l, n, o, p, f, q, r, g int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2216))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2220))
	j = Fn15952(m, l1, i, e, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
c:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8976964, 4450, 8632610)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 80, 786691, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = d
d:
	m.G0 = b + 16
	return g
e:
	if c != 0 {
		goto f
	}
g:
	g = 1
	goto d
a:
	return 0
b:
	c = 32 - (e+2)&31
	l = Fn15936(m, l1, c, b+12, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	goto c
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, r, int32(0), c)
	goto g
}
func Fn14026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, e, g, j, k, f, l, b, n, o, p, q, r, s, t int32
	var u, v, d, w, x, h int32
	c = 0
	i = m.G0
	e = i - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(g)+672))
	f = Fn15101(m, j, 9169156, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	b = Fn15082(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		d = c
		goto b
	}
	o = Fn15088(m, b, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= 0 {
		d = c
		goto b
	}
	q = Fn15090(m, b, l0+260, 32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q <= 0 {
		d = c
		goto b
	}
	s = Fn15090(m, b, l0+228, 32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= 0 {
		d = c
		goto b
	}
	u = Fn15092(m, b, l1, e+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = base.B2i32(0 < u)
b:
	Fn15083(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn13574(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = d
d:
	m.G0 = e + 16
	return h
a:
	return 0
c:
	h = c
	goto d
}
func Fn14099(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var p, a, h, c, i, d, e, j, k, q, r int32
	var l, f, n, g, o int64
	p = m.G0
	a = p - 16
	m.G0 = a
	l = base.I64_extend_i32_s(l1)
	if 0 <= l1 {
		h = 8
		f = l
		for {
			c = h - 1
			*(*uint8)(unsafe.Add(b, uint32(c+(a+8)))) = uint8(f)
			n = int64(uint64(f) >> 8)
			if n != 0 {
				h = c
				f = n
				continue
			}
			break
			break
		}
		e = c
		j = 2
	} else {
		i = 8
		g = 0 - l
		for {
			d = i - 1
			*(*uint8)(unsafe.Add(b, uint32(d+(a+8)))) = uint8(g)
			o = int64(uint64(g) >> 8)
			if o != 0 {
				i = d
				g = o
				continue
			}
			break
			break
		}
		e = d
		j = 258
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = j
	k = 8
	q = Fn14148(m, l0, a+k+e, k-e)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	m.G0 = a + 16
	return q
}
func Fn14128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, e, h, i, j, f, k, l, n, c int32
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	d = -1
	if l1 == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 30 < uint32(e) {
		c = d
		goto a
	}
	if int32(1)<<(uint(e)%32)&706998271 != 0 {
		c = d
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	h = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[125]))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn14115(m, b+12, i, j, h|4096, 8192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f < 0 {
		c = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = n
a:
	m.G0 = b + 32
	return c
b:
	return 0
}
func Fn14186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, a, h, f, c, i, d, j, k, l, n, o, e int32
	_ = k
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	if l1 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h != 0 {
		goto b
	}
	f = -1
	c = Fn14187(m, a+12, 0, l2, f, l3)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if 0 < c {
		goto d
	}
e:
	e = c
c:
	m.G0 = a + 16
	return e
b:
	n = Fn14187(m, a+12, l1, l2, -1, l3)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		e = n
		goto c
	}
a:
	return 0
d:
	d = Fn15905(m, c, 8987869, 65)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	k = Fn14187(m, a+12, a+8, l2, -1, l3)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	goto e
}
func Fn14245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, l, g, n, h, i, j, o, p, d, q, e, k, r, s int32
	var t, u, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto g
	}
h:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == h {
		goto c
	}
	j = Fn16151(m, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if j != 0 {
		goto c
	}
	return 0
a:
	return b
e:
	Fn14113(m, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto f
	}
b:
	return 0
g:
	Fn14223(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto h
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != 0 {
		goto i
	}
d:
	b = 1
	goto a
i:
	d = Fn14198(m, 23330376)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	e = 0
	if d == e {
		b = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = Fn14136(m, d, r, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		b = e
		goto a
	}
	goto d
	goto d
}
func Fn14336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, f, c, i, g, d, j, k, l, n, o, p, q, r, s int32
	var e int32
	h = m.G0
	b = h - 528
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = l2
	f = -1
	c = Fn27990(m, b, 512, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c < 0 {
		e = f
		goto b
	}
	if 512 <= uint32(c) {
		goto c
	}
	r = Fn14309(m, l0, b, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
b:
	m.G0 = b + 528
	return e
a:
	return 0
c:
	g = c + 1
	d = Fn15905(m, g, 8976989, 218)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+520))
	l = Fn27990(m, d, g, l1, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn14309(m, l0, d, l)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15908(m, d, 8976989, 224)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = o
	goto b
}
func Fn14426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, e, k, l, n, o, c, h, p, i, q, j, r, f int32
	d = 0
	if l1 < d {
		f = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = int32(uint32(l1) >> 5)
	if g <= b {
		goto c
	}
d:
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = q + b<<2
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = int32(int64(r) | int64(i<<(uint(l1)%32)))
	f = i
a:
	return f
c:
	e = b + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k <= b {
		goto e
	}
	c = g
f:
	if b < c {
		goto b
	}
	h = (e - c) << 2
	if h == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryFill(m, p+c<<2, int32(0), h)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto d
e:
	l = Fn14409(m, l0, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	if l == 0 {
		f = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = o
	goto f
g:
	return 0
}
func Fn14559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, i, e, b, j, k, g, l, f, n, o, p, q, r, s, h int32
	var t, d int32
	_ = q
	c = 0
	i = m.G0
	e = i - 16
	m.G0 = e
	if l3 == c {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = Fn14185(m, j, 0, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g < 0 {
		d = c
		goto a
	}
	f = Fn15905(m, g, 8985472, 143)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = Fn14185(m, o, e+12, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if h == 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h - t
	d = 1
a:
	m.G0 = e + 16
	return d
c:
	d = c
	goto a
b:
	return 0
}
func Fn14646(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, d, e, f, n, g, b, h, i, o, p, q, r, s, t int32
	var j, u, v, k, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	d = l
d:
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == e {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	g = n
f:
	b = -56
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = Fn14647(m, h, i, 1, o, base.B2i32(e < d))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = Fn14647(m, h, i, 2, r, base.B2i32(0 < g))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	j = b + 8
	if j != 0 {
		b = j
		goto g
	}
	return 1
c:
	d = -1
	goto d
e:
	g = -1
	goto f
b:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8976475, 268, 8542258)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 46, 161, k, k)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
a:
	return 0
}
func Fn14647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, h, e, i, j, k, f, g, l, n, o, b int32
	c = 0
	d = Fn16880(m, l3, l0, -1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d < 0 {
		goto d
	}
	e = Fn16881(m, l3, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	if e == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = Fn16528(m, j)
	a = m.M
	f = k
g:
	if l1&l2 == 0 {
		goto h
	}
	if l1&32 == 0 {
		goto e
	}
	g = Fn16880(m, l3, l0, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g < 0 {
		goto e
	}
	n = Fn16881(m, l3, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		b = c
		goto c
	}
e:
	if int32(uint32(l1)>>6)&base.B2i32(f != 1) != 0 {
		goto i
	}
	if f != 0 {
		goto b
	}
	b = c
c:
	return b
b:
	b = 1
	goto c
d:
	if l1&l2 == 0 {
		goto b
	}
	if l1&16 == 0 {
		goto b
	}
	if l4 != 0 {
		b = c
		goto c
	}
	goto b
a:
	return 0
f:
	f = 0
	goto g
h:
	return 0
i:
	return 0
}
func Fn14673(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, e, f, g, d, l, n, o, c, p, q, r, s, t int32
	var h, i, u, v, w, x int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto c
	}
d:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	e = k
f:
	if 0 < e {
		goto g
	}
h:
	Fn16515(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15908(m, v, 8983477, 181)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15908(m, l0, 8983477, 182)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
e:
	e = -1
	goto f
g:
	f = e + 1
i:
	g = f - 2
	d = 0
	if b == d {
		c = d
		goto b
	}
	if g < 0 {
		c = d
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= g {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n+g<<2)))
	c = o
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15908(m, p, 8983477, 176)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn15908(m, r, 8983477, 177)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15908(m, c, 8983477, 178)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 1
	i = f - h
	if uint32(h) < uint32(i) {
		f = i
		goto i
	}
	goto h
a:
	return
}
func Fn14682(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, f, a, g, h, i, j, k, o, l, p, q, c, n, d int32
	e = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if e < 0 {
		d = l1
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	a = l1
	g = e
d:
	h = f + g&255<<1
	i = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	if i&32 != 0 {
		goto e
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	if p&775 == 0 {
		goto f
	}
b:
	c = a + 1
c:
	n = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if 0 <= n {
		a = c
		g = n
		goto d
	}
	d = c
a:
	return d
e:
	j = int32(*(*int8)(unsafe.Add(b, uint32(a)+1)))
	if j < 0 {
		c = a + 2
		goto c
	}
	k = 1
	o = int32(*(*uint16)(unsafe.Add(b, uint32(f+j<<(uint(k)%32)))))
	if o&8 != 0 {
		goto g
	}
	l = a + 2
h:
	c = l
	goto c
g:
	l = a + k
	goto h
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q == 0 {
		d = a
		goto a
	}
	if i&4096 == 0 {
		d = a
		goto a
	}
	goto b
	goto b
}
func Fn14727(m *base.Module) int32 {
	a := m.M
	var b, f, c, g, h, i, d, j, k, e, l, n, o int32
	b = Fn15906(m, 40, 8988570, 17)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	return 0
a:
	return 0
b:
	c = Fn16511(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = 25510228
	e = *(*int32)(unsafe.Add(a, _consts[128]))
	if e == 0 {
		goto g
	}
	l = m.T0[e].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto h
	}
	Fn14728(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9622
	goto e
f:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8988570, 23, 8879918)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 37, 524303, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15908(m, b, 8988570, 24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
g:
	return b
h:
	return b
}
func Fn14789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, fl, fm, b, bZ, S, T, fn, fo, r, s, g, a3, b0, a4, b1 int32
	var B, C, b2, b3, a5, b4, b5, a6, b6, b7, b8, b9, ca, U, fp, cb int32
	var a7, cc, a8, cd, a9, ce, cf, cg, ch, ci, V, cj, fq, W, ck, cl int32
	var ba, bb, X, cm, cn, fr, Y, co, cp, fs, Z, cq, cr, cs, ct, D int32
	var cu, ft, aa, cv, bc, bd, ab, cw, cx, fu, ac, cy, cz, fv, ad, cA int32
	var cB, cC, l, cD, fw, be, fx, c, cE, ae, af, fy, fz, t, u, h int32
	var bf, cF, bg, cG, E, F, cH, cI, bh, cJ, cK, bi, cL, cM, cN, cO int32
	var cP, ag, fA, cQ, bj, cR, bk, cS, bl, cT, cU, cV, cW, cX, ah, cY int32
	var fB, ai, cZ, c0, bm, bn, aj, c1, c2, fC, ak, c3, c4, fD, al, c5 int32
	var c6, c7, c8, G, c9, fE, am, da, bo, bp, an, db, dc, fF, ao, dd int32
	var de, fG, ap, df, dg, dh, n, di, fH, bq, fI, d, dj, aq, ar, fJ int32
	var fK, v, w, i, br, dk, bs, dl, H, I, dm, dn, bt, do, dp, bu int32
	var dq, dr, ds, dt, du, as, fL, dv, bv, dw, bw, dx, bx, dy, dz, dA int32
	var dB, dC, at, dD, fM, au, dE, dF, by, bz, av, dG, dH, fN, aw, dI int32
	var dJ, fO, ax, dK, dL, dM, dN, J, dO, fP, ay, dP, bA, bB, az, dQ int32
	var dR, fQ, aA, dS, dT, fR, aB, dU, dV, dW, o, dX, fS, bC, fT, e int32
	var dY, aC, aD, fU, fV, x, y, j, bD, dZ, bE, d0, K, L, d1, d2 int32
	var bF, d3, d4, bG, d5, d6, d7, d8, d9, aE, fW, ea, bH, eb, bI, ec int32
	var bJ, ed, ee, ef, eg, eh, aF, ei, fX, aG, ej, ek, bK, bL, aH, el int32
	var em, fY, aI, en, eo, fZ, aJ, ep, eq, er, es, N, et, f0, aK, eu int32
	var bM, bN, aL, ev, ew, f1, aM, ex, ey, f2, aN, ez, eA, eB, p, eC int32
	var aO, f3, f4, f, eD, aP, aQ, f5, f6, z, A, k, bO, eE, bP, eF int32
	var O, P, eG, eH, bQ, eI, eJ, bR, eK, eL, eM, eN, eO, aR, f7, eP int32
	var bS, eQ, bT, eR, bU, eS, eT, eU, eV, eW, aS, eX, f8, aT, eY, eZ int32
	var bV, bW, aU, e0, e1, f9, aV, e2, e3, ga, aW, e4, e5, e6, e7, Q int32
	var e8, gb, aX, e9, bX, bY, aY, fa, fb, gc, aZ, fc, fd, gd, a0, fe int32
	var ff, fg, q, fh, fi, R, fj, ge, fk, a1, gf, gg, gh, gi int32
	a2 = 0
	fl = 23369648
	fm = m.G0
	b = fm - 16
	if l0 != 0 {
		goto m
	}
	bZ = a2
n:
	if bZ == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, _consts[129]))
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if fn&4 == 0 {
		goto p
	}
q:
	r = *(*int32)(unsafe.Add(a, _consts[131]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r < s {
		goto r
	}
	g = s
s:
	if g <= 0 {
		V = a2
		goto t
	}
	a3 = T
	b0 = a2
	a4 = S
	b1 = g
u:
	B = *(*int32)(unsafe.Add(a, uint32(a3)))
	C = *(*int32)(unsafe.Add(a, uint32(a4)))
	b2 = B ^ C
	b3 = 31
	a5 = (B - C ^ C | b2 ^ B) >> (uint(b3) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	b4 = -1
	b5 = a5 ^ b4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b5
	a6 = (C ^ (B ^ (C - B) | b2)) >> (uint(b3) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	b6 = a6 ^ b4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6
	b7 = 1
	b8 = b6&(a5|b0&b5) | a6&b7
	b9 = 4
	ca = b1 - b7
	if ca != 0 {
		a3 = a3 + b9
		b0 = b8
		a4 = a4 + b9
		b1 = ca
		goto u
	}
	V = b8
t:
	if r <= s {
		D = V
		goto h
	}
	cj = r - g
	if cj&1 != 0 {
		goto v
	}
	ba = V
	bb = g
w:
	if cj == 1 {
		D = ba
		goto h
	}
	X = T + bb<<2
	cm = r - bb
	cn = ba
x:
	fr = *(*int32)(unsafe.Add(a, uint32(X)))
	if fr != 0 {
		goto y
	}
	Y = -1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	co = -1
	cp = Y ^ co
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cp
	fs = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if fs != 0 {
		goto A
	}
	Z = co
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	cq = Z ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	cr = 1
	cs = cq&cr | Z&(cp&cr|cn&Y)
	ct = cm - 2
	if ct != 0 {
		X = X + 8
		cm = ct
		cn = cs
		goto x
	}
	D = cs
h:
	if s <= r {
		l = D
		goto a
	}
	cu = s - g
	if cu&1 != 0 {
		goto C
	}
	bc = D
	bd = g
D:
	if cu == 1 {
		l = bc
		goto a
	}
	ab = S + bd<<2
	cw = s - bd
	cx = bc
E:
	fu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if fu != 0 {
		goto F
	}
	ac = -1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	cy = -1
	cz = ac ^ cy
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	fv = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if fv != 0 {
		goto H
	}
	ad = cy
I:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	cA = ad ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cA
	cB = cA | ad&(cz|cx&ac)
	cC = cw - 2
	if cC != 0 {
		ab = ab + 8
		cw = cC
		cx = cB
		goto E
	}
	l = cB
a:
	cD = l
J:
	if cD == 0 {
		R = 9625
		goto f
	}
	fw = 23369668
	be = 0
	fx = m.G0
	c = fx - 16
	if l0 != 0 {
		goto K
	}
	cE = be
L:
	if cE == 0 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, _consts[132]))
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if fy&4 == 0 {
		goto N
	}
O:
	t = *(*int32)(unsafe.Add(a, _consts[134]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t < u {
		goto P
	}
	h = u
Q:
	if h <= 0 {
		ah = be
		goto R
	}
	bf = af
	cF = be
	bg = ae
	cG = h
S:
	E = *(*int32)(unsafe.Add(a, uint32(bf)))
	F = *(*int32)(unsafe.Add(a, uint32(bg)))
	cH = E ^ F
	cI = 31
	bh = (E - F ^ F | cH ^ E) >> (uint(cI) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bh
	cJ = -1
	cK = bh ^ cJ
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cK
	bi = (F ^ (E ^ (F - E) | cH)) >> (uint(cI) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi
	cL = bi ^ cJ
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cL
	cM = 1
	cN = cL&(bh|cF&cK) | bi&cM
	cO = 4
	cP = cG - cM
	if cP != 0 {
		bf = bf + cO
		cF = cN
		bg = bg + cO
		cG = cP
		goto S
	}
	ah = cN
R:
	if t <= u {
		G = ah
		goto i
	}
	cY = t - h
	if cY&1 != 0 {
		goto T
	}
	bm = ah
	bn = h
U:
	if cY == 1 {
		G = bm
		goto i
	}
	aj = af + bn<<2
	c1 = t - bn
	c2 = bm
V:
	fC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if fC != 0 {
		goto W
	}
	ak = -1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	c3 = -1
	c4 = ak ^ c3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c4
	fD = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if fD != 0 {
		goto Y
	}
	al = c3
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	c5 = al ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c5
	c6 = 1
	c7 = c5&c6 | al&(c4&c6|c2&ak)
	c8 = c1 - 2
	if c8 != 0 {
		aj = aj + 8
		c1 = c8
		c2 = c7
		goto V
	}
	G = c7
i:
	if u <= t {
		n = G
		goto b
	}
	c9 = u - h
	if c9&1 != 0 {
		goto aa
	}
	bo = G
	bp = h
ab:
	if c9 == 1 {
		n = bo
		goto b
	}
	an = ae + bp<<2
	db = u - bp
	dc = bo
ac:
	fF = *(*int32)(unsafe.Add(a, uint32(an)))
	if fF != 0 {
		goto ad
	}
	ao = -1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	dd = -1
	de = ao ^ dd
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = de
	fG = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if fG != 0 {
		goto af
	}
	ap = dd
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	df = ap ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = df
	dg = df | ap&(de|dc&ao)
	dh = db - 2
	if dh != 0 {
		an = an + 8
		db = dh
		dc = dg
		goto ac
	}
	n = dg
b:
	di = n
ah:
	if di == 0 {
		R = 9626
		goto f
	}
	fH = 23369688
	bq = 0
	fI = m.G0
	d = fI - 16
	if l0 != 0 {
		goto ai
	}
	dj = bq
aj:
	if dj == 0 {
		goto ak
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, _consts[135]))
	fJ = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if fJ&4 == 0 {
		goto al
	}
am:
	v = *(*int32)(unsafe.Add(a, _consts[137]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v < w {
		goto an
	}
	i = w
ao:
	if i <= 0 {
		at = bq
		goto ap
	}
	br = ar
	dk = bq
	bs = aq
	dl = i
aq:
	H = *(*int32)(unsafe.Add(a, uint32(br)))
	I = *(*int32)(unsafe.Add(a, uint32(bs)))
	dm = H ^ I
	dn = 31
	bt = (H - I ^ I | dm ^ H) >> (uint(dn) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bt
	do = -1
	dp = bt ^ do
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dp
	bu = (I ^ (H ^ (I - H) | dm)) >> (uint(dn) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bu
	dq = bu ^ do
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dq
	dr = 1
	ds = dq&(bt|dk&dp) | bu&dr
	dt = 4
	du = dl - dr
	if du != 0 {
		br = br + dt
		dk = ds
		bs = bs + dt
		dl = du
		goto aq
	}
	at = ds
ap:
	if v <= w {
		J = at
		goto j
	}
	dD = v - i
	if dD&1 != 0 {
		goto ar
	}
	by = at
	bz = i
as:
	if dD == 1 {
		J = by
		goto j
	}
	av = ar + bz<<2
	dG = v - bz
	dH = by
at:
	fN = *(*int32)(unsafe.Add(a, uint32(av)))
	if fN != 0 {
		goto au
	}
	aw = -1
av:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	dI = -1
	dJ = aw ^ dI
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dJ
	fO = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if fO != 0 {
		goto aw
	}
	ax = dI
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ax
	dK = ax ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dK
	dL = 1
	dM = dK&dL | ax&(dJ&dL|dH&aw)
	dN = dG - 2
	if dN != 0 {
		av = av + 8
		dG = dN
		dH = dM
		goto at
	}
	J = dM
j:
	if w <= v {
		o = J
		goto c
	}
	dO = w - i
	if dO&1 != 0 {
		goto ay
	}
	bA = J
	bB = i
az:
	if dO == 1 {
		o = bA
		goto c
	}
	az = aq + bB<<2
	dQ = w - bB
	dR = bA
aA:
	fQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if fQ != 0 {
		goto aB
	}
	aA = -1
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	dS = -1
	dT = aA ^ dS
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dT
	fR = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if fR != 0 {
		goto aD
	}
	aB = dS
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB
	dU = aB ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dU
	dV = dU | aB&(dT|dR&aA)
	dW = dQ - 2
	if dW != 0 {
		az = az + 8
		dQ = dW
		dR = dV
		goto aA
	}
	o = dV
c:
	dX = o
aF:
	if dX == 0 {
		R = 9627
		goto f
	}
	fS = 23369708
	bC = 0
	fT = m.G0
	e = fT - 16
	if l0 != 0 {
		goto aG
	}
	dY = bC
aH:
	if dY == 0 {
		goto aI
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, _consts[138]))
	fU = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if fU&4 == 0 {
		goto aJ
	}
aK:
	x = *(*int32)(unsafe.Add(a, _consts[140]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x < y {
		goto aL
	}
	j = y
aM:
	if j <= 0 {
		aF = bC
		goto aN
	}
	bD = aD
	dZ = bC
	bE = aC
	d0 = j
aO:
	K = *(*int32)(unsafe.Add(a, uint32(bD)))
	L = *(*int32)(unsafe.Add(a, uint32(bE)))
	d1 = K ^ L
	d2 = 31
	bF = (K - L ^ L | d1 ^ K) >> (uint(d2) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bF
	d3 = -1
	d4 = bF ^ d3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d4
	bG = (L ^ (K ^ (L - K) | d1)) >> (uint(d2) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bG
	d5 = bG ^ d3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d5
	d6 = 1
	d7 = d5&(bF|dZ&d4) | bG&d6
	d8 = 4
	d9 = d0 - d6
	if d9 != 0 {
		bD = bD + d8
		dZ = d7
		bE = bE + d8
		d0 = d9
		goto aO
	}
	aF = d7
aN:
	if x <= y {
		N = aF
		goto k
	}
	ei = x - j
	if ei&1 != 0 {
		goto aP
	}
	bK = aF
	bL = j
aQ:
	if ei == 1 {
		N = bK
		goto k
	}
	aH = aD + bL<<2
	el = x - bL
	em = bK
aR:
	fY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if fY != 0 {
		goto aS
	}
	aI = -1
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aI
	en = -1
	eo = aI ^ en
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = eo
	fZ = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if fZ != 0 {
		goto aU
	}
	aJ = en
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aJ
	ep = aJ ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ep
	eq = 1
	er = ep&eq | aJ&(eo&eq|em&aI)
	es = el - 2
	if es != 0 {
		aH = aH + 8
		el = es
		em = er
		goto aR
	}
	N = er
k:
	if y <= x {
		p = N
		goto d
	}
	et = y - j
	if et&1 != 0 {
		goto aW
	}
	bM = N
	bN = j
aX:
	if et == 1 {
		p = bM
		goto d
	}
	aL = aC + bN<<2
	ev = y - bN
	ew = bM
aY:
	f1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if f1 != 0 {
		goto aZ
	}
	aM = -1
a0:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aM
	ex = -1
	ey = aM ^ ex
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ey
	f2 = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if f2 != 0 {
		goto a1
	}
	aN = ex
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aN
	ez = aN ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ez
	eA = ez | aN&(ey|ew&aM)
	eB = ev - 2
	if eB != 0 {
		aL = aL + 8
		ev = eB
		ew = eA
		goto aY
	}
	p = eA
d:
	eC = p
a3:
	if eC == 0 {
		R = 9628
		goto f
	}
	aO = 0
	f3 = 23369728
	f4 = m.G0
	f = f4 - 16
	if l0 != 0 {
		goto a4
	}
	eD = aO
a5:
	if eD == 0 {
		goto a6
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, _consts[141]))
	f5 = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	if f5&4 == 0 {
		goto a7
	}
a8:
	z = *(*int32)(unsafe.Add(a, _consts[143]))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z < A {
		goto a9
	}
	k = A
ba:
	if k <= 0 {
		aS = aO
		goto bb
	}
	bO = aQ
	eE = aO
	bP = aP
	eF = k
bc:
	O = *(*int32)(unsafe.Add(a, uint32(bO)))
	P = *(*int32)(unsafe.Add(a, uint32(bP)))
	eG = O ^ P
	eH = 31
	bQ = (O - P ^ P | eG ^ O) >> (uint(eH) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bQ
	eI = -1
	eJ = bQ ^ eI
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eJ
	bR = (P ^ (O ^ (P - O) | eG)) >> (uint(eH) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bR
	eK = bR ^ eI
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eK
	eL = 1
	eM = eK&(bQ|eE&eJ) | bR&eL
	eN = 4
	eO = eF - eL
	if eO != 0 {
		bO = bO + eN
		eE = eM
		bP = bP + eN
		eF = eO
		goto bc
	}
	aS = eM
bb:
	if z <= A {
		Q = aS
		goto l
	}
	eX = z - k
	if eX&1 != 0 {
		goto bd
	}
	bV = aS
	bW = k
be:
	if eX == 1 {
		Q = bV
		goto l
	}
	aU = aQ + bW<<2
	e0 = z - bW
	e1 = bV
bf:
	f9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if f9 != 0 {
		goto bg
	}
	aV = -1
bh:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aV
	e2 = -1
	e3 = aV ^ e2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e3
	ga = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if ga != 0 {
		goto bi
	}
	aW = e2
bj:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aW
	e4 = aW ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e4
	e5 = 1
	e6 = e4&e5 | aW&(e3&e5|e1&aV)
	e7 = e0 - 2
	if e7 != 0 {
		aU = aU + 8
		e0 = e7
		e1 = e6
		goto bf
	}
	Q = e6
l:
	if A <= z {
		q = Q
		goto e
	}
	e8 = A - k
	if e8&1 != 0 {
		goto bk
	}
	bX = Q
	bY = k
bl:
	if e8 == 1 {
		q = bX
		goto e
	}
	aY = aP + bY<<2
	fa = A - bY
	fb = bX
bm:
	gc = *(*int32)(unsafe.Add(a, uint32(aY)))
	if gc != 0 {
		goto bn
	}
	aZ = -1
bo:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aZ
	fc = -1
	fd = aZ ^ fc
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fd
	gd = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if gd != 0 {
		goto bp
	}
	a0 = fc
bq:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a0
	fe = a0 ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fe
	ff = fe | a0&(fd|fb&aZ)
	fg = fa - 2
	if fg != 0 {
		aY = aY + 8
		fa = fg
		fb = ff
		goto bm
	}
	q = ff
e:
	fh = q
br:
	if fh != 0 {
		goto bs
	}
	fi = 9629
bt:
	R = fi
f:
	if R != 0 {
		goto bu
	}
	fj = 23372228
bv:
	if l3 == 0 {
		goto bw
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	fk = ge
bx:
	a1 = Fn14852(m, fk, 0, fj)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto g
	}
	if a1 != 0 {
		goto by
	}
bz:
	return 0
m:
	bZ = fl
	goto n
o:
	cD = base.B2i32(l0 == 0) - 0
	goto J
bA:
	U = *(*int32)(unsafe.Add(a, _consts[131]))
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cb = U - fp
	if cb != 0 {
		l = cb
		goto a
	}
	a7 = 0
	if U <= a7 {
		l = a7
		goto a
	}
	cc = U<<2 - 4
	a8 = cc + S
	cd = U + 1
	a9 = T + cc
bB:
	ce = *(*int32)(unsafe.Add(a, uint32(a9)))
	cf = *(*int32)(unsafe.Add(a, uint32(a8)))
	if ce == cf {
		goto bC
	}
	if uint32(cf) < uint32(ce) {
		goto bD
	}
	ci = -1
bE:
	l = ci
	goto a
p:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fo&4 == 0 {
		goto bA
	}
	goto q
r:
	g = r
	goto s
bC:
	cg = 4
	ch = cd - 1
	if 2 <= ch {
		a8 = a8 - cg
		cd = ch
		a9 = a9 - cg
		goto bB
	}
	l = a7
	goto a
bD:
	ci = 1
	goto bE
v:
	fq = *(*int32)(unsafe.Add(a, uint32(T+g<<2)))
	if fq != 0 {
		goto bF
	}
	W = -1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	ck = W ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ck
	cl = 1
	ba = ck&cl | W&V
	bb = g + cl
	goto w
bF:
	W = 0
	goto bG
y:
	Y = 0
	goto z
A:
	Z = 0
	goto B
C:
	ft = *(*int32)(unsafe.Add(a, uint32(S+g<<2)))
	if ft != 0 {
		goto bH
	}
	aa = -1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	cv = aa ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cv
	bc = cv | aa&D
	bd = g + 1
	goto D
bH:
	aa = 0
	goto bI
F:
	ac = 0
	goto G
H:
	ad = 0
	goto I
K:
	cE = fw
	goto L
M:
	di = base.B2i32(l0 == 0) - 0
	goto ah
bJ:
	ag = *(*int32)(unsafe.Add(a, _consts[134]))
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cQ = ag - fA
	if cQ != 0 {
		n = cQ
		goto b
	}
	bj = 0
	if ag <= bj {
		n = bj
		goto b
	}
	cR = ag<<2 - 4
	bk = cR + ae
	cS = ag + 1
	bl = af + cR
bK:
	cT = *(*int32)(unsafe.Add(a, uint32(bl)))
	cU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cT == cU {
		goto bL
	}
	if uint32(cU) < uint32(cT) {
		goto bM
	}
	cX = -1
bN:
	n = cX
	goto b
N:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fz&4 == 0 {
		goto bJ
	}
	goto O
P:
	h = t
	goto Q
bL:
	cV = 4
	cW = cS - 1
	if 2 <= cW {
		bk = bk - cV
		cS = cW
		bl = bl - cV
		goto bK
	}
	n = bj
	goto b
bM:
	cX = 1
	goto bN
T:
	fB = *(*int32)(unsafe.Add(a, uint32(af+h<<2)))
	if fB != 0 {
		goto bO
	}
	ai = -1
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	cZ = ai ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cZ
	c0 = 1
	bm = cZ&c0 | ai&ah
	bn = h + c0
	goto U
bO:
	ai = 0
	goto bP
W:
	ak = 0
	goto X
Y:
	al = 0
	goto Z
aa:
	fE = *(*int32)(unsafe.Add(a, uint32(ae+h<<2)))
	if fE != 0 {
		goto bQ
	}
	am = -1
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	da = am ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = da
	bo = da | am&G
	bp = h + 1
	goto ab
bQ:
	am = 0
	goto bR
ad:
	ao = 0
	goto ae
af:
	ap = 0
	goto ag
ai:
	dj = fH
	goto aj
ak:
	dX = base.B2i32(l0 == 0) - 0
	goto aF
bS:
	as = *(*int32)(unsafe.Add(a, _consts[137]))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dv = as - fL
	if dv != 0 {
		o = dv
		goto c
	}
	bv = 0
	if as <= bv {
		o = bv
		goto c
	}
	dw = as<<2 - 4
	bw = dw + aq
	dx = as + 1
	bx = ar + dw
bT:
	dy = *(*int32)(unsafe.Add(a, uint32(bx)))
	dz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if dy == dz {
		goto bU
	}
	if uint32(dz) < uint32(dy) {
		goto bV
	}
	dC = -1
bW:
	o = dC
	goto c
al:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fK&4 == 0 {
		goto bS
	}
	goto am
an:
	i = v
	goto ao
bU:
	dA = 4
	dB = dx - 1
	if 2 <= dB {
		bw = bw - dA
		dx = dB
		bx = bx - dA
		goto bT
	}
	o = bv
	goto c
bV:
	dC = 1
	goto bW
ar:
	fM = *(*int32)(unsafe.Add(a, uint32(ar+i<<2)))
	if fM != 0 {
		goto bX
	}
	au = -1
bY:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = au
	dE = au ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dE
	dF = 1
	by = dE&dF | au&at
	bz = i + dF
	goto as
bX:
	au = 0
	goto bY
au:
	aw = 0
	goto av
aw:
	ax = 0
	goto ax
ay:
	fP = *(*int32)(unsafe.Add(a, uint32(aq+i<<2)))
	if fP != 0 {
		goto bZ
	}
	ay = -1
b0:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	dP = ay ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dP
	bA = dP | ay&J
	bB = i + 1
	goto az
bZ:
	ay = 0
	goto b0
aB:
	aA = 0
	goto aC
aD:
	aB = 0
	goto aE
aG:
	dY = fS
	goto aH
aI:
	eC = base.B2i32(l0 == 0) - 0
	goto a3
b1:
	aE = *(*int32)(unsafe.Add(a, _consts[140]))
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ea = aE - fW
	if ea != 0 {
		p = ea
		goto d
	}
	bH = 0
	if aE <= bH {
		p = bH
		goto d
	}
	eb = aE<<2 - 4
	bI = eb + aC
	ec = aE + 1
	bJ = aD + eb
b2:
	ed = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ee = *(*int32)(unsafe.Add(a, uint32(bI)))
	if ed == ee {
		goto b3
	}
	if uint32(ee) < uint32(ed) {
		goto b4
	}
	eh = -1
b5:
	p = eh
	goto d
aJ:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fV&4 == 0 {
		goto b1
	}
	goto aK
aL:
	j = x
	goto aM
b3:
	ef = 4
	eg = ec - 1
	if 2 <= eg {
		bI = bI - ef
		ec = eg
		bJ = bJ - ef
		goto b2
	}
	p = bH
	goto d
b4:
	eh = 1
	goto b5
aP:
	fX = *(*int32)(unsafe.Add(a, uint32(aD+j<<2)))
	if fX != 0 {
		goto b6
	}
	aG = -1
b7:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aG
	ej = aG ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ej
	ek = 1
	bK = ej&ek | aG&aF
	bL = j + ek
	goto aQ
b6:
	aG = 0
	goto b7
aS:
	aI = 0
	goto aT
aU:
	aJ = 0
	goto aV
aW:
	f0 = *(*int32)(unsafe.Add(a, uint32(aC+j<<2)))
	if f0 != 0 {
		goto b8
	}
	aK = -1
b9:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aK
	eu = aK ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = eu
	bM = eu | aK&N
	bN = j + 1
	goto aX
b8:
	aK = 0
	goto b9
aZ:
	aM = 0
	goto a0
a1:
	aN = 0
	goto a2
a4:
	eD = f3
	goto a5
a6:
	fh = base.B2i32(l0 == 0) - 0
	goto br
ca:
	aR = *(*int32)(unsafe.Add(a, _consts[143]))
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eP = aR - f7
	if eP != 0 {
		q = eP
		goto e
	}
	bS = 0
	if aR <= bS {
		q = bS
		goto e
	}
	eQ = aR<<2 - 4
	bT = eQ + aP
	eR = aR + 1
	bU = aQ + eQ
cb:
	eS = *(*int32)(unsafe.Add(a, uint32(bU)))
	eT = *(*int32)(unsafe.Add(a, uint32(bT)))
	if eS == eT {
		goto cc
	}
	if uint32(eT) < uint32(eS) {
		goto cd
	}
	eW = -1
ce:
	q = eW
	goto e
a7:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if f6&4 == 0 {
		goto ca
	}
	goto a8
a9:
	k = z
	goto ba
cc:
	eU = 4
	eV = eR - 1
	if 2 <= eV {
		bT = bT - eU
		eR = eV
		bU = bU - eU
		goto cb
	}
	q = bS
	goto e
cd:
	eW = 1
	goto ce
bd:
	f8 = *(*int32)(unsafe.Add(a, uint32(aQ+k<<2)))
	if f8 != 0 {
		goto cf
	}
	aT = -1
cg:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aT
	eY = aT ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eY
	eZ = 1
	bV = eY&eZ | aT&aS
	bW = k + eZ
	goto be
cf:
	aT = 0
	goto cg
bg:
	aV = 0
	goto bh
bi:
	aW = 0
	goto bj
bk:
	gb = *(*int32)(unsafe.Add(a, uint32(aP+k<<2)))
	if gb != 0 {
		goto ch
	}
	aX = -1
ci:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aX
	e9 = aX ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e9
	bX = e9 | aX&Q
	bY = k + 1
	goto bl
ch:
	aX = 0
	goto ci
bn:
	aZ = 0
	goto bo
bp:
	a0 = 0
	goto bq
bs:
	fi = aO
	goto bt
bu:
	fj = 23372456
	goto bv
bw:
	fk = 0
	goto bx
g:
	return 0
by:
	gg = Fn14866(m, a1, l0, l1, l2, l3)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto g
	}
	if gg != 0 {
		goto cj
	}
	Fn14853(m, a1)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto g
	}
	goto bz
cj:
	return a1
}
func Fn14832(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, i, j, k, d, l, n, e, o, p, f, q, r, s int32
	var b, t int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto e
	}
b:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8974425, 397, 8407045)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 16, 786690, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
c:
	t = m.G0
	m.G0 = t + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if e == 0 {
		goto f
	}
	r = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = r
		goto c
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8974425, 402, 8407045)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 16, 786689, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = 0
	goto c
}
func Fn14858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, i, d, j, k, e, f, l, n, g, o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == b {
		goto d
	}
e:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8988868, 806, 8400671)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 16, 101, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
c:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8988868, 799, 8400671)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 16, 786689, d, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
b:
	if l0 == l1 {
		goto f
	}
	p = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return p
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto b
	}
	if e == f {
		goto b
	}
	goto e
f:
	return 1
}
func Fn14884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, i, j, k, c, l, n, o int32
	if l0 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 407 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if i == 0 {
		goto d
	}
a:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	Fn15027(m, 8988868, 1403, 8534481)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = 0
	Fn15028(m, 16, 786689, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	return 0
c:
	return 0
d:
	if l1 != 0 {
		goto e
	}
f:
	if l2 != 0 {
		goto g
	}
h:
	if l3 != 0 {
		goto i
	}
j:
	return 1
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	goto j
}
func Fn15140(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, b, i, g, j, e, k, l, n, o, h int32
	var c int64
	f = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = i&-257 | 256
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == f {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if j != 0 {
		goto a
	}
	h = 1
b:
	m.G0 = b - -64
	return h
a:
	e = d + -48
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d + -52
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = 8765137
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	n = Fn15490(m, k, l, d+-48)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		h = base.B2i32(n != 0)
		goto b
	}
	return 0
}
func Fn15243(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, c, d, e, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_ = h
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if e == 0 {
		goto c
	}
	h = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	Fn15879(m, 6, l0, l0+88)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	Fn16110(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15757(m, l0+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn14404(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn14404(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15908(m, l0, 8988757, 138)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = m.G0
	m.G0 = t + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn15322(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, c, d, e, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_ = h
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if e == 0 {
		goto c
	}
	h = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	Fn15879(m, 7, l0, l0+84)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn16110(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15757(m, l0+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn14404(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn14404(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15908(m, l0, 8988929, 211)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = m.G0
	m.G0 = t + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn15438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, g, c, h, i, j int32
	b = Fn15906(m, 84, 8974365, 23)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	f = e&254 | l2&1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(f)
	if uint32(l1) <= 3 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	if l3 == 0 {
		goto e
	}
	c = Fn15919(m, l3, 8974365, 50)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c != 0 {
		goto f
	}
	Fn15908(m, 0, 8974365, 57)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15908(m, b, 8974365, 60)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
b:
	return 0
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[144]))))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	goto d
e:
	return b
f:
	return b
}
func Fn15512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, d, j, e, k, l, f, n, o, p, q, r, c int32
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	if l3 == 0 {
		c = b
		goto b
	}
	if l4 == 0 {
		c = b
		goto b
	}
	if l1|l2 == 0 {
		c = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 8192 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)+36))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l1, l2, l3, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
b:
	return c
c:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8981750, 273, 8790642)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 6, 151, d, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return -1
	}
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8981750, 278, 8790642)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 150, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return -2
}
func Fn15513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, c, k, l, n, e, o, f, p, q, r, g, s, h, t int32
	var u, v, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b != 0 {
		f = b
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn15533(m, j, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	if c != 0 {
		f = c
		goto b
	}
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8988284, 37, 8447928)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 6, 524294, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = Fn15539(m, q, f, r, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = base.B2i32(g != 0)
	if b != 0 {
		d = h
		goto c
	}
	if g != 0 {
		d = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn15534(m, t, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	d = i
c:
	return d
a:
	return 0
d:
	return 1
}
func Fn15599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, z, A, B, c, b, e, k, l, n, C, o, p, q, r, s int32
	var f, t, u, v, w, D, x, g, h, E, F, d, G, H, y, I int32
	var J, K, L, i int32
	j = Fn15591(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j <= 0 {
		i = j
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if A != 2 {
		i = 0
		goto b
	}
	if l0 == 4 {
		goto e
	}
f:
	K = Fn15590(m, l0, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = K
b:
	return i
a:
	return 0
e:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	c = B
c:
	b = c + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	k = e & 255
	if k == 32 {
		c = b
		goto c
	}
	if 4294967290 < uint32(e-14) {
		c = b
		goto c
	}
	l = 1
	switch k - 43 {
	case 0:
		n = l
		goto d
	default:
	case 2:
		goto g
	}
	o = b - 1
	p = e
	q = l
h:
	r = 0
	s = p - 48
	if uint32(s) <= 9 {
		goto i
	}
	g = r
j:
	if q != 0 {
		goto k
	}
	h = g
l:
	if uint32(h) <= 3 {
		goto m
	}
	d = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = d
	if d == 0 {
		goto o
	}
	J = Fn28022(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = J
	goto f
d:
	C = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	o = b
	p = C
	q = n
	goto h
g:
	n = 0
	goto d
i:
	f = o + 1
	t = s
	u = r
p:
	v = 10
	w = u*v - t
	D = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	x = D - 48
	if uint32(x) < uint32(v) {
		f = f + 1
		t = x
		u = w
		goto p
	}
	g = w
	goto j
k:
	h = 0 - g
	goto l
m:
	E = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[145])))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	d = F
	goto n
o:
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8986034, 1081, 8809099)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 6, 222, y, y)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
}
func Fn15634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, d, E, F, j, k, l, e int32
	var n, G, o, f, g, h, H, p, I, J, q, r, s, t, u, i int32
	var v, K, L, N, O, c int32
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = Fn15676(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 6 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = Fn15586(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+72))
	j = Fn16528(m, F)
	a = m.M
	k = 0
	if k < j {
		goto e
	}
	l = k
f:
	if 2 <= uint32(l) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = Fn15676(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 912 {
		c = 0
		goto b
	}
	goto d
i:
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == i {
		c = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 2 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	N = Fn15590(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
e:
	l = j
	goto f
g:
	e = b + 48
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	o = Fn16528(m, G)
	a = m.M
	if o <= n {
		goto j
	}
	if e|b != 0 {
		goto k
	}
	t = 1
l:
	u = t
m:
	if u != 0 {
		goto i
	}
	goto h
j:
	u = 0
	goto m
k:
	f = n
	g = e
	h = b
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+72))
	p = Fn16529(m, H, f)
	a = m.M
	if e != 0 {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	q = 4
	r = 1
	s = f + r
	if o != s {
		f = s
		g = g + q
		h = h + q
		goto n
	}
	t = r
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	goto r
}
func Fn15635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, d, E, F, j, k, l, e int32
	var n, G, o, f, g, h, H, p, I, J, q, r, s, t, u, i int32
	var v, K, L, N, O, c int32
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = Fn15676(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 6 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = Fn15586(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+72))
	j = Fn16528(m, F)
	a = m.M
	k = 0
	if k < j {
		goto e
	}
	l = k
f:
	if 3 <= uint32(l) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = Fn15676(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 912 {
		c = 0
		goto b
	}
	goto d
i:
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == i {
		c = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 2 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	N = Fn15590(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
e:
	l = j
	goto f
g:
	e = b + 48
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	o = Fn16528(m, G)
	a = m.M
	if o <= n {
		goto j
	}
	if e|b != 0 {
		goto k
	}
	t = 1
l:
	u = t
m:
	if u != 0 {
		goto i
	}
	goto h
j:
	u = 0
	goto m
k:
	f = n
	g = e
	h = b
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+72))
	p = Fn16529(m, H, f)
	a = m.M
	if e != 0 {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	q = 4
	r = 1
	s = f + r
	if o != s {
		f = s
		g = g + q
		h = h + q
		goto n
	}
	t = r
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	goto r
}
func Fn15636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, d, E, F, j, k, l, e int32
	var n, G, o, f, g, h, H, p, I, J, q, r, s, t, u, i int32
	var v, K, L, N, O, c int32
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = Fn15676(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 6 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = Fn15586(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+72))
	j = Fn16528(m, F)
	a = m.M
	k = 0
	if k < j {
		goto e
	}
	l = k
f:
	if 4 <= uint32(l) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = Fn15676(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 912 {
		c = 0
		goto b
	}
	goto d
i:
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == i {
		c = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 2 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	N = Fn15590(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
e:
	l = j
	goto f
g:
	e = b + 48
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	o = Fn16528(m, G)
	a = m.M
	if o <= n {
		goto j
	}
	if e|b != 0 {
		goto k
	}
	t = 1
l:
	u = t
m:
	if u != 0 {
		goto i
	}
	goto h
j:
	u = 0
	goto m
k:
	f = n
	g = e
	h = b
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+72))
	p = Fn16529(m, H, f)
	a = m.M
	if e != 0 {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	q = 4
	r = 1
	s = f + r
	if o != s {
		f = s
		g = g + q
		h = h + q
		goto n
	}
	t = r
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	goto r
}
func Fn15637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, d, E, F, j, k, l, e int32
	var n, G, o, f, g, h, H, p, I, J, q, r, s, t, u, i int32
	var v, K, L, N, O, c int32
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = Fn15676(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 6 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = Fn15586(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+72))
	j = Fn16528(m, F)
	a = m.M
	k = 0
	if k < j {
		goto e
	}
	l = k
f:
	if 5 <= uint32(l) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = Fn15676(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 912 {
		c = 0
		goto b
	}
	goto d
i:
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == i {
		c = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 2 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	N = Fn15590(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
e:
	l = j
	goto f
g:
	e = b + 48
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	o = Fn16528(m, G)
	a = m.M
	if o <= n {
		goto j
	}
	if e|b != 0 {
		goto k
	}
	t = 1
l:
	u = t
m:
	if u != 0 {
		goto i
	}
	goto h
j:
	u = 0
	goto m
k:
	f = n
	g = e
	h = b
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+72))
	p = Fn16529(m, H, f)
	a = m.M
	if e != 0 {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	q = 4
	r = 1
	s = f + r
	if o != s {
		f = s
		g = g + q
		h = h + q
		goto n
	}
	t = r
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	goto r
}
func Fn15638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, d, E, F, j, k, l, e int32
	var n, G, o, f, g, h, H, p, I, J, q, r, s, t, u, i int32
	var v, K, L, N, O, c int32
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = Fn15676(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 6 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = Fn15586(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+72))
	j = Fn16528(m, F)
	a = m.M
	k = 0
	if k < j {
		goto e
	}
	l = k
f:
	if 6 <= uint32(l) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = Fn15676(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 912 {
		c = 0
		goto b
	}
	goto d
i:
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == i {
		c = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 2 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	N = Fn15590(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
e:
	l = j
	goto f
g:
	e = b + 48
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	o = Fn16528(m, G)
	a = m.M
	if o <= n {
		goto j
	}
	if e|b != 0 {
		goto k
	}
	t = 1
l:
	u = t
m:
	if u != 0 {
		goto i
	}
	goto h
j:
	u = 0
	goto m
k:
	f = n
	g = e
	h = b
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+72))
	p = Fn16529(m, H, f)
	a = m.M
	if e != 0 {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	q = 4
	r = 1
	s = f + r
	if o != s {
		f = s
		g = g + q
		h = h + q
		goto n
	}
	t = r
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	goto r
}
func Fn15639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, d, E, F, j, k, l, e int32
	var n, G, o, f, g, h, H, p, I, J, q, r, s, t, u, i int32
	var v, K, L, N, O, c int32
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = Fn15676(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 6 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = Fn15586(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+72))
	j = Fn16528(m, F)
	a = m.M
	k = 0
	if k < j {
		goto e
	}
	l = k
f:
	if 7 <= uint32(l) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = Fn15676(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 912 {
		c = 0
		goto b
	}
	goto d
i:
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == i {
		c = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 2 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	N = Fn15590(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
e:
	l = j
	goto f
g:
	e = b + 48
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	o = Fn16528(m, G)
	a = m.M
	if o <= n {
		goto j
	}
	if e|b != 0 {
		goto k
	}
	t = 1
l:
	u = t
m:
	if u != 0 {
		goto i
	}
	goto h
j:
	u = 0
	goto m
k:
	f = n
	g = e
	h = b
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+72))
	p = Fn16529(m, H, f)
	a = m.M
	if e != 0 {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	q = 4
	r = 1
	s = f + r
	if o != s {
		f = s
		g = g + q
		h = h + q
		goto n
	}
	t = r
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	goto r
}
func Fn15640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, d, E, F, j, k, l, e int32
	var n, G, o, f, g, h, H, p, I, J, q, r, s, t, u, i int32
	var v, K, L, N, O, c int32
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = Fn15676(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 6 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = Fn15586(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+72))
	j = Fn16528(m, F)
	a = m.M
	k = 0
	if k < j {
		goto e
	}
	l = k
f:
	if 8 <= uint32(l) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = Fn15676(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 912 {
		c = 0
		goto b
	}
	goto d
i:
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == i {
		c = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 2 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	N = Fn15590(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
e:
	l = j
	goto f
g:
	e = b + 48
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	o = Fn16528(m, G)
	a = m.M
	if o <= n {
		goto j
	}
	if e|b != 0 {
		goto k
	}
	t = 1
l:
	u = t
m:
	if u != 0 {
		goto i
	}
	goto h
j:
	u = 0
	goto m
k:
	f = n
	g = e
	h = b
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+72))
	p = Fn16529(m, H, f)
	a = m.M
	if e != 0 {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	q = 4
	r = 1
	s = f + r
	if o != s {
		f = s
		g = g + q
		h = h + q
		goto n
	}
	t = r
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	goto r
}
func Fn15643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, d, E, F, j, k, l, e int32
	var n, G, o, f, g, h, H, p, I, J, q, r, s, t, u, i int32
	var v, K, L, N, O, c int32
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = Fn15676(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 6 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = Fn15586(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+72))
	j = Fn16528(m, F)
	a = m.M
	k = 0
	if k < j {
		goto e
	}
	l = k
f:
	if 2 <= uint32(l) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = Fn15676(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 912 {
		c = 0
		goto b
	}
	goto d
i:
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == i {
		c = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 2 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	N = Fn15590(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
e:
	l = j
	goto f
g:
	e = b + 48
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	o = Fn16528(m, G)
	a = m.M
	if o <= n {
		goto j
	}
	if e|b != 0 {
		goto k
	}
	t = 1
l:
	u = t
m:
	if u != 0 {
		goto i
	}
	goto h
j:
	u = 0
	goto m
k:
	f = n
	g = e
	h = b
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+72))
	p = Fn16529(m, H, f)
	a = m.M
	if e != 0 {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	q = 4
	r = 1
	s = f + r
	if o != s {
		f = s
		g = g + q
		h = h + q
		goto n
	}
	t = r
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	goto r
}
func Fn15644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, d, E, F, j, k, l, e int32
	var n, G, o, f, g, h, H, p, I, J, q, r, s, t, u, i int32
	var v, K, L, N, O, c int32
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = Fn15676(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 6 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = Fn15586(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+72))
	j = Fn16528(m, F)
	a = m.M
	k = 0
	if k < j {
		goto e
	}
	l = k
f:
	if 3 <= uint32(l) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = Fn15676(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 912 {
		c = 0
		goto b
	}
	goto d
i:
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == i {
		c = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 2 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	N = Fn15590(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
e:
	l = j
	goto f
g:
	e = b + 48
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	o = Fn16528(m, G)
	a = m.M
	if o <= n {
		goto j
	}
	if e|b != 0 {
		goto k
	}
	t = 1
l:
	u = t
m:
	if u != 0 {
		goto i
	}
	goto h
j:
	u = 0
	goto m
k:
	f = n
	g = e
	h = b
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+72))
	p = Fn16529(m, H, f)
	a = m.M
	if e != 0 {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	q = 4
	r = 1
	s = f + r
	if o != s {
		f = s
		g = g + q
		h = h + q
		goto n
	}
	t = r
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	goto r
}
func Fn15645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, d, E, F, j, k, l, e int32
	var n, G, o, f, g, h, H, p, I, J, q, r, s, t, u, i int32
	var v, K, L, N, O, c int32
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = Fn15676(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 6 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = Fn15586(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+72))
	j = Fn16528(m, F)
	a = m.M
	k = 0
	if k < j {
		goto e
	}
	l = k
f:
	if 4 <= uint32(l) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = Fn15676(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 912 {
		c = 0
		goto b
	}
	goto d
i:
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == i {
		c = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 2 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	N = Fn15590(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
e:
	l = j
	goto f
g:
	e = b + 48
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	o = Fn16528(m, G)
	a = m.M
	if o <= n {
		goto j
	}
	if e|b != 0 {
		goto k
	}
	t = 1
l:
	u = t
m:
	if u != 0 {
		goto i
	}
	goto h
j:
	u = 0
	goto m
k:
	f = n
	g = e
	h = b
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+72))
	p = Fn16529(m, H, f)
	a = m.M
	if e != 0 {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	q = 4
	r = 1
	s = f + r
	if o != s {
		f = s
		g = g + q
		h = h + q
		goto n
	}
	t = r
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	goto r
}
func Fn15646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, d, E, F, j, k, l, e int32
	var n, G, o, f, g, h, H, p, I, J, q, r, s, t, u, i int32
	var v, K, L, N, O, c int32
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = Fn15676(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 6 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = Fn15586(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+72))
	j = Fn16528(m, F)
	a = m.M
	k = 0
	if k < j {
		goto e
	}
	l = k
f:
	if 5 <= uint32(l) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = Fn15676(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 912 {
		c = 0
		goto b
	}
	goto d
i:
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v == i {
		c = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 2 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	N = Fn15590(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
e:
	l = j
	goto f
g:
	e = b + 48
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	o = Fn16528(m, G)
	a = m.M
	if o <= n {
		goto j
	}
	if e|b != 0 {
		goto k
	}
	t = 1
l:
	u = t
m:
	if u != 0 {
		goto i
	}
	goto h
j:
	u = 0
	goto m
k:
	f = n
	g = e
	h = b
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+72))
	p = Fn16529(m, H, f)
	a = m.M
	if e != 0 {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	q = 4
	r = 1
	s = f + r
	if o != s {
		f = s
		g = g + q
		h = h + q
		goto n
	}
	t = r
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	goto r
}
func Fn15647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, d, E, F, j, k, l, e int32
	var n, G, o, f, g, h, H, p, I, J, q, r, s, t, u, i int32
	var v, K, L, N, O, c int32
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = Fn15676(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 6 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = Fn15586(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+72))
	j = Fn16528(m, F)
	a = m.M
	k = 0
	if k < j {
		goto e
	}
	l = k
f:
	if 6 <= uint32(l) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = Fn15676(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 912 {
		c = 0
		goto b
	}
	goto d
i:
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if v == i {
		c = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 2 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	N = Fn15590(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
e:
	l = j
	goto f
g:
	e = b + 48
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	o = Fn16528(m, G)
	a = m.M
	if o <= n {
		goto j
	}
	if e|b != 0 {
		goto k
	}
	t = 1
l:
	u = t
m:
	if u != 0 {
		goto i
	}
	goto h
j:
	u = 0
	goto m
k:
	f = n
	g = e
	h = b
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+72))
	p = Fn16529(m, H, f)
	a = m.M
	if e != 0 {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	q = 4
	r = 1
	s = f + r
	if o != s {
		f = s
		g = g + q
		h = h + q
		goto n
	}
	t = r
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	goto r
}
func Fn15648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, d, E, F, j, k, l, e int32
	var n, G, o, f, g, h, H, p, I, J, q, r, s, t, u, i int32
	var v, K, L, N, O, c int32
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = Fn15676(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 6 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = Fn15586(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+72))
	j = Fn16528(m, F)
	a = m.M
	k = 0
	if k < j {
		goto e
	}
	l = k
f:
	if 7 <= uint32(l) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = Fn15676(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 912 {
		c = 0
		goto b
	}
	goto d
i:
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v == i {
		c = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 2 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	N = Fn15590(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
e:
	l = j
	goto f
g:
	e = b + 48
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	o = Fn16528(m, G)
	a = m.M
	if o <= n {
		goto j
	}
	if e|b != 0 {
		goto k
	}
	t = 1
l:
	u = t
m:
	if u != 0 {
		goto i
	}
	goto h
j:
	u = 0
	goto m
k:
	f = n
	g = e
	h = b
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+72))
	p = Fn16529(m, H, f)
	a = m.M
	if e != 0 {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	q = 4
	r = 1
	s = f + r
	if o != s {
		f = s
		g = g + q
		h = h + q
		goto n
	}
	t = r
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	goto r
}
func Fn15649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, A, B, C, D, d, E, F, j, k, l, e int32
	var n, G, o, f, g, h, H, p, I, J, q, r, s, t, u, i int32
	var v, K, L, N, O, c int32
	w = m.G0
	b = w - 96
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = Fn15676(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 6 {
		goto c
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = Fn15586(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+72))
	j = Fn16528(m, F)
	a = m.M
	k = 0
	if k < j {
		goto e
	}
	l = k
f:
	if 8 <= uint32(l) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	B = Fn15676(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 912 {
		c = 0
		goto b
	}
	goto d
i:
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if v == i {
		c = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 2 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	N = Fn15590(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto b
e:
	l = j
	goto f
g:
	e = b + 48
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	o = Fn16528(m, G)
	a = m.M
	if o <= n {
		goto j
	}
	if e|b != 0 {
		goto k
	}
	t = 1
l:
	u = t
m:
	if u != 0 {
		goto i
	}
	goto h
j:
	u = 0
	goto m
k:
	f = n
	g = e
	h = b
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)+72))
	p = Fn16529(m, H, f)
	a = m.M
	if e != 0 {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	q = 4
	r = 1
	s = f + r
	if o != s {
		f = s
		g = g + q
		h = h + q
		goto n
	}
	t = r
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	goto r
}
func Fn15650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, k, d, l, e, f, n, b, o, p, g, q, r, s, h int32
	var t, u, v, w, x, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	j = Fn15676(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 408 {
		goto c
	}
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8986034, 1829, 8530794)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 224, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 1 {
		goto e
	}
	i = 0
f:
	return i
a:
	return 0
c:
	d = Fn15588(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = -1
	if d == 0 {
		b = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f == 0 {
		b = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b = n
b:
	if 0 <= b {
		goto d
	}
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8986034, 1823, 8530794)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 163, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = b
	w = Fn15590(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
	goto f
}
func Fn15687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, c, e, o, g, p, h, q, f, i, j, r, d, k int32
	var l, s, t int64
	n = m.G0
	b = n - 80
	m.G0 = b
	if l1 != 0 {
		goto b
	}
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	c = b + 32
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	s = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = t
	g = Fn15684(m, l0, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	if g == 0 {
		goto e
	}
	h = b + 32
	if h == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	f = base.B2i32(q != -1)
g:
	i = 0
	j = base.B2i32(f != i)
	if l4 == i {
		d = j
		goto a
	}
	if f == 0 {
		d = j
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	d = 1
a:
	k = d & g
	goto c
d:
	return 0
e:
	d = 0
	goto a
f:
	f = 0
	goto g
}
func Fn15703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, t, b, i, u, j, e, k, v, l, n, f, w, x, o, g int32
	var p, y, q, r, h, z, A, s, B, C, D, E, F, c int32
	d = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	i = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if u == d {
		goto e
	}
	if l0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto c
	}
	e = l0
	k = j
f:
	v = Fn28015(m, 8718981, k)
	a = m.M
	if v == 0 {
		goto g
	}
	l = e + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		e = l
		k = n
		goto f
	}
c:
	f = 0
h:
	if f == 0 {
		c = d
		goto a
	}
	w = Fn15974(m, f, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		c = d
		goto a
	}
	if l0 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto d
	}
	g = l0
	p = o
i:
	y = Fn28015(m, 8660481, p)
	a = m.M
	if y == 0 {
		goto j
	}
	q = g + 20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		g = q
		p = r
		goto i
	}
d:
	h = 0
k:
	if h == 0 {
		c = d
		goto a
	}
	z = Fn15974(m, h, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = E
a:
	m.G0 = b + 16
	return c
e:
	c = 1
	goto a
g:
	f = e
	goto h
b:
	return 0
j:
	h = g
	goto k
}
func Fn15801(m *base.Module, l0 int32) {
	a := m.M
	var g, h, c, d, i, j, k, e, l, p, q, r, b, f, n, o int32
	var s, t int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	o = g
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	Fn15908(m, o, 8984212, 92)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15908(m, l0, 8984212, 93)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
d:
	c = g
	d = 0
	i = h
f:
	j = d << 2
	k = *(*int32)(unsafe.Add(a, uint32(c+j)))
	if k != 0 {
		goto g
	}
	b = c
	f = i
h:
	*(*int32)(unsafe.Add(a, uint32(b+j))) = 0
	n = d + 1
	if uint32(n) < uint32(f) {
		c = b
		d = n
		i = f
		goto f
	}
	o = b
	goto e
g:
	e = k
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn15908(m, e, 8984212, 108)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = r
	f = q
	goto h
a:
	return
}
func Fn15852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, p, q, j, k, g, r, s, t, d, b, u, v, l, e, h int32
	var w, x, y, i, z, n, A, o, B, f int32
	c = 0
	if l0 == c {
		f = c
		goto a
	}
	if l1 <= 0 {
		f = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q == 1) == 0 {
		f = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = l1 - 1
	g = 0
	if j == g {
		d = g
		goto b
	}
	if k < 0 {
		d = g
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if r <= k {
		d = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+k<<2)))
	d = t
b:
	if d == 0 {
		goto e
	}
	b = Fn16510(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if b == 0 {
		f = c
		goto a
	}
	if b == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	l = v
g:
	if 0 < l {
		goto h
	}
i:
	Fn16515(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	f = base.B2i32(0 < l)
a:
	return f
e:
	return 0
c:
	return 0
f:
	l = -1
	goto g
h:
	e = 0
j:
	h = 0
	if b == h {
		i = h
		goto d
	}
	if e < 0 {
		i = h
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w <= e {
		i = h
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x+e<<2)))
	i = y
d:
	m.T0[l2].(func(*base.Module, int32, int32))(m, i, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	n = e + 1
	if b == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	o = A
l:
	if n < o {
		e = n
		goto j
	}
	goto i
k:
	o = -1
	goto l
}
func Fn15991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, p, b, q, r, c, k, d, l, e, s, n, o, f, g, t int32
	var u, h, v, w, x, i int32
	j = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	q = Fn15992(m, l0, l1, b+12, j, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		i = j
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(k) <= uint32(c) {
		goto d
	}
	g = c
e:
	if uint32(k) <= uint32(g) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	i = 1
b:
	m.G0 = b + 16
	return i
a:
	return 0
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		f = d
		goto c
	}
	l = c
	e = d
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s == 0 {
		f = e
		goto c
	}
	n = 1
	o = l - n
	if o != 0 {
		l = o
		e = e + n
		goto g
	}
	f = d + c
c:
	g = f - d
	goto e
f:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1403, 8755737)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 15, 128, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = h
	goto b
}
func Fn16096(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b, l, e, i, j, f, c, n, d int32
	var o, k, g, h int64
	b = 0
	if l0 == b {
		d = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		d = b
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(o) < uint64(l1) {
		d = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		c = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i < 2 {
		c = e
		goto b
	}
	k = base.I64_extend_i32_u(i)
	j = e
	g = k
	h = k<<2 - 4
c:
	f = *(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(int64(uint64(l1)>>(uint(h)%64)))&15<<2)))
	if f == 0 {
		c = f
		goto b
	}
	if 2 < uint64(g) {
		j = f
		g = g - 1
		h = h - 4
		goto c
	}
	c = f
b:
	if c == 0 {
		d = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(l1)&15<<2)))
	d = n
a:
	return d
}
func Fn16293(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16095(m, b, 10309, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16093(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16110(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn16095(m, h, 10309, l0+16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn16093(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn16110(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn16095(m, o, 10309, l0+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn16093(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn16110(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn16095(m, u, 10309, l0+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn16093(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn16110(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15908(m, l0, 8973990, 267)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto c
	}
a:
	return
}
func Fn16352(m *base.Module) int32 {
	a := m.M
	var c, i, j, k, d, l, e, n, o, f, g, h, b int32
	c = 0
	i = Fn16111(m, 25701788, 10344)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if i == 0 {
		b = c
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[146]))
		if k == 0 {
			b = c
		} else {
			d = *(*int32)(unsafe.Add(a, _consts[147]))
			if d == 0 {
				b = c
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(d)))
				if base.B2i32(l == 1) == 0 {
					b = c
				} else {
					e = *(*int32)(unsafe.Add(a, _consts[148]))
					if e != 0 {
						b = e
					} else {
						n = *(*int32)(unsafe.Add(a, _consts[147]))
						o = *(*int32)(unsafe.Add(a, uint32(n)))
						if base.B2i32(o == 1) == 0 {
							b = 0
						} else {
							f = *(*int32)(unsafe.Add(a, _consts[148]))
							if f == 0 {
								g = 25510424
								*(*int32)(unsafe.Add(a, _consts[148])) = g
								h = g
							} else {
								h = f
							}
							b = h
						}
					}
				}
			}
		}
	}
	return b
}
func Fn16429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, q, b, d, r, s, f, t, u, g, v, h, w, x, i, y int32
	var j, k, l, z, A, n, B, o, p, e int32
	var C, D int64
	c = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	d = b + 12
	if d == c {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	C = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	D = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(d))) = D
c:
	if l0 == 0 {
		e = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn14247(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if f == 0 {
		e = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = Fn14247(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	if g == 0 {
		e = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto d
	}
	i = b + 12
	if i == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = y
f:
	k = j
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != 0 {
		goto h
	}
	n = b + 12
	if n == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = B
j:
	p = o
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	e = 1
b:
	m.G0 = b + 32
	return e
a:
	return 0
d:
	w = Fn14100(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = w
	goto g
e:
	j = 20
	goto f
h:
	z = Fn14100(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = z
	goto k
i:
	o = 1
	goto j
}
func Fn16497(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, i, j, k, l, n, o, p, q, r, s, b int32
	var t, d int32
	c = 0
	if l0 == c {
		d = c
		goto c
	}
	e = Fn15168(m, l0, 9203405)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		b = 23547664
		goto b
	}
	g = Fn15168(m, l0, 9183234)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		b = 23547672
		goto b
	}
	i = Fn15168(m, l0, 9173235)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		b = 23547680
		goto b
	}
	k = Fn15168(m, l0, 9181955)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		b = 23547688
		goto b
	}
	n = Fn15168(m, l0, 9194930)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		b = 23547696
		goto b
	}
	p = Fn15168(m, l0, 9183050)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		b = 23547704
		goto b
	}
	r = Fn15168(m, l0, 9172956)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		d = c
		goto c
	}
	b = 23547712
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	d = t
c:
	return d
a:
	return 0
}
func Fn16527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, h, i, j, c, e, k, d, f, l, n, g, o, p, q, r int32
	var s int32
	b = 0
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < b {
		goto c
	}
	if l0 != 0 {
		goto d
	}
e:
	s = m.G0
	m.G0 = s + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < j {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, p, 8983286, 478)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15908(m, l0, 8983286, 479)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto e
f:
	c = b
	e = b
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(k+c)))
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		goto i
	}
	m.T0[l1].(func(*base.Module, int32))(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	g = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g < o {
		c = c + 4
		e = g
		goto h
	}
	goto g
i:
	m.T0[f].(func(*base.Module, int32, int32))(m, l1, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
}
func Fn16563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, c, g, h, i, d, j, b, k int32
	if l0 == 0 {
		goto c
	}
	if 3 < uint32(l1) {
		goto b
	}
	if l3 != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8988715, 107, 8453204)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 40, 105, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
c:
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8988715, 103, 8453204)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 40, 786690, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
b:
	b = Fn15906(m, 36, 8988715, 108)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		return b
	}
	return 0
}
func Fn16573(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, i, d, j, k, l, e, f, n, o, g, p, q int32
	b = Fn15905(m, 12, 8979514, 110)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = Fn14499(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	d = Fn16108(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14500(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 524303
	f = 123
e:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8979514, f, 8594640)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 11, e, g, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15908(m, b, 8979514, 130)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	return 1
c:
	e = 524291
	f = 116
	goto e
}
func Fn16694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, T, e, d, U, V, l, f, W, n, o, p, q, X, Y int32
	var r, Z, s, aa, t, g, ab, u, v, w, h, ac, x, ad, y, ae int32
	var z, i, af, A, B, C, D, E, ag, F, j, ah, G, H, I, J int32
	var ai, K, L, aj, N, k, ak, O, P, Q, R, S int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	switch T {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ai)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	N = 256
	k = aj & N
	ak = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if k != ak&N {
		goto d
	}
	P = Fn14155(m, K, L)
	a = m.M
	if k != 0 {
		goto e
	}
	Q = P
f:
	R = Q
g:
	S = R
h:
	return S
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = 256
	j = ag & F
	ah = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if j != ah&F {
		goto j
	}
	H = Fn14155(m, d, E)
	a = m.M
	if j != 0 {
		goto k
	}
	I = H
l:
	J = I
m:
	return J
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X != 1 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = 256
	g = aa & t
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if g != ab&t {
		goto n
	}
	v = Fn14155(m, r, s)
	a = m.M
	if g != 0 {
		goto o
	}
	w = v
p:
	h = w
q:
	if h != 0 {
		S = h
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = 256
	i = ae & z
	af = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if i != af&z {
		goto r
	}
	B = Fn14155(m, x, y)
	a = m.M
	if i != 0 {
		goto s
	}
	C = B
t:
	D = C
u:
	return D
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U != 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = 256
	f = V & l
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f != W&l {
		goto v
	}
	o = Fn14155(m, d, e)
	a = m.M
	if f != 0 {
		goto w
	}
	p = o
x:
	q = p
y:
	return q
v:
	if f != 0 {
		goto z
	}
	n = 1
A:
	q = n
	goto y
z:
	n = -1
	goto A
w:
	p = 0 - o
	goto x
n:
	if g != 0 {
		goto B
	}
	u = 1
C:
	h = u
	goto q
B:
	u = -1
	goto C
o:
	w = 0 - v
	goto p
r:
	if i != 0 {
		goto D
	}
	A = 1
E:
	D = A
	goto u
D:
	A = -1
	goto E
s:
	C = 0 - B
	goto t
j:
	if j != 0 {
		goto F
	}
	G = 1
G:
	J = G
	goto m
F:
	G = -1
	goto G
k:
	I = 0 - H
	goto l
d:
	if k != 0 {
		goto H
	}
	O = 1
I:
	R = O
	goto g
H:
	O = -1
	goto I
e:
	Q = 0 - P
	goto f
}
func Fn16805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, h, b, i, e, j, k, g, f int32
	_ = i
	a = *(*int32)(unsafe.Add(c, uint32(l1)+132))
	d = a & 2
	if l2 != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(c, uint32(l1)+136))
	g = 1
	f = int32(uint32(k)>>(uint(g)%32)) & g
a:
	return f
c:
	if d == 0 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if h&4 == 0 {
		return 0
	}
e:
	if a&1 != 0 {
		goto f
	}
	b = 8256
	i = base.B2i32(a&b == b)
	if a&b == b {
		goto g
	}
	e = 4
h:
	if a&b == b {
		f = e
		goto a
	}
	if d != 0 {
		f = e
		goto a
	}
	if a&8 == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+144)))
	if j&7 == 0 {
		goto b
	}
	return 5
f:
	return int32(uint32(a)>>4) & 1
g:
	e = 3
	goto h
b:
	return 0
d:
	return 1
}
func Fn16857(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, n, o, aH, U, aI, p, j, V, W, X, q, Y, Z, r, s int32
	var aa, ab, t, u, ac, v, w, ad, x, y, ae, af, ag, ah, ai, aj int32
	var ak, al, aJ, z, am, an, A, ao, B, C, ap, D, E, aq, F, G int32
	var ar, as, H, aK, aL, d, aM, aN, b, c, aO, aP, aQ, I, e, at int32
	var au, J, K, L, aR, av, aS, N, f, aw, ax, O, P, Q, aT, ay int32
	var aU, g, az, h, aA, aV, aB, aC, k, aD, aE, aF, l, R, S, aW int32
	var T, aX, aY, aG int32
	_, _, _ = aS, aU, aX
	i = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = n - 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aH&4 != 0 {
		goto g
	}
	if n == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(aJ+o<<2)))
	am = 0
	an = 16
	A = int32(uint32(z) >> (uint(an) % 32))
	if A != 0 {
		goto i
	}
	ao = am
j:
	if A != 0 {
		goto k
	}
	B = z
l:
	C = int32(uint32(B) >> 8)
	if C != 0 {
		goto m
	}
	ap = 0
n:
	if C != 0 {
		goto o
	}
	D = B
p:
	E = int32(uint32(D) >> 4)
	if E != 0 {
		goto q
	}
	aq = 0
r:
	if E != 0 {
		goto s
	}
	F = D
t:
	G = int32(uint32(F) >> 2)
	if G != 0 {
		goto u
	}
	ar = 0
v:
	if G != 0 {
		goto w
	}
	as = F
x:
	H = o<<5 | base.B2i32(z != am) | ao | ap | aq | ar + base.B2i32(1 < uint32(as))
b:
	if H <= 127 {
		goto y
	}
	d = Fn14375(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if d != 0 {
		goto z
	}
	aG = i
A:
	return aG
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < U {
		goto B
	}
	ak = i
C:
	if n != 0 {
		goto D
	}
	al = 0
E:
	H = al
	goto b
B:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = aI
	j = o
	V = i
	W = U
	X = i
F:
	if j != 0 {
		goto G
	}
	q = -1
H:
	Y = 0
	Z = 16
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	s = int32(uint32(r) >> (uint(Z) % 32))
	if s != 0 {
		goto I
	}
	aa = Y
J:
	ab = 0
	if s != 0 {
		goto K
	}
	t = r
L:
	u = int32(uint32(t) >> 8)
	if u != 0 {
		goto M
	}
	ac = ab
N:
	if u != 0 {
		goto O
	}
	v = t
P:
	w = int32(uint32(v) >> 4)
	if w != 0 {
		goto Q
	}
	ad = 0
R:
	if w != 0 {
		goto S
	}
	x = v
T:
	y = int32(uint32(x) >> 2)
	if y != 0 {
		goto U
	}
	ae = 0
V:
	if y != 0 {
		goto W
	}
	af = x
X:
	if j != 0 {
		goto Y
	}
	ag = aa | base.B2i32(r != ab) | ac | ad | ae + base.B2i32(1 < uint32(af))
Z:
	ah = (q^-1)&32 + V + ag
	ai = 1
	aj = W - ai
	if aj != 0 {
		p = p + 4
		j = j - ai
		V = ah
		W = aj
		X = q
		goto F
	}
	ak = ah
	goto C
G:
	q = X
	goto H
I:
	aa = Z
	goto J
K:
	t = s
	goto L
M:
	ac = 8
	goto N
O:
	v = u
	goto P
Q:
	ad = 4
	goto R
S:
	x = w
	goto T
U:
	ae = 2
	goto V
W:
	af = y
	goto X
Y:
	ag = Y
	goto Z
D:
	al = ak
	goto E
h:
	H = 0
	goto b
i:
	ao = an
	goto j
k:
	B = A
	goto l
m:
	ap = 8
	goto n
o:
	D = C
	goto p
q:
	aq = 4
	goto r
s:
	F = E
	goto t
u:
	ar = 2
	goto v
w:
	as = G
	goto x
y:
	aK = Fn14376(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		return aK
	}
a:
	return 0
z:
	aN = Fn28022(m, d)
	a = m.M
	b = aN + 3
	c = Fn15905(m, b, 8982278, 148)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if c == 0 {
		goto aa
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aQ == 45 {
		goto ab
	}
	N = 8422027
	if 2 <= uint32(b) {
		goto ac
	}
	if b == 0 {
		ay = N
		goto ad
	}
	P = c
	Q = N
c:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aT)
	ay = Q
ad:
	aU = Fn28022(m, ay)
	a = m.M
	g = d
ae:
	az = 0
	if b == az {
		goto af
	}
	h = az
ag:
	aA = c + h
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if aV == 0 {
		goto ah
	}
	aB = h + 1
	if b != aB {
		h = aB
		goto ag
	}
	T = g
d:
	aX = Fn28022(m, T)
	a = m.M
	Fn15908(m, d, 8982278, 162)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aG = c
	goto A
aa:
	Fn15908(m, d, 8982278, 150)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	return 0
ab:
	I = 8421970
	if 2 <= uint32(b) {
		goto ai
	}
	if b == 0 {
		av = I
		goto aj
	}
	K = c
	L = I
e:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aR)
	av = L
aj:
	aS = Fn28022(m, av)
	a = m.M
	g = d + 1
	goto ae
ai:
	e = 0
ak:
	at = c + e
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[152]))))
	if au == 0 {
		goto al
	}
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(au)
	J = e + 1
	if b-1 != J {
		e = J
		goto ak
	}
	K = c + J
	L = e + 8421971
	goto e
al:
	K = at
	L = I + e
	goto e
ac:
	f = 0
am:
	aw = c + f
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[153]))))
	if ax == 0 {
		goto an
	}
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(ax)
	O = f + 1
	if b-1 != O {
		f = O
		goto am
	}
	P = c + O
	Q = f + 8422028
	goto c
an:
	P = aw
	Q = N + f
	goto c
af:
	T = g
	goto d
ah:
	if h == b-1 {
		goto ao
	}
	aC = c + h
	k = 0
ap:
	aD = k + aC
	aE = g + k
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF == 0 {
		goto aq
	}
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(aF)
	l = k + 1
	if h^-1+b != l {
		k = l
		goto ap
	}
	R = g + l
	S = l + aC
f:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aW)
	T = R
	goto d
ao:
	R = g
	S = aA
	goto f
aq:
	R = aE
	S = aD
	goto f
}
func Fn16900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, t, b, u, i, j, d, e, v, w, x, c, k, y, l, h int32
	var z, n, o, p, q, A, B, C, D, r, E, s, f int32
	var F, G int64
	g = 0
	t = m.G0
	b = t - 224
	m.G0 = b
	if l0 == g {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = G
	if l0 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = u
e:
	if i <= 0 {
		f = g
		goto a
	}
	j = b + 4
	d = 0
f:
	e = 0
	if l0 == e {
		c = e
		goto b
	}
	if d < 0 {
		c = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= d {
		c = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w+d<<2)))
	c = x
b:
	if c == 0 {
		goto c
	}
	k = c + 4
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = 256
	h = y & l
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if h != z&l {
		goto g
	}
	o = Fn14155(m, k, j)
	a = m.M
	if h != 0 {
		goto h
	}
	p = o
i:
	q = p
j:
	if q != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = Fn16890(m, A, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto k
	}
	if C == 0 {
		f = c
		goto a
	}
c:
	r = d + 1
	if l0 == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = E
m:
	if r < s {
		d = r
		goto f
	}
	f = 0
a:
	m.G0 = b + 224
	return f
d:
	i = -1
	goto e
g:
	if h != 0 {
		goto n
	}
	n = 1
o:
	q = n
	goto j
n:
	n = -1
	goto o
h:
	p = 0 - o
	goto i
k:
	return 0
l:
	s = -1
	goto m
}
func Fn16982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, R, b, S, T, U, j, V, W, p, q, X, r, Y, Z, aa int32
	var k, s, ab, ac, t, d, u, v, l, w, x, y, z, ad, ae, A int32
	var B, af, ag, C, ah, ai, c, f int32
	var aj, g, n, h, D, E, F, G, H, o, I, J, K, L, N, i int64
	var O, P, Q int64
	_ = aj
	e = 0
	R = m.G0
	b = R - 48
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch S - 23 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		f = e
	}
b:
	m.G0 = b + 48
	return f
c:
	j = e
g:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+j))))
	if base.B2i32(uint32(W-48) < 10) == 0 {
		f = e
		goto b
	}
	p = 1
	q = j + p
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = X - p
	if q < r {
		j = q
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+r))))
	if Z != 90 {
		f = e
		goto b
	}
	aa = m.G0
	k = aa - 16
	m.G0 = k
	if l0 == 0 {
		goto h
	}
	ac = Fn14589(m, b, l0)
	a = m.M
	t = ac
i:
	m.G0 = k + 16
	if t == 0 {
		f = e
		goto b
	}
	d = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = base.I64_extend_i32_s(u) + 1900
	if 9999 < uint64(n) {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v <= 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = base.I64_extend_i32_s(l) + 1
	if 12 < uint64(h) {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = int64(1) << (uint(h) % 64)
	if D&5546 != 0 {
		o = 31
		goto d
	}
	if D&2640 == 0 {
		goto j
	}
	o = 30
d:
	I = base.I64_extend_i32_s(v)
	if uint64(o) < uint64(I) {
		c = d
		goto a
	}
	if 59 < w {
		c = d
		goto a
	}
	if 59 < x {
		c = d
		goto a
	}
	if 23 < y {
		c = d
		goto a
	}
	J = base.I64_extend_i32_s(w)
	K = base.I64_extend_i32_s(x)
	L = base.I64_extend_i32_s(y)
	if J|(K|L) < 0 {
		c = d
		goto a
	}
	A = 1
	if A < l {
		goto k
	}
	N = 9
l:
	B = 2
	af = base.I32_div_u_s((base.I32_wrap_i64(N+h)*153+B)&65535, int32(5))
	i = n - base.I64_extend_i32_u(base.B2i32(l < B))
	if i < 0 {
		goto m
	}
	O = i
n:
	ag = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(O)), int32(400))
	P = base.I64_extend16_s(base.I64_extend_i32_u(ag))
	Q = P*-400 + i
	C = base.I32_extend16_s(base.I32_wrap_i64(Q))
	ah = base.I32_div_s(C, int32(4))
	ai = base.I32_div_s(C, int32(-100))
	*(*int64)(unsafe.Add(a, uint32(l1))) = L*3600 + K*60 + J + (I+base.I64_extend_i32_u(af)+P*146097+Q*365+base.I64_extend16_s(base.I64_extend_i32_u(ah))+base.I64_extend16_s(base.I64_extend_i32_u(ai)))*86400 - 62162121600
	c = A
a:
	f = base.B2i32(c != 0)
	goto b
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U != 15 {
		f = e
		goto b
	}
	goto c
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 13 {
		goto c
	}
	f = e
	goto b
h:
	s = k + 8
	aj = Fn27776(m, s)
	a = m.M
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	ab = Fn14582(m, s, b)
	a = m.M
	t = base.B2i32(ab != 0)
	goto i
j:
	if h != 2 {
		c = d
		goto a
	}
	E = 28
	z = base.I32_wrap_i64(n) & 65535
	ad = base.I32_rem_u_s(z, int32(100))
	if ad != 0 {
		goto o
	}
	F = E
p:
	if u&3 != 0 {
		goto q
	}
	G = F
r:
	ae = base.I32_rem_u_s(z, int32(400))
	if ae != 0 {
		goto s
	}
	H = 29
t:
	o = H
	goto d
o:
	F = 29
	goto p
q:
	G = E
	goto r
s:
	H = G
	goto t
k:
	N = 65533
	goto l
m:
	O = i + 65137
	goto n
}
func Fn16992(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g, h, i, j, k, l, n, o, p int32
	_ = d
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if b != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto g
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn16967(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn16595(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	Fn15879(m, 5, l0, l0+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	Fn15908(m, n, 8974116, 2944)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15908(m, l0, 8974116, 2945)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
e:
	d = m.T0[b].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
		goto f
	}
a:
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if f == 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto h
i:
	Fn17008(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17483(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, f, g, h, i, j, b, k, l int32
	var d int64
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i & 268435455
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = 268435452
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j & b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k & b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l & b
	return
}
func Fn17527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, f, g, h, i, j, k, l, n, o, d, p, q, r, s, t int32
	var u, v, c, e, w int32
	b = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < b {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	i = h&253 | l6<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(i)
	if l3 != 0 {
		goto d
	}
e:
	if l1 != 0 {
		goto f
	}
g:
	u = Fn17533(m, l0, l5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
b:
	e = c
h:
	w = m.G0
	m.G0 = w + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = Fn17617(m, l0, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = b
		goto b
	}
	goto e
a:
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l != l2 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = b
		goto b
	}
	goto g
i:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8978210, 54, 8474094)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 105, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	goto h
}
func Fn17735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var k, e, a, c, f, g, d, h, i int32
	var l, n, j int64
	k = m.G0
	e = k - 16
	a = 0
	for {
		l = int64(*(*uint32)(unsafe.Add(b, uint32(l1+a))))
		n = int64(*(*uint32)(unsafe.Add(b, uint32(l0+a))))
		j = l * n
		c = base.I32_wrap_i64(int64(uint64(j*4236238847&4294967295*8380417+j) >> 32))
		f = c - 8380417
		g = -1
		d = f & (c ^ g) >> 31
		*(*int32)(unsafe.Add(b, uint32(e)+8)) = d
		h = d ^ g
		*(*int32)(unsafe.Add(b, uint32(e)+12)) = h
		*(*int32)(unsafe.Add(b, uint32(l2+a))) = f&h | c&d
		i = a + 4
		if i != 1024 {
			a = i
			continue
		}
		break
		break
	}
	return
}
func Fn17840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 1230299281376055969
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4583966954114332360
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 8638871050018654530
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 1111592415079452072
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 7466358040605728719
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 2160240930085379202
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 8350123849800275158
	*(*int64)(unsafe.Add(a, uint32(l0))) = -8341449602262348382
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = 120259084288
	return 1
}
func Fn17846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 1060366662362279074
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 3098927326965381290
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -4729309413028513390
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -7626776825740460061
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -7622211418569250115
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 2563595384472711505
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -6965556091613846334
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2463787394917988140
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = 137438953472
	return 1
}
func Fn18256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, e, i, j, c, k, l, f, n, o, p, g, q, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 != 0 {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8974017, 816, 8617492)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 786690, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = c
b:
	m.G0 = b + 16
	return d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	f = Fn14206(m, b, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 <= f {
		d = f
		goto b
	}
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8974017, 826, 8617492)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 524301, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e != 0 {
		goto e
	}
	goto d
a:
	return 0
}
func Fn18462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, b, k, l, e, n, c, g, o, h, f, p, q, r, s, t int32
	var d, u, v, i int32
	_ = s
	j = m.G0
	b = j - 16
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	g = Fn14802(m, l2, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g <= 0 {
		d = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		d = c
		goto b
	}
	f = Fn17133(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	q = Fn14309(m, f, h, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn14297(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = q
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, u, 8988226, 97)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = d
d:
	m.G0 = b + 16
	return i
c:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8988226, 175, 8865636)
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
		i = e
		goto d
	}
a:
	return 0
}
func Fn18464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, b, k, l, e, n, c, g, o, h, f, p, q, r, s, t int32
	var d, u, v, i int32
	_ = s
	j = m.G0
	b = j - 16
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	g = Fn14802(m, l2, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g <= 0 {
		d = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		d = c
		goto b
	}
	f = Fn17133(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	q = Fn14309(m, f, h, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn14297(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = q
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, u, 8988226, 97)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = d
d:
	m.G0 = b + 16
	return i
c:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8988226, 177, 8865651)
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
		i = e
		goto d
	}
a:
	return 0
}
func Fn18692(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o int32
	var b int64
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn17135(m, l0+4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15910(m, e, f, 8985557, 134)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15910(m, h, i, 8985557, 135)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15910(m, k, l, 8985557, 136)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	Fn15908(m, l0, 8985557, 124)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	return
}
func Fn18734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, i, d, j, k, l, n, e, o, f, p, q, g, r, h, s int32
	var t, u, v, w, x, b int32
	c = 0
	i = m.G0
	d = i - 16
	m.G0 = d
	if c <= l1 {
		goto c
	}
	w = Fn15951(m, l0, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		b = c
		goto a
	}
	b = 1
a:
	m.G0 = d + 16
	return b
c:
	if 30 < uint32(l1) {
		b = c
		goto a
	}
	j = Fn15948(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		b = c
		goto a
	}
	l = Fn15951(m, l0, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		b = c
		goto a
	}
	e = d + 12
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	f = 1
e:
	if f == 0 {
		b = c
		goto a
	}
	p = Fn15939(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		b = c
		goto a
	}
	g = d + 8
	if g == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	h = 1
g:
	if h == 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == t {
		b = 1
		goto a
	}
	u = Fn15949(m, l0, base.I64_extend_i32_u(l1|160), 1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = base.B2i32(u != 0)
		goto a
	}
b:
	return 0
d:
	f = 0
	goto e
f:
	h = 0
	goto g
}
func Fn18753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, i, j, k, g, l, n, h, o, e, p, d, q, r, s int32
	var t, c, u, v int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == b {
		goto c
	}
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = Fn14379(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = Fn14407(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == 0 {
		c = b
		goto b
	}
	if d == 0 {
		c = b
		goto b
	}
	if e == 0 {
		c = b
		goto b
	}
	r = Fn14396(m, 0, d, f, h, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		c = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = base.B2i32(base.B2i32(t == 0) == 0)
b:
	Fn14406(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14383(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return c
c:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8981671, 78, 8724149)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 220, g, g)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
d:
	return l1 ^ 1
}
func Fn18817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, e, c, d, h, i, j, k, l int32
	var f, n, o int64
	g = m.G0
	b = g - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = b + 32
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 8718981
	d = b + 12
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8660481
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	n = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = o
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	i = *(*int32)(unsafe.Add(a, uint32(e)+68))
	j = *(*int32)(unsafe.Add(a, uint32(e)+64))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, b+32, i)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	m.G0 = b + 112
	return k
}
func Fn18846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, e, c, d, h, i, j, k, l int32
	var f, n, o int64
	g = m.G0
	b = g - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = b + 32
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 8718981
	d = b + 12
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8660481
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	n = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = o
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	i = *(*int32)(unsafe.Add(a, uint32(e)+56))
	j = *(*int32)(unsafe.Add(a, uint32(e)+52))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, b+32, i)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	m.G0 = b + 112
	return k
}
func Fn18948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, j, c, k, g, l, n, o, h, p, q, r, s, f, t int32
	var u, v, w, d, x, e, y int32
	b = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < b {
		goto e
	}
	if l1&1 == 0 {
		e = b
		goto b
	}
	if l0 == 0 {
		e = b
		goto b
	}
	c = Fn15956(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		e = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		goto h
	}
d:
	f = Fn15966(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		d = b
		goto c
	}
	u = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, f, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn16015(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = u
c:
	Fn15957(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = d
b:
	y = m.G0
	m.G0 = y + 32
	return e
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = Fn15969(m, c, 0, 8426841, g, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = b
		goto c
	}
	goto g
h:
	p = Fn15175(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn15968(m, c, 0, 8608060, p)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		d = b
		goto c
	}
	goto d
	goto d
}
func Fn19050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, e, c, d, h, i, j, k, l int32
	var f, n, o int64
	g = m.G0
	b = g - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = b + 32
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 8718981
	d = b + 12
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8660481
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	n = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = o
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	i = *(*int32)(unsafe.Add(a, uint32(e)+52))
	j = *(*int32)(unsafe.Add(a, uint32(e)+48))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, b+32, i)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	m.G0 = b + 112
	return k
}
func Fn19059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, d, h, e, i, j, k, l, n, f, o, p, c int32
	var q, r, s, t int64
	b = 0
	g = m.G0
	d = g - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if l1&131 == b {
		c = b
		goto a
	}
	if l0 == 0 {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l1&128 == 0 {
		goto b
	}
	e = l0 + 48
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Fn16426(m, e, d+12, l2, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j == 0 {
		c = b
		goto a
	}
	if h&61440 == 4096 {
		goto b
	}
	if e == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	n = *(*int32)(unsafe.Add(a, _consts[154]))
	q = *(*int64)(unsafe.Add(a, uint32(e)))
	r = *(*int64)(unsafe.Add(a, _consts[155]))
	s = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	t = *(*int64)(unsafe.Add(a, _consts[156]))
	f = base.B2i32(base.I64_extend_i32_u(l^n)|(q^r|(s^t)) == 0)
e:
	if f == 0 {
		c = b
		goto a
	}
b:
	if l1&3 == 0 {
		goto f
	}
	o = Fn16422(m, l0, l2, l1&1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = base.B2i32(o != 0)
a:
	m.G0 = d + 16
	return c
c:
	return 0
d:
	f = 1
	goto e
f:
	c = 1
	goto a
}
func Fn19155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, i, j, f, k, l, g, h, b, n, o, p, q, r, s, c int32
	var t, u, d int32
	e = 0
	i = Fn19156(m, l0, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		d = e
		goto b
	}
	if l1 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = 0
	t = Fn15778(m, s, c, c, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
b:
	return d
a:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto e
	}
f:
	g = 1
	if uint32(l2) <= uint32(g) {
		goto g
	}
	h = l2
h:
	b = Fn15905(m, h, 8975590, 185)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	if b == 0 {
		d = e
		goto b
	}
	if l2 == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	base.MemoryCopy(m, b, l1, l2)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = Fn15778(m, o, l1, l2, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, f, k, 8975590, 183)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto f
g:
	h = g
	goto h
}
func Fn19208(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, c, k, e, l, n, o, f, p, g, h, q, r, d, s int32
	var b, t int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	c = 1
	if l0 == 0 {
		b = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		b = c
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = m.T0[e].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	g = 765
	h = 182
e:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8985154, g, 8761481)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, h, d, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = d
b:
	t = m.G0
	m.G0 = t + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = Fn16108(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f != 0 {
		b = c
		goto b
	}
	g = 770
	h = 180
	goto e
a:
	return 0
}
func Fn19466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, l, d, e, n, c, o, f, p, g, q, r, s, h, i int32
	var t, j int32
	b = Fn15906(m, 16, 8984768, 66)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	j = 0
f:
	return j
a:
	return 0
e:
	if l0 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = l
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if l1 != 0 {
		goto i
	}
b:
	c = Fn15563(m, d, l2, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	f = Fn15553(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if f == 0 {
		g = c
		goto d
	}
	h = c
	i = b
j:
	Fn15565(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = i
	goto f
g:
	d = 0
	goto h
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, q, 8984768, 91)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15908(m, b, 8984768, 92)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = g
	i = 0
	goto j
c:
	g = 0
	goto d
i:
	e = Fn15919(m, l1, 8984768, 71)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn19646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, c, i, j, k, l, n, o, p, q, r, e, f, g, s int32
	var t, u, d int32
	b = 0
	h = m.G0
	c = h - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	if l0 == b {
		d = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if i == 0 {
		d = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	k = Fn15178(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if uint32(k-65) < 4294967232 {
		d = b
		goto a
	}
	n = Fn19644(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		d = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	q = Fn15092(m, p, c+16, c+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		d = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != f {
		goto c
	}
	g = 0
d:
	if g != 0 {
		d = b
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = Fn19635(m, c+16, f, l1, l2, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = t
a:
	m.G0 = c + 80
	return d
b:
	return 0
c:
	g = e
	goto d
}
func Fn19699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, c, d, e, a, p, h, i, j, k, l, n, f, q, o int32
	g = l0 + 128
	if 1073741824 <= uint32(l3) {
		c = l1
		d = l2
		e = l3
		for {
			a = 1073741824
			p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			h = 1
			Fn19696(m, d, c, a, g, l0+32, int32(uint32(p)>>(uint(h)%32))&h)
			b = m.M
			i = c + a
			j = d + a
			k = e - a
			if e < a {
				c = i
				d = j
				e = k
				continue
			}
			break
			break
		}
		l = i
		n = j
		f = k
	} else {
		l = l1
		n = l2
		f = l3
	}
	if f != 0 {
		q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
		o = 1
		Fn19696(m, n, l, f, g, l0+32, int32(uint32(q)>>(uint(o)%32))&o)
		b = m.M
	} else {
	}
	return 1
}
func Fn19714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, c, d, e, a, p, h, i, j, k, l, n, f, q, o int32
	g = l0 + 128
	if 1073741824 <= uint32(l3) {
		c = l1
		d = l2
		e = l3
		for {
			a = 1073741824
			p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			h = 1
			Fn19711(m, d, c, a, g, l0+32, int32(uint32(p)>>(uint(h)%32))&h)
			b = m.M
			i = c + a
			j = d + a
			k = e - a
			if e < a {
				c = i
				d = j
				e = k
				continue
			}
			break
			break
		}
		l = i
		n = j
		f = k
	} else {
		l = l1
		n = l2
		f = l3
	}
	if f != 0 {
		q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
		o = 1
		Fn19711(m, n, l, f, g, l0+32, int32(uint32(q)>>(uint(o)%32))&o)
		b = m.M
	} else {
	}
	return 1
}
func Fn19744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, c, d, e, a, p, h, i, j, k, l, n, f, q, o int32
	g = l0 + 128
	if 1073741824 <= uint32(l3) {
		c = l1
		d = l2
		e = l3
		for {
			a = 1073741824
			p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			h = 1
			Fn19736(m, d, c, 8, a, g, l0+32, int32(uint32(p)>>(uint(h)%32))&h)
			b = m.M
			i = c + a
			j = d + a
			k = e - a
			if e < a {
				c = i
				d = j
				e = k
				continue
			}
			break
			break
		}
		l = i
		n = j
		f = k
	} else {
		l = l1
		n = l2
		f = l3
	}
	if f != 0 {
		q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
		o = 1
		Fn19736(m, n, l, 8, f, g, l0+32, int32(uint32(q)>>(uint(o)%32))&o)
		b = m.M
	} else {
	}
	return 1
}
func Fn19764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, c, d, e, a, p, h, i, j, k, l, n, f, q, o int32
	g = l0 + 128
	if 1073741824 <= uint32(l3) {
		c = l1
		d = l2
		e = l3
		for {
			a = 1073741824
			p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			h = 1
			Fn19760(m, d, c, a, g, l0+32, int32(uint32(p)>>(uint(h)%32))&h)
			b = m.M
			i = c + a
			j = d + a
			k = e - a
			if e < a {
				c = i
				d = j
				e = k
				continue
			}
			break
			break
		}
		l = i
		n = j
		f = k
	} else {
		l = l1
		n = l2
		f = l3
	}
	if f != 0 {
		q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
		o = 1
		Fn19760(m, n, l, f, g, l0+32, int32(uint32(q)>>(uint(o)%32))&o)
		b = m.M
	} else {
	}
	return 1
}
func Fn19789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, c, d, e, a, p, h, i, j, k, l, n, f, q, o int32
	g = l0 + 128
	if 1073741824 <= uint32(l3) {
		c = l1
		d = l2
		e = l3
		for {
			a = 1073741824
			p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			h = 1
			Fn19784(m, d, c, a, g, l0+32, int32(uint32(p)>>(uint(h)%32))&h)
			b = m.M
			i = c + a
			j = d + a
			k = e - a
			if e < a {
				c = i
				d = j
				e = k
				continue
			}
			break
			break
		}
		l = i
		n = j
		f = k
	} else {
		l = l1
		n = l2
		f = l3
	}
	if f != 0 {
		q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
		o = 1
		Fn19784(m, n, l, f, g, l0+32, int32(uint32(q)>>(uint(o)%32))&o)
		b = m.M
	} else {
	}
	return 1
}
func Fn19790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, b, p, aB, L, aC, g, q, N, O, P, c, l, E, r, d int32
	var Q, F, aD, aE, s, t, R, S, e, aF, aG, T, h, U, n, V int32
	var u, W, X, G, Y, v, w, aH, Z, aI, aa, aJ, ab, aK, ac, ad int32
	var x, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, f, y, o, i int32
	var H, ap, aL, aM, j, aN, k, z, A, aq, ar, aO, I, J, as, at int32
	var au, av, K, aw, B, C, aP, aQ, ax, aR, ay, aS, az, aA int32
	var aT, aU int64
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(D) <= uint32(l3) {
		b = l0 + 128
		p = 0
		for {
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			L = 1
			aC = m.G0
			g = aC - 16
			m.G0 = g
			aT = *(*int64)(unsafe.Add(a, uint32(l2+p)))
			*(*int64)(unsafe.Add(a, uint32(g)+8)) = aT
			if int32(uint32(aB)>>(uint(L)%32))&L != 0 {
				q = g + 8
				N = *(*int32)(unsafe.Add(a, uint32(q)+4))
				O = 16
				P = *(*int32)(unsafe.Add(a, uint32(q)))
				c = int32(uint32(N) >> (uint(O) % 32))
				l = N
				E = P
				r = int32(uint32(P) >> (uint(O) % 32))
				d = b
				Q = 3
				F = 5
				for {
					aD = *(*int32)(unsafe.Add(a, uint32(d+12)))
					aE = *(*int32)(unsafe.Add(a, uint32(d)))
					s = -1
					t = 65535
					R = (aE + (r&(c^s) + E + c&l)) & t
					S = 1
					e = R<<(uint(S)%32) | int32(uint32(R)>>15)
					aF = *(*int32)(unsafe.Add(a, uint32(d+8)))
					aG = *(*int32)(unsafe.Add(a, uint32(d+4)))
					T = (aG + r + l&(e^s) + c&e) & t
					h = T<<2 | int32(uint32(T)>>14)
					U = (aF + l + c&(h^s) + e&h) & t
					n = U<<3 | int32(uint32(U)>>13)
					V = (aD + c + e&(n^s) + n&h) & t
					u = V<<5 | int32(uint32(V)>>11)
					W = d + 16
					X = F - S
					if X != 0 {
						c = u
						l = n
						E = e
						r = h
						d = W
						F = X
						continue
					}
					G = Q - 1
					if G != 0 {
						if G == 2 {
							Y = 6
						} else {
							Y = 5
						}
						v = 63
						w = 2
						aH = *(*int32)(unsafe.Add(a, uint32(b+u&v<<(uint(w)%32))))
						Z = aH + e
						aI = *(*int32)(unsafe.Add(a, uint32(b+Z&v<<(uint(w)%32))))
						aa = aI + h
						aJ = *(*int32)(unsafe.Add(a, uint32(b+aa&v<<(uint(w)%32))))
						ab = aJ + n
						aK = *(*int32)(unsafe.Add(a, uint32(b+ab&v<<(uint(w)%32))))
						c = aK + u
						l = ab
						E = Z
						r = aa
						d = W
						Q = G
						F = Y
						continue
					}
					break
					break
				}
				ac = 65535
				ad = 16
				*(*int32)(unsafe.Add(a, uint32(q)+4)) = n&ac | u<<(uint(ad)%32)
				*(*int32)(unsafe.Add(a, uint32(q))) = e&ac | h<<(uint(ad)%32)
			} else {
				x = g + 8
				ae = *(*int32)(unsafe.Add(a, uint32(x)+4))
				af = 16
				ag = *(*int32)(unsafe.Add(a, uint32(x)))
				ah = ag
				ai = ae
				aj = int32(uint32(ag) >> (uint(af) % 32))
				ak = l0 + 380
				al = int32(uint32(ae) >> (uint(af) % 32))
				am = 3
				an = 5
				for {
					ao = 65535
					f = ah & ao
					y = ai & ao
					o = aj
					i = ak
					H = al
					ap = an
					for {
						aL = *(*int32)(unsafe.Add(a, uint32(i-8)))
						aM = *(*int32)(unsafe.Add(a, uint32(i)))
						j = H<<11 | int32(uint32(H)>>5) - (aM + ((f^o)&y ^ f))
						aN = *(*int32)(unsafe.Add(a, uint32(i-4)))
						k = y<<13 | int32(uint32(y)>>3) - (aN + (j ^ (f^j)&o))
						z = o<<14 | int32(uint32(o)>>2) - (aL + ((j^k)&f ^ k))
						A = 65535
						aq = z & A
						ar = 1
						aO = *(*int32)(unsafe.Add(a, uint32(i-12)))
						I = j & A
						J = f<<15 | int32(uint32(f)>>(uint(ar)%32)) - (aO + (z&(I^-1) | j&k))
						as = J & A
						at = k & A
						au = i - 16
						av = ap - ar
						if av != 0 {
							f = as
							y = at
							o = aq
							i = au
							H = I
							ap = av
							continue
						}
						break
						break
					}
					K = am - 1
					if K != 0 {
						if K == 2 {
							aw = 6
						} else {
							aw = 5
						}
						B = 63
						C = 2
						aP = *(*int32)(unsafe.Add(a, uint32(b+z&B<<(uint(C)%32))))
						aQ = *(*int32)(unsafe.Add(a, uint32(b+J&B<<(uint(C)%32))))
						ax = 65535
						aR = *(*int32)(unsafe.Add(a, uint32(b+k&B<<(uint(C)%32))))
						ay = j - aR
						aS = *(*int32)(unsafe.Add(a, uint32(b+ay&B<<(uint(C)%32))))
						ah = J - aS
						ai = k - aP
						aj = (z - aQ) & ax
						ak = au
						al = ay & ax
						am = K
						an = aw
						continue
					}
					break
					break
				}
				az = 16
				*(*int32)(unsafe.Add(a, uint32(x)+4)) = at | I<<(uint(az)%32)
				*(*int32)(unsafe.Add(a, uint32(x))) = as | aq<<(uint(az)%32)
			}
			aU = *(*int64)(unsafe.Add(a, uint32(g)+8))
			*(*int64)(unsafe.Add(a, uint32(l1+p))) = aU
			m.G0 = g + 16
			aA = p + D
			if uint32(aA) <= uint32(l3-D) {
				p = aA
				continue
			}
			break
			break
		}
	} else {
	}
	return 1
}
func Fn19834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, c, d, e, p, h, q, a, i, j, k, l, n, f, r, o int32
	var s int32
	g = l0 + 128
	if 1073741824 <= uint32(l3) {
		goto c
	}
	l = l1
	n = l2
	f = l3
d:
	if f != 0 {
		goto e
	}
a:
	return 1
c:
	c = l1
	d = l2
	e = l3
f:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	h = 1
	Fn19827(m, d, c, 1073741824, g, l0+32, int32(uint32(p)>>(uint(h)%32))&h)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	a = 1073741824
	i = c + a
	j = d + a
	k = e - a
	if e < a {
		c = i
		d = j
		e = k
		goto f
	}
	l = i
	n = j
	f = k
	goto d
b:
	return 0
e:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	o = 1
	Fn19827(m, n, l, f, g, l0+32, int32(uint32(r)>>(uint(o)%32))&o)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn19892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, j, a, e, f, k, l, n, g, h, i int32
	var c int64
	d = 0
	j = m.G0
	a = j - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	if l0 == d {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 6
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 44
	k = m.T0[f].(func(*base.Module, int32, int32) int32)(m, e, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+16))
	g = base.B2i32(n != -1)
d:
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+44))
	if h != 0 {
		i = h
		goto e
	}
a:
	i = l2
e:
	m.G0 = a + 48
	return i
b:
	return 0
c:
	g = 0
	goto d
}
func Fn19970(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, l, n, g, h, a, i, j, b, o, k, p, f int32
	if l1 == 0 {
		goto c
	}
	d = 0
	e = 25512528
d:
	l = *(*int32)(unsafe.Add(c, uint32(e)))
	n = Fn28015(m, l1, l)
	c = m.M
	if n == 0 {
		goto e
	}
	g = 28
	h = d + 1
	if h != g {
		d = h
		e = e + 12
		goto d
	}
	a = g
a:
	i = 0
	if a == 28 {
		f = i
		goto b
	}
	j = a - 28
	b = a*12 + 25512540
f:
	o = *(*int32)(unsafe.Add(c, uint32(b+4)))
	if o == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(c, uint32(b)))
	f = p
b:
	return f
c:
	a = -1
	goto a
e:
	a = d
	goto a
g:
	k = j + 1
	if k != 0 {
		j = k
		b = b + 12
		goto f
	}
	f = i
	goto b
}
func Fn20033(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, g, h, c, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_, _ = n, p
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
	t = m.G0
	m.G0 = t + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, _consts[157]))
	if i != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	b = 12
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0+b)))
	Fn20033(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = b + 4
	if c != 512 {
		b = c
		goto i
	}
	goto f
a:
	return
g:
	j = *(*int32)(unsafe.Add(a, _consts[159]))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 25704416
	o = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = o - k
	p = 25704452
	q = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = q - 1
	goto h
}
func Fn20074(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, c, l, d, n, e, f, b, o, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if i != 0 {
		goto a
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < k {
		goto b
	}
c:
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(c)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = l + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if d == c {
		goto a
	}
	Fn19984(m, d, 8397351, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7
	f = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if f == 0 {
		goto a
	}
	b = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o + 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if g != 0 {
		b = g
		goto e
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto c
d:
	return
}
func Fn20083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, d, i, j, k, l, e, c, n, o, p int32
	_ = j
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i < l1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	c = e
c:
	n = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if c == 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	return p
a:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if f&144 != 0 {
		goto g
	}
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(h)
h:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	return d
g:
	Fn19989(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto h
	}
i:
	return 0
b:
	j = Fn19985(m, b, l1, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = l
	goto c
d:
	return 0
e:
	base.MemoryFill(m, c, int32(0), l1)
	goto f
}
func Fn20116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, c, h, i, j, k, b, d, e, l, n, o, g, p int32
	f = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if h <= c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = k + c*20
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(d)
	e = c
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if n == 0 {
		goto c
	}
d:
	return e
a:
	i = Fn20127(m, l0, f, l2, l3, l4)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = i
		goto b
	}
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	g = o + e*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l5
	p = 253
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(p)
	goto d
}
func Fn20130(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, f, g, h, c, i, j, k, l int32
	b = l2
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	c = g + (h-1)*20
	if b < 0 {
		goto c
	}
d:
	Fn20118(m, l0, c, l1, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	return
a:
	return
b:
	if b == -12 {
		goto a
	}
	Fn20131(m, d, b, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
e:
	return
f:
	if b == -3 {
		goto g
	}
	if l1 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	if b != -12 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l + 1
	goto a
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if i == 0 {
		goto f
	}
	goto d
g:
	k = 253
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	return
}
func Fn20161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, d, l, n, e, b, c, f, g, h, o, p, q, i, r int32
	_ = p
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+500))
	if l1 <= 11 {
		goto c
	}
	e = 100
	b = l1*e - 872
	c = e
d:
	if b+c <= d {
		g = c
		goto a
	}
	f = d - b
	if 0 < f {
		g = f
		goto a
	}
	i = 0
e:
	r = m.G0
	m.G0 = r + 32
	return i
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[162]))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[163]))))
	b = l
	c = n
	goto d
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)+60))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, h, g*1000)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		i = 1
		goto e
	}
	return 0
}
func Fn20166(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, c, h, d, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_, _, _ = j, q, s
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn19948(m, 8435085, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = Fn19988(m, i, c, -1, d, -1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	l = *(*int32)(unsafe.Add(a, _consts[157]))
	if l != 0 {
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
d:
	n = *(*int32)(unsafe.Add(a, _consts[159]))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 25704416
	r = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = r - o
	s = 25704452
	t = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = t - 1
	goto e
}
func Fn20274(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var i, b, d, j, e, k, l, f, n, g, o, p, q, r, c, h int32
	var s, t, u int32
	var v int64
	i = m.G0
	b = i - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[164]))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	f = m.T0[l].(func(*base.Module, int32, int32) int32)(m, e, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if v <= l1 {
		c = 0
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = m.T0[p].(func(*base.Module, int32, int64) int32)(m, g, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
b:
	h = *(*int32)(unsafe.Add(a, _consts[165]))
	if h != 0 {
		goto f
	}
g:
	if c != 0 {
		goto h
	}
c:
	m.G0 = b + 16
	return
d:
	m.T0[d].(func(*base.Module))(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	return
f:
	m.T0[h].(func(*base.Module))(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn19918(m, c, 8573755, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, n, b, o, p, f, c, q, r, d, g, h int32
	var s, i, j, k int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, uint32(n)+228))
	if l1 != 0 {
		if l1 < 0 {
			o = *(*int32)(unsafe.Add(a, uint32(b)+36))
			p = *(*int32)(unsafe.Add(a, uint32(b)+32))
			s = base.I64_div_s(0-base.I64_extend_i32_s(l1)<<10, base.I64_extend_i32_s(o+p))
			f = base.I32_wrap_i64(s)
		} else {
			f = l1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c < 0 {
		i = 1000000000
		q = *(*int32)(unsafe.Add(a, uint32(b)+36))
		r = *(*int32)(unsafe.Add(a, uint32(b)+32))
		j = base.I64_div_s(0-base.I64_extend_i32_s(c)<<10, base.I64_extend_i32_s(q+r))
		if i <= j {
			k = i
		} else {
			k = j
		}
		d = base.I32_wrap_i64(k)
	} else {
		d = c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g < d {
		h = d
	} else {
		h = g
	}
	return h
}
func Fn20604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, d, b, k, e, f, c, l, g, n, o, p, h, q, r, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn20634(m, j, d, l2+1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if d <= 0 {
		goto b
	}
	e = 0
	f = b + 20
	c = l1 + 8
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	g = Fn20153(m, l0, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	h = p
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	*(*uint8)(unsafe.Add(a, uint32(q+e))) = uint8(r)
	i = e + 1
	if d != i {
		e = i
		f = f + 4
		c = c + 16
		goto c
	}
b:
	return b
a:
	return 0
d:
	h = g
	goto e
}
func Fn20796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, i, d, j, e, f, k, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch h - 168 {
	case 0, 11:
		b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if i <= b {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c+b<<2+4)))
			if d <= 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
			}
		}
	default:
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if j&1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		k = *(*int32)(unsafe.Add(a, uint32(f)))
		if k <= e {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f+e<<2+4)))
			if g <= 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+36)) = g
			}
		}
	}
	return 0
}
func Fn20860(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, f, l, n, j, c, o, p, q, r, k, d, s, g, t int32
	var u, v, h int64
	var i float64
	_ = r
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if e&36 != 0 {
		goto d
	}
	if e&8 != 0 {
		goto e
	}
	f = 0
	if e&18 == f {
		d = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
		d = f
		goto a
	}
	n = m.G0
	j = 16
	c = n - j
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	r = Fn20109(m, o, c+8, p, q)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + j
	h = v
b:
	k = base.I32_wrap_i64(h)
	if uint32(k) <= 42 {
		d = k
		goto a
	}
	g = 0
c:
	Fn20062(m, l0, g, -1, 1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	return
a:
	s = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[166])))
	g = s
	goto c
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	h = u
	goto b
e:
	i = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(i, float64(-9.223372036854775e+18)) != 0 {
		d = 0
		goto a
	}
	if base.F64_gt(i, float64(9.223372036854775e+18)) != 0 {
		g = 0
		goto c
	}
	h = base.I64_trunc_sat_f64_s(i)
	goto b
f:
	return
}
func Fn21281(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var e, b, f, c, g, h, i, j, k, l, n int32
	var o, d int64
	e = m.G0
	b = e - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	c = Fn21278(m, l0, 9261094, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = Fn19972(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 100 {
		goto c
	}
	d = Fn19973(m, c, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == l2 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b+16))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn21279(m, l0, 8886966, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = Fn19978(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l
b:
	m.G0 = b + 48
	return
a:
	return
}
func Fn21485(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, y, q, j, z, c, k, d, A, r, e, s, l, f, B, t int32
	var g, u, h, i, n, o, v, C, D, w, x, E, p int32
	b = 0
	if l0 == b {
		p = b
		goto a
	}
	y = m.G0
	q = 16
	j = y - q
	m.G0 = j
	z = Fn22176(m, 1, l0, j+12)
	a = m.M
	m.G0 = j + q
	if 0 < z {
		p = b
		goto a
	}
	c = Fn28022(m, l0)
	a = m.M
	k = 0
	if c == k {
		e = k
		goto b
	}
	d = l0 + c - 1
e:
	if uint32(d) < uint32(l0) {
		e = k
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	r = d - 1
	if A != 46 {
		d = r
		goto e
	}
	e = r + 1
b:
	if e == 0 {
		h = c
		i = b
		goto c
	}
	s = e - l0
	l = 0
	if s == l {
		g = l
		goto d
	}
	f = l0 + s - 1
f:
	if uint32(f) < uint32(l0) {
		g = l
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	t = f - 1
	if B != 46 {
		f = t
		goto f
	}
	g = t + 1
d:
	if g == 0 {
		h = c
		i = b
		goto c
	}
	u = g + 1
	h = l0 + c - u
	i = u
c:
	if h == 0 {
		goto g
	}
	if i != 0 {
		goto h
	}
	n = l0
i:
	o = n
	v = 5381
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	D = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[167]))))
	w = D ^ v*33
	x = o + 1
	if uint32(x) < uint32(n+h) {
		o = x
		v = w
		goto j
	}
	E = base.I32_rem_u_s(w, int32(63))
	p = E
a:
	return p
g:
	return 26
h:
	n = i
	goto i
}
func Fn21520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, c, g, h, i, j, d, k int32
	e = m.G0
	b = e - 16
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if f&8 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if c != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[168]))
	if i <= 0 {
		goto a
	}
c:
	if uint32(l1) <= 11 {
		goto d
	}
	d = 9139157
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	Fn21518(m, l0, 25520840, d, 0, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
a:
	m.G0 = b + 16
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g <= 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[168]))
	if 0 < h {
		goto c
	}
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[169])))
	d = j
	goto e
f:
	return
}
func Fn21576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, d, c, g, h, i, j, k, l, n, o, p, b, q int32
	_ = o
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	if l2&1 != 0 {
		goto d
	}
	d = 0
e:
	if d == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch k {
	case 0:
		goto g
	default:
	case 4:
		goto h
	}
	o = Fn13360(m, l1+16408)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
g:
	b = 23
b:
	q = m.G0
	m.G0 = q + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = l4
	goto e
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, l2, l3, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = i
	goto b
i:
	b = 23
	goto b
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[170]))) = l4
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[171]))) = l3
	l = Fn21573(m, l0, l1, l2, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = l
	goto b
}
func Fn21599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, j, g, c, k, l, n, E, o, p, q, F, r, s, h int32
	var d, t, G, e, i, u, v, w, x, H, f, y, z, I, J, A int32
	var K, B, C int32
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	j = b + 12
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	c = Fn28017(m, g, 9159633)
	a = m.M
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	k = 2
d:
	if k != 0 {
		goto b
	}
	l = b + 12
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if E == 58 {
		goto e
	}
	o = 5
f:
	if o != 0 {
		goto g
	}
h:
	s = b + 12
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	d = Fn28017(m, h, 9352412)
	a = m.M
	if d != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	e = t - 1
	i = G
k:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(u != 32)&base.B2i32(u != 9) == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	f = e
m:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	if base.B2i32(y != 32)&base.B2i32(y != 9) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	z = f - 1
	if z != -1 {
		f = z
		goto m
	}
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = Fn22180(m, I, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	if A != 0 {
		goto o
	}
	B = 27
p:
	C = B
q:
	m.G0 = b + 16
	return C
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	C = 43
	goto q
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(j))) = c + g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	k = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	o = 0
	goto f
g:
	p = b + 12
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if F == 59 {
		goto r
	}
	r = 5
s:
	if r != 0 {
		goto b
	}
	goto h
r:
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	r = 0
	goto s
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(s))) = d + h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	v = 1
	w = i + v
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = e - v
	if x != -1 {
		e = x
		i = w
		goto k
	}
	goto a
n:
	return 0
o:
	B = 0
	goto p
}
func Fn21901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, n, j, b, k, o, c, d, p, e, f, l int32
	var q int64
	g = l0 + 208
	h = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if h != 0 {
		b = h
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)+1888))
	i = Fn21899(m, l0, q)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if i != 0 {
		l = i
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j != 0 {
		b = j
		goto b
	}
	e = 0
	f = g
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	l = 0
e:
	return l
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(k) <= uint32(o) {
		e = b
		f = g
		goto a
	}
	c = b
f:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d != 0 {
		goto g
	}
	e = 0
	f = c + 4
	goto a
d:
	return 0
c:
	e = d
	f = c + 4
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(p) < uint32(k) {
		c = d
		goto f
	}
	goto c
	goto c
}
func Fn21971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, j, c, k, d, e, f, g, l, n, o, h int32
	if 4294967232 <= uint32(l1) {
		goto b
	}
	b = int32(uint32(l1+63) >> 6)
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == i {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[172]))
	c = m.T0[j].(func(*base.Module, int32, int32) int32)(m, b, 8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto f
	}
g:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return h
b:
	b = 67108863
	goto c
d:
	return 0
a:
	return 0
e:
	return 27
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b) < uint32(e) {
		goto h
	}
	f = e
i:
	g = f << 3
	if g != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, _consts[173]))
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto g
h:
	f = b
	goto i
j:
	base.MemoryCopy(m, c, d, g)
	goto k
}
func Fn22009(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, e, b, g, h int32
	var i, j, k, l, n int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		e = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d != 0 {
		e = d
		goto a
	}
	return l0
b:
	return l0
a:
	b = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if l0 != b {
		goto c
	}
d:
	return b
c:
	i = *(*int64)(unsafe.Add(a, uint32(l0)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l0)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l0)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l0)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l0)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = n
	g = *(*int32)(unsafe.Add(a, uint32(b)+1029))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(b)+1029)) = g&-1073741825 | h&1073741824
	goto d
}
func Fn22115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, l, n, o, e, p, q, r, f, s, t int32
	var u, v, w, g, x, c int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 100000
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = 27
	i = Fn22170(m, b, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		c = d
		goto b
	}
	k = Fn22169(m, b, 9159778, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = d
		goto b
	}
	n = Fn22169(m, b, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = d
		goto b
	}
	e = l1 << 2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2192))
	q = *(*int32)(unsafe.Add(a, uint32(e+p)))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	f = Fn21933(m, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	g = 0
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2192))
	*(*int32)(unsafe.Add(a, uint32(x+e))) = f
	c = g
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	Fn21972(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2192))
	v = *(*int32)(unsafe.Add(a, uint32(u+e)))
	Fn21936(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 27
	goto d
}
func Fn22158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, f, g, d, h, i, e, o, p, q, r, j, k, l, s int32
	var b int32
	n = m.G0
	c = n - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if f != 0 {
		goto b
	}
c:
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h == d {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if i == 0 {
		b = d
		goto a
	}
	e = i
d:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != 922961 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j = 10
	if r&j == j {
		goto f
	}
	k = 520
g:
	l = l1 + k
	if l == 0 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l)+78)))
	b = int32(uint32(s&16) >> 4)
a:
	m.G0 = c + 16
	return b
b:
	g = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if g != 0 {
		e = g
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	Fn21514(m, l1, 8931095, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = 0
		goto a
	}
	return 0
f:
	k = 616
	goto g
h:
	b = 0
	goto a
}
func Fn22161(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, B, f, n, o, p, q, b, C, D, c, E, F, G, H, I int32
	var r, i, g, s, t, J, K, L, u, v, w, x, j, y, k, l int32
	var z, d, A, h int32
	_ = E
	e = 0
	B = m.G0
	f = B - 16
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n != 0 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		h = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+188))
	if q == 0 {
		h = e
		goto a
	}
	b = q
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C != 922961 {
		goto i
	}
	c = b + 20
	E = Fn27844(m, c)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if F&1 != 0 {
		goto j
	}
	r = e
k:
	i = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	s = g & 128
	t = g & 15
	if t == i {
		k = i
		l = i
		goto b
	}
	J = 25711912
	K = *(*int32)(unsafe.Add(a, _consts[174]))
	if K != J {
		goto l
	}
m:
	L = *(*int32)(unsafe.Add(a, _consts[175]))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != u&1073741823 {
		goto c
	}
	if g&3 != 1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v - 1
n:
	h = r
a:
	m.G0 = f + 16
	return h
f:
	o = *(*int32)(unsafe.Add(a, uint32(n)+160))
	if o != 0 {
		b = o
		goto h
	}
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	Fn21514(m, l0, 8931095, f)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		h = e
		goto a
	}
	return 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = 25711912
	I = *(*int32)(unsafe.Add(a, _consts[174]))
	if I != H {
		goto o
	}
p:
	r = base.B2i32(25711912 == G)
	goto k
o:
	Fn27835(m)
	a = m.M
	goto p
c:
	goto n
b:
	z = b + 24
q:
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	if d == d {
		goto r
	}
	A = d
s:
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if d != d {
		goto q
	}
	if t == 0 {
		goto e
	}
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = 0
e:
	goto c
l:
	Fn27835(m)
	a = m.M
	goto m
d:
	if s != 0 {
		goto t
	}
u:
	w = u << 1 & (g << 29) >> 31 & 2147483647
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	y = 25711912
	if j == 25711984 {
		k = w
		l = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j-4))) = x
	k = w
	l = y
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[176])) = b + 36
	goto u
r:
	A = k
	goto s
}
func Fn22232(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, c, j, k, b, d, e, l, n, o, p, f, g, q int32
	_, _ = l, o
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if c == 0 {
		goto c
	}
	m.T0[c].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	k = m.G0
	b = k - 16
	m.G0 = b
	if l1 != 0 {
		goto e
	}
	d = 8921905
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = *(*int32)(unsafe.Add(a, _consts[21]))
	l = Fn27967(m, e, 8571833, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn27970(m, 10, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if g == 0 {
		goto b
	}
	m.T0[f].(func(*base.Module, int32, int32))(m, g, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	d = l1
	goto f
}
func Fn22891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, d, k, l, n, e, o, p, q, r int32
	var s, t int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f {
		goto a
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if b&1 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+124))
	m.T0[h].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < j {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if c&20 == 4 {
		goto d
	}
	d = -12
e:
	k = d&c | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < l {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	e = n
f:
	if e&2 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+128))
	m.T0[p].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < r {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	t = s | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(t)
a:
	return
c:
	e = b
	goto f
b:
	return
d:
	d = -10
	goto e
}
func Fn22898(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, d, e, k, l int32
	f = m.G0
	b = f - 16
	m.G0 = b
	if uint32(l1) <= 23 {
		goto b
	}
c:
	m.G0 = b + 16
	return
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if g&8 != 0 {
		goto d
	}
e:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0+l1)+100)) = uint8(c)
	if l1 != 23 {
		goto f
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
a:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	l = k & 240
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(l)
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+128))
	m.T0[i].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto e
	}
	return
f:
	if l1 != 2 {
		goto a
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = d
	goto a
}
func Fn22998(m *base.Module) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, d, n, o, p, q int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[177]))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, _consts[178]))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, _consts[179]))
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[180])) = 0
	q = m.G0
	m.G0 = q + 32
	return 1
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[h].(func(*base.Module, int32))(m, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, _consts[177])) = 0
		goto d
	}
a:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = 0
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32))(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[179])) = 0
	goto h
}
func Fn23043(m *base.Module) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, d, n, o, p, q int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[181]))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, _consts[182]))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, _consts[183]))
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[184])) = 0
	q = m.G0
	m.G0 = q + 32
	return 1
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[h].(func(*base.Module, int32))(m, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, _consts[181])) = 0
		goto d
	}
a:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[182])) = 0
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32))(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = 0
	goto h
}
func Fn23114(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var c, t, u, v, w int32
	_, _, _, _, _ = h, j, l, o, q
	Fn23116(m, l0+3392)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+3388))
	if b != 0 {
		goto c
	}
d:
	h = Fn23117(m, l0+1268)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1004)) = 23912400
	j = Fn26714(m, l0+1200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26714(m, l0+1136)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26714(m, l0+1072)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26714(m, l0+1008)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn23652(m, l0+752)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	if c != 0 {
		goto e
	}
b:
	Fn23116(m, l0+8)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return l0
	}
a:
	return 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23126(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, c, i, j, k, e, d, l, n, o, f, p, q, r int32
	var s, t, u int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23894068
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+992))
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = 0
	if c != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = *(*int32)(unsafe.Add(a, uint32(e)+996))
	*(*int32)(unsafe.Add(a, uint32(e)+996)) = 0
	if d != 0 {
		goto g
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f == 0 {
		goto b
	}
	p = Fn23114(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn24939(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = Fn23265(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = m.G0
	m.G0 = u + 32
	return s
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto f
	}
a:
	return 0
g:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.T0[n].(func(*base.Module, int32))(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, c, f, q, r, g, h, d, i, j, s, k, l, t, u, e int32
	var n, o, v, w, b int32
	p = m.G0
	c = p - 16
	m.G0 = c
	switch l1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1<<4+l2<<2)+uint32(_consts[187])))
	b = w
a:
	m.G0 = c + 16
	return b
d:
	g = 1
	if uint32(g) < uint32(l2-3) {
		b = g
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, _consts[185]))
	i = *(*int32)(unsafe.Add(a, _consts[186]))
	j = c + 12
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s <= h {
		goto e
	}
f:
	o = 2147483647
g:
	v = *(*int32)(unsafe.Add(a, _consts[188]))
	b = v - o
	goto a
c:
	if uint32(l2) < 2 {
		b = 0
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[185]))
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = q + r - 1
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i < k {
		goto b
	}
	l = i - k
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t <= l {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(u+l<<2)))
	if e == 0 {
		goto b
	}
	if e == -2147483391 {
		goto h
	}
	n = e >> 16
i:
	o = n
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto f
h:
	n = -1
	goto i
}
func Fn23515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, q, c, r, s, t, e, g, f, u, v, h, i, j, k, w int32
	var x, l, n, o, p, y, z, A, B int32
	var d int64
	_ = s
	b = Fn23264(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23907680
	c = Fn25595(m, b+76, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn25665(m, b+112, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+225)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = d
	e = b + 252
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(e))) = 23908032
	f = b + 268
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f))) = 23908032
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch u {
	case 0:
		j = 9357320
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch w {
	case 0:
		o = 9357320
		goto d
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = j
	goto c
f:
	j = c + 19
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if h != 0 {
		goto j
	}
	i = 9357320
k:
	k = i
	goto c
j:
	i = h
	goto k
e:
	Fn23271(m, b, k, p)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+40))
	m.T0[A].(func(*base.Module, int32, int32, int32))(m, b, l1, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return b
d:
	p = o
	goto e
h:
	o = c + 19
	goto d
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if l != 0 {
		goto l
	}
	n = 9357320
m:
	p = n
	goto e
l:
	n = l
	goto m
}
func Fn23615(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, f, g, h, i, j, k, l, n, o, p, q, r, c, s int32
	var t, u, d, v, w int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b < e {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if int32(uint32(g)>>7) != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if k&48 != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if int32(uint32(p&64)>>6) != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if s != 0 {
		d = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 1 {
		d = b
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	d = base.B2i32(u&112 == 0)
b:
	if d != 0 {
		goto a
	}
	Fn23632(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	Fn23606(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
a:
	return
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = h | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(i)
	goto e
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	n = l | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(n)
	return
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	r = q | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(r)
	return
c:
	return
}
func Fn23964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, g, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, h, d, e, i, f, j, D, E, F, G, b int32
	c = 0
	if l0 == l1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 4
	l = *(*int32)(unsafe.Add(a, uint32(k-g)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o-g)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if base.B2i32(n == q) == 0 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if r != s {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if t != u {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if v != w {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if x != y {
		b = c
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	if z != A {
		b = c
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
	if B != C {
		b = c
		goto a
	}
	h = 98
	d = l0 + h
	e = l1 + h
c:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if f == 0 {
		goto d
	}
	j = 2
	if i == f {
		d = d + j
		e = e + j
		goto c
	}
d:
	if f-i != 0 {
		b = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+97)))
	if D != E {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	b = base.B2i32(F == G)
a:
	return b
b:
	return 1
}
func Fn24108(m *base.Module, l0 int32) {
	a := m.M
	var f, j, c, k, g, b, l, e, n, d, h, i, o, p, q, r int32
	var s, t, u int32
	_, _ = p, t
	f = 0
	j = m.G0
	c = j - 80
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 10
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(k)
	g = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23921480
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23921496
	b = c + 16
	l = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == f {
		goto b
	}
	d = Fn26959(m, e)
	a = m.M
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if d <= 1023 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	i = h | -32
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 1
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	p = Fn26708(m, l0+4, b, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+77)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int32)(unsafe.Add(a, uint32(l0)+73)) = s
	t = Fn26714(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.G0 = c + 80
	return
b:
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(n)
	goto e
c:
	i = h&31 | d<<5
	goto d
a:
	return
}
func Fn24319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, e, j, k, l, b, n, d, o, p, q, r, f, s, t int32
	var u, c, v, g int32
	_ = p
	if l1 != 0 {
		goto c
	}
	e = Fn24317(m, l0, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k <= 0 {
		goto d
	}
	g = 0
e:
	return g
c:
	h = Fn24316(m, l0, l1, l2)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return h
	}
a:
	return 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = Fn25472(m, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	p = Fn24307(m, b, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < r {
		c = b
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f <= 0 {
		c = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.T0[t].(func(*base.Module, int32))(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
b:
	Fn26018(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = c
	goto e
f:
	d = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < o {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	c = d
	goto b
}
func Fn24394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, h, b, i, e, j, f, k, g, l, n, o, p, d int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l5)))
	if c < i {
		d = c
		goto a
	}
	if l2 != 0 {
		goto c
	}
	e = 1
d:
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	d = c
a:
	m.G0 = b + 16
	return d
b:
	if l2 < 0 {
		goto g
	}
	f = l2
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if l4 < 0 {
		goto i
	}
	g = l4
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+52))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+8, b, l5)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto k
	}
	d = o
	goto a
c:
	e = l1
	goto d
e:
	if l3 != 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	goto f
g:
	j = Fn28022(m, l1)
	a = m.M
	f = j
	goto h
i:
	k = Fn28022(m, l3)
	a = m.M
	g = k
	goto j
k:
	return 0
}
func Fn24404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, u, e, f, c, g, q, h, r, v, s, w, b, i, x, j int32
	var t, k, l, y, n, o, p int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if e < 0 {
		goto c
	}
	f = e >> 5
d:
	if f <= l1 {
		p = l1
		goto a
	}
	c = l1
	g = d
	q = e
	h = l1 << 1
	r = f
e:
	if uint32(c) < uint32(r) {
		goto f
	}
	b = 65535
g:
	i = 0
	if b < i {
		j = i
		goto b
	}
	if uint32(b) <= 255 {
		goto h
	}
	if 27 < uint32(b-8206) {
		j = i
		goto b
	}
	j = base.B2i32(uint32(b-8232) < 4294967272)
b:
	t = j
i:
	if t == 0 {
		p = c
		goto a
	}
	k = c + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if n < 0 {
		goto j
	}
	o = n >> 5
k:
	if k < o {
		c = k
		g = l
		q = n
		h = h + 2
		r = o
		goto e
	}
	p = k
a:
	return p
c:
	f = u
	goto d
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if q&2 != 0 {
		goto l
	}
	s = v
m:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(s+h))))
	b = w
	goto g
l:
	s = g + 6
	goto m
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))))
	t = int32(uint32(x)>>2) & 1
	goto i
j:
	o = y
	goto k
}
func Fn24607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, k, a, e, f, g, h, l, n, i, o, j, d int32
	c = 0
	k = m.G0
	a = k - 32
	m.G0 = a
	if base.B2i32(l1 == c)&base.B2i32(l2 != c) != 0 {
		d = c
		goto a
	}
	if l4 < 0 {
		d = c
		goto a
	}
	if l4 != 0 {
		goto b
	}
	e = 1
c:
	if e == 0 {
		d = c
		goto a
	}
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+31)) = uint8(f)
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	if l3 != 0 {
		goto d
	}
	g = f
e:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = g
	if l3 != 0 {
		goto f
	}
	h = a + 31
g:
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23937096
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 0
	Fn24604(m, l0, l1, l2, a+8, a+4)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+20))
	i = 0
	o = *(*int32)(unsafe.Add(b, uint32(a)+4))
	if o <= i {
		goto i
	}
	j = i
j:
	d = j
a:
	m.G0 = a + 32
	return d
b:
	e = l3
	goto c
d:
	g = l4
	goto e
f:
	h = l3
	goto g
h:
	return 0
i:
	j = n
	goto j
}
func Fn24699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, c, d, i, e, f, j, k, l, g, n, o, p, q int32
	_, _ = j, p
	h = m.G0
	b = h - 80
	m.G0 = b
	if l1 < 0 {
		goto b
	}
	if l3 <= l1 {
		goto b
	}
	if l4 == 0 {
		goto c
	}
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24309316
	g = 1
	Fn26021(m, b+12, l4, g, g, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn26022(m, b+12, l2+l1<<6, l0, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26020(m, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
c:
	c = l2 + l1<<6
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if e < d {
		goto d
	}
	f = e >> 5
e:
	j = Fn26753(m, l0, c, d, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	f = i
	goto e
a:
	return
}
func Fn24958(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, e, g, h, c, i, d, j int32
	var k, l, n, o, p int64
	_ = g
	b = Fn25472(m, 88)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	return b
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23942868
	e = 4
	g = Fn26707(m, b+e, l0+e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23942976
	k = *(*int64)(unsafe.Add(a, uint32(l0)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = k
	c = Fn25472(m, 32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	p = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = 23921636
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	l = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	goto e
}
func Fn24997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, n, o, p, q, b, r, s, t, f, g, h, d, u, i int32
	var e, j, k int32
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l <= c {
		goto e
	}
	k = 0
f:
	return k
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 23936248 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < o {
		e = c
		goto a
	}
	switch l1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	j = 0
j:
	k = j
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	return 0
a:
	j = e
	goto j
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if r == 0 {
		e = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch s {
	case 0:
		h = 9357320
		goto c
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = q + 88
	goto b
i:
	b = l0 + 20
	goto b
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if p == 0 {
		goto m
	}
	b = l0 + 20
	goto b
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if u != 0 {
		goto n
	}
	i = 8454427
o:
	e = i
	goto a
c:
	d = h
	goto d
k:
	h = b + 19
	goto c
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if f != 0 {
		goto p
	}
	g = 9357320
q:
	d = g
	goto d
p:
	g = f
	goto q
n:
	i = d
	goto o
}
func Fn25015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, b, g, l, e, n, o, p, q, r, d, f, h, s, i int32
	var t, u, j, v, w, x, y, z, A int32
	_ = z
	k = m.G0
	c = k - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	b = c + 16
	g = base.B2i32(l3 == -1)
	l = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == 0 {
		goto g
	}
	if l3 < -1 {
		goto c
	}
	if base.B2i32(g == 0)&base.B2i32(l3 == -1) != 0 {
		goto c
	}
	if g == 0 {
		goto d
	}
	if l3 == -1 {
		goto d
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(e+l3<<1))))
	if o != 0 {
		goto c
	}
	d = l3
	f = 8
e:
	if d <= 1023 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = f | -32
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + base.B2i32(g != 0)
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if l0 == i {
		goto a
	}
	t = Fn12170(m, l0, 23893276, 23939880, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)+128))
	m.T0[x].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	z = Fn26714(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	m.G0 = c + 80
	return
g:
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(n)
	goto f
d:
	if l3 != -1 {
		d = l3
		f = 8
		goto e
	}
	q = Fn26959(m, e)
	a = m.M
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	d = q
	f = r
	goto e
c:
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto f
h:
	h = f&31 | d<<5
	goto i
b:
	return
j:
	v = *(*int32)(unsafe.Add(a, uint32(j)+132))
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, l0, b, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn25168(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, n, f, g, b, h, i, o, c, p, q, r, s, d, j int32
	var t, k, u, v, w, x int32
	e = 0
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23945344
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 0
	v = Fn25361(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = m.G0
	m.G0 = x + 32
	return v
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < g {
		goto e
	}
	k = f
f:
	Fn25474(m, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
e:
	b = 0
	h = g
	i = e
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	c = *(*int32)(unsafe.Add(a, uint32(o+b)))
	if c != 0 {
		goto h
	}
	d = h
i:
	j = i + 1
	if j < d {
		b = b + 4
		h = d
		i = j
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = t
	goto f
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		d = s
		goto i
	}
a:
	return 0
}
func Fn25176(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, i, b, j, k, l, c, n, o, p, d, q, r, s int32
	var e, t, u, v, w, x, y int32
	_ = w
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23945500
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn25474(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto j
	}
b:
	w = Fn26714(m, l0+20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = m.G0
	m.G0 = y + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32))(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto i
j:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[u].(func(*base.Module, int32))(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, i, b, j, e, k, l, f, n, o, p, q, g, r, s int32
	var t, u, d, v int32
	var w int64
	_, _ = k, n
	c = 0
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < c {
		goto c
	}
	b = Fn25362(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23948492
	e = 76
	k = Fn26707(m, b+e, l1+e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 140
	n = Fn26707(m, b+f, l1+f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = w
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+212)))
	*(*uint8)(unsafe.Add(a, uint32(b)+212)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if q == 0 {
		d = c
		goto b
	}
	g = Fn25472(m, 220)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	t = Fn25334(m, g, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
b:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	v = m.G0
	m.G0 = v + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn25422(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, i, j, c, d, k, b, l, h, n, e, f int32
	if 0 < l2 {
		goto c
	}
d:
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(g^2147483647) < uint32(l2) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2 + g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = j - c
	if l2 <= d {
		b = l2
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(k)
	if 0 < d {
		b = d
		goto a
	}
	e = d
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + f
	goto d
e:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2147483647
	return
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = l + c
	if l1 == h {
		e = b
		f = c
		goto b
	}
	if b != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = b
	f = n
	goto b
f:
	base.MemoryCopy(m, h, l1, b)
	goto g
}
func Fn25424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, c, d, h int32
	if l1 <= 80 {
		return l1 - 16
	}
	if uint32(l1) <= 107 {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		return e | l1<<8 - 20736
	}
	if uint32(l1) <= 125 {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		return f | (l1<<16 | g<<8) - 7077888
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l1 == 126 {
		return c<<8 | d<<16 | b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	return h | (c<<16 | d<<24 | b<<8)
}
func Fn25503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, l, n, o, p, e, f, q, r, s, t int32
	var g, u, v, w, c int32
	h = m.G0
	b = h - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+68))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = 0
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o == 0 {
		c = 1
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, f, p, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if g != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = s
	v = Fn25497(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v ^ 1
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	Fn26994(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, d, j, b, k, l, e, n, o, p, q, r, s, t int32
	var f, c, u int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i <= 0 {
		goto e
	}
	f = 0
f:
	c = f
b:
	u = m.G0
	m.G0 = u + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = Fn25472(m, 64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	b = Fn26707(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l <= 0 {
		goto h
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = 0
		goto b
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	c = 0
	goto b
i:
	Fn27083(m, e, b, 17470, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = base.B2i32(t <= 0)
	goto f
h:
	e = l0 + 4
	n = Fn27080(m, e, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 0 {
		goto i
	}
	goto c
	goto c
}
func Fn25526(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, l, n, d, e, o, b, f, g, h, i, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, j, C, D, E int32
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < k {
		goto a
	}
	c = Fn26417(m, 0, 8694641, l1, 17502, l0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < n {
		goto a
	}
	d = 0
	if c == d {
		b = d
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		b = d
		goto c
	}
	o = Fn26403(m, e)
	a = m.M
	b = o + e
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f <= 75 {
		goto d
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = Fn26382(m, g, g, b+f, h-f, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(0 < q) {
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		s = *(*int32)(unsafe.Add(a, uint32(b)+32))
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(s)
		t = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(t)
		u = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(u)
		v = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*uint16)(unsafe.Add(a, uint32(l0)+10)) = uint16(v)
		w = *(*int32)(unsafe.Add(a, uint32(b)+56))
		*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(w)
		x = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(x)
		y = *(*int32)(unsafe.Add(a, uint32(b)+60))
		*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(y)
		z = *(*int32)(unsafe.Add(a, uint32(b)+64))
		*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(z)
		A = *(*int32)(unsafe.Add(a, uint32(b)+68))
		*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(A)
		B = *(*int32)(unsafe.Add(a, uint32(b)+48))
		*(*uint16)(unsafe.Add(a, uint32(l0)+22)) = uint16(B)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b + h
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b + r
		j = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+26)) = uint16(j)
		C = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(C)
		D = *(*int32)(unsafe.Add(a, uint32(b)+52))
		*(*uint16)(unsafe.Add(a, uint32(l0)+30)) = uint16(D)
		E = int32(uint32(j)>>3) - 65
		*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(E)
	}
a:
	return
b:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	return
}
func Fn25659(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, d, e, f, j, g, h, k, i, l, a int32
	b = 0
	d = int32(*(*int8)(unsafe.Add(c, uint32(l0))))
	if uint32((d-48)&255) <= 9 {
		goto b
	}
	h = d - 65
	if 25 < uint32(h) {
		a = b
		goto a
	}
	k = int32(*(*int8)(unsafe.Add(c, uint32(l0)+1)))
	i = k - 65
	if 25 < uint32(i) {
		a = b
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if l != 0 {
		a = b
		goto a
	}
	a = h*26 + i + 1001
a:
	return a
b:
	e = int32(*(*int8)(unsafe.Add(c, uint32(l0)+1)))
	if uint32((e-58)&255) < 246 {
		a = b
		goto a
	}
	f = int32(*(*int8)(unsafe.Add(c, uint32(l0)+2)))
	if uint32((f-58)&255) < 246 {
		a = b
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if j != 0 {
		a = b
		goto a
	}
	g = 10
	return (d*g+e)*g + f - 5327
}
func Fn25683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q int32
	var c int64
	_, _, _ = j, n, p
	d = m.G0
	b = d - 144
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < e {
		goto b
	}
	if l4 != 0 {
		goto c
	}
	c = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn26716(m, b+80, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24309316
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+80, b+8, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn26740(m, b+8, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26714(m, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26714(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 16
	goto b
a:
	return
}
func Fn25864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, i, j, d, k, e, l, n, f, o, p, q, r, s int32
	var b, t int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	if 0 < l1 {
		goto d
	}
	if l1 < 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+56))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = r
a:
	t = m.G0
	m.G0 = t + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = l1
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+52))
	d = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if uint32(c) < 2 {
		b = d
		goto a
	}
	if d != -1 {
		c = c - 1
		goto f
	}
	b = d
	goto a
b:
	return 0
e:
	e = l1 + 1
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+48))
	f = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e == 0 {
		b = f
		goto a
	}
	if f != -1 {
		e = e + 1
		goto g
	}
	b = f
	goto a
}
func Fn25946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, l, f, n, g, c, o, d, h, p, i, q, r, j int32
	var s, t, u, v int32
	_ = t
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if k == 0 {
		goto a
	}
	b = l0 + 8
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if e&1 != 0 {
		goto c
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if f&1 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = base.I32_extend16_s(e)
	if g < 0 {
		goto d
	}
	c = g >> 5
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = base.I32_extend16_s(f)
	if d < 0 {
		goto f
	}
	h = d >> 5
g:
	if c != h {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d&2 != 0 {
		goto h
	}
	i = p
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if r&2 != 0 {
		goto j
	}
	j = q
k:
	s = Fn28009(m, j, i, c<<1)
	a = m.M
	if base.B2i32(s == 0) == 0 {
		goto a
	}
l:
	t = Fn26720(m, l3, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return l3
a:
	Fn26696(m, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	return l3
c:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if l&1 != 0 {
		goto l
	}
	goto a
d:
	c = n
	goto e
f:
	h = o
	goto g
h:
	i = l1 + 6
	goto i
j:
	j = l0 + 14
	goto k
b:
	return 0
}
func Fn26082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, i, j, k, f, e, g, l, n, o, h, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 != d {
		goto b
	}
c:
	Fn26081(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if l1 < 0 {
		c = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if k <= l1 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	e = f + l1*12
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2 != 0 {
		goto e
	}
f:
	if l3 != 0 {
		goto g
	}
h:
	c = int32(uint32(g) >> 31)
a:
	return c
b:
	if d == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != d {
		c = b
		goto a
	}
	goto c
d:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g & 2147483647
	goto f
g:
	if l1 != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = o
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e-8)))
	h = l - n
	goto j
}
func Fn26155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, c, j, k, l, n, d, e, f, g, o, p, q, h int32
	b = l1
	i = m.G0
	c = i - 16
	m.G0 = c
	if uint32(b) <= 16383 {
		goto a
	}
	d = int32(uint32(b) >> 16)
	if 1073676288 <= uint32(b) {
		goto b
	}
	e = b
	f = d | 16384
	g = 2
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(e)
	o = f | l2<<15
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(o)
	p = Fn26151(m, l0, c+10, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	h = p
e:
	m.G0 = c + 16
	return h
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+60))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l2<<15|b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		h = l
		goto e
	}
d:
	return 0
b:
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(b)
	e = d
	f = 32767
	g = 3
	goto c
}
func Fn26182(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b <= f {
		d = 65535
	} else {
		g = 1
		e = b - g
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
		h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		c = int32(*(*uint16)(unsafe.Add(a, uint32(h+e<<(uint(g)%32)))))
		if e <= f {
			d = c
		} else {
			if c&64512 != 56320 {
				d = c
			} else {
				i = int32(*(*uint16)(unsafe.Add(a, uint32(h+b<<1-4))))
				if i&64512 != 55296 {
					d = c
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - 2
					d = c + i<<10 - 56613888
				}
			}
		}
	}
	return d
}
func Fn26332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, b, h, i, e, j, f, k, l, n, o, p, d int32
	var q, r int64
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c < h {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+528)) = q
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1)+520)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l1 + 520
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+34)) = uint8(j)
	f = 260
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn26194(m, l, l1+f, b+12, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	d = l1
a:
	m.G0 = b + 16
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 536
	d = c
	goto a
c:
	return 0
}
func Fn26402(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var d, b float64
	var c, i, j, e, f, g, h, k int32
	d = float64(0)
	c = Fn26400(m, l0, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < j {
		b = d
		goto a
	}
	switch l1 {
	case 0:
		e = 4
		f = c
		goto b
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	return float64(0)
c:
	return float64(0)
a:
	return b
b:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 <= uint32(g) {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e)))
	if h < 2 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[192])))
	b = base.F64_div(base.F64_convert_i32_u(h), base.F64_convert_i32_s(k))
	goto a
d:
	e = 12
	f = c + 8
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	return float64(0)
}
func Fn26588(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, K, b, L, N, O, h, f, r, s, P, Q, R, t, u, v int32
	var w, i, x, j, k, y, d, z, c, S, T, U, l, g, A, B int32
	var V, W, X, C, D, E, F, n, G, o, p, H, e, I, Y, Z int32
	var q, aa, ab, ac, ad int32
	_ = T
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24308748
	b = *(*int32)(unsafe.Add(a, _consts[193]))
	Fn26557(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
l:
	N = Fn26585(m, l0, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto l
	}
	h = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	r = f & 128
	s = f & 15
	if s == h {
		j = h
		k = h
		goto b
	}
	P = 25711912
	Q = *(*int32)(unsafe.Add(a, _consts[174]))
	if Q != P {
		goto m
	}
n:
	R = *(*int32)(unsafe.Add(a, _consts[175]))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if R != t&1073741823 {
		goto d
	}
	if f&3 != 1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u - 1
o:
	c = *(*int32)(unsafe.Add(a, _consts[193]))
	Fn26557(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn26585(m, l0, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	A = g & 128
	B = g & 15
	if B == l {
		o = l
		p = l
		goto c
	}
	V = 25711912
	W = *(*int32)(unsafe.Add(a, _consts[174]))
	if W != V {
		goto p
	}
q:
	X = *(*int32)(unsafe.Add(a, _consts[175]))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X != C&1073741823 {
		goto f
	}
	if g&3 != 1 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if D == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D - 1
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26438(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto s
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ad = m.G0
	m.G0 = ad + 32
	return l0
k:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	goto o
b:
	y = b + 4
t:
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if d == d {
		goto u
	}
	z = d
v:
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if d != d {
		goto t
	}
	if s == 0 {
		goto i
	}
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = 0
i:
	goto d
m:
	Fn27835(m)
	a = m.M
	goto n
e:
	if r != 0 {
		goto w
	}
x:
	v = t << 1 & (f << 29) >> 31 & 2147483647
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	x = 25711912
	if i == 25711984 {
		j = v
		k = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i-4))) = w
	j = v
	k = x
	goto b
w:
	*(*int32)(unsafe.Add(a, _consts[176])) = b + 16
	goto x
u:
	z = j
	goto v
f:
	goto r
c:
	H = c + 4
y:
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	if e == e {
		goto z
	}
	I = e
A:
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if e != e {
		goto y
	}
	if B == 0 {
		goto j
	}
	if A == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = 0
j:
	goto f
p:
	Fn27835(m)
	a = m.M
	goto q
g:
	if A != 0 {
		goto B
	}
C:
	E = C << 1 & (g << 29) >> 31 & 2147483647
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	G = 25711912
	if n == 25711984 {
		o = E
		p = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n-4))) = F
	o = E
	p = G
	goto c
B:
	*(*int32)(unsafe.Add(a, _consts[176])) = c + 16
	goto C
z:
	I = o
	goto A
s:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m.T0[ab].(func(*base.Module, int32))(m, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn26663(m *base.Module) int32 {
	a := m.M
	var b, e, j, k, l, f, c, g, n, o, p, h, d, q, r, i int32
	b = -564
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	if e != 0 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = 0
	f = b + 12
	if f != 0 {
		b = f
		goto c
	}
	c = -304
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	if g != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))) = 0
	h = c + 4
	if h != 0 {
		c = h
		goto f
	}
	d = -108
h:
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	Fn25474(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196]))) = 0
	i = d + 4
	if i != 0 {
		d = i
		goto h
	}
	return 1
d:
	j = Fn26607(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn24939(m, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	return 0
g:
	n = Fn26607(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn24939(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, c, n, x, o, I, e, J, p, f, K, d, y, z, L int32
	var g, A, N, q, h, r, B, C, D, i, j, O, E, F, s, t int32
	var k, G, P, u, l, H, v int32
	w = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == c {
		goto d
	}
	if b == 0 {
		v = w
		goto b
	}
	if c == 0 {
		v = w
		goto b
	}
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if x&1 != 0 {
		goto e
	}
	o = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n < o {
		goto f
	}
	e = n >> 5
g:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = base.I32_extend16_s(x)
	if p&2 != 0 {
		goto h
	}
	f = J
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p < 0 {
		goto j
	}
	d = p >> 5
k:
	y = 0
	if y < d {
		goto l
	}
	z = y
m:
	L = m.G0
	g = L - 16
	m.G0 = g
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if A&1 != 0 {
		l = 255
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = base.I32_extend16_s(A)
	if q < 0 {
		goto n
	}
	h = q >> 5
o:
	if o < h {
		goto p
	}
	r = h
q:
	B = h - r
	if e < B {
		goto r
	}
	C = B
s:
	D = 0
	if D <= e {
		goto t
	}
	i = D
u:
	if f != 0 {
		goto v
	}
	j = 0
w:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q&2 != 0 {
		goto x
	}
	E = O
y:
	F = r<<1 + E
	if f != 0 {
		goto z
	}
	s = 0
A:
	t = f + s<<1
	if F != t {
		goto B
	}
	if j < 0 {
		goto C
	}
	u = j
D:
	if i == u {
		goto c
	}
	l = int32(uint32(i-u)>>24) | 1
a:
	m.G0 = g + 16
	H = base.I32_extend8_s(l)
E:
	v = base.B2i32(H == 0)
b:
	return v
d:
	return 1
e:
	H = (n ^ -1) & 1
	goto E
f:
	e = I
	goto g
h:
	f = c + 6
	goto i
j:
	d = K
	goto k
l:
	z = d
	goto m
n:
	h = N
	goto o
p:
	r = o
	goto q
r:
	C = e
	goto s
t:
	i = C
	goto u
v:
	j = z
	goto w
c:
	l = 0
	goto a
x:
	E = b + 6
	goto y
z:
	s = d & (d >> 31)
	goto A
B:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	G = Fn26940(m, F, i, t, j, 65536, k, k, g+12)
	a = m.M
	if G == k {
		goto c
	}
	l = int32(uint32(G)>>24) | 1
	goto a
C:
	P = Fn26959(m, t+s<<1)
	a = m.M
	u = P
	goto D
}
func Fn26779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, d, i, j, k, e, l, n, o, p, f, q, r, s, c int32
	var t, b, u int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto d
	}
	if l1 <= 4095 {
		goto e
	}
	if uint32(l1) <= 4122 {
		goto f
	}
	if l1 != 8192 {
		goto g
	}
	if uint32(l0) <= 55295 {
		goto h
	}
	if uint32(l0) <= 65535 {
		goto i
	}
	if 1114111 < uint32(l0) {
		c = 4756
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[198]))))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+r<<1)+uint32(_consts[199]))))
	c = l0&31 + s<<2
b:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[199]))))
	b = int32(1) << (uint(t&31) % 32)
a:
	u = m.G0
	m.G0 = u + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 75 < uint32(l1) {
		goto j
	}
	d = l1 * 12
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, d+24309568, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	b = j
	goto a
j:
	b = 0
	goto a
c:
	return 0
f:
	e = l1 * 20
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, e+24228560, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	b = n
	goto a
g:
	b = 0
	goto a
h:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[199]))))
	c = l0&31 + p<<2
	goto b
i:
	if uint32(l0) < 56320 {
		goto k
	}
	f = 0
l:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+f)+uint32(_consts[199]))))
	c = l0&31 + q<<2
	goto b
k:
	f = 640
	goto l
}
func Fn26865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, O, b, w, x, y, z, c, A, d, e, i, B, j, f, k int32
	var P, C, D, E, l, n, Q, o, F, G, g, p, H, q, h, r int32
	var R, I, J, K, s, t, S, u, L, N int32
	v = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	c = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	d = *(*int32)(unsafe.Add(a, uint32(b+12)))
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if d == e {
		goto e
	}
	i = 0
	if d == i {
		o = i
		goto a
	}
	if e == 0 {
		o = i
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if B == 0 {
		l = e
		n = v
		goto b
	}
	j = B
	f = e
	k = d + 1
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if P != j&255 {
		goto g
	}
	C = 1
	D = f + C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if E != 0 {
		j = E
		f = D
		k = k + C
		goto f
	}
	l = D
	n = v
b:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	o = base.B2i32(Q == n&255)
a:
	F = o
h:
	if F != 0 {
		goto i
	}
	N = 0
j:
	m.G0 = b + 32
	return N
e:
	F = 1
	goto h
g:
	l = f
	n = j
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	G = 0
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if g == c {
		goto k
	}
	p = 0
	if g == p {
		u = p
		goto c
	}
	if c == 0 {
		u = p
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if H == 0 {
		s = c
		t = G
		goto d
	}
	q = H
	h = c
	r = g + 1
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if R != q&255 {
		goto m
	}
	I = 1
	J = h + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if K != 0 {
		q = K
		h = J
		r = r + I
		goto l
	}
	s = J
	t = G
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	u = base.B2i32(S == t&255)
c:
	L = u
n:
	N = base.B2i32(L != 0)
	goto j
k:
	L = 1
	goto n
m:
	s = h
	t = q
	goto d
}
func Fn26947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, O, h, P, Q, i, R, S, v, T, b, e, j, U, w, q int32
	var r, x, V, y, z, A, B, C, D, E, c, d, F, W, G, X int32
	var H, Y, I, Z, k, aa, ab, ac, ad, J, ae, l, af, K, f, ag int32
	var g, n, ah, s, t, L, o, N, ai, p int32
	u = 0
	O = m.G0
	h = O - 16
	m.G0 = h
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	i = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, l0, h+12, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if i == 0 {
		p = u
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < S {
		p = u
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v < 0 {
		goto f
	}
	b = v
g:
	e = l0 + 4
	j = Fn26718(m, e, b+1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	if b <= 0 {
		goto c
	}
	w = b & 7
	if w == 0 {
		goto i
	}
	q = i
	r = j
	x = w
j:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(V)
	y = r + 2
	z = 1
	A = q + z
	B = x - z
	if B != 0 {
		q = A
		r = y
		x = B
		goto j
	}
	C = A
	D = y
	E = b & -8
k:
	if uint32(b) < 8 {
		goto c
	}
	c = C
	d = D
	F = E + 8
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(W)
	G = 2
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	*(*uint16)(unsafe.Add(a, uint32(d+G))) = uint16(X)
	H = 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c+G))))
	*(*uint16)(unsafe.Add(a, uint32(d+H))) = uint16(Y)
	I = 6
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	*(*uint16)(unsafe.Add(a, uint32(d+I))) = uint16(Z)
	k = 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c+H))))
	*(*uint16)(unsafe.Add(a, uint32(d+k))) = uint16(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(ad)
	J = F - k
	if k < J {
		c = c + k
		d = d + 16
		F = J
		goto l
	}
c:
	ae = 0
	*(*uint16)(unsafe.Add(a, uint32(j+b<<1))) = uint16(ae)
	if b < -1 {
		goto d
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if l&16 == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = l & 2
	if K != 0 {
		goto m
	}
	f = af
n:
	if b == -1 {
		goto o
	}
	if b < f {
		goto p
	}
	L = f
q:
	o = L
r:
	if o <= 1023 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	N = l | -32
t:
	ai = N & 65519
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ai)
d:
	p = e
a:
	m.G0 = h + 16
	return p
b:
	return 0
f:
	T = Fn28022(m, i)
	a = m.M
	b = T
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	p = 0
	goto a
i:
	C = i
	D = j
	E = b
	goto k
m:
	f = 29
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if K != 0 {
		goto u
	}
	g = ag
v:
	if f <= 0 {
		t = g
		goto e
	}
	n = g
w:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if ah == 0 {
		t = n
		goto e
	}
	s = n + 2
	if uint32(s) < uint32(g+f<<1) {
		n = s
		goto w
	}
	t = s
e:
	o = (t - g) >> 1
	goto r
u:
	g = l0 + 10
	goto v
p:
	L = b
	goto q
s:
	N = l&31 | o<<5
	goto t
}
func Fn26989(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var f, g, j, d, c, k, h, l, n, i, o, p, b int32
	var e, q, r int64
	f = -1
	e = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if l1 < e {
		c = f
		goto b
	}
	q = int64(*(*int32)(unsafe.Add(a, uint32(l0)+28)))
	if e+q <= l1 {
		c = f
		goto b
	}
	g = base.I32_wrap_i64(l1 - e)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(j+g<<1))))
	if d&63488 != 55296 {
		b = d
		goto a
	}
	c = d
b:
	Fn26986(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if l1 < r {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l <= h {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(n+h<<1))))
	if i&63488 != 55296 {
		b = i
		goto a
	}
	o = Fn26988(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	b = o
a:
	return b
c:
	return 0
}
func Fn27067(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, l, e, f, c, g, n, h, o, p, q, d, i, r int32
	var s, t int32
	b = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < b {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24331716
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e <= 0 {
		goto a
	}
	f = e
	c = b
	g = b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(n+c)))
	if h != 0 {
		goto d
	}
	d = f
e:
	i = g + 1
	if i < d {
		f = d
		c = c + 4
		g = i
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn25474(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	t = m.G0
	m.G0 = t + 32
	return l0
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[o].(func(*base.Module, int32))(m, h)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = q
		goto e
	}
f:
	return 0
}
func Fn27122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, g, d, e, f, l, b, h, i, j int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c == 0 {
		goto a
	}
	if c != 42 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if k != 58 {
		goto b
	}
	return l0 + 2
a:
	return 0
b:
	g = l0
	d = l1
	e = c
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	l = base.B2i32(e&255 == 92)
	b = g + l
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h != 58 {
		goto c
	}
	if e&255 == 92 {
		goto c
	}
	if f == 0 {
		return b + 1
	}
c:
	if f == 0 {
		goto a
	}
	if h != f {
		goto a
	}
	i = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if j != 0 {
		g = b + i
		d = d + i
		e = j
		goto d
	}
	goto a
	goto a
}
func Fn27207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, i, j, k, l, d, n, o, f, p, q, g, h int32
	var e int64
	c = m.G0
	b = c + -64
	m.G0 = b
	i = Fn27203(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	e = 4294967300
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	d = Fn27176(m, l0, l, c+-52, c+-56, c+-48, 3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+28))
	f = o
d:
	Fn27143(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 1 {
		goto e
	}
	g = q
f:
	h = g
g:
	m.G0 = b - -64
	return h
a:
	return 0
b:
	h = -1
	goto g
c:
	f = 7
	goto d
e:
	g = -1
	goto f
}
func Fn27209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, b, j, k, l, f, n, c, o, p, g, q, r, h, d int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	j = Fn27203(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 0 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	f = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967300
	c = Fn27176(m, l0, f, b+16, b+12, b+20, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = p
e:
	Fn27143(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == 1 {
		goto f
	}
	h = 0
g:
	d = h
b:
	m.G0 = b + 32
	return d
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8792438
	Fn27228(m, l0, 8566178, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = e
	goto b
d:
	g = 7
	goto e
f:
	h = r
	goto g
}
func Fn27266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, aj, N, ak, al, s, am, an, ao, ap, aq, b, O, P, Q, t int32
	var u, i, R, v, S, w, x, j, T, y, U, k, z, l, V, A int32
	var W, B, X, c, d, e, h, ar, C, n, o, D, Y, E, Z, aa int32
	var F, p, q, G, ab, ac, ad, H, r, I, ae, J, af, ag, K, f int32
	var g, as, at, ah, L, au int32
	_ = ao
	ai = m.G0
	m.G0 = ai - 32
	aj = m.G0
	if aj < 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, _consts[201]))
	if N != 0 {
		goto k
	}
	if l3 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	if s == 0 {
		goto c
	}
	am = Fn28022(m, s)
	a = m.M
	if uint32(l1) < uint32(am+1) {
		goto l
	}
	b = s
m:
	if (l0^b)&3 != 0 {
		goto n
	}
	O = 0
	P = base.B2i32(l1 != O)
	if b&3 == O {
		goto o
	}
	if l1 == 0 {
		goto p
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	if Q == 0 {
		goto q
	}
	t = 1
	u = l0 + t
	i = l1 - t
	R = 0
	v = b + t
	if v&3 == R {
		goto d
	}
	if i == 0 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(S)
	if S == 0 {
		f = i
		g = u
		goto a
	}
	w = 2
	x = l0 + w
	j = l1 - w
	T = 0
	y = b + w
	if y&3 == T {
		goto e
	}
	if j == 0 {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(U)
	if U == 0 {
		f = j
		g = x
		goto a
	}
	k = 3
	z = l0 + k
	l = l1 - k
	V = 0
	A = b + k
	if A&k == V {
		goto f
	}
	if l == 0 {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(W)
	if W == 0 {
		f = l
		g = z
		goto a
	}
	B = 4
	X = l1 - B
	c = X
	d = l0 + B
	e = b + B
	h = base.B2i32(X != 0)
b:
	if h == 0 {
		K = d
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ar == 0 {
		goto r
	}
	if uint32(c) < 4 {
		p = c
		q = d
		G = e
		goto h
	}
	C = c
	n = d
	o = e
s:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = -2139062144
	if (16843008-D|D)&Y != Y {
		ab = C
		ac = n
		ad = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	E = 4
	Z = n + E
	aa = o + E
	F = C - E
	if 3 < uint32(F) {
		C = F
		n = Z
		o = aa
		goto s
	}
	p = F
	q = Z
	G = aa
h:
	if p == 0 {
		K = q
		goto g
	}
	ab = p
	ac = q
	ad = G
t:
	H = ab
	r = ac
	I = ad
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ae)
	if ae == 0 {
		goto v
	}
	J = 1
	af = r + J
	ag = H - J
	if ag != 0 {
		H = ag
		r = af
		I = I + J
		goto u
	}
	K = af
g:
	f = 0
	g = K
a:
	if f != 0 {
		goto w
	}
x:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+l1-1))) = uint8(as)
	at = Fn28022(m, l0)
	a = m.M
	L = at
i:
	au = m.G0
	m.G0 = au + 32
	return L
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ak = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		L = ak
		goto i
	}
y:
	return 0
c:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ah)
	L = ah
	goto i
l:
	an = *(*int32)(unsafe.Add(a, _consts[21]))
	ao = Fn27383(m, an, 9324994, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	b = aq
	goto m
n:
	p = l1
	q = l0
	G = b
	goto h
o:
	c = l1
	d = l0
	e = b
	h = P
	goto b
p:
	c = l1
	d = l0
	e = b
	h = P
	goto b
q:
	f = l1
	g = l0
	goto a
d:
	c = i
	d = u
	e = v
	h = base.B2i32(i != R)
	goto b
e:
	c = j
	d = x
	e = y
	h = base.B2i32(j != T)
	goto b
f:
	c = l
	d = z
	e = A
	h = base.B2i32(l != V)
	goto b
r:
	f = c
	g = d
	goto a
v:
	f = H
	g = r
	goto a
w:
	base.MemoryFill(m, g, int32(0), f)
	goto x
}
func Fn27352(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, f, a, g, h, b int32
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	e = base.I32_extend8_s(d)
	switch d - 142 {
	case 0:
		a = 2
		goto a
	case 1:
		goto c
	default:
	}
	if 0 <= e {
		goto d
	}
	f = 2
e:
	a = f
a:
	if l1 < a {
		b = -1
		goto b
	}
	if 0 <= e {
		goto f
	}
	if uint32(a) <= 1 {
		goto g
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if uint32((g+95)&255) < 94 {
		goto h
	}
i:
	b = -1
b:
	return b
c:
	a = 3
	goto a
d:
	f = 1
	goto e
f:
	return a
g:
	return a
h:
	if a != 3 {
		goto j
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if uint32((h+95)&255) < 94 {
		b = a
		goto b
	}
	goto i
j:
	return a
}
func Fn27471(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var a, d, e, h, f, i, j, k, l, c, n, b int32
	a = 0
	d = int32(*(*uint8)(unsafe.Add(g, uint32(l0))))
	if uint32((d-58)&255) < 246 {
		b = a
		goto a
	}
	e = a
	h = d
	f = a
b:
	if 429496729 < uint32(f) {
		b = a
		goto a
	}
	i = h&255 - 48
	j = f * 10
	if uint32(j^-1) < uint32(i) {
		b = a
		goto a
	}
	k = i + j
	l = 1
	c = e + l
	n = int32(*(*uint8)(unsafe.Add(g, uint32(l0+e+l))))
	if 245 < uint32((n-58)&255) {
		e = c
		h = n
		f = k
		goto b
	}
	if c == 0 {
		b = a
		goto a
	}
	if base.B2i32(d == 48)&base.B2i32(c != 1) != 0 {
		b = a
		goto a
	}
	*(*int32)(unsafe.Add(g, uint32(l1))) = k
	b = l0 + c
a:
	return b
}
func Fn27475(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.M
	var d, g, a, h, e, i, j, f, c int32
	d = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	base.MemoryFill(m, l0, d, int32(128))
	if base.B2i32(uint32(l4) < 2147483649)&base.B2i32(uint64(l2|l3) <= 4294967295) == d {
		goto c
	}
	if base.B2i32(8191 < uint32(l4))&base.B2i32(l3 != 0) == 0 {
		goto d
	}
	Fn27541(m, a, 16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	i = Fn27472(m, base.I32_wrap_i64(l3), int32(uint32(l4)>>10), 1, l1, base.I32_wrap_i64(l2), a, 16, e, 32, l0, 128, 2)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto e
	}
	f = e
f:
	c = f
b:
	m.G0 = a + 16
	return c
c:
	*(*int32)(unsafe.Add(b, _consts[38])) = 22
	c = -1
	goto b
d:
	*(*int32)(unsafe.Add(b, _consts[38])) = 28
	c = -1
	goto b
a:
	return 0
e:
	f = -1
	goto f
}
func Fn27708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, i, j, b, d, e int32
	var k, g, l, f int64
	_ = l
	h = m.G0
	c = h - 16
	m.G0 = c
	k = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	g = m.T0[l1].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, l0, l2, c+8, 8, 14)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if g < 0 {
		goto c
	}
	b = Fn28044(m, 64)
	a = m.M
	if b == 0 {
		goto d
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967296
	Fn1631(m, b+12)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(d)
e:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g & 9223372036854726911
	e = b
b:
	m.G0 = c + 16
	return e
a:
	return 0
c:
	if l3 != 0 {
		goto g
	}
h:
	l = m.T0[l1].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, l0, l2, l3, 12, 4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	goto h
d:
	Fn27619(m, l3, 14, 0)
	a = m.M
	goto e
f:
	e = 0
	goto b
}
func Fn27824(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, f, A, g, B, C, h, D, d, p, E, q, F, G, H, r int32
	var s, I, t, J, k, K, c, l, e, X, L, b, N, Y, O, n int32
	var i, P, u, v, Q, Z, R, S, T, j, w, U, x, V, y, o int32
	var W int32
	if l0 == 0 {
		goto d
	}
	if l0&3 == 0 {
		d = l0
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z == 0 {
		goto j
	}
	if z != 61 {
		goto k
	}
	l = l0
e:
	if l == l0 {
		goto d
	}
	e = l - l0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	if X == 0 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	return
l:
	L = Fn28022(m, l1)
	a = m.M
	b = Fn28044(m, e+L+2)
	a = m.M
	if b == 0 {
		goto m
	}
	if e != 0 {
		goto n
	}
o:
	N = e + b
	Y = 61
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(Y)
	O = L + 1
	if O != 0 {
		goto p
	}
q:
	n = 0
	Fn27800(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[202]))
	if i == n {
		j = n
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P == 0 {
		j = n
		goto f
	}
	u = i
	v = P
	Q = n
r:
	Z = Fn28025(m, b, v, e+1)
	a = m.M
	if Z == 0 {
		goto s
	}
	R = Q + 1
	S = u + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		u = S
		v = T
		Q = R
		goto r
	}
	j = R
f:
	w = j << 2
	U = w + 8
	x = *(*int32)(unsafe.Add(a, _consts[203]))
	if x == i {
		goto t
	}
	y = Fn28044(m, U)
	a = m.M
	if y == 0 {
		goto g
	}
	if j == 0 {
		goto h
	}
	if w == 0 {
		goto h
	}
	base.MemoryCopy(m, y, i, w)
h:
	Fn28045(m, x)
	a = m.M
	o = y
u:
	*(*int32)(unsafe.Add(a, _consts[203])) = o
	*(*int32)(unsafe.Add(a, _consts[202])) = o
	W = o + j<<2
	*(*int32)(unsafe.Add(a, uint32(W))) = b
	*(*int32)(unsafe.Add(a, uint32(W+4))) = 0
	if b != 0 {
		goto v
	}
c:
	return
a:
	l = c
	goto e
b:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	E = -2139062144
	if (16843008-p|p)&E != E {
		t = d
		goto i
	}
	q = d
	F = p
w:
	G = F ^ 1027423549
	H = -2139062144
	if (16843008-G|G)&H != H {
		t = q
		goto i
	}
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	I = -2139062144
	if (16843008-s|s)&I == I {
		q = r
		F = s
		goto w
	}
	t = r
i:
	J = t - 1
x:
	k = J + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if K == 0 {
		c = k
		goto a
	}
	if K != 61 {
		J = k
		goto x
	}
	c = k
	goto a
k:
	f = l0 + 1
	if f&3 == 0 {
		goto y
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A == 0 {
		c = f
		goto a
	}
	if A == 61 {
		c = f
		goto a
	}
	g = l0 + 2
	if g&3 == 0 {
		goto z
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if B == 0 {
		c = g
		goto a
	}
	if B == 61 {
		c = g
		goto a
	}
	C = 3
	h = l0 + C
	if h&C == 0 {
		goto A
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D == 0 {
		c = h
		goto a
	}
	if D == 61 {
		c = h
		goto a
	}
	d = l0 + 4
	goto b
j:
	l = l0
	goto e
y:
	d = f
	goto b
z:
	d = g
	goto b
A:
	d = h
	goto b
m:
	return
n:
	base.MemoryCopy(m, b, l0, e)
	goto o
p:
	base.MemoryCopy(m, N+1, l1, O)
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	Fn27823(m, v, b)
	a = m.M
	goto c
g:
	Fn28045(m, b)
	a = m.M
	goto c
t:
	V = Fn28047(m, x, U)
	a = m.M
	if V != 0 {
		o = V
		goto u
	}
	goto g
v:
	Fn27823(m, 0, b)
	a = m.M
	goto c
}
func Fn27835(m *base.Module) {
	a := m.M
	var b, c, d int32
	b = 25711912
	*(*int32)(unsafe.Add(a, _consts[174])) = b
	*(*int32)(unsafe.Add(a, _consts[204])) = 0
	c = 8388608
	*(*int32)(unsafe.Add(a, _consts[205])) = c
	*(*int32)(unsafe.Add(a, _consts[206])) = c
	d = *(*int32)(unsafe.Add(a, _consts[207]))
	*(*int32)(unsafe.Add(a, _consts[208])) = d
	*(*int32)(unsafe.Add(a, _consts[209])) = c
	*(*int32)(unsafe.Add(a, _consts[210])) = b
	*(*int32)(unsafe.Add(a, _consts[211])) = b
	return
}
func Fn27876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, ar, p, O, b, P, f, Q, d, R, q, r, S, g, s, h int32
	var t, T, U, V, W, as, at, u, au, v, av, X, aw, w, x, Y int32
	var Z, y, ax, aa, z, i, ab, ay, A, ac, c, ad, j, ae, e, af int32
	var B, C, ag, k, D, l, E, ah, ai, aj, ak, az, aA, F, aB, G int32
	var aC, al, aD, H, I, am, an, J, aE, ao, K, n, aF, ap, L, aG int32
	var aq, o int32
	N = 24461616
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ar != 0 {
		goto j
	}
	p = N
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	b = N
	P = 117
l:
	if O == 0 {
		U = b
		goto a
	}
	f = O
	Q = P
	d = p
	R = b
b:
	q = f | 32
	if 244 < uint32((f-59)&255) {
		g = d
		s = q
		goto c
	}
	if 228 < uint32((q-124)&255) {
		g = d
		s = q
		goto c
	}
	r = d + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if S != 0 {
		f = S
		d = r
		goto b
	}
	g = r
	s = 32
c:
	if s&255 != Q {
		goto d
	}
	h = R + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if t == 0 {
		U = h
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if T != 0 {
		f = t
		Q = T
		d = g + 1
		R = h
		goto b
	}
	V = t
	W = h
m:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if V != as {
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if at != 0 {
		goto n
	}
	X = b
o:
	i = X - 24461615
p:
	if i == -1 {
		goto e
	}
	ab = 24461616
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ay != 0 {
		goto q
	}
	A = ab
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	c = ab
	ad = 117
s:
	if ac == 0 {
		ai = c
		goto f
	}
	j = ac
	ae = ad
	e = A
	af = c
g:
	B = j | 32
	if 244 < uint32((j-59)&255) {
		k = e
		D = B
		goto h
	}
	if 228 < uint32((B-124)&255) {
		k = e
		D = B
		goto h
	}
	C = e + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ag != 0 {
		j = ag
		e = C
		goto g
	}
	k = C
	D = 32
h:
	if D&255 != ae {
		goto i
	}
	l = af + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if E == 0 {
		ai = l
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah != 0 {
		j = E
		ae = ah
		e = k + 1
		af = l
		goto g
	}
	aj = E
	ak = l
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if aj != az {
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aA != 0 {
		goto u
	}
	al = c
v:
	n = al - 24461615
w:
	if n == -1 {
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[212]))))
	if uint32(aF) < 216 {
		goto x
	}
e:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	return -1
x:
	ap = 1
	L = i<<(uint(ap)%32) | n<<16 | ap
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[212]))))
	aq = aG - 202
	if 8 < uint32(aq) {
		goto y
	}
	if int32(1)<<(uint(aq)%32)&263 == 0 {
		goto z
	}
	o = Fn28044(m, 8)
	a = m.M
	if o == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	return o
j:
	p = l0
	goto k
B:
	i = -1
	goto p
d:
	aw = Fn28022(m, b)
	a = m.M
	w = aw + b
	x = w + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if Y == 0 {
		goto C
	}
	aa = x
	z = Y
D:
	if z != 0 {
		b = aa
		P = z
		goto l
	}
	goto B
a:
	V = 0
	W = U
	goto m
n:
	u = b
E:
	au = Fn28022(m, u)
	a = m.M
	v = au + u + 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if av != 0 {
		u = v
		goto E
	}
	X = v
	goto o
C:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	if 128 < uint32(Z) {
		goto F
	}
	y = x + Z*-5 + 322
G:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aa = y
	z = ax
	goto D
F:
	y = w + 3
	goto G
q:
	A = l1
	goto r
H:
	n = -1
	goto w
i:
	aD = Fn28022(m, c)
	a = m.M
	H = aD + c
	I = H + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if am == 0 {
		goto I
	}
	ao = I
	K = am
J:
	if K != 0 {
		c = ao
		ad = K
		goto s
	}
	goto H
f:
	aj = 0
	ak = ai
	goto t
u:
	F = c
K:
	aB = Fn28022(m, F)
	a = m.M
	G = aB + F + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aC != 0 {
		F = G
		goto K
	}
	al = G
	goto v
I:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	if 128 < uint32(an) {
		goto L
	}
	J = I + an*-5 + 322
M:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ao = J
	K = aE
	goto J
L:
	J = H + 3
	goto M
y:
	return L
z:
	return L
A:
	return -1
}
func Fn27879(m *base.Module, l0 int32) int32 {
	q := m.M
	var i, j, a, b, c, k, l, r, d, e, f, n, o, g, p, h int32
	_ = r
	i = 28711
	if l0 == i {
		h = 17005
		goto a
	}
	j = 3439
	a = i
	b = 6879
	c = j
	k = j
	l = 0
b:
	if b == 1 {
		h = 0
		goto a
	}
	r = base.B2i32(uint32(l0) < uint32(a))
	if uint32(l0) < uint32(a) {
		goto c
	}
	d = k
d:
	if uint32(l0) < uint32(a) {
		goto e
	}
	e = b - c
f:
	f = 1
	n = int32(uint32(e) >> (uint(f) % 32))
	o = d + n
	g = int32(*(*uint16)(unsafe.Add(q, uint32(o<<(uint(f)%32))+uint32(_consts[213]))))
	p = int32(*(*uint16)(unsafe.Add(q, uint32(int32(uint32(g)>>8)*188+g&255<<(uint(f)%32))+uint32(_consts[214]))))
	if l0 != p {
		a = p
		b = e
		c = n
		k = o
		l = d
		goto b
	}
	h = g + 8481
a:
	return h
c:
	d = l
	goto d
e:
	e = c
	goto f
}
func Fn27894(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, d, e float64
	b = float64(1)
	a = base.F64_mul(l0, l0)
	c = base.F64_mul(a, float64(0.5))
	d = base.F64_sub(b, c)
	e = base.F64_mul(a, a)
	return base.F64_add(d, base.F64_add(base.F64_sub(base.F64_sub(b, d), c), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, l1))))
}
func Fn27899(m *base.Module, l0 float64) float64 {
	c := m.M
	var a, B, l, n, C, b, p, D, e, E, F, G, h, H, I, q float64
	var J, K, L, r, d, N, O, ae, af, ag, P, Q, R, ah, ai, i float64
	var s, aj, ak, al, am, an, t, S, u, T, j, U, V, W, X, Y float64
	var f, ao, Z, aa float64
	var v, w, x, y, ap, z int64
	var o, ab, A, g, k, ac, ad int32
	a = base.F64_abs(l0)
	v = base.I64_reinterpret_f64(a)
	if uint64(v) <= 4604418530035630079 {
		goto g
	}
	if uint64(v) <= 4649454526309335039 {
		goto h
	}
	ao = Fn27903(m, base.F64_add(a, float64(-1416.0996898839683)))
	c = m.M
	Z = float64(2.247116418577895e+307)
	aa = base.F64_mul(base.F64_mul(ao, Z), Z)
i:
	return aa
g:
	if uint64(v) < 4490088828488384512 {
		aa = float64(1)
		goto i
	}
	w = base.I64_reinterpret_f64(a)
	o = base.I32_wrap_i64(int64(uint64(w)>>32)) & 2147483647
	if 1078159482 <= uint32(o) {
		goto j
	}
	if uint32(o) < 1071001155 {
		goto k
	}
	if 1072734897 < uint32(o) {
		goto c
	}
	if 0 <= w {
		goto l
	}
	A = -1
	l = float64(-1.9082149292705877e-10)
	n = base.F64_add(a, float64(0.6931471803691238))
d:
	C = base.F64_sub(n, l)
	b = C
	g = A
	p = base.F64_sub(base.F64_sub(n, C), l)
m:
	D = base.F64_mul(b, float64(0.5))
	e = base.F64_mul(b, D)
	E = base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	F = base.F64_sub(float64(3), base.F64_mul(E, D))
	G = base.F64_mul(e, base.F64_div(base.F64_sub(E, F), base.F64_sub(float64(6), base.F64_mul(b, F))))
	if g == 0 {
		goto n
	}
	h = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(G, p)), p), e)
	switch g + 1 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	I = base.F64_reinterpret_i64(base.I64_extend_i32_u(g+1023) << 52)
	if 57 <= uint32(g) {
		goto q
	}
	K = base.F64_reinterpret_i64(base.I64_extend_i32_u(g^1023) << 52)
	if uint32(g) <= 19 {
		goto r
	}
	L = base.F64_add(base.F64_sub(b, base.F64_add(h, K)), float64(1))
s:
	r = base.F64_mul(L, I)
e:
	d = r
a:
	N = float64(1)
	O = base.F64_add(d, N)
	return base.F64_add(base.F64_div(base.F64_mul(d, d), base.F64_add(O, O)), N)
k:
	if uint32(o) < 1016070144 {
		r = a
		goto e
	}
	b = a
	g = 0
	p = float64(0)
	goto m
c:
	ab = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	B = base.F64_convert_i32_s(ab)
	A = ab
	l = base.F64_mul(B, float64(1.9082149292705877e-10))
	n = base.F64_add(a, base.F64_mul(B, float64(-0.6931471803691238)))
	goto d
j:
	if base.F64_ne(a, a) != 0 {
		r = a
		goto e
	}
	if w < 0 {
		goto t
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto c
	}
	d = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
t:
	d = float64(-1)
	goto a
l:
	A = 1
	l = float64(1.9082149292705877e-10)
	n = base.F64_add(a, float64(-0.6931471803691238))
	goto d
n:
	d = base.F64_sub(b, base.F64_sub(base.F64_mul(b, G), e))
	goto a
p:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto u
	}
	H = base.F64_sub(b, h)
	d = base.F64_add(base.F64_add(H, H), float64(1))
	goto a
o:
	d = base.F64_add(base.F64_mul(base.F64_sub(b, h), float64(0.5)), float64(-0.5))
	goto a
u:
	d = base.F64_mul(base.F64_sub(h, base.F64_add(b, float64(0.5))), float64(-2))
	goto a
q:
	q = base.F64_add(base.F64_sub(b, h), float64(1))
	if g == 1024 {
		goto v
	}
	J = base.F64_mul(q, I)
w:
	d = base.F64_add(J, float64(-1))
	goto a
v:
	J = base.F64_mul(base.F64_add(q, q), float64(8.98846567431158e+307))
	goto w
r:
	L = base.F64_add(base.F64_sub(float64(1), K), base.F64_sub(b, h))
	goto s
h:
	x = base.I64_reinterpret_f64(a)
	k = base.I32_wrap_i64(int64(uint64(x)>>52)) & 2047
	if uint32(k-969) < 63 {
		goto x
	}
	if uint32(k) < 969 {
		goto y
	}
	if uint32(k) < 1033 {
		ac = 0
		goto f
	}
	if x == -4503599627370496 {
		goto z
	}
	if k == 2047 {
		goto A
	}
	if x < 0 {
		goto B
	}
	af = Fn27902(m, 0)
	c = m.M
	f = af
b:
	return base.F64_mul(base.F64_add(f, base.F64_div(float64(1), f)), float64(0.5))
f:
	ag = *(*float64)(unsafe.Add(c, _consts[215]))
	P = *(*float64)(unsafe.Add(c, _consts[216]))
	Q = base.F64_add(base.F64_mul(a, ag), P)
	R = base.F64_sub(Q, P)
	ah = *(*float64)(unsafe.Add(c, _consts[217]))
	ai = *(*float64)(unsafe.Add(c, _consts[218]))
	i = base.F64_add(base.F64_mul(R, ah), base.F64_add(base.F64_mul(R, ai), a))
	s = base.F64_mul(i, i)
	aj = *(*float64)(unsafe.Add(c, _consts[219]))
	ak = *(*float64)(unsafe.Add(c, _consts[220]))
	al = *(*float64)(unsafe.Add(c, _consts[221]))
	am = *(*float64)(unsafe.Add(c, _consts[222]))
	y = base.I64_reinterpret_f64(Q)
	ad = base.I32_wrap_i64(y) << 4 & 2032
	an = *(*float64)(unsafe.Add(c, uint32(ad)+uint32(_consts[223])))
	t = base.F64_add(base.F64_mul(base.F64_mul(s, s), base.F64_add(base.F64_mul(i, aj), ak)), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(i, al), am)), base.F64_add(an, i)))
	ap = *(*int64)(unsafe.Add(c, uint32(ad)+uint32(_consts[224])))
	z = ap + y<<45
	if ac == 0 {
		goto C
	}
	Y = base.F64_reinterpret_i64(z)
	f = base.F64_add(base.F64_mul(Y, t), Y)
	goto b
x:
	ac = k
	goto f
y:
	f = float64(1)
	goto b
z:
	f = float64(0)
	goto b
A:
	f = base.F64_add(a, float64(1))
	goto b
B:
	ae = Fn27901(m, 0)
	c = m.M
	f = ae
	goto b
C:
	if y&2147483648 == 0 {
		goto D
	}
	u = base.F64_reinterpret_i64(z + 4602678819172646912)
	T = base.F64_mul(u, t)
	j = base.F64_add(T, u)
	if base.F64_lt(j, float64(1)) != 0 {
		goto E
	}
	W = j
F:
	X = base.F64_mul(W, float64(2.2250738585072014e-308))
G:
	f = X
	goto b
D:
	S = base.F64_reinterpret_i64(z - 4544132024016830464)
	X = base.F64_mul(base.F64_add(base.F64_mul(S, t), S), float64(5.486124068793689e+303))
	goto G
E:
	U = float64(1)
	V = base.F64_add(j, U)
	W = base.F64_add(base.F64_add(V, base.F64_add(base.F64_add(T, base.F64_sub(u, j)), base.F64_add(j, base.F64_sub(U, V)))), float64(-1))
	goto F
}
func Fn27920(m *base.Module, l0 float64) float64 {
	var g, a, r, h, i, s, c, k, t, d, u, v, w, f, x, y float64
	var l, z, A, B, n, b, F, C, D float64
	var o, p int64
	var j, E, q, e int32
	g = base.F64_copysign(float64(0.5), l0)
	a = base.F64_abs(l0)
	o = base.I64_reinterpret_f64(a)
	if uint64(o) <= 4649454526309335039 {
		goto e
	}
	F = Fn27903(m, base.F64_add(a, float64(-1416.0996898839683)))
	C = float64(2.247116418577895e+307)
	D = base.F64_mul(base.F64_add(g, g), base.F64_mul(base.F64_mul(F, C), C))
f:
	return D
e:
	p = base.I64_reinterpret_f64(a)
	j = base.I32_wrap_i64(int64(uint64(p)>>32)) & 2147483647
	if 1078159482 <= uint32(j) {
		goto g
	}
	if uint32(j) < 1071001155 {
		goto h
	}
	if 1072734897 < uint32(j) {
		goto b
	}
	if 0 <= p {
		goto i
	}
	q = -1
	h = float64(-1.9082149292705877e-10)
	i = base.F64_add(a, float64(0.6931471803691238))
c:
	s = base.F64_sub(i, h)
	c = s
	e = q
	k = base.F64_sub(base.F64_sub(i, s), h)
j:
	t = base.F64_mul(c, float64(0.5))
	d = base.F64_mul(c, t)
	u = base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	v = base.F64_sub(float64(3), base.F64_mul(u, t))
	w = base.F64_mul(d, base.F64_div(base.F64_sub(u, v), base.F64_sub(float64(6), base.F64_mul(c, v))))
	if e == 0 {
		goto k
	}
	f = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(w, k)), k), d)
	switch e + 1 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	y = base.F64_reinterpret_i64(base.I64_extend_i32_u(e+1023) << 52)
	if 57 <= uint32(e) {
		goto n
	}
	A = base.F64_reinterpret_i64(base.I64_extend_i32_u(e^1023) << 52)
	if uint32(e) <= 19 {
		goto o
	}
	B = base.F64_add(base.F64_sub(c, base.F64_add(f, A)), float64(1))
p:
	n = base.F64_mul(B, y)
d:
	b = n
a:
	if uint64(o) <= 4607182418800017407 {
		goto q
	}
	return base.F64_mul(g, base.F64_add(b, base.F64_div(b, base.F64_add(b, float64(1)))))
h:
	if uint32(j) < 1016070144 {
		n = a
		goto d
	}
	c = a
	e = 0
	k = float64(0)
	goto j
b:
	E = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	r = base.F64_convert_i32_s(E)
	q = E
	h = base.F64_mul(r, float64(1.9082149292705877e-10))
	i = base.F64_add(a, base.F64_mul(r, float64(-0.6931471803691238)))
	goto c
g:
	if base.F64_ne(a, a) != 0 {
		n = a
		goto d
	}
	if p < 0 {
		goto r
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto b
	}
	b = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
r:
	b = float64(-1)
	goto a
i:
	q = 1
	h = float64(1.9082149292705877e-10)
	i = base.F64_add(a, float64(-0.6931471803691238))
	goto c
k:
	b = base.F64_sub(c, base.F64_sub(base.F64_mul(c, w), d))
	goto a
m:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto s
	}
	x = base.F64_sub(c, f)
	b = base.F64_add(base.F64_add(x, x), float64(1))
	goto a
l:
	b = base.F64_add(base.F64_mul(base.F64_sub(c, f), float64(0.5)), float64(-0.5))
	goto a
s:
	b = base.F64_mul(base.F64_sub(f, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
n:
	l = base.F64_add(base.F64_sub(c, f), float64(1))
	if e == 1024 {
		goto t
	}
	z = base.F64_mul(l, y)
u:
	b = base.F64_add(z, float64(-1))
	goto a
t:
	z = base.F64_mul(base.F64_add(l, l), float64(8.98846567431158e+307))
	goto u
o:
	B = base.F64_add(base.F64_sub(float64(1), A), base.F64_sub(c, f))
	goto p
q:
	if uint64(o) < 4490088828488384512 {
		D = l0
		goto f
	}
	return base.F64_mul(g, base.F64_sub(base.F64_add(b, b), base.F64_div(base.F64_mul(b, b), base.F64_add(b, float64(1)))))
}
func Fn27969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, b, g, h, i, e, o, j, p, k, f, l, q, r, s int32
	var t, u, c int32
	d = l1
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h - 1 | h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i&8 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + o
	j = 0
e:
	if j != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = p
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == f {
		goto b
	}
	l = d & 255
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l == q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(d)
	c = l
a:
	m.G0 = b + 16
	return c
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+15, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	if s != 1 {
		goto i
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	c = u
	goto a
c:
	k = g
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i | 32
	j = -1
	goto e
f:
	c = -1
	goto a
h:
	return 0
i:
	c = -1
	goto a
}
