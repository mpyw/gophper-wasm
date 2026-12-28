//go:build !arm64 && !amd64

package p176

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p175"
	"math"
	"unsafe"
)

func Fn155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, e, i, t, u, v, f, w, x, g, y, j, z, k, b int32
	var l, A, n, o, B, C, c, h, d, D, E, F, G, p, H, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = e - 8
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t == 0 {
		goto e
	}
	f = Fn11253(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Fn156(m, i, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = Fn11536(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if j != 0 {
		goto f
	}
g:
	return
d:
	Fn9523(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn146(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k = j
	b = z
	l = 0
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A&4 != 0 {
		goto i
	}
	n = b + 24
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 12 {
		c = b
		h = n
		d = o
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	c = C
	h = n
	d = o
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D == 0 {
		goto b
	}
	E = Fn11283(m, f, d, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if G == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = H + 1
b:
	q = k - 1
	if q != 0 {
		k = q
		b = h
		l = d
		goto h
	}
	goto g
i:
	c = b
	h = b + 16
	d = l
	goto c
}
func Fn178(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, c, v, l, w, d, x, e, b, y, z, f, A, n, B, i int32
	var j, o, p, q, g, r, h, s, C, k, D, E, F, G, t, H int32
	var I int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 1 {
		goto e
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto f
	}
	k = b
g:
	if k == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9525(m, 3, 1, E+16, 0, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	return
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = Fn83(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn176(m, c, e, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto b
f:
	if b == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if f == b {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if A&1 != 0 {
		goto i
	}
	q = f
j:
	g = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(g == b)
	if g == b {
		h = r
		goto d
	}
	if g != 0 {
		q = g
		goto j
	}
	h = r
d:
	s = h
k:
	if s != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	k = C
	goto g
i:
	n = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if n == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = B
	j = n - 1
m:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		h = p
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto m
	}
	h = p
	goto d
l:
	s = 0
	goto k
h:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn182(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, c, v, l, w, d, x, e, b, y, z, f, A, n, B, i int32
	var j, o, p, q, g, r, h, s, C, k, D, E, F, G, t, H int32
	var I int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 1 {
		goto e
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto f
	}
	k = b
g:
	if k == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9525(m, 3, 1, E+16, 0, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	return
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = Fn83(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn181(m, c, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto b
f:
	if b == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if f == b {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if A&1 != 0 {
		goto i
	}
	q = f
j:
	g = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(g == b)
	if g == b {
		h = r
		goto d
	}
	if g != 0 {
		q = g
		goto j
	}
	h = r
d:
	s = h
k:
	if s != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	k = C
	goto g
i:
	n = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if n == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = B
	j = n - 1
m:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		h = p
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto m
	}
	h = p
	goto d
l:
	s = 0
	goto k
h:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn213(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, d, s, t, u, f, v, w, g, x, i, y, j, b, k int32
	var z, l, n, A, B, c, h, e, C, D, E, F, o, G, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d-8))))
	if s == 0 {
		goto e
	}
	f = Fn11253(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Fn214(m, d-16, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = Fn11536(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if i != 0 {
		goto f
	}
g:
	return
d:
	Fn9523(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn146(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
f:
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	j = i
	b = y
	k = 0
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z&4 != 0 {
		goto i
	}
	l = b + 24
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if A != 12 {
		c = b
		h = l
		e = n
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	c = B
	h = l
	e = n
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C == 0 {
		goto b
	}
	D = Fn11283(m, f, e, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if F == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
b:
	p = j - 1
	if p != 0 {
		j = p
		b = h
		k = e
		goto h
	}
	goto g
i:
	c = b
	h = b + 16
	e = k
	goto c
}
func Fn240(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, e, i, t, u, v, f, w, x, g, y, j, z, k, b int32
	var l, A, n, o, B, C, c, h, d, D, E, F, G, p, H, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = e - 32
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t == 0 {
		goto e
	}
	f = Fn11253(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Fn241(m, i, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = Fn11536(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if j != 0 {
		goto f
	}
g:
	return
d:
	Fn9523(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn146(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k = j
	b = z
	l = 0
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A&4 != 0 {
		goto i
	}
	n = b + 24
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 12 {
		c = b
		h = n
		d = o
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	c = C
	h = n
	d = o
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D == 0 {
		goto b
	}
	E = Fn11283(m, f, d, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if G == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = H + 1
b:
	q = k - 1
	if q != 0 {
		k = q
		b = h
		l = d
		goto h
	}
	goto g
i:
	c = b
	h = b + 16
	d = l
	goto c
}
func Fn304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, h, q, i, r, j, f, s, t, u, k, v, b, d, l, n int32
	var o, w, x, p, g, e, y, z, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 16 {
		goto b
	}
	b = h
	d = c
c:
	if b <= 15 {
		goto d
	}
e:
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	i = Fn9486(m, q, 512)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + 1
	f = i + j<<4
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(f))) = -4294966529
	t = Fn9494(m, 8919539)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
		k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		v = *(*int32)(unsafe.Add(a, uint32(k)+8))
		b = v
		d = k
		goto c
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if b&(b-1) == 0 {
		goto f
	}
	p = l
	g = b
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g + 1
	e = p + g<<4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4 - l3
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(y)
	z = Fn9494(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	goto e
f:
	if b != 0 {
		goto h
	}
	n = 16
i:
	o = Fn9486(m, l, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = o
	g = x
	goto g
h:
	n = b << 5
	goto i
}
func Fn305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, h, q, i, r, j, f, s, t, u, k, v, b, d, l, n int32
	var o, w, x, p, g, e, y, z, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 16 {
		goto b
	}
	b = h
	d = c
c:
	if b <= 15 {
		goto d
	}
e:
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = Fn9486(m, q, 512)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 1
	f = i + j<<4
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(f))) = -4294966785
	t = Fn9494(m, 8919593)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
		k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		v = *(*int32)(unsafe.Add(a, uint32(k)+12))
		b = v
		d = k
		goto c
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b&(b-1) == 0 {
		goto f
	}
	p = l
	g = b
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g + 1
	e = p + g<<4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4 - l3
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(y)
	z = Fn9494(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	goto e
f:
	if b != 0 {
		goto h
	}
	n = 16
i:
	o = Fn9486(m, l, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = o
	g = x
	goto g
h:
	n = b << 5
	goto i
}
func Fn339(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, f, c, g, h, i, a, u, j, v, w, d, k, x, y, l int64
	var n, o, p, q, r, z, s, t, A int64
	e = 86400
	f = base.I64_div_s(l0, e)
	c = (l0-f*e)>>63 + f
	g = c + 719468
	if c < -719468 {
		h = c + 573372
	} else {
		h = g
	}
	i = base.I64_div_s(h, int64(146097))
	a = i*-146097 + g
	u = base.I64_div_u_s(a, int64(36524))
	j = 1460
	v = base.I64_div_u_s(a, j)
	w = base.I64_div_u_s(a, int64(146096))
	d = u + a - (v + w)
	k = base.I64_div_u_s(d, int64(365))
	*(*int64)(unsafe.Add(b, uint32(l1))) = k + i*400
	x = base.I64_div_u_s(d, j)
	y = base.I64_div_u_s(d, int64(36500))
	l = a - x + y + k*-365
	n = 5
	o = 2
	p = l*n + o
	q = 153
	r = base.I64_div_u_s(p, q)
	z = base.I64_div_u_s(r*q+o, n)
	*(*int64)(unsafe.Add(b, uint32(l3))) = l - z + 1
	if uint64(p) < 1530 {
		s = 3
	} else {
		s = -9
	}
	t = s + r
	*(*int64)(unsafe.Add(b, uint32(l2))) = t
	A = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l1))) = A + base.I64_extend_i32_u(base.B2i32(t < 3))
	return
}
func Fn348(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var d, h, b, i, j, k, e, c, l, f, o, g, p, n, q, r int32
	var s int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((h-58)&255) <= 245 {
		goto b
	}
	e = d
c:
	c = 1
d:
	l = c + e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	f = c + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 9 < uint32((o-48)&255) {
		goto e
	}
	if uint32(c) < uint32(l1) {
		c = f
		goto d
	}
e:
	g = Fn9493(m, 1, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	n = f - 1
	if n != 0 {
		goto f
	}
g:
	s = Fn27938(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return s
b:
	b = d + 1
	i = h
h:
	if i&255 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = b + 1
	if uint32((j-58)&255) < 246 {
		b = k
		i = j
		goto h
	}
	e = k - 1
	goto c
i:
	return -9999999
a:
	return 0
f:
	base.MemoryCopy(m, g, e, n)
	goto g
}
func Fn581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, n, d, o, f, g, l, p, h, q, r, i, s, t, u, v int32
	var w, e, x, j, y, z, k, A, c int32
	b = 0
	n = m.G0
	d = n - 32
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	f = Fn15808(m, l0+24, o)
	a = m.M
	if f == 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		c = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if l == 0 {
		c = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if p == 0 {
		c = b
		goto a
	}
	h = 0
	if l0 == h {
		i = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		i = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = r
c:
	if l1 == 0 {
		c = b
		goto a
	}
	if 771 < i {
		c = b
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+100))
	t = Fn27955(m, l1)
	a = m.M
	u = Fn585(m, f, s+24, l1, t, d+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		c = b
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if w == 1 {
		c = b
		goto a
	}
	e = Fn413(m, d+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if e == 0 {
		k = b
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(l3) < uint32(j) {
		goto e
	}
	if j != 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = z
d:
	Fn11796(m, d+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = k
a:
	m.G0 = d + 32
	return c
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	Fn11873(m, 8540314, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	k = b
	goto d
f:
	base.MemoryCopy(m, l2, e+16, j)
	goto g
}
func Fn618(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, h, i, e, j, t, f, k, l, n, o, p, b, q, r int32
	var s, g, u int32
	if 100 <= l0 {
		goto d
	}
	if 0 <= l0 {
		goto e
	}
	d = 0 - l0
	c = 9764976
f:
	if d <= 0 {
		goto g
	}
	h = c
	i = d
h:
	e = h
	j = i + 1
i:
	t = Fn27955(m, e)
	a = m.M
	f = t + e + 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k != 0 {
		goto j
	}
	return
a:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+g))) = uint8(u)
	return
b:
	b = 1
	q = p
k:
	*(*uint8)(unsafe.Add(a, uint32(l1+b-1))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(o+b))))
	if r == 0 {
		goto c
	}
	s = b + 1
	if s != 128 {
		b = s
		q = r
		goto k
	}
	g = 127
	goto a
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n != 0 {
		o = c
		p = n
		goto b
	}
	g = 0
	goto a
d:
	d = l0 - 100
	c = 9760432
	goto f
e:
	h = 9767493
	i = 1
	goto h
j:
	l = j - 1
	if 2 <= l {
		e = f
		j = l
		goto i
	}
	o = f
	p = k
	goto b
c:
	g = b
	goto a
	goto c
}
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, K, b, c, L, v, i, j, k, w, x, y, l, z, n, d int32
	var A, N, O, P, B, Q, o, p, C, D, E, e, R, S, T, f int32
	var U, F, q, r, s, G, H, I, t, J, u, V, W, g int32
	h = 1
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	b = *(*int32)(unsafe.Add(a, uint32(K)+92))
	if l2 != h {
		goto a
	}
	if l1 != b {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	A = 1
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	if d == N {
		e = A
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = O + P
	if B == 0 {
		e = A
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = Q
	p = B - 1
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	D = base.B2i32(C == 0)
	if C != 0 {
		e = D
		goto b
	}
	E = 1
	if p != 0 {
		o = o + E
		p = p - E
		goto i
	}
	e = D
b:
	return e ^ 1
a:
	if l1 == b {
		g = h
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == U {
		goto j
	}
k:
	if f != 5 {
		g = 0
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	g = base.B2i32(V^1818321779|(W^101) == 0)
c:
	return g
d:
	if c != 5 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if R^1818321779|(S^101) != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	return base.B2i32(T != 0)
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != L {
		goto d
	}
	v = 16
	i = 0
	if c == i {
		n = i
		goto e
	}
	j = l1 + v
	k = b + v
	w = c
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x == y {
		goto m
	}
	n = x - y
e:
	if n != 0 {
		goto d
	}
	goto h
m:
	l = 1
	z = w - l
	if z != 0 {
		j = j + l
		k = k + l
		w = z
		goto l
	}
	n = i
	goto e
j:
	F = 16
	q = 0
	if f == q {
		u = q
		goto f
	}
	r = l1 + F
	s = b + F
	G = f
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if H == I {
		goto o
	}
	u = H - I
f:
	if u == 0 {
		g = h
		goto c
	}
	goto k
o:
	t = 1
	J = G - t
	if J != 0 {
		r = r + t
		s = s + t
		G = J
		goto n
	}
	u = q
	goto f
}
func Fn893(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, l, d, n, w, o, e, f, p, q, x, g, h, r, y int32
	var i, z, s, A, j, k, t, B, c, u int32
	v = m.G0
	b = v - 32
	m.G0 = b
	l = l1 >> 31
	d = l1 ^ l - l
	n = 10
	w = base.I32_rem_u_s(d, n)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	if uint32(d) < uint32(n) {
		goto b
	}
	e = d
	f = 1
c:
	p = 10
	q = base.I32_div_u_s(e, p)
	x = base.I32_rem_u_s(q, p)
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(x)
	g = f + 1
	if 99 < uint32(e) {
		e = q
		f = g
		goto c
	}
	h = g
	r = g + b
d:
	Fn890(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = Fn888(m, h, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if l1 < 0 {
		goto e
	}
f:
	s = 1
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = r - s
	k = A
	t = h + s
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(B)
	c = 1
	u = t - c
	if c < u {
		j = j - c
		k = k + c
		t = u
		goto g
	}
	m.G0 = b + 32
	return
b:
	o = 1
	h = o
	r = b | o
	goto d
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	goto f
}
func Fn966(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C, f, D, k, i, l, E, g, F int32
	var h, G, e, j, c, n, H, o, p, q, r, s, I, d, J int32
	var t, K, L, u, v, N int64
	_ = D
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 67
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 68
	z = Fn9560(m, y, 9287642, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == -1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if B == 1 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if k < 0 {
		goto f
	}
	u = base.I64_extend_i32_u(k)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	i = b + 16
	v = *(*int64)(unsafe.Add(a, uint32(b+72)))
	if 18310926899920143615 <= uint64(v-67908586878892801) {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[5])) = 61
	g = 0
j:
	if g == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = F + 1900
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = G + 1
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = 0
	if h == c {
		d = c
		goto a
	}
	if uint32(h-2147478848) < 2147483734 {
		d = c
		goto a
	}
	if uint32(e-13) < 4294967284 {
		d = c
		goto a
	}
	if uint32(j-32) < 4294967265 {
		d = c
		goto a
	}
	if h != -4714 {
		goto d
	}
	if uint32(e) < 11 {
		d = c
		goto a
	}
	if e != 11 {
		goto d
	}
	if uint32(j) < 25 {
		d = c
		goto a
	}
d:
	if h < 0 {
		goto l
	}
	n = 4800
m:
	H = base.B2i32(uint32(e) < 3)
	o = n + h - H
	p = 100
	q = base.I32_div_u_s(o, p)
	r = 2
	if uint32(e) < 3 {
		goto n
	}
	s = 65533
o:
	I = base.I32_div_u_s(((s+e)*153+2)&65535, int32(5))
	d = j + int32(uint32((o-q*p)*1461)>>(uint(r)%32)) + int32(uint32(q*146097)>>(uint(r)%32)) + I - 32045
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
b:
	m.G0 = b + 80
	return
c:
	return
f:
	Fn9533(m, 1, 9211118, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	goto b
e:
	C = m.G0
	f = C - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	t = 1000000000
	D = Fn27713(m, 0, t, f+8)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(f)+8))
	L = base.I64_div_u_s(K, t)
	m.G0 = f + 16
	u = L
	goto g
h:
	l = 0
	Fn27785(m, b+48, b+52, l, b+56)
	a = m.M
	N = int64(*(*int32)(unsafe.Add(a, uint32(i)+36)))
	E = Fn27782(m, v+N, i)
	a = m.M
	if l <= E {
		g = i
		goto j
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	n = 4801
	goto m
n:
	s = 9
	goto o
}
func Fn1015(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	a := m.M
	var i, j, k, l int64
	var d, n, b, o, e, p, c, q, r, s, t, u, v, w, x, f int32
	var g, y, h int32
	i = l1
	j = l2
	k = l3
	l = l4
	d = 0
	n = m.G0
	b = n - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if o == d {
		goto b
	}
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = p + e
	c = 4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(l)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*uint32)(unsafe.Add(a, uint32(b)+64)) = uint32(k)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(j)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 504
	Fn1036(m, l0, l0+80, b, 5, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 0 {
		goto c
	}
	g = e
d:
	Fn11796(m, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = g
e:
	m.G0 = b + 96
	return h
b:
	h = d
	goto e
a:
	return 0
c:
	Fn981(m, l0, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 4 {
		goto f
	}
	v = Fn11633(m, b, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = v
g:
	g = base.B2i32(f != 0)
	goto d
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	f = u
	goto g
}
func Fn1260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, b int32
	c = -1
	switch l0 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
b:
	b = l3
c:
	return b
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	B = Fn1147(m, l3, l2, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G = Fn1488(m, D, l3, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	return -2
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = Fn1147(m, l3, l2, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		b = c
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = Fn1488(m, w, l3, l1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	return -2
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = Fn1147(m, l3, l2, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		b = c
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = Fn1488(m, p, l3, l1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	return -2
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d == 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = Fn1147(m, l3, l2, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = Fn1488(m, h, l3, i, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	return -2
j:
	return 0
a:
	return 0
h:
	return 0
i:
	return -1
}
func Fn1309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bf, n, bg, j, bh, b, f, y, J, o, bi, K, L, bj, N, O int32
	var bk, P, bl, bm, bn, v, Q, r, w, R, S, z, bo, A, T, U int32
	var bp, V, bq, br, bs, W, X, bt, bu, Y, Z, aa, ab, ac, ad, ae int32
	var af, B, C, s, p, ag, bv, d, e, g, h, q, i, ah, bw, ai int32
	var aj, ak, bx, by, bz, al, am, an, ao, ap, aq, D, ar, as, at, au int32
	var bA, bB, bC, av, aw, E, ax, ay, az, aA, bD, bE, bF, aB, aC, aD int32
	var aE, aF, F, aG, aH, aI, aJ, bG, bH, bI, aK, aL, G, aM, aN, aO int32
	var aP, bJ, bK, bL, aQ, aR, aS, aT, aU, bM, bN, bO, aV, aW, t, u int32
	var k, aX, x, l, aY, aZ, a0, a1, a2, bP, a3, bQ, bR, bS, bT, a4 int32
	var a5, a6, H, bU, a7, a8, I, c, a9, bV, bW, bX, ba, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, bb, bc, bd, be int32
	bf = m.G0
	n = bf - 16
	m.G0 = n
	bg = Fn27955(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l1
	j = l1 + bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = bh
n:
	f = n + 12
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	J = 1
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if bi == J {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if v != 0 {
		goto q
	}
	W = y
	X = y
r:
	ab = v
	ac = W
	ad = o
	ae = X
	af = 0
s:
	B = af
	C = ab
	s = ac
	p = ad
	ag = ae
f:
	if B == 0 {
		goto t
	}
	x = C
	l = p
u:
	if uint32(j) <= uint32(l) {
		goto v
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if -64 <= aZ {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a4 = aZ&63 | bT<<6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = 1
	a6 = l + a5
	H = x - a5
	if H != 0 {
		x = H
		l = a6
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 1
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bU+s<<2))) = a4
	a7 = H
	a8 = a6
x:
	B = 0
	C = a7
	p = a8
	goto f
g:
	m.G0 = n + 16
	return be
y:
	be = -1
	goto g
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a9
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ba = bX
z:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, ba, n+8, a9+bW<<2)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b7 = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, b2, b3, b5)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto h
	}
	if b7 != 0 {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = 0
	if b0 == 15 {
		ba = bb
		goto z
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = bc
	if c == 15 {
		b = bd
		goto n
	}
	be = bc
	goto g
d:
	c = I
	goto a
o:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L == K {
		I = J
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bj) < uint32(N+O) {
		goto A
	}
	P = N << 2
	if P != 0 {
		goto B
	}
C:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm + bn
	goto p
A:
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bk)
	c = 15
	goto a
B:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bl+O<<2, L, P)
	goto C
i:
	ab = Z
	ac = r
	ad = aa
	ae = w
	af = 1
	goto s
D:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z&63 | bu<<6
	Y = 1
	Z = v - Y
	aa = o + Y
	goto i
q:
	if uint32(j) <= uint32(o) {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(w) <= uint32(r) {
		I = 15
		goto d
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if S == R {
		Z = v
		aa = o
		goto i
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(S) <= uint32(z) {
		goto F
	}
G:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(A)
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if T == A {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(w) < uint32(U+r) {
		goto I
	}
	V = U << 2
	if V != 0 {
		goto J
	}
K:
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br + bs
	W = r
	X = w
	goto r
E:
	Q = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	I = Q
	goto d
F:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if uint32(z) <= uint32(bo) {
		goto D
	}
	goto G
H:
	c = 1
	goto a
I:
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	c = 15
	goto a
J:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bq+r<<2, T, V)
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	c = 15
	goto a
e:
	goto L
t:
	if uint32(p) < uint32(j) {
		goto M
	}
	aX = p
N:
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	c = 0
	goto a
M:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = bv
	e = p
O:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(g) <= uint32(d) {
		goto e
	}
	h = e + 1
	q = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	i = q & 255
	if 0 <= q {
		goto P
	}
	if uint32(q) <= 4294967263 {
		goto Q
	}
	if uint32(q) <= 4294967279 {
		goto R
	}
	if uint32(q) <= 4294967284 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aS == 0 {
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(aT+d) {
		goto e
	}
	aU = aT << 2
	if aU != 0 {
		goto U
	}
V:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = bN + bO
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	k = aV
b:
	if j != h {
		d = k
		e = h
		goto O
	}
	aX = j
	goto N
P:
	ah = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	bw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bw+d<<2))) = i
	k = ah
	goto b
c:
	B = 1
	C = t
	s = d
	p = u
	ag = g
	goto f
Q:
	if !(uint32(q) <= 4294967233) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = i & 31
		am = 1
		t = am
		u = e + am
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ai == 0 {
		goto W
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(aj+d) {
		goto e
	}
	ak = aj << 2
	if ak != 0 {
		goto X
	}
Y:
	by = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = by + bz
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	k = al
	goto b
W:
	c = 1
	goto a
X:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bx+d<<2, ai, ak)
	goto Y
j:
	t = aW
	u = e + 1
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i & 15
	if j == h {
		goto Z
	}
	switch i - 224 {
	case 0:
		goto aa
	default:
		aW = 2
		goto j
	case 13:
		goto ab
	}
Z:
	switch i - 224 {
	case 0:
		an = 160
		ao = 191
		goto k
	default:
	case 13:
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 1
	ap = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	c = ap
	goto a
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(an)
	goto ad
ac:
	an = 128
	ao = 159
	goto k
ab:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -96 <= aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw&31 | 832
	t = 1
	u = e + 2
	goto c
aa:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if !(uint32((aq - -64)&255) <= 223) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq & 63
		t = 1
		u = e + 2
		goto c
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(D)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ar == D {
		goto af
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(as+d) {
		goto ag
	}
	au = as << 2
	if au != 0 {
		goto ah
	}
ai:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = bB + bC
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	k = av
	goto b
af:
	c = 1
	goto a
ag:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(f))) = e + at
	c = 15
	goto a
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bA+d<<2, ar, au)
	goto ai
ae:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(E)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ax == E {
		goto aj
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(ay+d) {
		goto ak
	}
	aA = ay << 2
	if aA != 0 {
		goto al
	}
am:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = bE + bF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	k = aB
	goto b
aj:
	c = 1
	goto a
ak:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(f))) = e + az
	c = 15
	goto a
al:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bD+d<<2, ax, aA)
	goto am
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i & 7
	if j == h {
		goto an
	}
	switch i - 240 {
	case 0:
		goto ao
	default:
		aW = 3
		goto j
	case 4:
		goto ap
	}
an:
	switch i - 240 {
	case 0:
		aC = 144
		aD = 191
		goto l
	default:
	case 4:
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 1
	aE = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	c = aE
	goto a
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aC)
	goto ar
aq:
	aC = 128
	aD = 143
	goto l
m:
	aR = 2
	t = aR
	u = e + aR
	goto c
ap:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -112 <= aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL&15 | 256
	goto m
ao:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if !(uint32((aF - -64)&255) <= 207) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF & 63
		goto m
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(F)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aG == F {
		goto at
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(aH+d) {
		goto au
	}
	aJ = aH << 2
	if aJ != 0 {
		goto av
	}
aw:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aK = bH + bI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	k = aK
	goto b
at:
	c = 1
	goto a
au:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(f))) = e + aI
	c = 15
	goto a
av:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bG+d<<2, aG, aJ)
	goto aw
as:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(G)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aM == G {
		goto ax
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(aN+d) {
		goto ay
	}
	aP = aN << 2
	if aP != 0 {
		goto az
	}
aA:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aQ = bK + bL
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	k = aQ
	goto b
ax:
	c = 1
	goto a
ay:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(f))) = e + aO
	c = 15
	goto a
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bJ+d<<2, aM, aP)
	goto aA
T:
	c = 1
	goto a
U:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bM+d<<2, aS, aU)
	goto V
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	aY = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	c = aY
	goto a
w:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a1 == a0 {
		goto aB
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(ag) < uint32(a2+s) {
		goto aC
	}
	a3 = a2 << 2
	if a3 != 0 {
		goto aD
	}
aE:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR + bS
	a7 = x
	a8 = l
	goto x
aB:
	c = 1
	goto a
aC:
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	c = 15
	goto a
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bQ+s<<2, a1, a3)
	goto aE
h:
	return 0
}
func Fn1334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, h, l, c, n, i, o, f, p, q, j, g int32
	var d, r int64
	e = 0
	k = m.G0
	b = k + -64
	m.G0 = b
	if l0 == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	c = l
a:
	if c == 0 {
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	r = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	f = Fn1329(m, l0, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = r
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q&64 != 0 {
		goto f
	}
	j = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	g = e
b:
	m.G0 = b - -64
	return g
c:
	Fn1201(m, 11, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = -1
		goto b
	}
d:
	return 0
e:
	g = -1
	goto b
f:
	j = 6
	goto g
}
func Fn1360(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, n, d, o, h, e, p, c, i, j, q, k, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto c
	}
d:
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = g
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d&1 != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h - 1
	if h <= 0 {
		goto a
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)+48))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = p
	c = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = c
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = c
b:
	Fn12405(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k - 1
	if 0 < k {
		goto g
	}
a:
	l = b + 24
	if l != g+f*24 {
		b = l
		goto e
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d&-2)+36)) = o
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	goto i
j:
	return
}
func Fn1383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, l, c, n, i, g, b, d, o, j, p, q, r, s, e int32
	var t, k int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		c = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	c = l
a:
	if c == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 18 < uint32(i) {
		goto b
	}
	if int32(1)<<(uint(i)%32)&262150 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = Fn27955(m, g)
	a = m.M
	if 2 <= uint32(b) {
		goto e
	}
	if b == 0 {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[6])))
	e = s
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	return 0
d:
	Fn1201(m, 11, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return -1
	}
i:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
e:
	d = Fn9488(m, b, 1, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if b != 0 {
		goto j
	}
k:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b+j))) = uint8(p)
	e = d
	goto c
j:
	base.MemoryCopy(m, j, g, b)
	goto k
f:
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	e = q
	goto c
g:
	k = 6
	goto h
}
func Fn1558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, q, r, s, i, f, t, u, j, v, g, k, l, n, d int32
	var e, c, w, x, o, y, p int32
	_ = t
	h = 0
	b = Fn12463(m, l1, l2, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	p = h
c:
	return p
a:
	return 0
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s != 1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if i == 0 {
		goto e
	}
	f = i
f:
	t = Fn1349(m, l0, b, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		f = j
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = v
g:
	k = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if k != 0 {
		g = k
		goto g
	}
	l = g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if n == 0 {
		goto i
	}
	d = l
	e = n
j:
	c = Fn12463(m, e, l2, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	x = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o != 0 {
		d = c
		e = o
		goto j
	}
	return b
d:
	return b
e:
	l = 0
	goto h
i:
	return b
k:
	Fn12410(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = 0
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	goto m
}
func Fn1688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, g, c, q, r, s, h, d, i, t, u, e int32
	var j, f, v, w, x, y, z, A, k, B int32
	_ = o
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	if l2 != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = Fn11842(m, b+12, l2, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto d
	}
	k = 0
e:
	Fn9438(m, k)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto c
	}
a:
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if c != q {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	h = 1
	if c != 0 {
		goto g
	}
	d = h
h:
	i = Fn9490(m, s, d, 24, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	e = u
	j = i
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = e + 1
	f = j + e*24
	*(*int64)(unsafe.Add(a, uint32(f))) = 4295163903
	v = Fn9494(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	x = Fn9494(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = z | 2
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = A
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	e = c
	j = r
	goto i
g:
	d = c << (uint(h) % 32)
	goto h
}
func Fn1897(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, d, p, q, r int32
	var s, t, u int32
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	h = Fn9560(m, f, 8719055, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = Fn1893(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(d-101) <= 4294967193 {
		goto d
	}
	Fn2056(m, l, c, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.T0[t].(func(*base.Module, int32))(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9533(m, 3, 9209170, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, c, h, i, f, d, n, j, g, k, o, p, q, r, e int32
	b = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	if l1 < b {
		goto c
	}
	h = 0
	Fn26910(m, h, h, c+12, l0, l1, -1, l2)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(i != 15)&base.B2i32(i != -124) != 0 {
		e = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Fn9488(m, 2, f, 24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f << (uint(j) % 32)
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	k = d + 16
	Fn26910(m, k, f&2147483647+j, g, l0, l1, -1, l2)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < o {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(k+q<<1))) = uint16(r)
	e = d
a:
	m.G0 = c + 16
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	e = b
	goto a
b:
	return 0
d:
	Fn9438(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = b
	goto a
}
func Fn2437(m *base.Module, l0 int32) {
	a := m.M
	var l, d, n, o, p, q, f, g, r, h, i, e, s, t, j, u int32
	var v, w, x, b, c, y, k, z int32
	l = m.G0
	d = l - 16
	m.G0 = d
	Fn2371(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = f - 16
	Fn2371(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	i = 12
	e = f - i
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	j = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, h, d+i, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[9])) = v
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < w {
		goto c
	}
	if j == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = Fn9485(m, b&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(z)
b:
	m.G0 = d + 16
	return
a:
	return
c:
	Fn2379(m, g, 8468582)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	base.MemoryCopy(m, k, j, b)
	goto e
}
func Fn2449(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, r, b, s, i, t, c, u, v, j, w, x, y, k, l, z int32
	var A, B, n, o, C, D, E, F, p, q, d, e, f, g, G int32
	h = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 4 {
		goto f
	}
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto g
	}
	j = 1
	w = Fn9548(m, c, b+12, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	d = 0
	e = c
	f = j
	g = 9
c:
	Fn9525(m, g, f, 0, d, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
f:
	i = 4
	Fn9524(m, i, i)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		d = 0
		e = h
		f = h
		g = 1
		goto c
	}
a:
	return
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y != 6 {
		goto i
	}
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if B != 6 {
		goto k
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2450(m, l1, l0+16, E, l0+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	goto b
e:
	d = 4
	e = p
	f = q
	g = 9
	goto c
i:
	k = 2
	l = l0 - -64
	z = Fn9542(m, l, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		p = l
		q = k
		goto e
	}
	goto j
k:
	n = 3
	o = l0 + 80
	C = Fn9542(m, o, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		p = o
		q = n
		goto e
	}
	goto d
	goto d
}
func Fn2458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, d, k, l, n, g, o, b, p, q, r, s, t, u, v, w int32
	var h, c, x, e, f, y, i, z int32
	j = m.G0
	d = j - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if k != 0 {
		goto d
	}
	Fn2380(m, l0+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	g = Fn26134(m, l1, l0+52)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < b {
		goto f
	}
	e = Fn27955(m, g)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	i = f + 16
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(z)
c:
	m.G0 = d + 16
	return
d:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	goto c
f:
	if uint32(b) <= 31 {
		goto i
	}
	if uint32(b+128) <= 8 {
		goto j
	}
	if uint32(b-65536) <= 34 {
		goto k
	}
	if uint32(b-65792) <= 32 {
		goto l
	}
	if uint32(b-66048) <= 13 {
		goto m
	}
	if uint32(b-66304) <= 21 {
		goto n
	}
	if uint32(b-66560) <= 8 {
		goto o
	}
	if b&-2 == 66816 {
		goto p
	}
	h = 9005711
q:
	c = h
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn2451(m, l0, b, 8576972, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[10])))
	c = p
	goto a
j:
	q = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[11])))
	c = q
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[12])))
	c = r
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[13])))
	c = s
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[14])))
	c = t
	goto a
n:
	u = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[15])))
	c = u
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[16])))
	c = v
	goto a
p:
	w = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[17])))
	h = w
	goto q
g:
	base.MemoryCopy(m, i, g, e)
	goto h
}
func Fn2484(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, j, k, l, n, e, o, p, q, c, f, r, s, g int32
	var t, h, u, v, w, x int32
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
	n = *(*int32)(unsafe.Add(a, _consts[18]))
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
	f = c - 32
	Fn2371(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c-24)))
	if s == 0 {
		goto e
	}
	h = c - 28
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[9])) = u
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < v {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c-20)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
b:
	m.G0 = b + 16
	return
a:
	return
c:
	e = l0 + 16
	goto d
e:
	g = 0
	Fn11869(m, g, 8597651, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	Fn2379(m, f, 9221695)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2485(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, j, k, l, n, e, o, p, q, c, f, r, s, g int32
	var t, h, u, v, w, x int32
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
	n = *(*int32)(unsafe.Add(a, _consts[18]))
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
	f = c - 32
	Fn2371(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c-24)))
	if s == 0 {
		goto e
	}
	h = c - 28
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[9])) = u
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < v {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c-16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
b:
	m.G0 = b + 16
	return
a:
	return
c:
	e = l0 + 16
	goto d
e:
	g = 0
	Fn11869(m, g, 8597651, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	Fn2379(m, f, 9221729)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, j, b, k, l, n, o, f, p, q, r, c, g, s, h, i int32
	var t, d, u, v, w, x int32
	var y float64
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	Fn2371(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if n == 8 {
		goto c
	}
	f = 0
d:
	p = Fn9561(m, l, f, 9067766, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	g = c - 16
	Fn2371(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if h == 0 {
		goto e
	}
	d = c - 12
	y = Fn22818(m, h, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[9])) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < w {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = y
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
	Fn11869(m, i, 8621991, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	Fn2379(m, g, 8820942)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2625(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, l, n, o, e, p, q, r, c, f, s, g, h int32
	var t, u, i, v, w, x int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2371(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if n == 8 {
		goto c
	}
	e = 0
d:
	p = Fn9561(m, l, e, 9067766, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	f = c - 16
	Fn2371(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if g == 0 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+143)))
	i = c - 12
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[9])) = v
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < w {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
b:
	m.G0 = b + 16
	return
a:
	return
c:
	e = l0 + 16
	goto d
e:
	h = 0
	Fn11869(m, h, 8621991, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	Fn2379(m, f, 8923226)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, l, b, n, o, p, q, f, r, s, t, u, g, v, w, h int32
	var x, c, i, y, j, z, A, d, k int32
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2371(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if p == 8 {
		goto d
	}
	f = 0
e:
	r = Fn9561(m, o, f, 8719011, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 24 <= uint32(t) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn2371(m, h-16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if c == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 23 < uint32(j) {
		d = 0
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if z&8 != 0 {
		d = 1
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+j)+100)))
	d = base.B2i32(A != 0)
c:
	if d != 0 {
		goto h
	}
	k = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
b:
	m.G0 = b + 32
	return
a:
	return
d:
	f = l0 + 16
	goto e
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if u == 8 {
		goto j
	}
	g = 2
k:
	Fn9533(m, g, 8888814, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
j:
	g = 1
	goto k
g:
	i = 0
	Fn11869(m, i, 8621991, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	k = 3
	goto i
}
func Fn2635(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, b, l, n, o, p, f, q, r, s, t, g, u, v, h int32
	var w, c, i, x, d, j, y, z, A int32
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2371(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if o == 8 {
		goto d
	}
	f = 0
e:
	q = Fn9561(m, n, f, 8719011, b)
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
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn2371(m, h-16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if c == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 6 < uint32(d-1) {
		goto c
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c)+141)))
	if d == int32(uint32(j)>>3)&15 {
		goto c
	}
	y = j&65415 | d<<3
	*(*uint16)(unsafe.Add(a, uint32(c)+141)) = uint16(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	A = z & 253
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(A)
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
d:
	f = l0 + 16
	goto e
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 8 {
		goto h
	}
	g = 2
i:
	Fn9533(m, g, 8722184, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	g = 1
	goto i
g:
	i = 0
	Fn11869(m, i, 8621991, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, n, b, o, p, q, r, g, s, t, u, v, h, w, x, i int32
	var y, c, j, z, d, k, l, e, A, B, C int32
	f = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn2371(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if q == 8 {
		goto c
	}
	g = 0
d:
	s = Fn9561(m, p, g, 8719011, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(u-8) <= 4294967288 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn2371(m, i-16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if c == 0 {
		goto f
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	k = 7
	if uint32(k) <= uint32(d) {
		goto g
	}
	l = d
h:
	if d != 0 {
		goto i
	}
	e = 1
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+143)))
	if e != A {
		goto k
	}
l:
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == 8 {
		goto m
	}
	h = 2
n:
	Fn9533(m, h, 9166192, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
m:
	h = 1
	goto n
f:
	j = 0
	Fn11869(m, j, 8621991, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	l = k
	goto h
i:
	e = l
	goto j
k:
	*(*uint8)(unsafe.Add(a, uint32(c)+143)) = uint8(e)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	C = B & 253
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(C)
	goto l
}
func Fn2809(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, f, g, h, i, c, j, k, l, n, d int32
	if l0 == 0 {
		goto a
	}
	a = Fn27955(m, l0)
	b = m.M
	if a == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if base.B2i32(e != 95)&base.B2i32(e != 45) != 0 {
		goto d
	}
	if uint32(a) < 3 {
		goto d
	}
	f = 1
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if g == 45 {
		d = f
		goto b
	}
	if g != 95 {
		goto e
	}
	d = f
b:
	return d
a:
	d = -1
	goto b
e:
	h = 0
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if i == 45 {
		d = h
		goto b
	}
	if i == 95 {
		d = h
		goto b
	}
	if a == 2 {
		goto a
	}
	c = 2
f:
	j = l0 + c
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(k != 95)&base.B2i32(k != 45) != 0 {
		goto c
	}
	if uint32(a) <= uint32(c+2) {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(j+2))))
	if base.B2i32(l != 95)&base.B2i32(l != 45) != 0 {
		goto c
	}
	return c + 1
d:
	if a == 1 {
		goto a
	}
	goto e
c:
	n = c + 1
	if a != n {
		c = n
		goto f
	}
	goto a
	goto a
}
func Fn2841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, s, b, t, g, u, h, v, e, w, x, i, y, z, j, k int32
	var l, n, A, o, B, p, q, C, r, D, E, c, d, F int32
	f = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	Fn2371(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != g {
		goto d
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	i = 1
	y = Fn9548(m, e, b+12, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	j = e
	k = i
	l = 9
f:
	n = 0
	Fn9525(m, l, k, n, n, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2371(m, o-16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o-8)))
	if p == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 6 <= uint32(base.I32_rotl(r, int32(4))-1) {
		goto h
	}
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = Fn25038(m, p, c+12)
	a = m.M
	if d != 0 {
		goto i
	}
j:
	m.G0 = c + 16
	goto b
d:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	k = f
	l = g
	goto f
e:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	goto c
g:
	q = 0
	Fn11869(m, q, 8604678, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	Fn9533(m, 1, 9101839, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F | 16
	goto j
}
func Fn2847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, t, b, g, u, h, v, c, i, j, k, l, w, x, n, o int32
	var p, q, y, r, z, A, e, f, B, C, s int32
	d = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != g {
		goto c
	}
	c = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 6 {
		goto d
	}
	if i == 4 {
		goto e
	}
	l = 1
	w = Fn9555(m, c, b+12, b+8, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	n = c
	o = l
	p = 9
	q = 28
g:
	Fn9525(m, p, o, 0, q, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	s = -1
h:
	m.G0 = b + 16
	return s
b:
	B = Fn2850(m, l1, e, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = B
	goto h
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = A
	f = z
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	e = r
	f = 0
	goto b
c:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		n = d
		o = d
		p = g
		q = 0
		goto g
	}
a:
	return 0
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = j
	f = k
	goto b
}
func Fn2965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, f, c, A, d, n, e, B, o, C, p, D, q, g int32
	var h, r, s, i, t, u, E, v, w, x, y, z, j int32
	b = 0
	if l1 != 0 {
		goto a
	}
	j = 0
b:
	return (j ^ int32(uint32(j)>>11)) * 32769
a:
	k = l1 & 3
	if 4 <= uint32(l1) {
		goto c
	}
	r = b
	s = b
d:
	i = l0 + s
	t = r
	u = k
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = (t + E) * 1025
	w = int32(uint32(v)>>6) ^ v
	x = 1
	y = u - x
	if y != 0 {
		i = i + x
		t = w
		u = y
		goto e
	}
	z = w
f:
	j = z * 9
	goto b
c:
	l = b
	f = b
g:
	c = l0 + f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = 1025
	n = (l + A) * d
	e = 6
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	o = (int32(uint32(n)>>(uint(e)%32)) ^ n + B) * d
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	p = (int32(uint32(o)>>(uint(e)%32)) ^ o + C) * d
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	q = (int32(uint32(p)>>(uint(e)%32)) ^ p + D) * d
	g = int32(uint32(q)>>(uint(e)%32)) ^ q
	h = f + 4
	if l1&-4 != h {
		l = g
		f = h
		goto g
	}
	if k == 0 {
		z = g
		goto f
	}
	r = g
	s = h
	goto d
}
func Fn3048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, b, B, C, D, E, g, f, o, e, p, q, F, G, r int32
	var l, s, H, h, t, i, u, I, v, J, w, K, c, L, N, O int32
	var j, n, k, P, Q, R, S, x, y, T, U, z, V int32
	_, _ = D, N
	A = m.G0
	d = A - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if B == 27 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		goto a
	}
	if l2 == g {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)+24))
	o = 511
	e = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	p = 261632
	q = 133955584
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		l = f&o + e&o | (f&p + e&p | (f&q + e&q | e&-134217728))
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G == 1 {
		l = e | f
		goto b
	}
	if uint32(e) < uint32(f) {
		goto g
	}
	r = e
h:
	l = r
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	h = l2
k:
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t != 0 {
		h = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if i != 0 {
		goto l
	}
	w = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	if g != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = 20858576
	N = Fn3007(m, L, 9256310, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if n != 0 {
		goto o
	}
p:
	if j != 0 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == P {
		goto s
	}
t:
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if c == R {
		goto u
	}
v:
	Fn3029(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = x - 52
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(y) <= uint32(T) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(U) <= uint32(y) {
		goto d
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(x-z))) = uint8(z)
d:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(V)
n:
	m.G0 = d + 32
	return 0
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 20858576
	D = Fn3007(m, C, 8651953, d+16)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto f
	}
c:
	return 0
g:
	r = f
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = s
	goto j
l:
	u = *(*int32)(unsafe.Add(a, uint32(i)+24))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I == 7 {
		goto w
	}
	v = u*36 + 20858528
x:
	J = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = J
	goto m
w:
	v = u*36 + 20857824
	goto x
o:
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = j
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = n
	goto r
s:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	goto v
}
func Fn3059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, n, i, o, j, k, b, p, q, g, e, h, r, l int32
	var s, t, u, v, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(f)+24))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		goto b
	}
	k = d&133955584 + 262144 | d&-133955585
c:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
d:
	b = Fn3028(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	l = g
g:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = Fn3111(m, l1, b+8, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn3067(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return v
b:
	if d&133955584 != 0 {
		goto d
	}
	i = 262144
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 1 {
		goto h
	}
	j = d | i
i:
	k = j
	goto c
h:
	j = i
	goto i
a:
	return 0
e:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if h != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = b
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = r
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = b
	goto k
}
func Fn3069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, j, k, l, n, o, p, f, q, r, s, t, u, c int32
	var v, w, x, d, e, y, z, A, B, b, C int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if j != 2106 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+51)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3110(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn3109(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = d - 52
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) <= uint32(y) {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d-44)))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = A
b:
	C = m.G0
	m.G0 = C + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = k
	b = l0 + 48
	goto b
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = f
	b = 0
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = x
	b = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(d-48))) = 2142
	b = c
	goto b
}
func Fn3447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, f, d, l, n, t, u, v, g, o, p, c, w, x, y int32
	var z, q, h, i, r, e, A, s, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b = l2 - l1
	if b != 0 {
		goto a
	}
b:
	p = k + b
c:
	c = p
d:
	if c == 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(q) < uint32(h+b) {
		goto g
	}
	j = h
h:
	if b != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + j
	return l2
a:
	f = l1
	d = k
	l = b
k:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 0 {
		p = d
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[20]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[20]))))
	if t != v {
		goto l
	}
	g = 1
	o = l - g
	if o != 0 {
		f = f + g
		d = d + g
		l = o
		goto k
	}
	goto b
l:
	c = 0
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, w, l1, 18)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2577
		return l1
	}
m:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2597
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	return l1 + (c - z)
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	r = b + q - i + 4096
	e = Fn3530(m, i, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	if e == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e + r
	s = e + (h - i)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s
	j = s
	goto h
i:
	base.MemoryCopy(m, j, l1, b)
	goto j
}
func Fn3790(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, c, j, f, k, l, n, d, o, p, q, r, s, t, u int32
	var v, w, x, y, z, e, g, A, B, C, b, D int32
	_ = k
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c != 0 {
		goto e
	}
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if n != 0 {
		goto g
	}
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == e {
		b = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = m.T0[g].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = B
b:
	D = m.G0
	m.G0 = D + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if uint32(c-65377) <= 62 {
		goto h
	}
	f = c
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2767
	k = Fn3789(m, f, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2768
	goto f
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	f = j | 12288
	goto i
a:
	return 0
g:
	d = -1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 27, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		b = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 40, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < 0 {
		b = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, 66, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		b = d
		goto b
	}
	goto c
	goto c
}
func Fn3878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, e, b, l, i, f, j, n, g, c, d, o, k, p, q, r int32
	var s int32
	h = l3 - (l0 + l1)
	if uint32(l2) < uint32(h) {
		goto a
	}
	e = h
b:
	if 2 <= uint32(e) {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	return l
e:
	i = b + e&-2
	if uint32(l3) < uint32(i) {
		goto f
	}
	f = i
g:
	j = f - 2
	n = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if n&252 == 216 {
		goto h
	}
	g = f
i:
	c = g - b
	if 2 <= uint32(c) {
		goto j
	}
	if g == b {
		goto k
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[6])))
	return s
a:
	e = l2
	goto b
c:
	b = l0 + l1&-2
	if 1 < l3-b {
		goto e
	}
	goto d
f:
	f = l3
	goto g
h:
	g = j
	goto i
j:
	d = Fn9488(m, c, 1, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto m
	}
n:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(k+c))) = uint8(p)
	return d
l:
	return 0
m:
	base.MemoryCopy(m, k, b, c)
	goto n
k:
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	return q
}
func Fn3880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, e, b, l, h, f, n, i, j, c, d, o, k, p, q, r int32
	var s int32
	g = l3 - (l0 + l1)
	if uint32(l2) < uint32(g) {
		goto a
	}
	e = g
b:
	if 2 <= uint32(e) {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	return l
e:
	h = b + e&-2
	if uint32(l3) < uint32(h) {
		goto f
	}
	f = h
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f-1))))
	if n&252 == 216 {
		goto h
	}
	i = 0
i:
	j = f + i
	c = j - b
	if 2 <= uint32(c) {
		goto j
	}
	if j == b {
		goto k
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[6])))
	return s
a:
	e = l2
	goto b
c:
	b = l0 + l1&-2
	if 1 < l3-b {
		goto e
	}
	goto d
f:
	f = l3
	goto g
h:
	i = -2
	goto i
j:
	d = Fn9488(m, c, 1, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto m
	}
n:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(k+c))) = uint8(p)
	return d
l:
	return 0
m:
	base.MemoryCopy(m, k, b, c)
	goto n
k:
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	return q
}
func Fn3968(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, n, c, d, o, p, q, r, s int32
	var t, u, f, v, w, x int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if i == 8 {
		goto c
	}
	e = 0
d:
	k = Fn9561(m, h, e, 9067766, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(r) <= 1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+76))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = b + 48
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn11869(m, 0, 8914978, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3970(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, e, q, c, d, r, f int32
	var s int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h == 8 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	n = Fn9560(m, k, 9289602, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto c
	}
	e = 0
	Fn8924(m, e, 8192, 8909260, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = Fn27955(m, 9210321)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(s)
b:
	m.G0 = b + 16
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto c
	}
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
e:
	base.MemoryCopy(m, f, int32(9210321), c)
	goto f
}
func Fn3983(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, c, d, p, q, r, s, t int32
	var u, v, w, f, x, y, z, A, g int32
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9561(m, i, e, 9067766, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(s) <= 1 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+24))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
	g = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	m.G0 = b + 48
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11869(m, 0, 8914978, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	g = 3
	goto h
}
func Fn3985(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, n, c, d, o, p, q, r, s int32
	var t, u, f, v, w, x int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if i == 8 {
		goto c
	}
	e = 0
d:
	k = Fn9561(m, h, e, 9067766, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(r) <= 1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+60))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = b + 48
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn11869(m, 0, 8914978, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, c, d, p, q, r, s, t int32
	var u, v, w, f, x, y, z, A, g int32
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9561(m, i, e, 9067766, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(s) <= 1 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+40))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
	g = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	m.G0 = b + 48
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11869(m, 0, 8914978, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	g = 2
	goto h
}
func Fn4012(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, n, c, d, o, p, q, r, s int32
	var t, u, v, f, w, x, y, z int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if i == 8 {
		goto c
	}
	e = 0
d:
	k = Fn9561(m, h, e, 9067766, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+108))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
b:
	m.G0 = b + 48
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn11869(m, 0, 8914978, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, e, t, f, u, d, v, g, h, w, x, i, j, k, l int32
	var y, z, c, A, n, o, p, q, r int32
	s = m.G0
	b = s - 16
	m.G0 = b
	e = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != e {
		goto d
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	h = 1
	w = Fn9548(m, d, b+12, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	i = h
	j = d
	k = 9
g:
	l = 0
	Fn9525(m, k, i, l, l, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if c < 0 {
		goto h
	}
	n = 2147483647
	if uint32(n) <= uint32(c) {
		goto i
	}
	o = c
j:
	p = m.Gophper.Alarm(m, o)
	a = m.M
	q = 0
	if q < p {
		goto k
	}
	r = q
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = z
	goto c
d:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		i = 0
		j = 0
		k = e
		goto g
	}
a:
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = g
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	Fn9533(m, 1, 8432833, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	o = n
	goto j
k:
	r = p
	goto l
}
func Fn4364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	h := m.M
	var i, j, e, f, d, g, l, n, c, a, k, o, b int32
	i = 8506125
	if 1023 < uint32(l1) {
		a = i
		goto a
	}
	j = 15
	e = l1 & j
	if e != 0 {
		goto f
	}
	f = l0 & j
g:
	if e != 0 {
		goto h
	}
	d = l0 & -16
i:
	if d == 0 {
		goto c
	}
	if f == 8 {
		goto d
	}
	if d&896 == 0 {
		goto d
	}
	a = 9039249
a:
	k = 0
	Fn9533(m, l2, a, k)
	h = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	b = k
b:
	return b
f:
	f = e
	goto g
c:
	c = 1
	switch f - c {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 10, 11:
		b = c
		goto b
	case 8:
		goto k
	case 9:
		goto l
	default:
		a = i
		goto a
	}
h:
	d = l1 & 1008
	goto i
d:
	if d&512 == 0 {
		goto c
	}
	g = 0
	Fn8924(m, g, 8192, 8911848, g)
	h = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(h, _consts[25]))
	if n != 0 {
		b = g
		goto b
	}
	goto c
e:
	return 0
k:
	if l3 == 0 {
		b = c
		goto b
	}
	a = 9254290
	goto a
j:
	if l3 == 0 {
		b = c
		goto b
	}
	a = 9254229
	goto a
l:
	if l3 != 0 {
		b = c
		goto b
	}
	a = 9254166
	goto a
}
func Fn4386(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, c, f, g, k, l, n, d, o, p, q, e, r int32
	var s, t, u, v, w, x int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = c - 24
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto e
	}
	d = c - 88
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if p == 0 {
		goto f
	}
	e = c - 80
	r = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(r)
	s = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	t = Fn4387(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 16
	return
d:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
f:
	Fn4326(m, g, d, 9204058, 8507911)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	v = Fn27948(m, e, 9209722)
	a = m.M
	if v != 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn4327(m, w, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, e, f, k, g, w, x, y, c, h, l, z, A, B, n, C int32
	var o, D, p, q, d, E, F, r, i, b, G, H, I, J, s, t int32
	var K, L, N, O, P, u, Q, j int32
	v = m.G0
	e = v - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 1
	g = Fn9493(m, k, 12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = 22762732
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	y = x | 12
	*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(y)
	if l3 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = 10
	l = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z&4 != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o+(D|h)<<2)))
	if p == -1 {
		i = l
		goto c
	}
	q = p
h:
	d = q + o
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if E != h {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F != 0 {
		goto d
	}
	b = d
e:
	if b == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if G == 4 {
		goto i
	}
	I = Fn11633(m, b, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = I
j:
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	t = 0
	Fn4512(m, l0, t, 8978111, 187)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = t
f:
	m.G0 = e + 16
	return j
a:
	return 0
b:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = Fn19912(m, L, l1+16, N, g+4, e+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		j = k
		goto f
	}
	u = 0
	Fn4512(m, l0, u, 8978111, 196)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = u
	goto f
c:
	b = i
	goto e
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(h) < uint32(A) {
		goto k
	}
l:
	b = 0
	goto e
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = B + 160
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if C != 0 {
		i = n
		goto c
	}
	goto l
m:
	i = l
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r != -1 {
		q = r
		goto h
	}
	goto m
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	s = H
	goto j
}
func Fn4568(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, n, x, c, y, d, b, z, h, e, A, o, B, i, j, p int32
	var q, r, f, s, g, t, C, k, u, v, D, E, l, F, G, H int32
	var I, J int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[28]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, G+16, 0, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return
	}
a:
	return
h:
	I = Fn27045(m, u)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if A&1 != 0 {
		goto i
	}
	r = e
j:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto j
	}
	g = s
b:
	t = g
k:
	if t == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	k = C
c:
	u = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if u != 0 {
		goto h
	}
	v = 0
	Fn11869(m, v, 8915501, v)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
l:
	E = *(*int32)(unsafe.Add(a, _consts[28]))
	l = E
	goto f
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = B
	j = o - 1
n:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto n
	}
	g = q
	goto b
m:
	t = 0
	goto k
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
}
func Fn4614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, y, c, z, d, b, A, h, e, B, o, C, i, j, p int32
	var q, r, f, s, g, t, D, k, u, v, w, E, F, l, G, H int32
	var I, J int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[29]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, H+16, 0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
h:
	Fn27076(m, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto i
	}
	r = e
j:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto j
	}
	g = s
b:
	t = g
k:
	if t == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	k = D
c:
	u = k - 12
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		goto h
	}
	w = 0
	Fn11869(m, w, 8915411, w)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
l:
	F = *(*int32)(unsafe.Add(a, _consts[29]))
	l = F
	goto f
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = C
	j = o - 1
n:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto n
	}
	g = q
	goto b
m:
	t = 0
	goto k
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
}
func Fn4632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, o, y, c, z, d, b, A, h, e, B, p, C, i, j, q int32
	var r, s, f, t, g, u, D, k, l, v, E, F, n, G, H, I int32
	var J, w int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[29]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto e
	}
	n = b
f:
	if n == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, H+16, 0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
d:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
h:
	if l == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+156))
	w = J
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto k
	}
	s = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(f == b)
	if f == b {
		g = t
		goto b
	}
	if f != 0 {
		s = f
		goto l
	}
	g = t
b:
	u = g
m:
	if u == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	k = D
c:
	l = *(*int32)(unsafe.Add(a, uint32(k-12)))
	if l != 0 {
		goto h
	}
	v = 0
	Fn11869(m, v, 8915411, v)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
n:
	F = *(*int32)(unsafe.Add(a, _consts[29]))
	n = F
	goto f
k:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = C
	j = p - 1
p:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	g = r
	goto b
o:
	u = 0
	goto m
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
i:
	w = 0
	goto j
}
func Fn4639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, f, n, c, d, b, o, p, q, e, r, s, t, u, v int32
	var w, g, x, y, h, z, i, j int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k == 6 {
		goto c
	}
	f = Fn11641(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		j = -1
		goto d
	}
	c = f
	d = f
e:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b != 0 {
		goto f
	}
g:
	p = Fn27107(m, l0, c+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
h:
	if d == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	if g != 1 {
		goto i
	}
	i = 0
j:
	j = i
d:
	return j
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = l
	d = 0
	goto e
a:
	return 0
k:
	e = Fn9488(m, b, 1, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
m:
	s = 10
	*(*uint16)(unsafe.Add(a, uint32(b+e))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = Fn27107(m, l0, e, t+1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn9438(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = u
	goto h
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+b)+15)))
	if o != 10 {
		goto k
	}
	goto g
l:
	base.MemoryCopy(m, e, c+16, b)
	goto m
i:
	i = -1
	goto j
}
func Fn4648(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, o, y, c, z, d, b, A, h, e, B, p, C, i, j, q int32
	var r, s, f, t, g, u, D, k, l, v, E, F, n, G, H, I int32
	var J, w int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[28]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto e
	}
	n = b
f:
	if n == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, H+16, 0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
d:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
h:
	if l == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+256))
	w = J
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto k
	}
	s = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(f == b)
	if f == b {
		g = t
		goto b
	}
	if f != 0 {
		s = f
		goto l
	}
	g = t
b:
	u = g
m:
	if u == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	k = D
c:
	l = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if l != 0 {
		goto h
	}
	v = 0
	Fn11869(m, v, 8915501, v)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
n:
	F = *(*int32)(unsafe.Add(a, _consts[28]))
	n = F
	goto f
k:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = C
	j = p - 1
p:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	g = r
	goto b
o:
	u = 0
	goto m
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
i:
	w = 1
	goto j
}
func Fn4649(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, p, z, d, A, e, b, B, j, f, C, q, D, k, l, r int32
	var s, t, g, u, h, v, E, n, c, w, F, G, o, H, I, J int32
	var x, K, L, N, i int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		goto e
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[28]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto f
	}
	o = b
g:
	if o == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9525(m, 3, 1, I+16, 0, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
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
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
i:
	x = 4
	if c == 0 {
		i = x
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if K != 0 {
		i = x
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if L != 0 {
		i = 1
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+264))
	i = N
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		n = j
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if f == b {
		n = j
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto j
	}
	t = f
k:
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == b)
	if g == b {
		h = u
		goto c
	}
	if g != 0 {
		t = g
		goto k
	}
	h = u
c:
	v = h
l:
	if v == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	n = E
d:
	c = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if c != 0 {
		goto i
	}
	w = 0
	Fn11869(m, w, 8915501, w)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
m:
	G = *(*int32)(unsafe.Add(a, _consts[28]))
	o = G
	goto g
j:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = D
	l = q - 1
o:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = base.B2i32(r == b)
	if r == b {
		h = s
		goto c
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto o
	}
	h = s
	goto c
n:
	v = 0
	goto l
h:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
}
func Fn4650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, o, z, c, A, d, b, B, i, e, C, p, D, j, k, q int32
	var r, s, f, t, g, u, E, l, h, v, F, G, n, H, I, J int32
	var K, L, w, x int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[28]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto e
	}
	n = b
f:
	if n == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, I+16, 0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
d:
	o = 1
	Fn9524(m, o, o)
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
h:
	Fn27062(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+256))
	w = L
j:
	if w == 1 {
		goto k
	}
	x = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		l = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		l = i
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	l = E
c:
	h = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if h != 0 {
		goto h
	}
	v = 0
	Fn11869(m, v, 8915501, v)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
p:
	G = *(*int32)(unsafe.Add(a, _consts[28]))
	n = G
	goto f
m:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = D
	k = p - 1
r:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto r
	}
	g = r
	goto b
q:
	u = 0
	goto o
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
i:
	w = 1
	goto j
k:
	x = 2
	goto l
}
func Fn4661(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, q, z, c, A, d, b, B, i, e, C, r, D, j, k, s int32
	var t, u, f, v, g, w, E, l, h, x, F, G, n, H, I, J int32
	var o, K, L, p int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[28]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto f
	}
	n = b
g:
	if n == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, I+16, 0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
e:
	q = 1
	Fn9524(m, q, q)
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
i:
	o = 0
	if h == o {
		p = o
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+256))
	if K != 0 {
		p = o
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+568))
	p = L
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		l = i
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		l = i
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto j
	}
	u = e
k:
	f = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(f == b)
	if f == b {
		g = v
		goto b
	}
	if f != 0 {
		u = f
		goto k
	}
	g = v
b:
	w = g
l:
	if w == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	l = E
d:
	h = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if h != 0 {
		goto i
	}
	x = 0
	Fn11869(m, x, 8915501, x)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
m:
	G = *(*int32)(unsafe.Add(a, _consts[28]))
	n = G
	goto g
j:
	r = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if r == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = D
	k = r - 1
o:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = base.B2i32(s == b)
	if s == b {
		g = t
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto o
	}
	g = t
	goto b
n:
	w = 0
	goto l
h:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
}
func Fn4744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, d, o, p, c, q, e, r, s, t, u, f int32
	var v, g, w, h, x, i, y, z int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	l = Fn9560(m, k, 8719175, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	c = *(*int32)(unsafe.Add(a, uint32(d-p)))
	if c == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch t - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	x = *(*int32)(unsafe.Add(a, _consts[31]))
	i = 0
	y = Fn10001(m, x, i, 8930244, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
c:
	q = *(*int32)(unsafe.Add(a, _consts[30]))
	e = 0
	r = Fn10001(m, q, e, 8490495, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
d:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	if w&96 != 0 {
		goto g
	}
	h = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
f:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	if v&32 != 0 {
		goto i
	}
	g = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto a
e:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	if u&64 != 0 {
		goto k
	}
	f = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto a
k:
	f = 3
	goto l
i:
	g = 3
	goto j
g:
	h = 2
	goto h
}
func Fn4757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, d, n, o, e, c, p, f, q, r, g, s, t int32
	var h, u, v, w, x, y, z, i, A, B, C, D, E int32
	_, _, _, _ = q, u, y, B
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	e = d - o
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto e
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if s != 1 {
		goto c
	}
	if g&128 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[33]))
	h = 0
	u = Fn10001(m, t, h, 8402212, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	f = 0
	q = Fn10001(m, p, f, 8490495, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
c:
	w = g & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = Fn4818(m, x, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	B = Fn10001(m, A, 0, 8580213, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, b, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, e, c, f, g, A, B, C, h int32
	_ = n
	i = m.G0
	d = i - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = Fn9248(m, j, k+l, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = Fn9240(m, p, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != l2 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+104))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = y - z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f < e {
		goto c
	}
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	C = B | 2
	*(*uint16)(unsafe.Add(a, uint32(c)+106)) = uint16(C)
	h = l2
e:
	m.G0 = d + 16
	return h
a:
	return 0
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+48))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	Fn9216(m, l0, 0, 2, 1, 4, 9283340, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = -1
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	g = e
	goto d
}
func Fn4923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, d, k, l, e, n, o, f, p, q, r, g, c, h, s int32
	var t, i, u, v, w, x, y int32
	_ = v
	j = m.G0
	b = j - 16
	m.G0 = b
	d = Fn11253(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn11262(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto c
	}
	Fn9573(m, l1, 8826753, 4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto e
	}
	Fn9573(m, l1, 8875700, 6)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if g != 0 {
		goto g
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = Fn11292(m, u, 8521174, 7, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9572(m, l1, 8892088, 3, x)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
c:
	Fn9577(m, l1, 8826753, 4, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	Fn9577(m, l1, 8875700, 6, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
g:
	c = 4
	h = g
h:
	Fn9592(m, b, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(t+c)))
	if i != 0 {
		c = c + 4
		h = i
		goto h
	}
	goto b
	goto b
}
func Fn4931(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, s, b, t, f, u, d, v, w, g, h, x, i, e, y, z int32
	var A, j, B, C, k, l, n, o, p, q, r, D int32
	c = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto e
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto f
	}
	g = 1
	h = Fn9542(m, d, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		i = h
		goto b
	}
	k = d
	l = g
	n = 4
g:
	o = k
	p = n
	q = l
	r = 9
h:
	Fn9525(m, r, q, 0, p, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
d:
	if y == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 63
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	f = 2
	Fn9524(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		o = c
		p = c
		q = c
		r = 1
		goto h
	}
a:
	return
b:
	e = l0 - -64
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z == 4 {
		goto j
	}
	j = 2
	B = Fn9548(m, e, b+12, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	k = e
	l = j
	n = 0
	goto g
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	i = w
	goto b
j:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn5313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, n, o, p, c int32
	d = m.G0
	a = d - 80
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+52))) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a+48))) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = a + 60
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = a + 76
	f = Fn9560(m, e, 8509548, a+32)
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
	h = *(*int32)(unsafe.Add(b, uint32(a)+68))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = h
	i = *(*int32)(unsafe.Add(b, uint32(a)+56))
	*(*int32)(unsafe.Add(b, uint32(a+20))) = i
	j = *(*int32)(unsafe.Add(b, uint32(a)+76))
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	k = *(*int32)(unsafe.Add(b, uint32(a)+64))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = k
	l = *(*int32)(unsafe.Add(b, uint32(a)+72))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int32)(unsafe.Add(b, uint32(a)+60))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = n
	o = Fn5471(m, l1, l5, l3, l2, 8509586, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = o
	c = 0
	goto c
}
func Fn5472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, c, j, k, b, l, f, n, o, p, q, r, s, e, g, t int32
	var h, u, v, w, x, y, d int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if j != 1 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k&254 != 4 {
		goto c
	}
	b = Fn11646(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = b + 16
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn9495(m, f, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	e = 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g&64 != 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		d = e
		goto a
	}
	if g&128 != 0 {
		goto e
	}
	Fn9438(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = e
a:
	m.G0 = c + 16
	return d
c:
	v = Fn5474(m, l0, l1, c+8, c+12)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(l2))) = x
		y = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = y
		d = v
		goto a
	}
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	d = 0
	goto a
e:
	Fn27978(m, b)
	a = m.M
	d = e
	goto a
}
func Fn5537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, l, n, c, o, p, d, q, e, r, s int32
	var f, t, u, v, w, x int32
	var y int64
	_ = w
	g = m.G0
	b = g - 32
	m.G0 = b
	h = Fn5451(m, l1, b+28, b+4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j != 42 {
		goto b
	}
	k = Fn11253(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+8, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != -1 {
		f = c
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if p == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	e = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11795(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
e:
	f = -1
d:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+120)))
	if t == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = Fn11301(m, v, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	m.G0 = b + 32
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	goto e
a:
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto g
}
func Fn5628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, i, j, k, l, n, o, p, d, q, e, r, s, t int32
	var f, u, g, v, w int32
	_ = n
	h = m.G0
	b = h - 48
	m.G0 = b
	c = Fn9459(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = Fn10029(m, l0, b+32, b+16, 1, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if p == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	e = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11795(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if t == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	g = u - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
a:
	return
}
func Fn5843(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9560(m, h, 8389964, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5837(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5471(m, d, d, b+12, 9102762, 9355702, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5909(m, c, e, p, n, 43)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5932(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, y)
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
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[36]))
	t = Fn9980(m, s, 8851153, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5844(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9560(m, h, 8389964, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5837(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5471(m, d, d, b+12, 9102760, 9355702, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5909(m, c, e, p, n, 43)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5932(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, y)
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
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[36]))
	t = Fn9980(m, s, 8851153, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5848(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9560(m, h, 8389964, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5837(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5471(m, d, d, b+12, 9101224, 9355702, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5909(m, c, e, p, n, 58)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5946(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, y)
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
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[36]))
	t = Fn9980(m, s, 8851153, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5849(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9560(m, h, 8389964, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5837(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5471(m, d, d, b+12, 9099186, 9355702, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5909(m, c, e, p, n, 43)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5932(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, y)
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
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[36]))
	t = Fn9980(m, s, 8851153, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9560(m, h, 8389964, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5837(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5471(m, d, d, b+12, 9102751, 9355702, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5909(m, c, e, p, n, 58)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5946(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, y)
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
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[36]))
	t = Fn9980(m, s, 8851153, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9560(m, h, 8389964, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5837(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5471(m, d, d, b+12, 9111642, 9355702, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5909(m, c, e, p, n, 42)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5953(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, y)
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
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[36]))
	t = Fn9980(m, s, 8851153, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9560(m, h, 8389964, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5837(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5471(m, d, d, b+12, 9109568, 9355702, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5909(m, c, e, p, n, 42)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5953(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, y)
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
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[36]))
	t = Fn9980(m, s, 8851153, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9560(m, h, 8389964, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5837(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5471(m, d, d, b+12, 9009709, 9355702, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5909(m, c, e, p, n, 36)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5929(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, y)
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
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[36]))
	t = Fn9980(m, s, 8851153, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, h, c, i, j, k, l, n, o, p, f, q, d, r, s, g int32
	var t, u, v, w, b, x, y, z int32
	_ = y
	e = l1
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = uint16(e)
	h = *(*int32)(unsafe.Add(a, uint32(l0+e<<2+16)))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i)+120)))
	if j != 1 {
		goto c
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if k == 1 {
		goto c
	}
	l = Fn5910(m, c, 9350462, 15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+120)) = uint16(p)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+164))
	*(*int32)(unsafe.Add(a, uint32(f)+164)) = q + 15
c:
	d = -1
	r = Fn5911(m, l0, l2, l3, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		b = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+164))
	*(*int32)(unsafe.Add(a, uint32(g)+164)) = t + l3
	u = Fn5912(m, l0, l0+83024)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		b = d
		goto b
	}
	if l4 != -1 {
		goto f
	}
d:
	b = 0
b:
	return b
e:
	x = *(*int32)(unsafe.Add(a, _consts[36]))
	y = Fn9980(m, x, 8454771, 0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return -1
	}
a:
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
	if l4 != w {
		b = d
		goto b
	}
	goto d
	goto d
}
func Fn6050(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, e, f, o, p, g, q, r, b, s, h, t, u, v int32
	var d, i, c, w, x, j int32
	_ = u
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if b == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s&268435456 != 0 {
		goto e
	}
	h = 25549336
f:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = Fn9569(m, l1, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-16))) = b
	*(*int32)(unsafe.Add(a, uint32(d-12))) = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	j = 262
h:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = j
a:
	return
c:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
b:
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[25]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[40]))
	if o == p {
		goto a
	}
	goto j
e:
	h = 25549332
	goto f
g:
	j = 6
	goto h
}
func Fn6063(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, c, e, o, p, f, q, g, r, s, t, h, u, v int32
	var b, d, w, x, i, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r == 1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+68))
	b = v
e:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b+24))))
	if base.B2i32(2 <= uint32(d-63))&base.B2i32(d != 164) == 0 {
		goto f
	}
g:
	b = b + 28
	goto e
b:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
h:
	return
a:
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	if e != 0 {
		goto i
	}
j:
	f = 0
	Fn11869(m, f, 8491073, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = *(*int32)(unsafe.Add(a, _consts[40]))
	if o == p {
		goto a
	}
	goto j
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != 0 {
		goto k
	}
	h = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	return
k:
	h = 3
	goto l
m:
	if d == 64 {
		goto n
	}
	j = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if w == u+1 {
		goto m
	}
	goto g
n:
	x = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if x != 0 {
		goto p
	}
	i = 2
q:
	j = i
	goto o
p:
	i = 3
	goto q
}
func Fn6175(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, b, e, l, n, f, o, p, q, r, s, d, g, t int32
	var u, c, v, w, x, h, y int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if b == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if p == 0 {
		goto e
	}
	q = Fn11253(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	s = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if s == 0 {
		goto b
	}
	d = 0
	g = 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+288))
	u = *(*int32)(unsafe.Add(a, uint32(t+d)))
	c = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 == 0 {
		goto g
	}
h:
	Fn9591(m, l1, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = g + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if uint32(h) < uint32(y) {
		d = d + 4
		g = h
		goto f
	}
b:
	return
c:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	if e != 0 {
		goto i
	}
j:
	f = 0
	Fn11869(m, f, 8491073, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[40]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	goto h
}
func Fn6179(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, e, f, o, p, g, q, b, r, h, s, t, u, d int32
	var i, c, v, w, j int32
	_ = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if e == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
e:
	return
b:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[25]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[40]))
	if o == p {
		goto e
	}
	goto g
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r&268435456 != 0 {
		goto h
	}
	h = 25549336
i:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = Fn9569(m, l1, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-16))) = b
	*(*int32)(unsafe.Add(a, uint32(d-12))) = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	j = 262
k:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = j
	return
h:
	h = 25549332
	goto i
j:
	j = 6
	goto k
}
func Fn6186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, h, i, s, t, j, u, k, d, l, g, e, v, n int32
	var f, b, c, w, o, x, y int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = k + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = 0
	if l == g {
		f = g
		goto a
	}
	e = l
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+(d-1)))))
	if 92 != v {
		goto f
	}
	f = d + e - 1
a:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
h:
	return
c:
	Fn9523(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
b:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[25]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	Fn11869(m, j, 8491073, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	if s == t {
		goto h
	}
	goto j
f:
	n = e - 1
	if n != 0 {
		e = n
		goto e
	}
	f = g
	goto a
g:
	b = f - d
	c = Fn9485(m, b&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	o = c + 16
	if b != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(x)
	return
k:
	base.MemoryCopy(m, o, d, b)
	goto l
}
func Fn6220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, q, e, f, r, s, g, t, b, h, i, u, v, j, k int32
	var w, x, y, c, z, l, n, d int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(q-16)))
	if e == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i&16 != 0 {
		goto e
	}
	if i&512 != 0 {
		d = 2
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+32))
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	c = x + (y-32)&-16
f:
	if c == 0 {
		d = 2
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	l = z
g:
	if l&255 != 0 {
		goto h
	}
	n = 2
i:
	d = n
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
j:
	return
b:
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
k:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[25]))
	if f != 0 {
		goto l
	}
m:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto k
	}
	return
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	if r == s {
		goto j
	}
	goto m
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(h)+36))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	j = u + v<<4
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if k != 12 {
		l = k
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	c = w
	goto f
h:
	n = 3
	goto i
}
func Fn6281(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, h, i, s, t, j, u, k, d, l, g, e, v, n int32
	var f, b, c, w, o, x, y int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = k + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = 0
	if l == g {
		f = g
		goto a
	}
	e = l
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+(d-1)))))
	if 92 != v {
		goto f
	}
	f = d + e - 1
a:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
h:
	return
c:
	Fn9523(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
b:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[25]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	Fn11869(m, j, 8491073, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	if s == t {
		goto h
	}
	goto j
f:
	n = e - 1
	if n != 0 {
		e = n
		goto e
	}
	f = g
	goto a
g:
	b = f - d
	c = Fn9485(m, b&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	o = c + 16
	if b != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(x)
	return
k:
	base.MemoryCopy(m, o, d, b)
	goto l
}
func Fn6320(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, s, b, h, i, j, t, u, d, k, l, c, v, w, x, y int32
	var z, A, n, B, C, D, o, p, e, q, r, E, f, F int32
	var G int64
	_ = t
	g = 0
	s = m.G0
	b = s - 192
	m.G0 = b
	h = -1
	i = g
	j = g
c:
	if h != 1 {
		goto d
	}
	l = i
	c = j
e:
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = c
	Fn6335(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11853(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = 25636280
	u = *(*int32)(unsafe.Add(a, _consts[41]))
	d = b + 16
	*(*int32)(unsafe.Add(a, _consts[41])) = d
	k = b + 12
	if k != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(d))) = k
		l = 0
		c = u
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	D = int32(m.ExcTag)
	G = int64(m.ExcVals[0])
	m.ExcPending = 0
	if D == 0 {
		goto g
	}
	m.ExcPending = 1
h:
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0+16, v)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != -1 {
		goto i
	}
	Fn6335(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = -1
j:
	*(*int32)(unsafe.Add(a, _consts[41])) = c
	m.G0 = b + 192
	return n
i:
	n = 0
	goto j
g:
	o = int32(G)
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(o+4)))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	q = b + 12
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if r == 0 {
		goto b
	}
	if q == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E == q {
		goto k
	}
	f = 0
l:
	if f == 0 {
		goto m
	}
	h = f
	i = p
	j = c
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = r
	goto l
m:
	Fn12098(m, e, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, d, i, c, j, e, k, l, n, o, p, q, r int32
	var s, t int32
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if g&64 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	d = 262
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if i == 1 {
		goto e
	}
	e = 1
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(e)
	k = Fn10029(m, 0, 25549752, b, e, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
b:
	p = 0
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(p)
g:
	Fn11796(m, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn6390(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = b + 32
	return r
c:
	d = 6
	goto d
e:
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn8924(m, c, 2, 8602861, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto g
	}
a:
	return 0
f:
	Fn11796(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
}
func Fn6402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, f, d, g, c, h, i, j, k, l, n, o, p, q, r, e int32
	var s int32
	var t int64
	_ = k
	b = Fn9485(m, l2&-8+24)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = b + 16
	if l2 != 0 {
		goto d
	}
e:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+d))) = uint8(g)
	c = Fn11289(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch i - 1 {
	case 0:
		goto f
	default:
	case 6:
		goto g
	}
	n = Fn11258(m, c, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = n
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	e = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	return
a:
	return
d:
	base.MemoryCopy(m, d, l1, l2)
	goto e
f:
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = Fn11301(m, j, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6680(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, p, E, F, G, H, b, q, r, I, J, s, K, t, e, f int32
	var c, L, u, N, j, k, O, v, P, l, n, Q, w, h, x, d int32
	var g, y, z, R, A, o, S, T, B, U, C, D int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = i - 56
	E = Fn6635(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	q = i - 36
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto e
	}
	s = r
f:
	K = *(*int32)(unsafe.Add(a, _consts[44]))
	t = 4
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(K+s*12+t)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = L & t
	if u != 0 {
		goto g
	}
	if uint32(f) <= uint32(c) {
		d = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = c
	n = P + c*24 + 8
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Q != 0 {
		h = l
		goto c
	}
	w = l + 1
	if f != w {
		l = w
		n = n + 24
		goto h
	}
	d = e
a:
	g = d
i:
	if g == 0 {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if y == 12 {
		goto k
	}
	A = g
	o = y
l:
	if o&255 == 10 {
		goto m
	}
	B = o
n:
	switch B&255 - 7 {
	case 0:
		D = 3
		goto o
	case 1:
		goto p
	default:
	}
	D = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	return
b:
	return
d:
	Fn9523(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	return
e:
	Fn6646(m, b, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	s = J
	goto f
c:
	if uint32(f) <= uint32(h) {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u != 0 {
		goto q
	}
	d = x + h*24
	goto a
g:
	if uint32(f) <= uint32(c) {
		d = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = c
	k = N + c<<4 + 8
r:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if O != 0 {
		h = j
		goto c
	}
	v = j + 1
	if f != v {
		j = v
		k = k + 16
		goto r
	}
	d = e
	goto a
q:
	g = x + h<<4
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
k:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	A = z
	o = R
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	B = T
	goto n
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i-32))))
	if U&4 != 0 {
		goto s
	}
	C = 3
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	return
s:
	C = 2
	goto t
}
func Fn6815(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, j, k, l, n, d, e, b, o, f, g, p, h, q, r int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	k = Fn9560(m, j, 8389964, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
c:
	m.G0 = c + 16
	return
a:
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(n-24)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = Fn9459(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if h&65280 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if f != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r + 1
	goto c
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	goto g
}
func Fn6816(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, j, k, l, n, d, e, b, o, f, g, p, h, q, r int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	k = Fn9560(m, j, 8389964, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
c:
	m.G0 = c + 16
	return
a:
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(n-24)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = Fn9459(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if h&65280 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if f != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r + 1
	goto c
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	goto g
}
func Fn7058(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, f, o, d, e, g, p, h, q, r, s, t, i, j int32
	var u, v, w, c, x, y, k, z int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = b - 88
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		goto e
	}
f:
	k = -1
g:
	z = m.G0
	m.G0 = z + 32
	return k
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(b-84)))
	if d < 0 {
		goto a
	}
	e = d * 40
	g = d + 1
h:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(p+e)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+64))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto i
	}
	k = 0
	goto g
a:
	j = *(*int32)(unsafe.Add(a, uint32(b-60)))
	if j == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b-68))))
	if u != 1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = *(*int32)(unsafe.Add(a, uint32(b-36)))
	c = 0
	Fn10032(m, j, v, w, c, c, c, c, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b-68))) = uint8(y)
	goto f
b:
	return 0
i:
	i = g - 1
	if 0 < i {
		e = e - 40
		g = i
		goto h
	}
	goto a
	goto a
}
func Fn7095(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, c, t, K, L, N, O, d, P, u, Q, f, v, R, S, T int32
	var w, U, x, V, y, z, g, W, X, A, j, k, Y, Z, b, B int32
	var aa, ab, l, n, ac, C, o, D, h, i, ad, E, ae, af, F, p int32
	var G, q, r, s, ag, ah, H, ai, e, I int32
	_ = aa
	J = m.G0
	c = J - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 20
	N = Fn9560(m, K, 9067766, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != -1 {
		goto i
	}
j:
	m.G0 = c + 32
	return
b:
	return
i:
	d = t + -64
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if Q == 0 {
		goto k
	}
	Y = Fn7066(m, c+24, d, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == -1 {
		goto l
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+28))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == 0 {
		goto m
	}
	l = B
n:
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(n+(ac|l)<<2)))
	if C == -1 {
		goto o
	}
	o = C + n
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if D == b {
		q = o
		goto e
	}
	h = o
	i = D
p:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ad != l {
		goto c
	}
	if i == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != ae {
		goto c
	}
	af = Fn27942(m, i+16, b+16, E)
	a = m.M
	if af == 0 {
		q = h
		goto e
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F == -1 {
		goto q
	}
	p = F + n
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if G != b {
		h = p
		i = G
		goto p
	}
	q = p
e:
	r = q
f:
	s = base.B2i32(r != 0)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ag&64 != 0 {
		e = s
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	H = ah - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		e = s
		goto a
	}
	Fn9438(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = s
a:
	if e != 0 {
		goto r
	}
	I = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto j
k:
	f = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if R&4 != 0 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x+(V|f)<<2)))
	if y == -1 {
		j = v
		goto d
	}
	z = y
u:
	g = z + x
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if W != f {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if X != 0 {
		goto g
	}
	k = g
h:
	e = base.B2i32(k != 0)
	goto a
d:
	k = j
	goto h
t:
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(f) < uint32(S) {
		goto v
	}
w:
	k = 0
	goto h
v:
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = T + f<<4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if U != 0 {
		j = w
		goto d
	}
	goto w
x:
	j = v
	goto d
g:
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if A != -1 {
		z = A
		goto u
	}
	goto x
l:
	e = 1
	goto a
m:
	aa = Fn11765(m, b)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = ab
	goto n
o:
	r = 0
	goto f
q:
	r = 0
	goto f
r:
	I = 3
	goto s
}
func Fn7110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, y, z, A, b, B, c, j, C, D, E, k, F, l, G, n int32
	var o, d, H, I, p, g, e, J, q, K, L, r, h, s, t, u int32
	var N, i, v, O, f, P, w int32
	var Q int64
	_ = K
	if l1 == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x != 8 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	if y&1 == 0 {
		goto g
	}
b:
	z = Fn11559(m, l0, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	return z
g:
	b = l0 + -64
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(B)+8))
	j = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C&4 != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l+(G|c)<<2)))
	if n == -1 {
		g = j
		goto a
	}
	o = n
i:
	d = o + l
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if H != c {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I != 0 {
		goto d
	}
	e = d
e:
	if e == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	h = r + 8
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if s&65280 == 0 {
		f = h
		goto f
	}
	if s&255 == 10 {
		goto k
	}
	i = h
l:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
	f = i
f:
	Q = *(*int64)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l3))) = Q
	w = l3
m:
	return w
c:
	return 0
a:
	e = g
	goto e
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(c) < uint32(D) {
		goto n
	}
o:
	e = 0
	goto e
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = E + c<<4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if F != 0 {
		g = k
		goto a
	}
	goto o
p:
	g = j
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != -1 {
		o = p
		goto i
	}
	goto p
j:
	if l2 == 3 {
		w = 25636024
		goto m
	}
	J = *(*int32)(unsafe.Add(a, _consts[33]))
	q = 0
	K = Fn10001(m, J, q, 8879935, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	return 0
k:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = t + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if N == 0 {
		f = u
		goto f
	}
	i = u
	goto l
}
func Fn7285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, i, j, k, l, n, o, d, p, q, r int32
	var s, t, u, v, w, x, y int32
	_ = p
	b = *(*int32)(unsafe.Add(a, _consts[46]))
	if b != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, _consts[47]))
	if c != 0 {
		goto d
	}
e:
	Fn11312(m, 25552764)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11312(m, 25552900)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9256(m, 8629387)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9256(m, 8625147)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9256(m, 8625294)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn7353(m, 25557072, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[48]))
	if d != 0 {
		goto f
	}
g:
	p = Fn750(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9143(m, 9186727)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9143(m, 8602416)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9143(m, 8595792)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9143(m, 9226198)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn9143(m, 8921656)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn9143(m, 8720668)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11312(m, 25562016)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn11312(m, 25561480)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
b:
	Fn11312(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		f = *(*int32)(unsafe.Add(a, _consts[46]))
		Fn27978(m, f)
		a = m.M
		goto c
	}
a:
	return 0
d:
	Fn11312(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn27978(m, h)
	a = m.M
	goto e
f:
	Fn27978(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[48])) = 0
	goto g
}
func Fn7293(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, cp, x, az, cq, aA, cr, y, cs, aB, aC, ct, cu, z, aD, aE int32
	var j, cv, W, X, Y, Z, cw, c, d, cx, h, aF, aa, aG, cy, aH int32
	var A, o, aI, cz, ab, aJ, aK, aL, B, cA, aM, aN, ac, aO, cB, aP int32
	var C, p, aQ, cC, ad, aR, aS, aT, D, cD, aU, aV, ae, aW, cE, aX int32
	var E, q, aY, cF, af, aZ, a0, a1, F, cG, a2, a3, ag, a4, cH, a5 int32
	var G, r, a6, cI, ah, a7, a8, a9, cJ, ba, cK, bb, g, i, ai, k int32
	var bc, bd, be, bf, aj, bg, bh, bi, ak, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, H, I, al, J, am, by, bz, cL int32
	var an, bA, bB, s, K, L, ao, bC, ap, bD, bE, bF, bG, bH, l, N int32
	var bI, e, cM, bJ, cN, bK, cO, bL, cP, bM, cQ, bN, cR, bO, cS, bP int32
	var cT, cU, bQ, bR, bS, f, bT, aq, bU, cV, bV, O, t, bW, cW, ar int32
	var bX, bY, bZ, P, cX, b0, b1, as, b2, cY, b3, Q, u, b4, cZ, at int32
	var b5, b6, b7, R, c0, b8, b9, au, ca, c1, cb, S, v, cc, c2, av int32
	var cd, ce, cf, T, c3, cg, ch, aw, ci, c4, cj, U, w, ck, c5, ax int32
	var cl, cm, cn, c6, b, n, ay, co int32
	_, _, _, _, _, _, _, _ = cz, cC, cF, cI, cW, cZ, c2, c5
	V = 0
	cp = m.G0
	x = cp - 16
	m.G0 = x
	az = 1
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cq != az {
		goto l
	}
	y = l0 + 48
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cs != 6 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	z = cu
n:
	aD = 16
	aE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j = z + aD
	cv = Fn27955(m, j)
	a = m.M
	if aE == cv {
		goto o
	}
	W = 9
	X = y
	Y = aD
	Z = 1
e:
	Fn9525(m, W, Z, 0, Y, X)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto f
	}
g:
	m.G0 = x + 16
	return
o:
	if aE != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
l:
	aA = 1
	Fn9524(m, aA, aA)
	a = m.M
	cr = m.ExcPending
	if cr == 0 {
		W = az
		X = V
		Y = V
		Z = V
		goto e
	}
f:
	return
m:
	aB = 1
	aC = Fn9542(m, y, aB)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto f
	}
	if aC != 0 {
		z = aC
		goto n
	}
	W = 9
	X = y
	Y = 16
	Z = aB
	goto e
r:
	ay = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	co = 8
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32((ay^base.I32_rotr(ay, int32(16)))&-16711936)>>(uint(co)%32)) ^ base.I32_rotr(ay, co)
	goto g
p:
	c = x + 12
	d = 0
	cx = m.G0
	h = cx - 16
	switch d {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 5
	n = -1
b:
	if n == 1 {
		goto r
	}
	goto q
a:
	n = b
	goto b
t:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ba == 58 {
		goto u
	}
	bb = j
v:
	g = 0
	i = bb
	ai = ba
	k = -1
w:
	bc = 0
	if base.B2i32(ai&255 == 58)&base.B2i32(k < bc) == bc {
		goto x
	}
	ak = 1
	bj = 0
	*(*uint16)(unsafe.Add(a, uint32(h|g&7<<(uint(ak)%32)))) = uint16(bj)
	bk = i + ak
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if bl == bj {
		goto y
	}
	if g != 7 {
		bQ = bl
		bR = bk
		bS = g
		goto h
	}
z:
	n = 0
	goto b
s:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	aa = aF - 48
	if 9 < uint32(aa) {
		b = d
		goto a
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if 9 < uint32(aG-48) {
		goto A
	}
	if aF == 48 {
		b = d
		goto a
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	aH = 48
	A = cy - aH
	o = 10
	aI = aa*o + aG - aH
	cz = base.B2i32(uint32(A) < uint32(o))
	if uint32(A) < uint32(o) {
		goto B
	}
	ab = aI
C:
	if 255 < uint32(ab) {
		b = d
		goto a
	}
	if uint32(A) < uint32(o) {
		goto D
	}
	aJ = 2
E:
	aK = ab
	aL = aJ
F:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aK)
	B = j + aL
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cA != 46 {
		b = d
		goto a
	}
	aM = B + 1
	aN = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	ac = aN - 48
	if 9 < uint32(ac) {
		b = d
		goto a
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	if 9 < uint32(aO-48) {
		goto G
	}
	if aN == 48 {
		b = d
		goto a
	}
	cB = int32(*(*int8)(unsafe.Add(a, uint32(B)+3)))
	aP = 48
	C = cB - aP
	p = 10
	aQ = ac*p + aO - aP
	cC = base.B2i32(uint32(C) < uint32(p))
	if uint32(C) < uint32(p) {
		goto H
	}
	ad = aQ
I:
	if 255 < uint32(ad) {
		b = d
		goto a
	}
	if uint32(C) < uint32(p) {
		goto J
	}
	aR = 2
K:
	aS = ad
	aT = aR
L:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aS)
	D = aT + aM
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cD != 46 {
		b = d
		goto a
	}
	aU = D + 1
	aV = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	ae = aV - 48
	if 9 < uint32(ae) {
		b = d
		goto a
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	if 9 < uint32(aW-48) {
		goto M
	}
	if aV == 48 {
		b = d
		goto a
	}
	cE = int32(*(*int8)(unsafe.Add(a, uint32(D)+3)))
	aX = 48
	E = cE - aX
	q = 10
	aY = ae*q + aW - aX
	cF = base.B2i32(uint32(E) < uint32(q))
	if uint32(E) < uint32(q) {
		goto N
	}
	af = aY
O:
	if 255 < uint32(af) {
		b = d
		goto a
	}
	if uint32(E) < uint32(q) {
		goto P
	}
	aZ = 2
Q:
	a0 = af
	a1 = aZ
R:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(a0)
	F = a1 + aU
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cG != 46 {
		b = d
		goto a
	}
	a2 = F + 1
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	ag = a3 - 48
	if 9 < uint32(ag) {
		b = d
		goto a
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	if uint32(a4-48) <= 9 {
		goto S
	}
	a8 = ag
	a9 = 1
T:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(a8)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(a2+a9))))
	n = base.B2i32(cJ == 0)
	goto b
A:
	aK = aa
	aL = 1
	goto F
B:
	ab = A + aI*o
	goto C
D:
	aJ = 3
	goto E
G:
	aS = ac
	aT = 1
	goto L
H:
	ad = C + aQ*p
	goto I
J:
	aR = 3
	goto K
M:
	a0 = ae
	a1 = 1
	goto R
N:
	af = E + aY*q
	goto O
P:
	aZ = 3
	goto Q
S:
	if a3 == 48 {
		b = d
		goto a
	}
	cH = int32(*(*int8)(unsafe.Add(a, uint32(F)+3)))
	a5 = 48
	G = cH - a5
	r = 10
	a6 = ag*r + a4 - a5
	cI = base.B2i32(uint32(G) < uint32(r))
	if uint32(G) < uint32(r) {
		goto U
	}
	ah = a6
V:
	if 255 < uint32(ah) {
		b = d
		goto a
	}
	if uint32(G) < uint32(r) {
		goto W
	}
	a7 = 2
X:
	a8 = ah
	a9 = a7
	goto T
U:
	ah = G + a6*r
	goto V
W:
	a7 = 3
	goto X
u:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cK == 58 {
		bb = z + 17
		goto v
	}
	n = 0
	goto b
Y:
	f = 0
	bT = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	aq = bT - 48
	if 9 < uint32(aq) {
		b = f
		goto a
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if 9 < uint32(bU-48) {
		goto Z
	}
	if bT == 48 {
		b = f
		goto a
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	bV = 48
	O = cV - bV
	t = 10
	bW = aq*t + bU - bV
	cW = base.B2i32(uint32(O) < uint32(t))
	if uint32(O) < uint32(t) {
		goto aa
	}
	ar = bW
ab:
	if 255 < uint32(ar) {
		b = f
		goto a
	}
	if uint32(O) < uint32(t) {
		goto ac
	}
	bX = 2
ad:
	bY = ar
	bZ = bX
ae:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bY)
	P = l + bZ
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cX != 46 {
		b = f
		goto a
	}
	b0 = P + 1
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	as = b1 - 48
	if 9 < uint32(as) {
		b = f
		goto a
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(P)+2)))
	if 9 < uint32(b2-48) {
		goto af
	}
	if b1 == 48 {
		b = f
		goto a
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(P)+3)))
	b3 = 48
	Q = cY - b3
	u = 10
	b4 = as*u + b2 - b3
	cZ = base.B2i32(uint32(Q) < uint32(u))
	if uint32(Q) < uint32(u) {
		goto ag
	}
	at = b4
ah:
	if 255 < uint32(at) {
		b = f
		goto a
	}
	if uint32(Q) < uint32(u) {
		goto ai
	}
	b5 = 2
aj:
	b6 = at
	b7 = b5
ak:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(b6)
	R = b7 + b0
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if c0 != 46 {
		b = f
		goto a
	}
	b8 = R + 1
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	au = b9 - 48
	if 9 < uint32(au) {
		b = f
		goto a
	}
	ca = int32(*(*int8)(unsafe.Add(a, uint32(R)+2)))
	if 9 < uint32(ca-48) {
		goto al
	}
	if b9 == 48 {
		b = f
		goto a
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(R)+3)))
	cb = 48
	S = c1 - cb
	v = 10
	cc = au*v + ca - cb
	c2 = base.B2i32(uint32(S) < uint32(v))
	if uint32(S) < uint32(v) {
		goto am
	}
	av = cc
an:
	if 255 < uint32(av) {
		b = f
		goto a
	}
	if uint32(S) < uint32(v) {
		goto ao
	}
	cd = 2
ap:
	ce = av
	cf = cd
aq:
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ce)
	T = cf + b8
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if c3 != 46 {
		b = f
		goto a
	}
	cg = T + 1
	ch = int32(*(*int8)(unsafe.Add(a, uint32(cg))))
	aw = ch - 48
	if 9 < uint32(aw) {
		b = f
		goto a
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(T)+2)))
	if uint32(ci-48) <= 9 {
		goto ar
	}
	cm = aw
	cn = 1
as:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(cm)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(cg+cn))))
	b = base.B2i32(c6 == 0)
	goto a
h:
	g = g + 1
	i = bR
	ai = bQ
	k = bS
	goto w
at:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	bQ = cU
	bR = al + 1
	bS = k
	goto h
c:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	e = 8
	cM = bI<<(uint(e)%32) | int32(uint32(bI)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cM)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	cN = bJ<<(uint(e)%32) | int32(uint32(bJ)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cN)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	cO = bK<<(uint(e)%32) | int32(uint32(bK)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cO)
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	cP = bL<<(uint(e)%32) | int32(uint32(bL)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cP)
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	cQ = bM<<(uint(e)%32) | int32(uint32(bM)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cQ)
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	cR = bN<<(uint(e)%32) | int32(uint32(bN)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(cR)
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	cS = bO<<(uint(e)%32) | int32(uint32(bO)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cS)
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(h)+14)))
	cT = bP<<(uint(e)%32) | int32(uint32(bP)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(cT)
	if N == 0 {
		goto Y
	}
	n = 1
	goto b
i:
	bC = 1
	ap = h + ao<<(uint(bC)%32)
	bD = (s-ao)<<(uint(bC)%32) + 2
	if bD != 0 {
		goto au
	}
av:
	if 6 < s {
		l = K
		N = L
		goto c
	}
	bE = 1
	bF = 7 - s
	if bF <= bE {
		goto aw
	}
	bG = bF
ax:
	bH = bG << 1
	if bH == 0 {
		l = K
		N = L
		goto c
	}
	base.MemoryFill(m, ap, int32(0), bH)
	l = K
	N = L
	goto c
d:
	*(*uint16)(unsafe.Add(a, uint32(h|g&7<<1))) = uint16(H)
	al = i + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if J == 0 {
		goto ay
	}
	am = 0
	if g == 7 {
		b = am
		goto a
	}
	if J == 58 {
		goto at
	}
	if J != 46 {
		b = am
		goto a
	}
	if base.B2i32(k < 0)&base.B2i32(uint32(g) <= 5) != 0 {
		b = am
		goto a
	}
	by = 1
	bz = g + by
	cL = 0
	*(*uint16)(unsafe.Add(a, uint32(h|bz&7<<(uint(by)%32)))) = uint16(cL)
	an = bz
j:
	bA = 0
	bB = base.B2i32(J == bA)
	if k < bA {
		l = i
		N = bB
		goto c
	}
	s = an
	K = i
	L = bB
	ao = k
	goto i
k:
	bn = 4
	bo = bm + aj<<(uint(bn)%32)
	bp = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	bq = bp - 48
	if 10 <= uint32(bq) {
		goto az
	}
	bs = bq
aA:
	bt = bo<<(uint(bn)%32) + bs
	bu = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	bv = bu - 48
	if 10 <= uint32(bv) {
		goto aB
	}
	bx = bv
aC:
	H = bt<<4 + bx
	I = 4
	goto d
aD:
	bm = bi - 87
	goto k
x:
	bd = base.I32_extend8_s(ai)
	be = bd - 48
	if 10 <= uint32(be) {
		goto aE
	}
	aj = be
aF:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	bh = bg - 48
	if uint32(bh) < 10 {
		bm = bh
		goto k
	}
	bi = bg | 32
	if uint32(bi-97) <= 5 {
		goto aD
	}
	H = aj
	I = 1
	goto d
aE:
	bf = bd | 32
	if 5 < uint32(bf-97) {
		goto z
	}
	aj = bf - 87
	goto aF
y:
	s = g
	K = bk
	L = ak
	ao = g
	goto i
aG:
	H = bt
	I = 3
	goto d
aH:
	H = bo
	I = 2
	goto d
az:
	br = bp | 32
	if 5 < uint32(br-97) {
		goto aH
	}
	bs = br - 87
	goto aA
aB:
	bw = bu | 32
	if 5 < uint32(bw-97) {
		goto aG
	}
	bx = bw - 87
	goto aC
ay:
	if 0 <= k {
		an = g
		goto j
	}
	if g == 7 {
		an = g
		goto j
	}
	n = 0
	goto b
au:
	base.MemoryCopy(m, ap-s<<1+14, ap, bD)
	goto av
aw:
	bG = bE
	goto ax
Z:
	bY = aq
	bZ = 1
	goto ae
aa:
	ar = O + bW*t
	goto ab
ac:
	bX = 3
	goto ad
af:
	b6 = as
	b7 = 1
	goto ak
ag:
	at = Q + b4*u
	goto ah
ai:
	b5 = 3
	goto aj
al:
	ce = au
	cf = 1
	goto aq
am:
	av = S + cc*v
	goto an
ao:
	cd = 3
	goto ap
ar:
	if ch == 48 {
		b = f
		goto a
	}
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(T)+3)))
	cj = 48
	U = c4 - cj
	w = 10
	ck = aw*w + ci - cj
	c5 = base.B2i32(uint32(U) < uint32(w))
	if uint32(U) < uint32(w) {
		goto aI
	}
	ax = ck
aJ:
	if 255 < uint32(ax) {
		b = f
		goto a
	}
	if uint32(U) < uint32(w) {
		goto aK
	}
	cl = 2
aL:
	cm = ax
	cn = cl
	goto as
aI:
	ax = U + ck*w
	goto aJ
aK:
	cl = 3
	goto aL
}
func Fn7303(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, e, f, n, o, p, g, q, r, h, d, b, s, i, t int32
	var j, c, u, v int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[49]))
	if e == 0 {
		goto d
	}
	j = e
e:
	c = j
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	return
c:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
d:
	f = Fn9102(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g = Fn12057(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	d = Fn27955(m, h)
	a = m.M
	b = Fn9485(m, d&-8+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	i = b + 16
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[49])) = b
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(t)
	j = b
	goto e
g:
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	c = o
	goto b
h:
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	c = r
	goto b
i:
	base.MemoryCopy(m, i, h, d)
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn7415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, q, d, r, e, f, s, t, b, u, v, w, x, g, h, i int32
	var j, k, l, n, y, o, z, p, A, B, C int32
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
	g = *(*int32)(unsafe.Add(a, _consts[25]))
	if g != 0 {
		goto f
	}
	h = 14
g:
	if g != 0 {
		goto h
	}
	i = 9
i:
	j = h
	k = f
	l = i
	n = 1
j:
	Fn9525(m, l, n, 0, j, k)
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
	p = Fn9241(m, o)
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
	if p == -1 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(p&255<<2)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	return
c:
	d = 1
	Fn9524(m, d, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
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
	t = *(*int32)(unsafe.Add(a, _consts[50]))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[51]))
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
	h = 0
	goto g
h:
	i = 1
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, s, f, t, g, u, v, b, w, x, y, z, h, i, j int32
	var k, l, n, o, A, B, p, C, q, D, E, r, F, c, G int32
	d = 0
	e = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != e {
		goto c
	}
	g = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[25]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = i
	l = g
	n = j
	o = 1
j:
	Fn9525(m, k, o, 0, n, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = B - 4
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = Fn9457(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	c = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	return
c:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		k = e
		l = d
		n = d
		o = 0
		goto j
	}
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, _consts[50]))
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[51]))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == y {
		goto b
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	q = 0
	Fn11869(m, q, 8905689, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
}
func Fn8022(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, i, f, j, b, r, c, s, t, d, e, g, k, l, n, h int32
	var o, p, u int32
	var v int64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if q == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f != 0 {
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = b
	e = 0
g:
	g = d + 8
	k = e
h:
	l = 4
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g+k<<(uint(l)%32))+8)) = n
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	o = h + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(g+h<<(uint(l)%32))+12)) = n
	if h < e {
		k = o
		goto h
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	p = g + e<<4
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(p))) = v
a:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j < 255 {
		d = f
		e = j
		goto g
	}
	goto c
d:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	goto f
}
func Fn8237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, j, d, k, e, l, n, o, p, c, q, r, s, t int32
	var f, u, v, w, x, b int32
	if l0 != 0 {
		goto c
	}
d:
	d = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if k == 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e == 0 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == l {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n != o {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l1, 16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if c == 0 {
		b = 0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9225379
	*(*int32)(unsafe.Add(a, uint32(c))) = 9225378
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	b = 1
a:
	return b
c:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		b = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != 0 {
		b = g
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		b = g
		goto a
	}
	goto d
b:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l1, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if f != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[w].(func(*base.Module, int32, int32))(m, l1, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return 0
g:
	v = 46
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto f
}
func Fn8351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, o, g, h, p, i, b, e, d, q, j, r, s, c, t, k int32
	var l, f, u, v, w, x, y, z, A, B, C int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, r, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	C = m.G0
	m.G0 = C + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t == 47 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, A, c, b-c+1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(p)+36))
	b = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(b) <= uint32(e) {
		c = b
		goto c
	}
	d = b
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q == 60 {
		c = d
		goto c
	}
	j = d - 1
	if uint32(e) < uint32(j) {
		d = j
		goto g
	}
	c = e
	goto c
a:
	return
f:
	k = b - c
	l = k + 1
	f = Fn9495(m, c, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 62
	*(*uint8)(unsafe.Add(a, uint32(f+k))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[x].(func(*base.Module, int32, int32, int32))(m, w, f, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, h, b, p, q, r, i, s, t, u, v, d, j, w, e, k int32
	var x, y, f, z, g, A, B, l, C, D, E, c, n int32
	o = m.G0
	h = 16
	b = o - h
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if q == 8 {
		goto d
	}
	i = 0
e:
	s = Fn9561(m, p, i, 9067766, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == -1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = *(*int32)(unsafe.Add(a, uint32(v-8)))
	if d == 0 {
		goto f
	}
	e = -1
	if d == 0 {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
h:
	if f == 0 {
		c = e
		goto a
	}
	if f == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = z
j:
	if g == 0 {
		c = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A != 6 {
		c = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	l = Fn12618(m, B, 9154432)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l < 0 {
		c = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn12525(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = l
a:
	if c == -1 {
		goto k
	}
	n = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
c:
	m.G0 = b + 16
	return
d:
	i = l0 + h
	goto e
b:
	return
f:
	j = 0
	Fn11869(m, j, 8490453, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
g:
	f = 0
	goto h
i:
	g = 0
	goto j
k:
	n = 2
	goto l
}
func Fn8672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, c, f, d, p, g, e, q, h, r int32
	var s, t, u, v, w, x, y int32
	var z, A int64
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+696))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, b+692)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[53])))
	f = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if f != 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[55]))
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == p {
		goto c
	}
	g = d + c<<3
	z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = z + 1
c:
	if f == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == q {
		goto a
	}
	h = e + c<<3
	A = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = A + 1
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+856))
	s = *(*int32)(unsafe.Add(a, uint32(r)+180))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = m.G0
	m.G0 = y + 32
	return t
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn8947(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, v, b, j, k, l, w, x, c, n, o, d, p, y, e, z int32
	var A, B, f, q, C, D, E, r, s, g, t, u, F, h, G int32
	var H int64
	_, _ = w, C
	i = 0
	v = m.G0
	b = v - 192
	m.G0 = b
	j = i
	k = -1
	l = i
d:
	if k != 1 {
		goto e
	}
	o = j
	d = l
f:
	p = -1
	if o != 0 {
		f = p
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[56]))
	e = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		f = p
		goto b
	}
	Fn11612(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9438(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
b:
	*(*int32)(unsafe.Add(a, _consts[41])) = d
	q = *(*int32)(unsafe.Add(a, _consts[25]))
	if q == 0 {
		goto g
	}
	C = Fn9976(m, q, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	m.G0 = b + 192
	return f
e:
	w = 25636280
	x = *(*int32)(unsafe.Add(a, _consts[41]))
	c = b + 16
	*(*int32)(unsafe.Add(a, _consts[41])) = c
	n = b + 12
	if n != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(c))) = n
		o = 0
		d = x
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	E = int32(m.ExcTag)
	H = int64(m.ExcVals[0])
	m.ExcPending = 0
	if E == 0 {
		goto h
	}
	m.ExcPending = 1
i:
	return 0
h:
	r = int32(H)
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	t = b + 12
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if u == 0 {
		goto c
	}
	if t == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == t {
		goto j
	}
	h = 0
k:
	if h == 0 {
		goto l
	}
	j = s
	k = h
	l = d
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = u
	goto k
l:
	Fn12098(m, g, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9070(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, q, e, r, f, s, t, b, u, c, g, h, v, i, j int32
	var k, w, l, x, y, z, d, A, B, C, n, D, E int32
	_ = B
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if q == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[59]))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	f = r - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn11795(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	b = Fn11253(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 775
	*(*int32)(unsafe.Add(a, _consts[59])) = b
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	if c == 0 {
		d = b
		goto c
	}
	g = 69
	h = Fn27947(m, c, g)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if v == g {
		goto e
	}
	i = 0
f:
	if i == 0 {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[x].(func(*base.Module, int32))(m, 25633704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[59]))
	d = z
c:
	Fn9073(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn11285(m, 25636192, l0, 25633704)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[59]))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	E = m.G0
	m.G0 = E + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	i = h
	goto f
g:
	j = 101
	k = Fn27947(m, c, j)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if w == j {
		goto i
	}
	l = 0
j:
	if l == 0 {
		d = b
		goto c
	}
	goto h
i:
	l = k
	goto j
}
func Fn9364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_, _, _, _ = h, k, o, r
	c = m.G0
	b = c + -64
	m.G0 = b
	switch l1 - 4 {
	case 0:
		goto d
	default:
	case 4:
		goto e
	}
	if l1&6 != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	n = *(*int32)(unsafe.Add(a, _consts[62]))
	o = Fn27900(m, n, 8949695, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	r = Fn27900(m, q, 8949635, c+-48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	k = Fn27900(m, j, 8949639, c+-16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(d) <= uint32(l2) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	f = *(*int32)(unsafe.Add(a, uint32(e+l2<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 16
	g = *(*int32)(unsafe.Add(a, _consts[62]))
	h = Fn27900(m, g, 9233382, c+-32)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	return
}
func Fn9378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, k, l, h, f, s, d, t, n, u, v, i, e, w, x int32
	var y, z, A, B, C, o, g, p, D, E, q, F, c, r int32
	if l2 != 0 {
		goto f
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b&33554431 == 0 {
		goto h
	}
	j = int32(uint32(b)>>13)&2 | b&1022
	if b&4096 != 0 {
		goto i
	}
	k = j
j:
	l = int32(uint32(b)>>7)&256 | k
	if b&128 != 0 {
		goto k
	}
	h = l
l:
	if b&29360128 == 0 {
		c = h
		goto a
	}
	f = h | 256
	if l2 == 0 {
		c = f
		goto a
	}
	if b&16777216 == 0 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = Fn11703(m, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if l0 == 0 {
		goto e
	}
	n = Fn11323(m, l0+204, d)
	a = m.M
	if n == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	p = u
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&64 != 0 {
		c = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	q = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		c = f
		goto a
	}
	Fn9438(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	c = f
a:
	if c&960 != 0 {
		goto n
	}
	r = c
o:
	return r
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto g
h:
	return -520094722
i:
	k = j | 553646528
	goto j
k:
	h = l | 553646080
	goto l
d:
	return 0
e:
	v = *(*int32)(unsafe.Add(a, _consts[63]))
	i = Fn11323(m, v, d)
	a = m.M
	if i == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if w&4 != 0 {
		goto p
	}
q:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if C != 2 {
		g = e
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+320))
	if o == 0 {
		goto b
	}
	if o == 0 {
		g = e
		goto c
	}
b:
	g = 0
c:
	p = g
	goto m
p:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if x&16 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[65]))
	z = *(*int32)(unsafe.Add(a, _consts[66]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	B = base.I32_div_s(i-A, int32(24))
	if uint32(B) < uint32(y) {
		g = e
		goto c
	}
	goto q
n:
	r = c | -1073741824
	goto o
}
func Fn9519(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, g, d, e, h, i, j, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if b == 10 {
		goto a
	}
	d = l0
	e = b
b:
	switch e&255 - 2 {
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
	case 8, 9, 13, 15:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	case 12:
		goto n
	case 14:
		goto o
	case 16:
		goto p
	case 17:
		goto q
	default:
		f = 8710061
	}
r:
	return f
p:
	f = 8704188
	goto r
d:
	return 8779819
c:
	return 8799752
k:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	return 8493834
o:
	return 8894789
n:
	return 8890053
h:
	return 8414624
m:
	return 8837936
l:
	return 8838188
j:
	return 8868385
g:
	return 8757634
f:
	return 8493975
e:
	return 8459706
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	return j + 16
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	d = c + 8
	e = g
	goto b
}
func Fn9577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, e, f, B, p, C, q, h, D, i, d, r, j, s, k int32
	var t, l, u, v, w, n, E, x, o, y, z, g, F, c, G, H int32
	var I, J, K int32
	_, _ = H, J
	A = m.G0
	b = A - 32
	m.G0 = b
	e = Fn27955(m, l3)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	p = f + 16
	if e != 0 {
		goto d
	}
e:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(e+p))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto f
	}
g:
	i = b + 28
	d = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = base.B2i32(r == 45)
	s = l1 + j
	k = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(k == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		c = d
		goto a
	}
	t = l2 - j
	if 10 < t {
		c = d
		goto a
	}
	if base.B2i32(t == 10)&base.B2i32(51 <= k) != 0 {
		c = d
		goto a
	}
	l = k - 48
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	if r == 45 {
		goto h
	}
	u = 1
i:
	if l2 != u {
		goto j
	}
	g = l
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if F == 45 {
		goto l
	}
	if g < 0 {
		c = d
		goto a
	}
m:
	c = 1
a:
	if c == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = Fn11302(m, q, G, b+8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
n:
	m.G0 = b + 32
	return
c:
	return
d:
	base.MemoryCopy(m, p, l3, e)
	goto e
b:
	J = Fn11292(m, q, l1, l2, b+8)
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((D-58)&255) < 246 {
		goto b
	}
	goto g
h:
	u = 2
	goto i
j:
	v = j ^ -1 + l2
	w = l
	n = s + 1
o:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	x = (E - 48) & 255
	if 9 < uint32(x) {
		c = d
		goto a
	}
	o = w*10 + x
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	y = 1
	z = v - y
	if z != 0 {
		v = z
		w = o
		n = n + y
		goto o
	}
	g = o
	goto k
l:
	if g-1 < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0 - g
	goto m
}
func Fn9578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, e, A, o, B, p, g, C, h, d, q, i, r, j, s int32
	var k, t, u, v, l, D, w, n, x, y, f, E, c, F, G, H int32
	var I, J int32
	_, _ = G, I
	z = m.G0
	b = z - 32
	m.G0 = b
	e = Fn9485(m, l4&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if l4 != 0 {
		goto d
	}
e:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+o))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < g {
		goto b
	}
	if g <= 47 {
		goto f
	}
g:
	h = b + 28
	d = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = base.B2i32(q == 45)
	r = l1 + i
	j = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		c = d
		goto a
	}
	s = l2 - i
	if 10 < s {
		c = d
		goto a
	}
	if base.B2i32(s == 10)&base.B2i32(51 <= j) != 0 {
		c = d
		goto a
	}
	k = j - 48
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	if q == 45 {
		goto h
	}
	t = 1
i:
	if l2 != t {
		goto j
	}
	f = k
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E == 45 {
		goto l
	}
	if f < 0 {
		c = d
		goto a
	}
m:
	c = 1
a:
	if c == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = Fn11302(m, p, F, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
n:
	m.G0 = b + 32
	return
c:
	return
d:
	base.MemoryCopy(m, o, l3, l4)
	goto e
b:
	I = Fn11292(m, p, l1, l2, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	goto n
f:
	if g != 45 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((C-58)&255) < 246 {
		goto b
	}
	goto g
h:
	t = 2
	goto i
j:
	u = i ^ -1 + l2
	v = k
	l = r + 1
o:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	w = (D - 48) & 255
	if 9 < uint32(w) {
		c = d
		goto a
	}
	n = v*10 + w
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	x = 1
	y = u - x
	if y != 0 {
		u = y
		v = n
		l = l + x
		goto o
	}
	f = n
	goto k
l:
	if f-1 < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0 - f
	goto m
}
func Fn9644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	_, _ = d, h
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = 25636348
		e = *(*int32)(unsafe.Add(a, _consts[67]))
		*(*int32)(unsafe.Add(a, _consts[67])) = l0
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		g = *(*int32)(unsafe.Add(a, uint32(f)+24))
		h = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, 0)
		a = m.M
		i = m.ExcPending
		if i != 0 {
			return
		}
		*(*int32)(unsafe.Add(a, _consts[67])) = e
		j = m.G0
		m.G0 = j + 32
		return
	}
}
func Fn9675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, g, e, h, i, f, c, p, b, q, r, j, k, l, n int32
	var s int32
	o = l0
	d = *(*int32)(unsafe.Add(a, _consts[68]))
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
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[68])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + f
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 48
	b = c + 16
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(q)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(o)
	if l1 != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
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
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if r&65534 == 64 {
		goto g
	}
	j = 4
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	l = *(*int32)(unsafe.Add(a, _consts[69]))
	if uint32(k) < uint32(l) {
		goto i
	}
	n = l
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	return b
g:
	j = 20
	goto h
i:
	n = k
	goto j
}
func Fn9716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, s, b, h, i, t, d, e, j, k, u, l, n, o, p, v int32
	var q, f, w, r, c, x, y, z, A, B int32
	g = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto d
	}
	if h == 0 {
		c = 1
		goto a
	}
	d = l0 + 48
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if e == 6 {
		goto e
	}
	j = 1
	if e == j {
		c = e
		goto a
	}
	k = Fn9542(m, d, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if k != 0 {
		f = k
		goto c
	}
	l = 9
	n = d
	o = j
	p = 5
f:
	Fn9525(m, l, o, 0, p, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
g:
	m.G0 = b + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	x = *(*int32)(unsafe.Add(a, _consts[70]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+112))
	Fn9644(m, x, y, A, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if w&64 != 0 {
		goto h
	}
	r = 262
i:
	c = r
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 0 {
		c = 1
		goto a
	}
	f = q
	goto c
d:
	i = 1
	Fn9524(m, 0, i)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		l = i
		n = g
		o = g
		p = 0
		goto f
	}
b:
	return
h:
	r = 6
	goto i
}
func Fn9879(m *base.Module, l0 int32) {
	a := m.M
	var h, w, x, y, z, b, A, i, j, k, f, l, B, C, D, c int32
	var g, n, E, o, F, G, H, e, p, q, I, r, J, s, d, K int32
	var t, L, u, N, O, P, Q, v, R, S, T int32
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if h != 64 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if x != 6 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	b = Fn9878(m, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+260))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if i == f {
		goto f
	}
	c = i
	g = j
g:
	n = *(*int32)(unsafe.Add(a, uint32(g)+264))
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if E == c {
		goto h
	}
	e = c
	p = g
i:
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if I != e {
		goto j
	}
	r = 16
	J = Fn11669(m, b+r, e, q+r, e)
	a = m.M
	if J != 0 {
		goto k
	}
	s = 3
l:
	d = s
b:
	if d == 3 {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if K == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	u = L - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11795(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = d << 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(Q)
	if P&64 != 0 {
		goto n
	}
	v = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	return
m:
	Fn11865(m, 64, 8505603, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11865(m, 64, 8825482, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn11865(m, 64, 8665875, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if h == 71 {
		goto p
	}
	Fn11865(m, 64, 8665974, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	l = 16
	B = Fn11669(m, b+l, f, k+l, f)
	a = m.M
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		D = *(*int32)(unsafe.Add(a, uint32(b)+12))
		c = D
		g = C
		goto g
	}
	d = 1
	goto b
h:
	o = 16
	F = Fn11669(m, b+o, c, n+o, c)
	a = m.M
	if F != 0 {
		G = *(*int32)(unsafe.Add(a, _consts[3]))
		H = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = H
		p = G
		goto i
	}
	d = 2
	goto b
j:
	d = 0
	goto b
k:
	s = 0
	goto l
n:
	v = 6
	goto o
}
func Fn9896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, n, o, v, c, w, d, x, y, z, p, A, B, e, f, g int32
	var C, q, h, i, j, r, s, t, k, u, l, D, E int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 1 < uint32((n-513)&65535) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if v != 256 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+8))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if w != 64 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if x != 64 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if y != 6 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if z != 6 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if A != 4 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if B != 1936287860 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != f {
		goto d
	}
e:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(D)
	return
b:
	return
a:
	if n&64 != 0 {
		goto b
	}
	Fn9686(m, b, 7412, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != C {
		goto a
	}
	q = 16
	h = 0
	if g == h {
		l = h
		goto c
	}
	i = e + q
	j = f + q
	r = g
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if s == t {
		goto h
	}
	l = s - t
c:
	if l != 0 {
		goto a
	}
	goto e
h:
	k = 1
	u = r - k
	if u != 0 {
		i = i + k
		j = j + k
		r = u
		goto g
	}
	l = h
	goto c
f:
	return
}
func Fn9990(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, h, B, C, l, c, b, D, n, E, i, j, o, p, q, d int32
	var r, e, s, t, F, G, u, v, H, I, f, J, w, x, y, K int32
	var k, z, L, g, N int32
	var O int64
	A = m.G0
	h = A - 16
	m.G0 = h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b = *(*int32)(unsafe.Add(a, _consts[71]))
	if c != b {
		goto d
	}
	u = b
	v = l
e:
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+108))
	f = Fn9653(m, u, v, I, 0, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w&65280 == 0 {
		g = f
		goto b
	}
	if w&255 == 10 {
		goto g
	}
	k = f
h:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
	g = k
b:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l1))) = O
i:
	m.G0 = h + 16
	return
c:
	Fn9523(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto i
	}
f:
	return
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto j
	}
	q = c
k:
	d = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(d == b)
	if d == b {
		e = r
		goto a
	}
	if d != 0 {
		q = d
		goto k
	}
	e = r
a:
	s = e
l:
	if s&1 != 0 {
		goto m
	}
	t = 25637984
n:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = F
	v = G
	goto e
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if n == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+288))
	i = E
	j = n - 1
p:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		e = p
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	e = p
	goto a
o:
	s = 0
	goto l
m:
	t = 25637860
	goto n
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = x + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if K == 0 {
		g = y
		goto b
	}
	k = y
	goto h
}
func Fn9991(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, h, B, C, l, c, b, D, n, E, i, j, o, p, q, d int32
	var r, e, s, t, F, G, u, v, H, I, f, J, w, x, y, K int32
	var k, z, L, g, N int32
	var O int64
	A = m.G0
	h = A - 16
	m.G0 = h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b = *(*int32)(unsafe.Add(a, _consts[71]))
	if c != b {
		goto d
	}
	u = b
	v = l
e:
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+124))
	f = Fn9653(m, u, v, I, 0, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w&65280 == 0 {
		g = f
		goto b
	}
	if w&255 == 10 {
		goto g
	}
	k = f
h:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
	g = k
b:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l1))) = O
i:
	m.G0 = h + 16
	return
c:
	Fn9523(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto i
	}
f:
	return
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto j
	}
	q = c
k:
	d = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(d == b)
	if d == b {
		e = r
		goto a
	}
	if d != 0 {
		q = d
		goto k
	}
	e = r
a:
	s = e
l:
	if s&1 != 0 {
		goto m
	}
	t = 25637984
n:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = F
	v = G
	goto e
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if n == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+288))
	i = E
	j = n - 1
p:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		e = p
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	e = p
	goto a
o:
	s = 0
	goto l
m:
	t = 25637860
	goto n
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = x + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if K == 0 {
		g = y
		goto b
	}
	k = y
	goto h
}
func Fn9992(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, h, B, C, l, c, b, D, n, E, i, j, o, p, q, d int32
	var r, e, s, t, F, G, u, v, H, I, f, J, w, x, y, K int32
	var k, z, L, g, N int32
	var O int64
	A = m.G0
	h = A - 16
	m.G0 = h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b = *(*int32)(unsafe.Add(a, _consts[71]))
	if c != b {
		goto d
	}
	u = b
	v = l
e:
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+116))
	f = Fn9653(m, u, v, I, 0, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w&65280 == 0 {
		g = f
		goto b
	}
	if w&255 == 10 {
		goto g
	}
	k = f
h:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
	g = k
b:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l1))) = O
i:
	m.G0 = h + 16
	return
c:
	Fn9523(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto i
	}
f:
	return
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto j
	}
	q = c
k:
	d = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(d == b)
	if d == b {
		e = r
		goto a
	}
	if d != 0 {
		q = d
		goto k
	}
	e = r
a:
	s = e
l:
	if s&1 != 0 {
		goto m
	}
	t = 25637984
n:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = F
	v = G
	goto e
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if n == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+288))
	i = E
	j = n - 1
p:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		e = p
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	e = p
	goto a
o:
	s = 0
	goto l
m:
	t = 25637860
	goto n
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = x + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if K == 0 {
		g = y
		goto b
	}
	k = y
	goto h
}
func Fn9997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, h, B, C, l, c, b, D, n, E, i, j, o, p, q, d int32
	var r, e, s, t, F, G, u, v, H, I, f, J, w, x, y, K int32
	var k, z, L, g, N int32
	var O int64
	A = m.G0
	h = A - 16
	m.G0 = h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b = *(*int32)(unsafe.Add(a, _consts[71]))
	if c != b {
		goto d
	}
	u = b
	v = l
e:
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+104))
	f = Fn9653(m, u, v, I, 1, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w&65280 == 0 {
		g = f
		goto b
	}
	if w&255 == 10 {
		goto g
	}
	k = f
h:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
	g = k
b:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l1))) = O
i:
	m.G0 = h + 16
	return
c:
	Fn9523(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto i
	}
f:
	return
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto j
	}
	q = c
k:
	d = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(d == b)
	if d == b {
		e = r
		goto a
	}
	if d != 0 {
		q = d
		goto k
	}
	e = r
a:
	s = e
l:
	if s&1 != 0 {
		goto m
	}
	t = 25637984
n:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = F
	v = G
	goto e
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if n == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+288))
	i = E
	j = n - 1
p:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		e = p
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	e = p
	goto a
o:
	s = 0
	goto l
m:
	t = 25637860
	goto n
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = x + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if K == 0 {
		g = y
		goto b
	}
	k = y
	goto h
}
func Fn10257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, c, f, g, k, l, n, h, o, p, q, r, s int32
	var t, u, v, w, d, e float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + j
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n <= l {
		goto c
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = 3
	return l1 + 28
a:
	r = Fn10250(m, l0, l1, c, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	return r
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 2
	return l1 + 28
b:
	if base.F64_gt(e, d) != 0 {
		goto f
	}
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 5 {
		goto i
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	d = v
	e = w
	goto b
d:
	if f == 5 {
		goto h
	}
	goto a
e:
	if g != 5 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(k)
	e = t
	goto b
i:
	if h != 4 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	d = u
	e = base.F64_convert_i32_s(o)
	goto b
g:
	return 0
}
func Fn10268(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, c, f, g, k, l, n, h, o, p, q, r, s int32
	var t, u, v, w, d, e float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + j
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n < l {
		goto c
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = 3
	return l1 + 28
a:
	r = Fn10261(m, l0, l1, c, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	return r
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 2
	return l1 + 28
b:
	if base.F64_ge(e, d) != 0 {
		goto f
	}
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 5 {
		goto i
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	d = v
	e = w
	goto b
d:
	if f == 5 {
		goto h
	}
	goto a
e:
	if g != 5 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(k)
	e = t
	goto b
i:
	if h != 4 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	d = u
	e = base.F64_convert_i32_s(o)
	goto b
g:
	return 0
}
func Fn10279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, b, l, n, f, o, p, q, r, h, s, e, t, d int32
	var u, i, v, w, x, g, y, z int32
	var A, B int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if l == 0 {
		g = b
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n == 10 {
		goto d
	}
	e = b
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = A
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&-1008 != 0 {
		goto a
	}
	Fn11207(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
b:
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(g))) = B
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o != 0 {
		goto g
	}
	h = f + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if s == 0 {
		g = h
		goto b
	}
	e = h
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn10100(m, b, c, 2, int32(uint32(q)>>31))
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
c:
	return 0
f:
	Fn11795(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn10287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, b, f, i, j, k, l, n, o, p, q, r, s, t, e int32
	var u, v, w, g, x, y, z, d int32
	h = m.G0
	c = h - 16
	m.G0 = c
	b = l1
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if f != 4 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	e = i
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u&4 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(v) <= uint32(e) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = w + e<<4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if x != 0 {
		d = g
		goto a
	}
c:
	y = Fn11304(m, l0, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = y
a:
	m.G0 = c + 16
	return d
g:
	o = Fn10090(m, l0, b, c+8, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	switch o - 4 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	d = 0
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	b = n + 8
	goto d
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = Fn11289(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
	goto a
e:
	switch f - 6 {
	case 0:
		goto k
	default:
		goto g
	case 4:
		goto j
	}
b:
	return 0
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = t
	goto f
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = Fn11289(m, l0, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = r
	goto a
}
func Fn10391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, q, r, f, g, h, s, t, i, u, c, v, w, j, x int32
	var y, d, z, k, A, l, B, C, D, e, E, n, F, o, G, H int32
	var I int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q == 12 {
		goto d
	}
	f = b
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + g
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if s != 0 {
		goto f
	}
	Fn10097(m, g, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 25636024
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 12 {
		goto h
	}
	j = c
i:
	Fn10389(m, f, i, j, l1, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if z == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if E == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	o = F - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	return I + 56
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	f = r
	goto e
f:
	i = h
	goto g
a:
	return 0
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	j = w
	goto i
}
func Fn10558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, b, c, h, i, s, d, e, j, t, k, l, u, v int32
	var w, x, y, z, A, f, g, B, n, C, o, D, E, F, G int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h == 12 {
		goto e
	}
	d = c
	e = h
f:
	if e != 8 {
		goto g
	}
	k = d
h:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+44))
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, l, u, v+w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = A
b:
	g = l0 + f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if B == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11795(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = m.G0
	m.G0 = G + 32
	return F + 28
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	d = i
	e = s
	goto f
g:
	if e != 10 {
		f = b
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if t != 8 {
		f = b
		goto b
	}
	k = j + 8
	goto h
a:
	return 0
}
func Fn10755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, f, l, g, n, h, b, i, o, p, d, e, q, j, r int32
	var s int64
	if l1 == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k != 10 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l == 1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+27)))
	if n != 2 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if base.B2i32(3 <= uint32(h-129))&base.B2i32(h != 60) != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i - 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if j&65280 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
a:
	return
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	Fn9481(m, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
	return
}
func Fn10882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, d, j, f, k, l, c, n, o, e, p, g int32
	var q int64
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch i {
	case 0:
		goto b
	default:
	case 10:
		goto c
	}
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
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	e = c
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	return l1 + 28
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	e = l
	goto a
b:
	d = Fn9460(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
		e = d
		goto a
	}
d:
	return 0
}
func Fn10883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, b, e, j, c, k, l, n, o, f, p, d, q, r int32
	var s, t, u, v, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+128))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(h+i<<2)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	n = Fn11283(m, l, k, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn9845(m, v, b, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	return x + 28
a:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if f != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
b:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if s == 1 {
		goto h
	}
c:
	m.G0 = c + 16
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11606(m, b, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, f, g, o, b, h, d, p, q, e, i, r, s, t, j int32
	var k, u, v, w, l int32
	_ = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f == 10 {
		goto a
	}
	b = c
	h = f
b:
	if 2 <= uint32(h&255) {
		goto c
	}
	l = l1 + 28
d:
	return l
a:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	b = g + 8
	h = o
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if i&65280 != 0 {
		goto e
	}
f:
	s = 25491588
	t = *(*int32)(unsafe.Add(a, _consts[74]))
	j = t - 1
	*(*int32)(unsafe.Add(a, _consts[74])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto g
	}
h:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if u != 1 {
		l = k
		goto d
	}
	v = Fn10119(m, l0, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto i
	}
	return v
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	goto f
g:
	*(*int32)(unsafe.Add(a, _consts[74])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
i:
	return 0
}
func Fn11004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, s, c, t, u, f, v, w, e, x, y, j, k, z, l int32
	var n, A, B, C, o, b, D, E, g, h, F, i, G, p, H, q int32
	var I, J, K int32
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 8 {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j == 10 {
		goto f
	}
	l = c
	n = j
g:
	switch n&255 - 2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8, 9, 13, 15:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 14:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	default:
		o = 8710061
	}
w:
	b = o
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11871(m, 8679011, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + E
	h = 0
c:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if G == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	q = H - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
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
	m.G0 = d + 16
	return K + 28
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	e = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		g = f
		h = 6
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	g = f
	h = 262
	goto c
u:
	o = 8704188
	goto w
i:
	b = 8779819
	goto a
h:
	b = 8799752
	goto a
p:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	b = 8493834
	goto a
t:
	b = 8894789
	goto a
s:
	b = 8890053
	goto a
m:
	b = 8414624
	goto a
r:
	b = 8837936
	goto a
q:
	b = 8838188
	goto a
o:
	b = 8868385
	goto a
l:
	b = 8757634
	goto a
k:
	b = 8493975
	goto a
j:
	b = 8459706
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b = C + 16
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	n = z
	goto g
b:
	return 0
}
func Fn11341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, j, e, k, f, l, g, n, o, p, h, t, q, i, r, s int32
	var d, u, a int32
	c = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	e = base.B2i32(j == 45)
	k = l0 + e
	f = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(f == 48)&base.B2i32(2 <= uint32(l1)) != 0 {
		a = c
		goto a
	}
	l = l1 - e
	if 10 < l {
		a = c
		goto a
	}
	if base.B2i32(l == 10)&base.B2i32(51 <= f) != 0 {
		a = c
		goto a
	}
	g = f - 48
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	if j == 45 {
		goto b
	}
	n = 1
c:
	if l1 != n {
		goto d
	}
	d = g
e:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if u == 45 {
		goto f
	}
	if d < 0 {
		a = c
		goto a
	}
g:
	a = 1
a:
	return a
b:
	n = 2
	goto c
d:
	o = e ^ -1 + l1
	p = g
	h = k + 1
h:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	q = (t - 48) & 255
	if 9 < uint32(q) {
		a = c
		goto a
	}
	i = p*10 + q
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	r = 1
	s = o - r
	if s != 0 {
		o = s
		p = i
		h = h + r
		goto h
	}
	d = i
	goto e
f:
	if d-1 < 0 {
		a = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0 - d
	goto g
}
func Fn11659(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, j, k, g, h, c, l, n, o, p, q, r, s, t, u int32
	var v, d, w int32
	var e, x, i float64
	b = l0
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if f != 10 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	b = w + 8
	goto c
e:
	return d
d:
	switch f - 3 {
	case 0:
		goto a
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
	case 6:
		goto k
	default:
	}
l:
	return 0
b:
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d = base.B2i32(v != 0)
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if r == 3283 {
		goto m
	}
	s = Fn11660(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto n
	}
	return s
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	return base.B2i32(o != 0)
a:
	return 1
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 1 < uint32(h) {
		goto a
	}
	c = 0
	if h == c {
		d = c
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if l == 48 {
		d = c
		goto b
	}
	goto a
g:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(e, e) != 0 {
		goto o
	}
	i = e
p:
	if base.F64_ne(i, float64(0)) != 0 {
		goto a
	}
	goto l
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	return base.B2i32(j != 0)
o:
	Fn11636(m, 18)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		x = *(*float64)(unsafe.Add(a, uint32(b)))
		i = x
		goto p
	}
n:
	return 0
m:
	return 1
}
func Fn11720(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, q, g, r, s, b, h, i, j, t, k, u, l, v, c, w int32
	var x, y, z, A, B, n, o, C, p, D, f, d, E, F, G, H int32
	var I, J int32
	e = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == e {
		goto c
	}
	g = Fn9674(m, 128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == 0 {
		f = g
		goto b
	}
	b = l0 + 49
	h = g
	i = e
d:
	j = b - 9
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t != 0 {
		goto e
	}
f:
	l = Fn9662(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b-17)))
	if c != 0 {
		goto g
	}
	n = l
h:
	o = Fn9678(m, h, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = i + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(p) < uint32(D) {
		b = b + 24
		h = o
		i = p
		goto d
	}
	f = o
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 == 0 {
		goto i
	}
j:
	G = Fn9663(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn9667(m, 546, G, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return I
c:
	f = e
	goto b
a:
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
	goto f
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 == 0 {
		goto k
	}
l:
	y = Fn9663(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9667(m, 549, y, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = A
	goto h
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	goto l
i:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
	goto j
}
func Fn12018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, h, i, j, r, d, b, s, t, k, u, l, n, v, e, f int32
	var w, c, g, o, x, p int32
	if l0 < 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[76]))
	if q <= l0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	if h == 0 {
		goto f
	}
	i = h + l0*20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= j {
		d = j
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if r != 1 {
		d = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8
	d = -1
b:
	b = d
a:
	if b < 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[78]))
	if s <= b {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[79]))
	k = t + b*12
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u != 1 {
		goto c
	}
	l = 2147483647
	if uint32(l) <= uint32(l2) {
		goto h
	}
	n = l2
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	e = 0
	f = m.Gophper.Sock_send(m, b, l1, n, v<<1&2, e, e)
	a = m.M
	if e <= f {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 0 - f
	return -1
d:
	b = l0
	goto a
e:
	b = l0
	goto a
f:
	b = l0
	goto a
g:
	return -1
c:
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	g = Fn27717(m, b, c+8, 1, c+4)
	a = m.M
	if g != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = x
l:
	m.G0 = c + 16
	return p
h:
	n = l
	goto i
j:
	return f
k:
	if g == 76 {
		goto m
	}
	o = g
n:
	*(*int32)(unsafe.Add(a, _consts[5])) = o
	p = -1
	goto l
m:
	o = 8
	goto n
}
func Fn12090(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, r, e, s, f, t, u, v, h, b, w, i, c, x, y, z int32
	var j, A, k, l, n, g, B, C, D, o, E, p, q, F int32
	_, _, _ = t, y, C
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(s) {
		h = d
		b = e
		goto c
	}
	f = e
d:
	t = Fn11736(m, l0, f, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = v
	b = f
c:
	w = 115
	*(*uint8)(unsafe.Add(a, uint32(h+b+15))) = uint8(w)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	c = b + 4
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) <= uint32(c) {
		goto e
	}
	k = i
	l = b
f:
	*(*int32)(unsafe.Add(a, uint32(l+k)+16)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	g = l2 + c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) <= uint32(g) {
		goto g
	}
	p = c
	q = n
h:
	if l2 != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = g
	return
b:
	f = 1
	goto d
a:
	return
e:
	y = Fn11736(m, l0, c, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = j
	l = A
	goto f
g:
	C = Fn11736(m, l0, g, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = E
	q = o
	goto h
i:
	base.MemoryCopy(m, p+q+16, l1, l2)
	goto j
}
func Fn12185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var d, i, s, j, e, a, f, t, k, u, g, h, l, n, o, p int32
	var q, r, c int32
	d = -1
	if l4 == 0 {
		c = d
		goto a
	}
	if l2 == 0 {
		c = d
		goto a
	}
	if l1 == 0 {
		c = d
		goto a
	}
	if l3 == 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < i {
		goto c
	}
	l = l3
	n = l1
d:
	o = n - l1
	p = l
	q = o
	r = o
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = q
	*(*int32)(unsafe.Add(b, uint32(l4))) = p - l3
	c = r
a:
	return c
b:
	p = e
	q = a - l1
	r = -3
	goto e
c:
	s = *(*int32)(unsafe.Add(b, uint32(l2)))
	j = l1 + s
	e = l3
	a = l1
f:
	f = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if 0 <= f {
		goto g
	}
	if j-a < 2 {
		goto b
	}
	t = f & 191
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(t)
	k = 192
	u = int32(uint32(f&k)>>6) | k
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(u)
	g = a + 2
h:
	h = e + 1
	if uint32(h) < uint32(l3+i) {
		e = h
		a = g
		goto f
	}
	l = h
	n = g
	goto d
g:
	if uint32(j) <= uint32(a) {
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(f)
	g = a + 1
	goto h
}
func Fn12203(m *base.Module) {
	a := m.M
	var h, c, i, j, d, k, l, e, n, o, f, p, q, g, r, s int32
	var b int64
	h = *(*int32)(unsafe.Add(a, _consts[80]))
	if h != 0 {
		goto c
	}
d:
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[81]))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, _consts[83]))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, _consts[84]))
	if e != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, _consts[85]))
	if f != 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, _consts[86]))
	if g != 0 {
		goto m
	}
b:
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
	b = 0
	*(*int64)(unsafe.Add(a, _consts[88])) = b
	*(*int64)(unsafe.Add(a, _consts[86])) = b
	*(*int64)(unsafe.Add(a, _consts[84])) = b
	*(*int64)(unsafe.Add(a, _consts[83])) = b
	*(*int64)(unsafe.Add(a, _consts[81])) = b
	*(*int64)(unsafe.Add(a, _consts[89])) = b
	goto d
e:
	i = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto f
	}
a:
	return
g:
	k = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto h
i:
	n = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[n].(func(*base.Module, int32))(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto j
k:
	p = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[p].(func(*base.Module, int32))(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto l
m:
	r = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[r].(func(*base.Module, int32))(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, o, p, d, q, g, h, b, r, s, i, t, f, u, v int32
	var w, x, j, y, z, A, B, C, k, e, l, D int32
	c = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < c {
		goto f
	}
	if l0 == 0 {
		e = c
		goto b
	}
	if l1 == 0 {
		e = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn12218(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto g
	}
c:
	e = d
b:
	l = e
h:
	D = m.G0
	m.G0 = D + 32
	return l
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = h
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16)))
	i = b + 4
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(b+8)))
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	j = 0
	y = Fn12223(m, d, v, w, x, f, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 < y {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	m.T0[l2].(func(*base.Module, int32, int32))(m, f, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	Fn12220(m, d, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	goto h
d:
	k = b + 20
	if uint32(k) < uint32(h+g*20) {
		b = k
		goto i
	}
	goto c
	goto c
}
func Fn12292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, x, y, z, A, B, C, b, d, k, e, f, g, l, n, o int32
	var h, p, q, r, D, i, j, s, t, u, v, E, w, F int32
	_ = A
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if x&64 != 0 {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 249 < y-z {
		b = c
		goto a
	}
	A = Fn12331(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = C
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k != 0 {
		goto d
	}
	q = l1
	r = d
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	i = r
	j = 0
	s = D
f:
	if s == 0 {
		goto g
	}
h:
	v = Fn12252(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if l1 == v {
		goto i
	}
	w = v
j:
	return w
b:
	return 0
d:
	e = l1
	f = d
	g = k
k:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != l {
		i = f
		j = g
		s = l
		goto f
	}
	n = 1
	o = e + n
	h = f + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p != 0 {
		e = o
		f = h
		g = p
		goto k
	}
	q = o
	r = h
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + (i - d)
	return 1
g:
	t = j - 9
	if int32(1)<<(uint(t)%32)&8388627 != 0 {
		goto l
	}
	u = 0
m:
	if u != 0 {
		goto c
	}
	if j == 62 {
		goto c
	}
	goto h
l:
	u = base.B2i32(uint32(t) <= 23)
	goto m
i:
	w = 1
	goto j
}
func Fn12372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, Q, g, R, c, S, T, U, V, W, X, d, e, b, Y, Z int32
	var p, q, r, s, aa, t, u, v, ab, l, ac, w, x, y, ad, z int32
	var A, B, ae, i, h, C, D, E, F, af, G, H, I, ag, j, k int32
	var ah, ai, J, K, L, aj, N, O, P, ak, n, f int32
	o = 0
	Q = m.G0
	g = Q - 16
	m.G0 = g
	if l0 == o {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if R == 0 {
		goto r
	}
s:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y != 1 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if Z == 2 {
		goto t
	}
	if b == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if x == 0 {
		goto i
	}
	y = Fn12230(m, x, l1)
	a = m.M
	if y != 0 {
		i = y
		goto j
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ad == 1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if A == 0 {
		goto c
	}
	B = Fn12230(m, A, l1)
	a = m.M
	if B != 0 {
		i = B
		goto j
	}
c:
	ae = Fn12167(m, l1)
	a = m.M
	i = ae
j:
	if i != 0 {
		f = i
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = C
	if h == C {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if D == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+48))
	if E == 0 {
		goto k
	}
	F = Fn12230(m, E, l1)
	a = m.M
	if F != 0 {
		j = F
		goto l
	}
k:
	af = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if af == 1 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if G == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+48))
	if H == 0 {
		goto d
	}
	I = Fn12230(m, H, l1)
	a = m.M
	if I != 0 {
		j = I
		goto l
	}
d:
	ag = Fn12167(m, l1)
	a = m.M
	j = ag
l:
	if j != 0 {
		goto u
	}
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = 1
	f = j
b:
	m.G0 = g + 16
	return f
q:
	f = o
	goto b
r:
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch S - 97 {
	case 0:
		goto w
	default:
		d = c
	case 6:
		goto x
	case 11:
		goto y
	case 16:
		goto z
	}
a:
	e = d
e:
	if e != 0 {
		f = e
		goto b
	}
	goto s
z:
	X = Fn12625(m, l1, 8453920)
	a = m.M
	if X == 0 {
		d = c
		goto a
	}
	d = 25496288
	goto a
w:
	V = Fn12625(m, l1, 8627710)
	a = m.M
	if V != 0 {
		goto A
	}
	W = Fn12625(m, l1, 8523172)
	a = m.M
	if W == 0 {
		d = c
		goto a
	}
	e = 25496208
	goto e
x:
	U = Fn12625(m, l1, 8478903)
	a = m.M
	if U == 0 {
		d = c
		goto a
	}
	e = 25496048
	goto e
y:
	T = Fn12625(m, l1, 8473150)
	a = m.M
	if T == 0 {
		d = c
		goto a
	}
	e = 25495968
	goto e
A:
	e = 25496128
	goto e
h:
	if b == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if J == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if K == 0 {
		goto m
	}
	L = Fn12230(m, K, l1)
	a = m.M
	if L != 0 {
		n = L
		goto n
	}
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aj == 1 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if N == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+48))
	if O == 0 {
		goto f
	}
	P = Fn12230(m, O, l1)
	a = m.M
	if P != 0 {
		n = P
		goto n
	}
f:
	ak = Fn12167(m, l1)
	a = m.M
	n = ak
n:
	f = n
	goto b
t:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if b == p {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if q == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if r == 0 {
		goto o
	}
	s = Fn12230(m, r, l1)
	a = m.M
	if s != 0 {
		l = s
		goto p
	}
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aa == 1 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if u == 0 {
		goto g
	}
	v = Fn12230(m, u, l1)
	a = m.M
	if v != 0 {
		l = v
		goto p
	}
g:
	ab = Fn12167(m, l1)
	a = m.M
	l = ab
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = 1
	f = l
	goto b
u:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	Fn12326(m, l0, 1, 103, 3, l1, k, k, k, 9304705, g)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto v
	}
	return 0
}
func Fn12440(m *base.Module, l0 int32) {
	a := m.M
	var y, o, p, bW, q, r, f, as, at, au, av, aw, ax, z, ay, az int32
	var A, aA, aB, B, aC, aD, aE, aF, C, D, E, F, aG, aH, G, aI int32
	var aJ, aK, b, aL, H, aM, bX, bY, bZ, b0, b1, b2, aN, I, J, aO int32
	var b3, g, b4, b5, b6, b7, s, t, h, aP, aQ, aR, aS, aT, aU, K int32
	var aV, aW, L, aX, aY, N, aZ, a0, a1, a2, O, P, Q, R, a3, a4 int32
	var S, a5, a6, a7, c, a8, T, a9, b8, b9, ca, cb, cc, cd, ba, U int32
	var V, bb, ce, i, cf, cg, ch, ci, u, v, j, bc, bd, be, bf, bg int32
	var bh, W, bi, bj, X, bk, bl, Y, bm, bn, bo, bp, Z, aa, ab, ac int32
	var bq, br, ad, bs, bt, bu, d, bv, ae, bw, cj, ck, cl, cm, cn, co int32
	var bx, af, ag, by, cp, k, cq, cr, cs, ct, w, x, l, bz, bA, bB int32
	var bC, bD, bE, ah, bF, bG, ai, bH, bI, aj, bJ, bK, bL, bM, ak, al int32
	var am, an, bN, bO, ao, bP, bQ, bR, e, bS, ap, bT, cu, cv, cw, cx int32
	var cy, cz, bU, aq, ar, bV, cA, n, cB, cC, cD, cE int32
	_, _, _, _ = b6, ch, cs, cD
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if y == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(y)+48))
	p = *(*int32)(unsafe.Add(a, uint32(y)+44))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	switch bW - 1 {
	case 0, 1, 2:
		goto u
	case 3, 4:
		goto v
	default:
	}
a:
	return
v:
	if p == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)+60))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = 0
	if u == j {
		k = j
		goto b
	}
	if v == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bc == 0 {
		k = j
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)+16))
	be = base.I32_rotl(bd, int32(15))
	bf = bd ^ 15104
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bg != 0 {
		goto w
	}
	Y = bf
	bm = be
x:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = Y * 81
	bp = 7
	Z = 5
	aa = base.I32_rotl(bo+base.I32_rotl(bm+Y*9, bp)*Z, bp) * Z
	ab = aa ^ bo + base.I32_rotl(aa, int32(14))
	ac = ab ^ aa + base.I32_rotl(ab, int32(26))
	bq = ac ^ ab + base.I32_rotl(ac, Z)
	br = bq ^ ac + base.I32_rotl(bq, int32(24))
	ad = bc - 1
	bs = br & ad
	bt = bn + bs*20
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu == 0 {
		k = j
		goto b
	}
	d = bt
	bv = bu
	ae = 0
y:
	if bv != br|-2147483648 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if cj == 0 {
		goto h
	}
	if v != bw {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ck != 0 {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cl == 0 {
		goto p
	}
h:
	cm = Fn27948(m, bw, v)
	a = m.M
	if cm != 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cn != 0 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if co == 0 {
		goto p
	}
g:
	bx = ae + (bs + 1)
	if bx&ad != 0 {
		goto z
	}
	af = bn
A:
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 0 {
		k = j
		goto b
	}
	by = ae + 1
	if uint32(by) <= uint32((bx-ag)&ad) {
		d = af
		bv = ag
		ae = by
		goto y
	}
	k = j
b:
	if k != l0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(a, uint32(p)+60))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cs = Fn12238(m, cq, cr, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto f
	}
o:
	if o == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+60))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = 0
	if w == l {
		n = l
		goto c
	}
	if x == 0 {
		n = l
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bz == 0 {
		n = l
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bB = base.I32_rotl(bA, int32(15))
	bC = bA ^ 15104
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bD != 0 {
		goto B
	}
	aj = bC
	bJ = bB
C:
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	bL = aj * 81
	bM = 7
	ak = 5
	al = base.I32_rotl(bL+base.I32_rotl(bJ+aj*9, bM)*ak, bM) * ak
	am = al ^ bL + base.I32_rotl(al, int32(14))
	an = am ^ al + base.I32_rotl(am, int32(26))
	bN = an ^ am + base.I32_rotl(an, ak)
	bO = bN ^ an + base.I32_rotl(bN, int32(24))
	ao = bz - 1
	bP = bO & ao
	bQ = bK + bP*20
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR == 0 {
		n = l
		goto c
	}
	e = bQ
	bS = bR
	ap = 0
D:
	if bS != bO|-2147483648 {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cu == 0 {
		goto j
	}
	if x != bT {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cv != 0 {
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cw == 0 {
		goto q
	}
j:
	cx = Fn27948(m, bT, x)
	a = m.M
	if cx != 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cy != 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cz == 0 {
		goto q
	}
i:
	bU = ap + (bP + 1)
	if bU&ao != 0 {
		goto E
	}
	aq = bK
F:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == 0 {
		n = l
		goto c
	}
	bV = ap + 1
	if uint32(bV) <= uint32((bU-ar)&ao) {
		e = aq
		bS = ar
		ap = bV
		goto D
	}
	n = l
c:
	if n != l0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)+60))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cD = Fn12238(m, cB, cC, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto f
	}
	goto a
u:
	if p == 0 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+48))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 0
	if q == f {
		g = f
		goto d
	}
	if r == 0 {
		g = f
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if as == 0 {
		g = f
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+16))
	au = base.I32_rotl(at, int32(15))
	av = at ^ 15104
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aw != 0 {
		goto G
	}
	B = av
	aC = au
H:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = B * 81
	aF = 7
	C = 5
	D = base.I32_rotl(aE+base.I32_rotl(aC+B*9, aF)*C, aF) * C
	E = D ^ aE + base.I32_rotl(D, int32(14))
	F = E ^ D + base.I32_rotl(E, int32(26))
	aG = F ^ E + base.I32_rotl(F, C)
	aH = aG ^ F + base.I32_rotl(aG, int32(24))
	G = as - 1
	aI = aH & G
	aJ = aD + aI*20
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == 0 {
		g = f
		goto d
	}
	b = aJ
	aL = aK
	H = 0
I:
	if aL != aH|-2147483648 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bX == 0 {
		goto l
	}
	if r != aM {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bY != 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bZ == 0 {
		goto s
	}
l:
	b0 = Fn27948(m, aM, r)
	a = m.M
	if b0 != 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b1 != 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b2 == 0 {
		goto s
	}
k:
	aN = H + (aI + 1)
	if aN&G != 0 {
		goto J
	}
	I = aD
K:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		g = f
		goto d
	}
	aO = H + 1
	if uint32(aO) <= uint32((aN-J)&G) {
		b = I
		aL = J
		H = aO
		goto I
	}
	g = f
d:
	if g != l0 {
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+48))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b6 = Fn12238(m, b4, b5, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto f
	}
r:
	if o == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)+48))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = 0
	if s == h {
		i = h
		goto e
	}
	if t == 0 {
		i = h
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aP == 0 {
		i = h
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aR = base.I32_rotl(aQ, int32(15))
	aS = aQ ^ 15104
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aT != 0 {
		goto L
	}
	N = aS
	aZ = aR
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = N * 81
	a2 = 7
	O = 5
	P = base.I32_rotl(a1+base.I32_rotl(aZ+N*9, a2)*O, a2) * O
	Q = P ^ a1 + base.I32_rotl(P, int32(14))
	R = Q ^ P + base.I32_rotl(Q, int32(26))
	a3 = R ^ Q + base.I32_rotl(R, O)
	a4 = a3 ^ R + base.I32_rotl(a3, int32(24))
	S = aP - 1
	a5 = a4 & S
	a6 = a0 + a5*20
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 == 0 {
		i = h
		goto e
	}
	c = a6
	a8 = a7
	T = 0
N:
	if a8 != a4|-2147483648 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if b8 == 0 {
		goto n
	}
	if t != a9 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b9 != 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ca == 0 {
		goto t
	}
n:
	cb = Fn27948(m, a9, t)
	a = m.M
	if cb != 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cc != 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cd == 0 {
		goto t
	}
m:
	ba = T + (a5 + 1)
	if ba&S != 0 {
		goto O
	}
	U = a0
P:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		i = h
		goto e
	}
	bb = T + 1
	if uint32(bb) <= uint32((ba-V)&S) {
		c = U
		a8 = V
		T = bb
		goto N
	}
	i = h
e:
	if i != l0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)+48))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ch = Fn12238(m, cf, cg, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto f
	}
	return
G:
	ax = aw
	z = r + 1
	ay = av
	az = au
Q:
	A = (ay + ax&255) * 9
	aA = base.I32_rotl(A+az, int32(7)) * 5
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aB != 0 {
		ax = aB
		z = z + 1
		ay = A
		az = aA
		goto Q
	}
	B = A
	aC = aA
	goto H
R:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = b3
	goto d
s:
	goto R
J:
	I = b + 20
	goto K
f:
	return
L:
	aU = aT
	K = t + 1
	aV = aS
	aW = aR
S:
	L = (aV + aU&255) * 9
	aX = base.I32_rotl(L+aW, int32(7)) * 5
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aY != 0 {
		aU = aY
		K = K + 1
		aV = L
		aW = aX
		goto S
	}
	N = L
	aZ = aX
	goto M
T:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = ce
	goto e
t:
	goto T
O:
	U = c + 20
	goto P
w:
	bh = bg
	W = v + 1
	bi = bf
	bj = be
U:
	X = (bi + bh&255) * 9
	bk = base.I32_rotl(X+bj, int32(7)) * 5
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bl != 0 {
		bh = bl
		W = W + 1
		bi = X
		bj = bk
		goto U
	}
	Y = X
	bm = bk
	goto x
V:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = cp
	goto b
p:
	goto V
z:
	af = d + 20
	goto A
B:
	bE = bD
	ah = x + 1
	bF = bC
	bG = bB
W:
	ai = (bF + bE&255) * 9
	bH = base.I32_rotl(ai+bG, int32(7)) * 5
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bI != 0 {
		bE = bI
		ah = ah + 1
		bF = ai
		bG = bH
		goto W
	}
	aj = ai
	bJ = bH
	goto C
X:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = cA
	goto c
q:
	goto X
E:
	aq = e + 20
	goto F
}
func Fn12487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, j, b, p, e, f, g, k, q, l, d, n, c, r, s, t int32
	var u, v, w, x, h, i, y int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto a
	}
	b = j
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto e
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n != 0 {
		b = n
		goto d
	}
a:
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i != 0 {
		goto j
	}
k:
	if h != 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn12414(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto n
	}
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == l1 {
		goto o
	}
	if e == 0 {
		goto p
	}
	if l1 == 0 {
		goto q
	}
	f = e
	g = l1
r:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k != q {
		goto s
	}
	l = 1
	if k != 0 {
		f = f + l
		g = g + l
		goto r
	}
	d = 1
b:
	if d != 0 {
		goto g
	}
	goto f
o:
	d = 1
	goto b
p:
	d = 0
	goto b
q:
	d = 0
	goto b
s:
	d = 0
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r == 2 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b == u {
		goto u
	}
v:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if w != b {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto i
t:
	s = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if s != b {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	goto c
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	goto v
j:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = h
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = i
	goto m
n:
	return
}
func Fn12488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, d, n, g, e, h, i, o, j, p, f, q, r, s, t int32
	var u, k, v, w, x, y, c int32
	b = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 1 {
		c = b
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if g == 58 {
		goto c
	}
	e = 1
	h = g
d:
	i = h & 255
	if i == 0 {
		goto c
	}
	if i != 58 {
		goto e
	}
	j = l1 + e
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if p == 0 {
		goto c
	}
	f = Fn12621(m, l1, e-1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if f == 0 {
		c = b
		goto a
	}
	r = Fn12453(m, l0, f, d+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[t].(func(*base.Module, int32))(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if r < 0 {
		c = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k == 0 {
		goto c
	}
	v = Fn12467(m, l0, k, j, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = v
a:
	m.G0 = d + 16
	return c
c:
	x = Fn12467(m, l0, 0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = x
	goto a
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e))))
	e = e + 1
	h = o
	goto d
b:
	return 0
}
func Fn12533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var h, b, i, d, j, k, l, f, c, n, o, p, q, r, s, t int32
	var u, g, v, w, x, e int32
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if i&2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l9
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12327(m, d, l1, 23, l2, l3, l4, l5, l6, l7, l8, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if l == 2 {
		goto f
	}
	f = 0
g:
	e = f
d:
	m.G0 = b + 16
	return e
a:
	e = -1
	goto d
c:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn12205(m, c, n, o, c, l1, 23, l2, l3, c, c, l4, l5, l5, l7, c, l8, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if 0 <= q {
		e = c
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if s&2 != 0 {
		goto h
	}
	g = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, g, v, w, 23, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l9
	goto c
b:
	return 0
f:
	f = -1
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12324(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12761(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, d, p, q, r, i, s, j, t, e, u, k, l, v int32
	var n, w, o, x, f, y, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if h != 0 {
		goto d
	}
	d = g
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch p - 1 {
	case 0, 1:
		goto f
	default:
		b = c
	case 17:
		goto g
	}
a:
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	b = 0
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if k == 0 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = Fn12158(m, v, l, -1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if n != 0 {
		b = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o != 0 {
		goto h
	}
	f = 0
	Fn12202(m, f, f, f, 1, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == 0 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = Fn12158(m, r, 8527451, -1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if i != 0 {
		b = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto i
	}
	e = 0
	Fn12202(m, e, e, e, 1, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto c
d:
	d = h
	goto e
b:
	return 0
i:
	Fn12324(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
h:
	Fn12324(m, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, d, u, v, w, x, y, z, h, A, B, i, C, D, j, E int32
	var F, G, H, k, l, n, o, I, J, p, K, L, N, c, O, q int32
	var P, T, U, V, W, X, Y, Q, r, s, R, Z, e, aa, b, ab int32
	var g, ac, ad, ae, af, ag, ah, S, ai, aj, ak, al int32
	var t int64
	if l3 == 0 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[90]))
	if f == 0 {
		goto a
	}
	d = 0
	if f == d {
		e = d
		goto b
	}
	if l0 == 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u == 0 {
		e = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = base.I32_rotl(v, int32(15))
	x = v ^ 15104
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y != 0 {
		goto h
	}
	j = x
	E = w
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = j * 81
	H = 7
	k = 5
	l = base.I32_rotl(G+base.I32_rotl(E+j*9, H)*k, H) * k
	n = l ^ G + base.I32_rotl(l, int32(14))
	o = n ^ l + base.I32_rotl(n, int32(26))
	I = o ^ n + base.I32_rotl(o, k)
	J = I ^ o + base.I32_rotl(I, int32(24))
	p = u - 1
	K = J & p
	L = F + K*20
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		e = d
		goto b
	}
	c = L
	O = N
	q = 0
j:
	if O != J|-2147483648 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if T == 0 {
		goto e
	}
	if l0 != P {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V == 0 {
		goto f
	}
e:
	W = Fn27948(m, P, l0)
	a = m.M
	if W != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y == 0 {
		goto f
	}
d:
	Q = q + (K + 1)
	if Q&p != 0 {
		goto k
	}
	r = F
l:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		e = d
		goto b
	}
	R = q + 1
	if uint32(R) <= uint32((Q-s)&p) {
		c = r
		O = s
		q = R
		goto j
	}
	e = d
b:
	if e != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[91]))
	b = m.T0[aa].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if b == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	ad = Fn12622(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	af = *(*int32)(unsafe.Add(a, _consts[90]))
	ag = Fn12227(m, af, l0, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if 0 <= ag {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S != 0 {
		goto n
	}
g:
	ak = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[ak].(func(*base.Module, int32))(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
a:
	return
h:
	z = y
	h = l0 + 1
	A = x
	B = w
o:
	i = (A + z&255) * 9
	C = base.I32_rotl(i+B, int32(7)) * 5
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D != 0 {
		z = D
		h = h + 1
		A = i
		B = C
		goto o
	}
	j = i
	E = C
	goto i
p:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = Z
	goto b
f:
	goto p
k:
	r = c + 20
	goto l
c:
	return
m:
	g = 0
	Fn12202(m, g, g, g, 19, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	return
n:
	ai = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[ai].(func(*base.Module, int32))(m, S)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	goto g
	goto g
}
func Fn12845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, s, b, h, t, i, u, v, e, f, j, w, x, k, l, d int32
	var y, z, g, n, A, o, B, C, p, q, r, D int32
	c = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	if l0 != 0 {
		goto b
	}
	e = c
	f = c
	j = 0
c:
	if e|f == 0 {
		goto d
	}
	k = e
	l = j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	d = 0
	y = Fn12213(m, f, k, l, d, l1, 18, l2, 2, d, l4, l5, d, d, l3, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto f
	}
g:
	m.G0 = b + 16
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto h
	}
	i = c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = i
	f = h
	j = v
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = t
	goto i
d:
	w = *(*int32)(unsafe.Add(a, _consts[92]))
	x = *(*int32)(unsafe.Add(a, _consts[93]))
	k = x
	l = w
	goto e
a:
	return
f:
	g = 0
	if l0 != 0 {
		goto j
	}
	p = g
	q = g
	r = c
k:
	Fn12202(m, r, q, p, 18, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto l
	}
	o = g
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = C
	q = o
	r = n
	goto k
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = A
	goto m
}
func Fn12854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, b, j, f, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, d, g, e, y int32
	c = l2
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	b = l1
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch j - 4 {
	case 0:
		goto h
	default:
	case 7, 9:
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = Fn12854(m, l0, v, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
b:
	if d == 0 {
		goto j
	}
c:
	e = d
d:
	y = m.G0
	m.G0 = y + 32
	return e
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = 0
	goto d
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = Fn12854(m, l0, s, c+1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto b
i:
	f = int32(*(*int16)(unsafe.Add(a, uint32(b)+48)))
	if f == -1 {
		goto k
	}
	if c != f {
		d = 0
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12845(m, l0, p, 1099, 9307645, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = -1
	goto d
k:
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(c)
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = Fn12854(m, l0, k, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = 65534
		*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(o)
		d = l
		goto b
	}
a:
	return 0
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g != 0 {
		b = g
		goto g
	}
	goto c
	goto c
}
func Fn12869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, s, b, h, t, i, u, v, e, f, j, w, x, k, l, d int32
	var y, z, g, n, A, o, B, C, p, q, r, D int32
	c = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	if l0 != 0 {
		goto b
	}
	e = c
	f = c
	j = 0
c:
	if e|f == 0 {
		goto d
	}
	k = e
	l = j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	d = 0
	y = Fn12213(m, f, k, l, d, l1, 19, l2, 2, d, l4, l5, d, d, l3, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto f
	}
g:
	m.G0 = b + 16
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto h
	}
	i = c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = i
	f = h
	j = v
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = t
	goto i
d:
	w = *(*int32)(unsafe.Add(a, _consts[92]))
	x = *(*int32)(unsafe.Add(a, _consts[93]))
	k = x
	l = w
	goto e
a:
	return
f:
	g = 0
	if l0 != 0 {
		goto j
	}
	p = g
	q = g
	r = c
k:
	Fn12202(m, r, q, p, 19, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto l
	}
	o = g
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = C
	q = o
	r = n
	goto k
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = A
	goto m
}
func Fn12873(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, p, h, q, r, s, t, b, i, j, u, d, e, v, k int32
	var l, w, n, x, y, z, A, o, f int32
	if l1 != 0 {
		goto c
	}
d:
	return
c:
	if l0 != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[s].(func(*base.Module, int32))(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u <= j {
		goto i
	}
	o = i
	f = j
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(o+f<<2))) = l1
	goto d
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if g != 0 {
		b = g
		goto b
	}
	c = Fn12880(m, l0, 40)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	if c != 0 {
		b = c
		goto b
	}
	goto f
a:
	return
g:
	q = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[q].(func(*base.Module, int32))(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	d = 4
	e = Fn12620(m, i, d, b+d, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		o = e
		f = A
		goto j
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == k {
		goto k
	}
	n = k
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, l, n, y, 19, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = w
	goto l
}
func Fn12980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, G, H, x, I, r, f, b, y, n, J, K, g, s, l, t int32
	var L, N, z, O, u, h, c, A, o, P, Q, i, v, B, C, D int32
	var R, S, T, d, j, E, p, U, V, W, X, e, k, F, w, Y int32
	q = 0
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < q {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < x {
		goto g
	}
h:
	w = 0
c:
	Y = m.G0
	m.G0 = Y + 32
	return w
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = q
	f = x
	b = I
	y = q
i:
	n = *(*int32)(unsafe.Add(a, uint32(r+b)))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if J != 2000 {
		e = f
		k = b
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if K != 16 {
		e = f
		k = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if g == 0 {
		e = f
		k = b
		goto a
	}
	if l0 == g {
		w = n
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if s&4 != 0 {
		e = f
		k = b
		goto a
	}
	if s&16 == 0 {
		e = f
		k = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if l == 0 {
		e = f
		k = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = s | 4
	t = 0
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < t {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if 0 < z {
		goto k
	}
d:
	p = 0
e:
	U = m.G0
	m.G0 = U + 32
	V = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = V ^ 4
	if p != 0 {
		w = p
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = W
	k = X
a:
	F = y + 1
	if F < e {
		r = r + 4
		f = e
		b = k
		y = F
		goto i
	}
	goto h
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	u = t
	h = z
	c = O
	A = t
l:
	o = *(*int32)(unsafe.Add(a, uint32(u+c)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != 2000 {
		d = h
		j = c
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if Q != 16 {
		d = h
		j = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if i == 0 {
		d = h
		j = c
		goto b
	}
	if l0 == i {
		p = o
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if v&4 != 0 {
		d = h
		j = c
		goto b
	}
	if v&16 == 0 {
		d = h
		j = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if B == 0 {
		d = h
		j = c
		goto b
	}
	C = 4
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = v | C
	D = Fn12980(m, l0, B)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = R ^ C
	if D != 0 {
		p = D
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	d = S
	j = T
b:
	E = A + 1
	if E < d {
		u = u + 4
		h = d
		c = j
		A = E
		goto l
	}
	goto d
	goto d
}
func Fn13149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, f, n, o, p, q, g, r, h, i, s, c, t int32
	var u, d, e int32
	j = m.G0
	b = j - 16
	m.G0 = b
	if l2 == 2 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if g != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[93]))
	h = r
	i = 25695192
e:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	c = 0
	t = Fn12213(m, g, h, s, l0, l1, 11, l2, 2, c, l4, c, c, c, l3, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	if t < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l2
	d = 1
	if uint32(l2-d) < 2 {
		e = d
		goto b
	}
	if uint32(l2-115) < 2 {
		e = d
		goto b
	}
	e = base.B2i32(uint32(l2-1500) < 100)
b:
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 1
a:
	m.G0 = b + 16
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn12202(m, l, f, n, 11, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
f:
	return
d:
	h = 0
	i = l0 + 80
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	goto a
}
func Fn13223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, e, h, i, j, b, k, l, n, f, o, p, q int32
	var c int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 4
		h = *(*int32)(unsafe.Add(a, uint32(e)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = l1
		i = *(*int32)(unsafe.Add(a, uint32(d)+16))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = i - 1
		return e
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[91]))
	b = m.T0[j].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[l].(func(*base.Module, int32))(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto e
	}
c:
	return 0
a:
	return 0
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	return b
e:
	o = *(*int32)(unsafe.Add(a, uint32(f)+132))
	p = *(*int32)(unsafe.Add(a, uint32(f)+128))
	Fn12202(m, o, 0, p, 12, f+136)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e, c, i, h, j, k, b, l, f, n, o, p int32
	var d int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 2
		i = *(*int32)(unsafe.Add(a, uint32(c)+24))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
		h = 0
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(l1 != h)
		j = *(*int32)(unsafe.Add(a, uint32(e)+16))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = j - 1
		return c
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[91]))
	b = m.T0[k].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto e
	}
c:
	return 0
b:
	return 0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(l1 != 0)
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	return b
e:
	n = *(*int32)(unsafe.Add(a, uint32(f)+132))
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	Fn12202(m, n, 0, o, 12, f+136)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn13287(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, i, j, b, k, l, e, g, f, c int32
	var h int64
	d = -2
	if l0 == 0 {
		c = d
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if i == 0 {
			c = d
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			if j == 0 {
				c = d
			} else {
				b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				if b == 0 {
					c = d
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(b)))
					if k != l0 {
						c = d
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(b)+4))
						if 31 < uint32(l-16180) {
							c = d
						} else {
							e = 0
							*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
							h = 0
							*(*int64)(unsafe.Add(a, uint32(b)+44)) = h
							*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
							*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
							*(*int64)(unsafe.Add(a, uint32(l0)+20)) = h
							*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
							g = *(*int32)(unsafe.Add(a, uint32(b)+12))
							if g != 0 {
								*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g & 1
							} else {
							}
							*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
							*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
							*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32768
							*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
							*(*int64)(unsafe.Add(a, uint32(b)+4)) = 16180
							*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = -4294967295
							f = b + 1332
							*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
							*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
							*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
							c = e
						}
					}
				}
			}
		}
	}
	return c
}
func Fn13289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, e, f, g, h, o, p, b, q, i, j, r, s, t int32
	var u, c, d, v int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if n != 49 {
		c = -6
		goto b
	}
	if l0 == 0 {
		goto e
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == e {
		goto f
	}
	h = f
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o == 0 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, p, 1, 7120)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	i = 0
	base.MemoryFill(m, b+8, i, int32(7112))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16180
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	j = Fn13288(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j == 0 {
		c = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[t].(func(*base.Module, int32, int32))(m, s, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = j
b:
	d = c
c:
	v = m.G0
	m.G0 = v + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = -2
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	g = 8967
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	h = g
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 8968
	goto i
a:
	return 0
j:
	d = -4
	goto c
}
func Fn13424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, k, l, n, o, p, q, r, s, g, t, c, d, u int32
	var h, v, w, x, y, z, A, B, C, D, E, F, i, G, j int32
	b = 23312672
	e = 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	k = Fn16069(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn15612(m, l0, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
e:
	if l1 == 0 {
		j = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	return b
b:
	return j
f:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+992))
	if t != 0 {
		goto g
	}
h:
	j = 0
	goto b
i:
	g = e + 1
	if g != 9 {
		b = b + 8
		e = g
		goto c
	}
	goto f
a:
	return 0
d:
	p = Fn16070(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn15612(m, l0, p)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto i
	}
	goto e
g:
	c = 0
	d = 9
j:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+220))
	h = u + c
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = Fn16069(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn15612(m, l0, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto k
	}
l:
	if l1 != 0 {
		goto m
	}
n:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+220))
	return F + c
o:
	i = 8
	G = *(*int32)(unsafe.Add(a, uint32(l2)+992))
	if uint32(d-i) < uint32(G) {
		c = c + i
		d = d + 1
		goto j
	}
	goto h
k:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = Fn16070(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn15612(m, l0, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto o
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto n
}
func Fn13696(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, o, c, f, p, q, r, g, h, s, i, t, u, v, w int32
	var j, x, y, z, A, k, l, B, C, D, E, F, G int32
	var b, n int64
	_, _, _ = v, z, D
	d = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if uint32(e) < uint32(o) {
		goto c
	}
	i = d
d:
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = Fn14230(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto e
	}
f:
	k = l0 + 12
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto g
	}
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(k))) = n
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if F != 0 {
		goto i
	}
b:
	return i
c:
	c = e
	f = d
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Fn13697(m, p, l0+96+c*40, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q & f
	h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if uint32(h) < uint32(s) {
		c = h
		f = g
		goto j
	}
	i = g
	goto d
a:
	return 0
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	Fn13691(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, s, b, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	var j, d, k, G, H, e, I, J, K, f, l, n, o, g, L, N int32
	var O, P, h, p, q, r, i int32
	c = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	if l1 == c {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	if t != 0 {
		goto b
	}
	u = Fn15867(m, l2, l1, b+8)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1604, 8472138)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = c
c:
	m.G0 = b + 16
	return i
b:
	E = Fn15868(m, l2, 80-l1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
i:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1621, 8472138)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		i = c
		goto c
	}
a:
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, w, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	goto g
j:
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l == f {
		goto k
	}
	g = l
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if L&1 != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = g + P
d:
	p = h
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = q
	r = p - q
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = r
	i = 1
	goto c
h:
	j = b + 12
	d = 0
	if j == d {
		e = d
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if k == 0 {
		e = d
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = G - H
	e = 1
e:
	if e != 0 {
		goto j
	}
	goto i
k:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n == 0 {
		h = f
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 0 {
		h = f
		goto d
	}
	g = o
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = g + N - O
	goto n
}
func Fn13815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, n, e, o, p, q, r, s, t, f, u int32
	var v, w, x, g, y, z, b, d, A int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto f
	}
	c = 1
	if l2 == 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if r != 9 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2236))
	if s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if t != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
	w = m.T0[f].(func(*base.Module, int32, int32) int32)(m, u, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w != 0 {
		goto d
	}
b:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2232)) = g
	d = g
e:
	A = m.G0
	m.G0 = A + 32
	return d
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = b
	goto e
g:
	if l1 != 1024 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2236))
	if k != 0 {
		b = c
		goto a
	}
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	Fn14960(m, 8977024, 1986, 8995109)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	e = 0
	Fn13931(m, l0, 47, 233, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		d = 0
		goto e
	}
c:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+2232)) = 2
	y = Fn13683(m, l0, 97)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		b = c
		goto a
	}
	b = 0
	goto a
}
func Fn13881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, k, l, h, n, o, p, q, i, r, s, t int32
	var c, u, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d-1 != b {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	f = 1
	g = e + f
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + b
	if b != 0 {
		goto c
	}
b:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8977694, 255, 8509153)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 50, 110, h, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if o == 0 {
		goto d
	}
	j = f
e:
	return j
a:
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2152))
	Fn15841(m, p, 8744584, 487)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2148)) = 0
	i = Fn15855(m, g, b, 8744584, 496)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2152)) = i
	if i != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8977694, 263, 8509153)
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
	j = c
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+2148)) = b
	return 1
}
func Fn13980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, b, o, c, d, e, f, g, p, q, h, r, s int32
	var t, i, u, v, w int32
	j = Fn13702(m, l0+2708)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 0 {
		goto c
	}
d:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8987079, 713, 8791778)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 50, 122, h, h)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8987079, 707, 8791778)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 10, 182, b, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
e:
	if 2 <= uint32(e) {
		goto f
	}
	if e == 1 {
		goto g
	}
h:
	v = Fn13685(m, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return base.B2i32(v != 0)
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	f = 1
	g = c - f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + f
	if g == 0 {
		goto e
	}
	goto d
f:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8987079, 723, 8791778)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 47, 122, i, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+2612)) = 0
	goto h
}
func Fn14092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, n, o, p, e, q, b, f, r, g, h, s, t, u, i int32
	var j, v, w, k, x, y, z, l int32
	if l2 != 0 {
		goto f
	}
g:
	d = Fn14083(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto b
	}
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8981755, 24, 8724101)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 13, 524301, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
b:
	f = 0
	Fn14085(m, b, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = b + 8
	h = Fn14121(m, l0, g, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h <= 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t == 0 {
		goto i
	}
	if l2 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
c:
	l = b
j:
	return l
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c != 0 {
		b = c
		goto b
	}
	goto g
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8981755, i, 8724101)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 13, j, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l2 != 0 {
		goto k
	}
e:
	Fn14084(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
h:
	i = 34
	j = 112
	goto d
i:
	i = 38
	j = 524301
	goto d
k:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y != 0 {
		l = 0
		goto j
	}
	goto e
	goto e
}
func Fn14165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, d, p, h, q, c, r, f, i, j, s, t, u, k, v int32
	var w, l, x, g, y, z, n, b int32
	e = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch o - 1 {
	case 0, 5:
		goto c
	default:
		b = e
	}
a:
	return b
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if d == 0 {
		b = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&1 == 0 {
		b = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = h + q
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = h + r
	switch l1 + 1 {
	case 0:
	case 1:
		goto d
	case 2:
		goto e
	default:
		b = -1
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	g = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		b = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn16043(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	b = n
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	l = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	return l
d:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	j = Fn16041(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j != 0 {
		b = i
		goto a
	}
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn14960(m, 8980729, 91, 8722846)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	k = 0
	Fn14961(m, 13, 524303, k, k)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return -1
	}
b:
	return 0
}
func Fn14230(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, p, q, g, h, d, i, j, b, r, s, k, e, t, u, l int32
	var n, o, v, w, x, y, f, z int32
	_ = v
	c = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < c {
		goto d
	}
	if l0 == 0 {
		f = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g - h
	if g <= h {
		goto e
	}
f:
	f = 1
b:
	z = m.G0
	m.G0 = z + 32
	return f
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		goto g
	}
	if d == 0 {
		goto h
	}
i:
	j = 1
	b = 0
	r = m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, j, b, b, b, b, j, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = r
j:
	if l <= 0 {
		f = c
		goto b
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if o == 0 {
		goto c
	}
	v = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	Fn15812(m, 12, l0, l0+72)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15841(m, l0, 8987039, 147)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
h:
	k = 1
	e = 0
	t = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, k, e, e, e, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = t
	goto j
g:
	if d != 0 {
		goto i
	}
	goto k
a:
	return 0
}
func Fn14353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, h, ao, D, ap, i, f, E, F, G, j, H, I, k, l int32
	var J, K, n, o, L, p, q, N, r, s, O, P, Q, R, S, T int32
	var U, V, aq, t, W, X, u, Y, v, w, Z, x, y, aa, z, A int32
	var ab, ac, b, c, ad, ae, af, ar, ag, B, d, C, ah, ai, as, at int32
	var aj, ak, al, am, an int32
	e = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = g - 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ao&4 != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(aq+h<<2)))
	W = 0
	X = 16
	u = int32(uint32(t) >> (uint(X) % 32))
	if u != 0 {
		goto d
	}
	Y = W
e:
	if u != 0 {
		goto f
	}
	v = t
g:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto h
	}
	Z = 0
i:
	if w != 0 {
		goto j
	}
	x = v
k:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto l
	}
	aa = 0
m:
	if y != 0 {
		goto n
	}
	z = x
o:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto p
	}
	ab = 0
q:
	if A != 0 {
		goto r
	}
	ac = z
s:
	b = h<<5 | base.B2i32(t != W) | Y | Z | aa | ab + base.B2i32(1 < uint32(ac))
a:
	c = base.I32_div_s(b+7, int32(8))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ad == 0 {
		goto t
	}
	if uint32(b+14) < 15 {
		goto u
	}
	ae = 1
	af = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = 2
	B = af - ar<<(uint(ag)%32)
	d = af
	C = c
	ah = e
v:
	ai = 31
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(as+d&-4)))
	aj = 255
	ak = B >> (uint(ai) % 32) & int32(uint32(at)>>(uint(d<<3)%32)) & aj
	al = ak + ah
	*(*uint8)(unsafe.Add(a, uint32(C+(l1-ae)))) = uint8(al)
	am = 1
	an = C - am
	if an != 0 {
		B = B + am
		d = int32(uint32(d+(ae-ad<<(uint(ag)%32)))>>(uint(ai)%32)) + d
		C = an
		ah = base.B2i32(uint32(al&aj) < uint32(ak))
		goto v
	}
w:
	return c
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < D {
		goto x
	}
	U = e
y:
	if g != 0 {
		goto z
	}
	V = 0
A:
	b = V
	goto a
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = ap
	f = h
	E = e
	F = D
	G = e
B:
	if f != 0 {
		goto C
	}
	j = -1
D:
	H = 0
	I = 16
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	l = int32(uint32(k) >> (uint(I) % 32))
	if l != 0 {
		goto E
	}
	J = H
F:
	K = 0
	if l != 0 {
		goto G
	}
	n = k
H:
	o = int32(uint32(n) >> 8)
	if o != 0 {
		goto I
	}
	L = K
J:
	if o != 0 {
		goto K
	}
	p = n
L:
	q = int32(uint32(p) >> 4)
	if q != 0 {
		goto M
	}
	N = 0
N:
	if q != 0 {
		goto O
	}
	r = p
P:
	s = int32(uint32(r) >> 2)
	if s != 0 {
		goto Q
	}
	O = 0
R:
	if s != 0 {
		goto S
	}
	P = r
T:
	if f != 0 {
		goto U
	}
	Q = J | base.B2i32(k != K) | L | N | O + base.B2i32(1 < uint32(P))
V:
	R = (j^-1)&32 + E + Q
	S = 1
	T = F - S
	if T != 0 {
		i = i + 4
		f = f - S
		E = R
		F = T
		G = j
		goto B
	}
	U = R
	goto y
C:
	j = G
	goto D
E:
	J = I
	goto F
G:
	n = l
	goto H
I:
	L = 8
	goto J
K:
	p = o
	goto L
M:
	N = 4
	goto N
O:
	r = q
	goto P
Q:
	O = 2
	goto R
S:
	P = s
	goto T
U:
	Q = H
	goto V
z:
	V = U
	goto A
c:
	b = 0
	goto a
d:
	Y = X
	goto e
f:
	v = u
	goto g
h:
	Z = 8
	goto i
j:
	x = w
	goto k
l:
	aa = 4
	goto m
n:
	z = y
	goto o
p:
	ab = 2
	goto q
r:
	ac = A
	goto s
t:
	if uint32(b+14) < 15 {
		goto W
	}
	if c == 0 {
		goto w
	}
	base.MemoryFill(m, l1, int32(0), c)
	return c
W:
	return 0
u:
	return 0
}
func Fn14484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, i, o, p, e, q, r, j, s, t, u, f, c, v, g int32
	var w, k, x, h, y, z, l, A, B, C, D, E, d int32
	_ = D
	if l0 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = n
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if i <= 0 {
		d = 1
		goto a
	}
	if b == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	e = Fn14242(m, b, o+p, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r & -16
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	s = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t | u&15
	if e <= 0 {
		d = e
		goto a
	}
	f = l1 + 52
	c = e
g:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	g = v - c
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g <= 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	k = w + c
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	h = Fn14242(m, b, x+k, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z & -16
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	A = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B | C&15
	if 0 < h {
		c = h
		goto g
	}
	d = h
a:
	return d
d:
	b = 0
	goto e
f:
	return 0
b:
	return 0
h:
	if l2 != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3
	d = c
	goto a
i:
	D = m.T0[l2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1+48, f, l1+60)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn14506(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, u, l, n, j, o, k, p, q, r, b, s, v, t, f int32
	var d, w, x, y, z, g, h, i, A, B, C int32
	e = 0
	if l1 == e {
		b = e
		goto c
	}
	c = Fn15852(m, l1, 8985010, 926)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n == 0 {
		b = c
		goto c
	}
	j = c
	o = n
f:
	k = base.I32_extend8_s(o)
	if uint32(k-65) < 26 {
		goto g
	}
	p = k
h:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(p)
	q = j + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if r != 0 {
		j = q
		o = r
		goto f
	}
	b = c
c:
	if l2 == 0 {
		f = e
		goto d
	}
	s = Fn15852(m, l2, 8985010, 933)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if s != 0 {
		f = s
		goto d
	}
	t = 0
	g = t
	h = b
	i = t
b:
	Fn15841(m, h, 8985010, 947)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15841(m, i, 8985010, 948)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15841(m, g, 8985010, 949)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	return
a:
	return
e:
	l = 0
	g = l
	h = l
	i = e
	goto b
g:
	p = k ^ 32
	goto h
d:
	d = Fn15838(m, 8, 8985010, 938)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = Fn16457(m, x, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto i
	}
	g = d
	h = b
	i = f
	goto b
j:
	g = 0
	h = b
	i = f
	goto b
}
func Fn14590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, f, j, g, n, o, v, p, w, q, x, d, r, y, s int32
	var k, z, h, l, A, e, B, C, D, E, i, F, G, H, t, I int32
	var J, K, L, c int32
	u = m.G0
	b = u - 80
	m.G0 = b
	if l1 != 0 {
		c = 1
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	g = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		c = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		c = g
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = Fn16077(m, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if p == 0 {
		c = g
		goto b
	}
	if j <= 0 {
		goto e
	}
	e = j
f:
	B = Fn15615(m, f, b, 80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 2 {
		i = e
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if D^1162104405|(E^70) != 0 {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	t = e
g:
	I = Fn16067(m, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn14173(m, v, I, -1, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
b:
	m.G0 = b + 80
	return c
a:
	return 0
c:
	F = Fn16089(m, b, p, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		c = g
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	t = H
	goto g
e:
	q = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if r != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s == 0 {
		h = q
		goto d
	}
	k = 0
	Fn15414(m, k, k, k, d+12, s)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = z
d:
	m.G0 = d + 16
	if h == 0 {
		i = j
		goto c
	}
	l = Fn16078(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l <= 0 {
		i = l
		goto c
	}
	e = l
	goto f
h:
	y = *(*int32)(unsafe.Add(a, uint32(r)+12))
	h = y
	goto d
}
func Fn14730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, d, j, b, k, l, c, n, o, p, g, q, r, s, t int32
	var u, v, h, w, x, y, z, A, e int32
	f = 0
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	b = Fn14112(m, f, d+12, l2, 23369256)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	c = Fn14729(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == 1 {
		goto e
	}
f:
	g = 0
	q = Fn14664(m, c, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	if l0 != 0 {
		goto h
	}
i:
	Fn14126(m, b, 23369256)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	e = c
b:
	m.G0 = d + 16
	return e
a:
	return 0
c:
	Fn14126(m, 0, 23369256)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = f
	goto b
d:
	Fn14126(m, b, 23369256)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	goto f
g:
	Fn14786(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14126(m, b, 23369256)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8988728, 895, 8517390)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 16, 129, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	goto b
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14786(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto i
}
func Fn14784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, b, l, g, n, o, h, p, q, r, i, s, t, u, d int32
	var f, j, v, w, e int32
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if g == c {
		goto c
	}
	if l1 < 0 {
		goto d
	}
	t = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+8, b+4, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		e = c
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(d) < uint32(l1) {
		goto e
	}
	f = l1
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto g
	}
h:
	Fn15843(m, j, d, 8982134, 147)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = w
b:
	m.G0 = b + 16
	return e
c:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8982134, 131, 8407204)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 16, 152, h, h)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		e = c
		goto b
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
	Fn14960(m, 8982134, 135, 8407204)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 16, 161, i, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = c
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = d
	goto f
g:
	base.MemoryCopy(m, l0, j, f)
	goto h
}
func Fn14803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, b, e, n, o, f, p, q, c, g, h, r, i, s, t int32
	var u, v, w, j, x, d, y int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != q {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != s {
		goto b
	}
c:
	t = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
d:
	y = m.G0
	m.G0 = y + 32
	return d
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8987316, 1046, 8627101)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 16, 786689, f, f)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		d = -1
		goto d
	}
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8987316, 1050, 8627101)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 16, 101, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = -1
	goto d
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != g {
		goto h
	}
	h = 0
i:
	if h != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != r {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i == 0 {
		goto c
	}
	if i == c {
		goto c
	}
	goto b
h:
	h = g
	goto i
}
func Fn14836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, w, b, n, x, c, y, z, A, B, C, f, g, h, i, o int32
	var p, q, j, r, k, D, E, s, F, G, H, I, t, J, u, K int32
	var d, e, L, N, O, v int32
	l = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = Fn14736(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	c = -1
	if n != 0 {
		goto d
	}
	v = c
e:
	m.G0 = b + 16
	return v
a:
	return 0
d:
	y = Fn14738(m, b+12, b+8, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = l
		e = c
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = Fn14739(m, A, b+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l4 != B {
		d = f
		e = c
		goto b
	}
	g = 0
	if l4 == g {
		k = g
		goto c
	}
	h = l3
	i = f
	o = l4
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if p == q {
		goto g
	}
	k = p - q
c:
	if k != 0 {
		d = f
		e = c
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l5)))
	s = *(*int32)(unsafe.Add(a, uint32(E)+56))
	if s != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8983688, 31, 8404538)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 16, 152, t, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = -1
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = K
	e = u
b:
	Fn15841(m, d, 8980841, 437)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14737(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = e
	goto e
g:
	j = 1
	r = o - j
	if r != 0 {
		h = h + j
		i = i + j
		o = r
		goto f
	}
	k = g
	goto c
h:
	F = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, D, l5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	u = F
	goto i
}
func Fn14873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, B, C, D, h, E, b, q, F, d, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, r, V, W, X, Y, Z, e, s int32
	var aa, t, i, ab, f, u, g, j, k, v, w, ac, ad, l, n, o int32
	var x, ae, af, p, ag, ah, y, z, ai, A, aj int32
	c = 0
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < c {
		goto g
	}
	if l3 != 0 {
		b = l3
		q = c
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = Fn14314(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h != 0 {
		b = h
		q = h
		goto c
	}
	A = 0
h:
	aj = m.G0
	m.G0 = aj + 32
	return A
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn14317(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = Fn14319(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = Fn14681(m, d, H, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		e = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+128))
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, d, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		e = c
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = Fn14396(m, l1, l1, Q, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+128))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l1, d, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = base.B2i32(Y != 0)
b:
	if b != 0 {
		goto k
	}
d:
	Fn14316(m, q)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		A = e
		goto h
	}
a:
	return 0
j:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8981101, 1405, 8426353)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 16, 165, r, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = c
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s != 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = aa - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(ab+t<<2)))
	if uint32(i) <= uint32(f) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = i - f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u - g
	j = 1
	k = (u - j) & 15
	if g&j == 0 {
		l = g
		n = k
		goto f
	}
	v = 1
	w = g - v
	if k != 0 {
		l = w
		n = k - v
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	l = w
	n = 15
f:
	if i == f+j {
		goto e
	}
	o = n
	x = l
m:
	if o == 0 {
		goto n
	}
	p = o - 1
o:
	if p != 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	y = 15
q:
	z = x - 2
	if z != 0 {
		o = y
		x = z
		goto m
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s - 1
	goto d
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	p = 15
	goto o
p:
	y = p - 1
	goto q
}
func Fn15547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, n, e, o, h, p, q, i, r, s, d, t, u, v, w, x int32
	var j, y, f, z, A, B, C, g, D, E, F, k, G, H, c, I int32
	var l int32
	b = 0
	n = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	e = Fn15521(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = h
	if e == h {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+44))
	d = Fn14312(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	l = b
e:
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
	Fn14960(m, 8984482, 1675, 8970655)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 6, 224, i, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x != 2 {
		c = b
		goto b
	}
	j = Fn14319(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = Fn14319(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		c = b
		goto b
	}
	A = Fn14807(m, v, u, j, f, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = b
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if D != 113 {
		c = b
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if E != 120 {
		goto f
	}
	k = j
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = k
	G = Fn15523(m, l0, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G
b:
	Fn14316(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = c
	goto e
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if F != 121 {
		c = b
		goto b
	}
	k = f
	goto g
}
func Fn15633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, g, h, i, b, p, q, r, s, t, u, c, j, d, e, f int32
	var v, w, k, x, y, z, A, l, B, n int32
	if l0 != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8979688, 64, 8474140)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 6, 150, l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = -2
e:
	return n
d:
	Fn15647(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = -2
	h = 150
	i = 64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		d = g
		e = h
		f = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		d = g
		e = h
		f = i
		goto b
	}
	switch l1 - 2 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = q
h:
	if j != 0 {
		n = 1
		goto e
	}
	d = 0
	e = 134
	f = 51
b:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8979688, f, 8474140)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 6, e, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15647(m, l0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		return d
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	j = c
	goto h
g:
	t = Fn15468(m, b, 3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto c
f:
	r = Fn15468(m, b, 132)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto c
}
func Fn15769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, k, l, c, n, d, o, p, q, e, r, s, t, f, u, v int32
	var w, g, h, x, i, j int32
	b = 0
	if l4 == b {
		goto c
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	if l2 == d {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if o != 0 {
		goto b
	}
	i = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = i
	j = 1
e:
	return j
c:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8982993, 65, 8650898)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 15, 786690, c, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
b:
	if l4 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 1 {
		goto g
	}
	g = 0
h:
	h = g
i:
	if h == 0 {
		j = b
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = base.B2i32(x == 0)
	goto d
f:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8984816, 2065, 8476326)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 15, 786690, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	goto i
g:
	f = int32(uint32(l1) >> 3)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(f) < uint32(u) {
		goto j
	}
k:
	g = 1
	goto h
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+f))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = int32(uint32(w)>>(uint(l1&7)%32)) & 1
	goto k
}
func Fn15774(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var d, i, e, b, f, j, g, k, l, n int32
	var o, t, c, u, v, w, h, p, q, x, r, s int64
	d = 0
	if l1 == d {
		goto a
	}
	i = l1 & 3
	if uint32(l1) < 4 {
		goto b
	}
	o = -3750763034362895579
	e = d
c:
	b = l0 + e
	t = int64(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = 1099511628211
	u = int64(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	v = int64(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	w = int64(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	h = ((((o^t)*c^u)*c^v)*c ^ w) * c
	f = e + 4
	if l1&-4 != f {
		o = h
		e = f
		goto c
	}
	if i == 0 {
		s = h
		goto d
	}
	p = h
	j = f
e:
	g = l0 + j
	q = p
	k = i
f:
	x = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	r = (q ^ x) * 1099511628211
	l = 1
	n = k - l
	if n != 0 {
		g = g + l
		q = r
		k = n
		goto f
	}
	s = r
d:
	return s
a:
	return -3750763034362895579
b:
	p = -3750763034362895579
	j = d
	goto e
}
func Fn15897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, g, h, e, i, j, c, b, k, f, l, n, o, p, q int32
	d = 0
	if l0 == d {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
b:
	Fn14959(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn14960(m, 8985780, 329, 8754843)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 15, 786690, e, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
c:
	if l3 == 0 {
		goto d
	}
	c = l3
e:
	b = Fn15839(m, 40, 8985780, 55)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	f = int32(uint32(c+8) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = Fn16457(m, n, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	return 1
a:
	return 0
d:
	j = Fn27955(m, l2)
	a = m.M
	c = j
	goto e
f:
	return 0
g:
	Fn15841(m, b, 8985780, 68)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
}
func Fn15981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, e, k, f, l, g, c, n, h, o, p, q, r, i, s int32
	var t, u, v, w, x, d int32
	b = Fn15839(m, 8, 8984816, 814)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		d = 0
		goto b
	}
	e = Fn15852(m, l1, 8984816, 815)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e == 0 {
		goto c
	}
	f = Fn15852(m, l2, 8984816, 816)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto d
	}
	h = g
e:
	o = Fn16457(m, h, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 < o {
		d = 1
		goto b
	}
f:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8984816, 822, 8936077)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 15, 524303, i, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15841(m, t, 8984816, 830)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, v, 8984816, 831)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15841(m, b, 8984816, 832)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
b:
	return d
a:
	return 0
d:
	c = Fn16444(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c == 0 {
		goto f
	}
	h = c
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10121
	goto h
}
func Fn16026(m *base.Module, l0 int32) {
	a := m.M
	var l, b, n, c, g, e, h, f, o, i, p, j, k, d, q int32
	l = m.G0
	b = l - 128
	m.G0 = b
	if l0 != 0 {
		goto b
	}
c:
	m.G0 = b + 128
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	c = 0
d:
	g = c << 2
	e = *(*int32)(unsafe.Add(a, uint32(b+g)))
	h = b - -64 + g
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if 16 <= f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f + 1
	if e == 0 {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+f<<2)))
	if i == 0 {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p-1 <= c {
		d = c
		goto a
	}
	j = c + 1
	k = j << 2
	*(*int32)(unsafe.Add(a, uint32(b+k))) = i
	*(*int32)(unsafe.Add(a, uint32(b - -64 + k))) = 0
	d = j
a:
	if 0 <= d {
		c = d
		goto d
	}
	Fn15841(m, l0, 8973272, 114)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	goto c
e:
	if e != 0 {
		goto g
	}
h:
	d = c - 1
	goto a
g:
	Fn15841(m, e, 8973272, 102)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto h
	}
f:
	return
}
func Fn16439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Y, cI, w, Z, aa, cJ, aT, cK, ab, x, aU, aV, aW, ac, aX, aY int32
	var ad, ae, aZ, a0, af, ag, a1, ah, ai, a2, aj, ak, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, cL, al, bb, bc, am, bd, an, ao, be, ap, aq, bf int32
	var ar, as, bg, bh, at, g, au, cM, av, cN, b, bi, bj, y, z, cO int32
	var cP, j, k, d, aw, bk, ax, bl, o, p, bm, bn, ay, bo, bp, az int32
	var bq, br, bs, bt, bu, A, cQ, bv, aA, bw, aB, bx, aC, by, bz, bA int32
	var bB, bC, B, bD, cR, C, bE, bF, aD, aE, D, bG, bH, cS, E, bI int32
	var bJ, cT, F, bK, bL, bM, bN, q, bO, cU, G, bP, aF, aG, H, bQ int32
	var bR, cV, I, bS, bT, cW, J, bU, bV, bW, h, bX, aH, cX, c, bY int32
	var bZ, K, L, cY, cZ, l, n, e, aI, b0, aJ, b1, r, s, b2, b3 int32
	var aK, b4, b5, aL, b6, b7, b8, b9, ca, N, c0, cb, aM, cc, aN, cd int32
	var aO, ce, cf, cg, ch, ci, O, cj, c1, P, ck, cl, aP, aQ, Q, cm int32
	var cn, c2, R, co, cp, c3, S, cq, cr, cs, ct, t, cu, c4, T, cv int32
	var aR, aS, U, cw, cx, c5, V, cy, cz, c6, W, cA, cB, cC, i, cD int32
	var f, c7, X, c8, cE, c9, cF, da, db, dc, dd, cG, u, v, de, df int32
	var cH int32
	Y = 0
	cI = m.G0
	w = cI - 32
	m.G0 = w
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aa = Z - 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if cJ&4 != 0 {
		goto i
	}
	if Z == 0 {
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = *(*int32)(unsafe.Add(a, uint32(cL+aa<<2)))
	bb = 0
	bc = 16
	am = int32(uint32(al) >> (uint(bc) % 32))
	if am != 0 {
		goto k
	}
	bd = bb
l:
	if am != 0 {
		goto m
	}
	an = al
n:
	ao = int32(uint32(an) >> 8)
	if ao != 0 {
		goto o
	}
	be = 0
p:
	if ao != 0 {
		goto q
	}
	ap = an
r:
	aq = int32(uint32(ap) >> 4)
	if aq != 0 {
		goto s
	}
	bf = 0
t:
	if aq != 0 {
		goto u
	}
	ar = ap
v:
	as = int32(uint32(ar) >> 2)
	if as != 0 {
		goto w
	}
	bg = 0
x:
	if as != 0 {
		goto y
	}
	bh = ar
z:
	at = aa<<5 | base.B2i32(al != bb) | bd | be | bf | bg + base.B2i32(1 < uint32(bh))
f:
	g = base.I32_div_s(at+7, int32(8))
	au = Fn15034(m, l3, 9201853, l4)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if au == 0 {
		goto A
	}
	if l0 != l2 {
		goto B
	}
C:
	if l1 != l2 {
		goto D
	}
E:
	f = Fn15743(m, g, 2, 8986955, 42)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	X = 0
	if g < X {
		goto F
	}
	c8 = Fn14352(m, l0, f, g, 0, 1)
	a = m.M
	cE = c8
G:
	if cE < 0 {
		u = X
		v = f
		goto d
	}
	if g < 0 {
		goto H
	}
	c9 = Fn14352(m, l1, f+g, g, 0, 1)
	a = m.M
	cF = c9
I:
	if cF < 0 {
		u = X
		v = f
		goto d
	}
	da = Fn15032(m, f, g<<1, w, 0, au)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 0 {
		u = X
		v = f
		goto d
	}
	dc = Fn14349(m, w, 20, 0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	u = dc
	v = f
d:
	Fn15012(m, au)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn15841(m, v, 8986955, 51)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	cH = u
J:
	m.G0 = w + 32
	return cH
i:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < aT {
		goto K
	}
	a9 = Y
L:
	if Z != 0 {
		goto M
	}
	ba = 0
N:
	at = ba
	goto f
K:
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = cK
	x = aa
	aU = Y
	aV = aT
	aW = Y
O:
	if x != 0 {
		goto P
	}
	ac = -1
Q:
	aX = 0
	aY = 16
	ad = *(*int32)(unsafe.Add(a, uint32(ab)))
	ae = int32(uint32(ad) >> (uint(aY) % 32))
	if ae != 0 {
		goto R
	}
	aZ = aX
S:
	a0 = 0
	if ae != 0 {
		goto T
	}
	af = ad
U:
	ag = int32(uint32(af) >> 8)
	if ag != 0 {
		goto V
	}
	a1 = a0
W:
	if ag != 0 {
		goto X
	}
	ah = af
Y:
	ai = int32(uint32(ah) >> 4)
	if ai != 0 {
		goto Z
	}
	a2 = 0
aa:
	if ai != 0 {
		goto ab
	}
	aj = ah
ac:
	ak = int32(uint32(aj) >> 2)
	if ak != 0 {
		goto ad
	}
	a3 = 0
ae:
	if ak != 0 {
		goto af
	}
	a4 = aj
ag:
	if x != 0 {
		goto ah
	}
	a5 = aZ | base.B2i32(ad != a0) | a1 | a2 | a3 + base.B2i32(1 < uint32(a4))
ai:
	a6 = (ac^-1)&32 + aU + a5
	a7 = 1
	a8 = aV - a7
	if a8 != 0 {
		ab = ab + 4
		x = x - a7
		aU = a6
		aV = a8
		aW = ac
		goto O
	}
	a9 = a6
	goto L
P:
	ac = aW
	goto Q
R:
	aZ = aY
	goto S
T:
	af = ae
	goto U
V:
	a1 = 8
	goto W
X:
	ah = ag
	goto Y
Z:
	a2 = 4
	goto aa
ab:
	aj = ai
	goto ac
ad:
	a3 = 2
	goto ae
af:
	a4 = ak
	goto ag
ah:
	a5 = aX
	goto ai
M:
	ba = a9
	goto N
j:
	at = 0
	goto f
k:
	bd = bc
	goto l
m:
	an = am
	goto n
o:
	be = 8
	goto p
q:
	ap = ao
	goto r
s:
	bf = 4
	goto t
u:
	ar = aq
	goto v
w:
	bg = 2
	goto x
y:
	bh = as
	goto z
a:
	return 0
A:
	cH = 0
	goto J
e:
	cG = 0
	u = cG
	v = cG
	goto d
B:
	av = 0
	cN = m.G0
	b = cN - 16
	if l2 != 0 {
		goto aj
	}
	bi = av
ak:
	if bi == 0 {
		goto al
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if cO&4 == 0 {
		goto am
	}
an:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if j < k {
		goto ao
	}
	d = k
ap:
	if d <= 0 {
		B = av
		goto aq
	}
	aw = z
	bk = av
	ax = y
	bl = d
ar:
	o = *(*int32)(unsafe.Add(a, uint32(aw)))
	p = *(*int32)(unsafe.Add(a, uint32(ax)))
	bm = o ^ p
	bn = 31
	ay = (o - p ^ p | bm ^ o) >> (uint(bn) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bo = -1
	bp = ay ^ bo
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	az = (p ^ (o ^ (p - o) | bm)) >> (uint(bn) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	bq = az ^ bo
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq
	br = 1
	bs = bq&(ay|bk&bp) | az&br
	bt = 4
	bu = bl - br
	if bu != 0 {
		aw = aw + bt
		bk = bs
		ax = ax + bt
		bl = bu
		goto ar
	}
	B = bs
aq:
	if j <= k {
		q = B
		goto g
	}
	bD = j - d
	if bD&1 != 0 {
		goto as
	}
	aD = B
	aE = d
at:
	if bD == 1 {
		q = aD
		goto g
	}
	D = z + aE<<2
	bG = j - aE
	bH = aD
au:
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if cS != 0 {
		goto av
	}
	E = -1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	bI = -1
	bJ = E ^ bI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	cT = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if cT != 0 {
		goto ax
	}
	F = bI
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	bK = F ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	bL = 1
	bM = bK&bL | F&(bJ&bL|bH&E)
	bN = bG - 2
	if bN != 0 {
		D = D + 8
		bG = bN
		bH = bM
		goto au
	}
	q = bM
g:
	if k <= j {
		h = q
		goto b
	}
	bO = k - d
	if bO&1 != 0 {
		goto az
	}
	aF = q
	aG = d
aA:
	if bO == 1 {
		h = aF
		goto b
	}
	H = y + aG<<2
	bQ = k - aG
	bR = aF
aB:
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if cV != 0 {
		goto aC
	}
	I = -1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	bS = -1
	bT = I ^ bS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bT
	cW = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if cW != 0 {
		goto aE
	}
	J = bS
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	bU = J ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	bV = bU | J&(bT|bR&I)
	bW = bQ - 2
	if bW != 0 {
		H = H + 8
		bQ = bW
		bR = bV
		goto aB
	}
	h = bV
b:
	bX = h
aG:
	if 0 <= bX {
		goto e
	}
	goto C
aj:
	bi = l0
	goto ak
al:
	bj = 0
	bX = base.B2i32(l2 == bj) - base.B2i32(l0 == bj)
	goto aG
aH:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bv = A - cQ
	if bv != 0 {
		h = bv
		goto b
	}
	aA = 0
	if A <= aA {
		h = aA
		goto b
	}
	bw = A<<2 - 4
	aB = bw + y
	bx = A + 1
	aC = z + bw
aI:
	by = *(*int32)(unsafe.Add(a, uint32(aC)))
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if by == bz {
		goto aJ
	}
	if uint32(bz) < uint32(by) {
		goto aK
	}
	bC = -1
aL:
	h = bC
	goto b
am:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if cP&4 == 0 {
		goto aH
	}
	goto an
ao:
	d = j
	goto ap
aJ:
	bA = 4
	bB = bx - 1
	if 2 <= bB {
		aB = aB - bA
		bx = bB
		aC = aC - bA
		goto aI
	}
	h = aA
	goto b
aK:
	bC = 1
	goto aL
as:
	cR = *(*int32)(unsafe.Add(a, uint32(z+d<<2)))
	if cR != 0 {
		goto aM
	}
	C = -1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	bE = C ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE
	bF = 1
	aD = bE&bF | C&B
	aE = d + bF
	goto at
aM:
	C = 0
	goto aN
av:
	E = 0
	goto aw
ax:
	F = 0
	goto ay
az:
	cU = *(*int32)(unsafe.Add(a, uint32(y+d<<2)))
	if cU != 0 {
		goto aO
	}
	G = -1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	bP = G ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	aF = bP | G&q
	aG = d + 1
	goto aA
aO:
	G = 0
	goto aP
aC:
	I = 0
	goto aD
aE:
	J = 0
	goto aF
D:
	aH = 0
	cX = m.G0
	c = cX - 16
	if l2 != 0 {
		goto aQ
	}
	bY = aH
aR:
	if bY == 0 {
		goto aS
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cY&4 == 0 {
		goto aT
	}
aU:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l < n {
		goto aV
	}
	e = n
aW:
	if e <= 0 {
		O = aH
		goto aX
	}
	aI = L
	b0 = aH
	aJ = K
	b1 = e
aY:
	r = *(*int32)(unsafe.Add(a, uint32(aI)))
	s = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b2 = r ^ s
	b3 = 31
	aK = (r - s ^ s | b2 ^ r) >> (uint(b3) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK
	b4 = -1
	b5 = aK ^ b4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5
	aL = (s ^ (r ^ (s - r) | b2)) >> (uint(b3) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	b6 = aL ^ b4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b6
	b7 = 1
	b8 = b6&(aK|b0&b5) | aL&b7
	b9 = 4
	ca = b1 - b7
	if ca != 0 {
		aI = aI + b9
		b0 = b8
		aJ = aJ + b9
		b1 = ca
		goto aY
	}
	O = b8
aX:
	if l <= n {
		t = O
		goto h
	}
	cj = l - e
	if cj&1 != 0 {
		goto aZ
	}
	aP = O
	aQ = e
a0:
	if cj == 1 {
		t = aP
		goto h
	}
	Q = L + aQ<<2
	cm = l - aQ
	cn = aP
a1:
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if c2 != 0 {
		goto a2
	}
	R = -1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	co = -1
	cp = R ^ co
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cp
	c3 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if c3 != 0 {
		goto a4
	}
	S = co
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	cq = S ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cq
	cr = 1
	cs = cq&cr | S&(cp&cr|cn&R)
	ct = cm - 2
	if ct != 0 {
		Q = Q + 8
		cm = ct
		cn = cs
		goto a1
	}
	t = cs
h:
	if n <= l {
		i = t
		goto c
	}
	cu = n - e
	if cu&1 != 0 {
		goto a6
	}
	aR = t
	aS = e
a7:
	if cu == 1 {
		i = aR
		goto c
	}
	U = K + aS<<2
	cw = n - aS
	cx = aR
a8:
	c5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if c5 != 0 {
		goto a9
	}
	V = -1
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	cy = -1
	cz = V ^ cy
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cz
	c6 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if c6 != 0 {
		goto bb
	}
	W = cy
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	cA = W ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cA
	cB = cA | W&(cz|cx&V)
	cC = cw - 2
	if cC != 0 {
		U = U + 8
		cw = cC
		cx = cB
		goto a8
	}
	i = cB
c:
	cD = i
bd:
	if 0 <= cD {
		goto e
	}
	goto E
aQ:
	bY = l1
	goto aR
aS:
	bZ = 0
	cD = base.B2i32(l2 == bZ) - base.B2i32(l1 == bZ)
	goto bd
be:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cb = N - c0
	if cb != 0 {
		i = cb
		goto c
	}
	aM = 0
	if N <= aM {
		i = aM
		goto c
	}
	cc = N<<2 - 4
	aN = cc + K
	cd = N + 1
	aO = L + cc
bf:
	ce = *(*int32)(unsafe.Add(a, uint32(aO)))
	cf = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ce == cf {
		goto bg
	}
	if uint32(cf) < uint32(ce) {
		goto bh
	}
	ci = -1
bi:
	i = ci
	goto c
aT:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if cZ&4 == 0 {
		goto be
	}
	goto aU
aV:
	e = l
	goto aW
bg:
	cg = 4
	ch = cd - 1
	if 2 <= ch {
		aN = aN - cg
		cd = ch
		aO = aO - cg
		goto bf
	}
	i = aM
	goto c
bh:
	ci = 1
	goto bi
aZ:
	c1 = *(*int32)(unsafe.Add(a, uint32(L+e<<2)))
	if c1 != 0 {
		goto bj
	}
	P = -1
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	ck = P ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ck
	cl = 1
	aP = ck&cl | P&O
	aQ = e + cl
	goto a0
bj:
	P = 0
	goto bk
a2:
	R = 0
	goto a3
a4:
	S = 0
	goto a5
a6:
	c4 = *(*int32)(unsafe.Add(a, uint32(K+e<<2)))
	if c4 != 0 {
		goto bl
	}
	T = -1
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	cv = T ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cv
	aR = cv | T&t
	aS = e + 1
	goto a7
bl:
	T = 0
	goto bm
a9:
	V = 0
	goto ba
bb:
	W = 0
	goto bc
F:
	cE = -1
	goto G
H:
	cF = -1
	goto I
}
func Fn16736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, o, i, p, j, b, q, g, h, r, k, l, n, e, s, d int32
	var f int32
	_ = q
	a = *(*int32)(unsafe.Add(c, uint32(l1)+132))
	if a&4 != 0 {
		goto e
	}
f:
	if l2 != 0 {
		goto g
	}
	k = 1
	if a&8 == 0 {
		e = k
		goto d
	}
	l = *(*int32)(unsafe.Add(c, uint32(l1)+144))
	if l&32 != 0 {
		e = k
		goto d
	}
	n = int32(uint32(l)>>6) & 2
	if n == 0 {
		goto a
	}
	e = n
d:
	if a&2 == 0 {
		d = e
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if s&192 != 0 {
		d = e
		goto b
	}
a:
	d = 0
b:
	return d
c:
	return f
e:
	o = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+140)))
	if o&4 == 0 {
		goto a
	}
	goto f
g:
	i = a & 2
	if i != 0 {
		goto h
	}
i:
	j = 1
	if a&j == 0 {
		goto j
	}
	if a&16 != 0 {
		f = j
		goto c
	}
	goto a
h:
	p = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if p&4 == 0 {
		goto a
	}
	goto i
j:
	b = 8256
	q = base.B2i32(a&b == b)
	if a&b == b {
		goto k
	}
	g = 4
l:
	if a&b == b {
		f = g
		goto c
	}
	if i != 0 {
		f = g
		goto c
	}
	h = 0
	if a&8 == h {
		d = h
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+144)))
	if r&2 == 0 {
		d = h
		goto b
	}
	f = 5
	goto c
k:
	g = 3
	goto l
}
func Fn16737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, o, i, p, j, b, q, g, h, r, k, l, n, e, s, d int32
	var f int32
	_ = q
	a = *(*int32)(unsafe.Add(c, uint32(l1)+132))
	if a&4 != 0 {
		goto e
	}
f:
	if l2 != 0 {
		goto g
	}
	k = 1
	if a&8 == 0 {
		e = k
		goto d
	}
	l = *(*int32)(unsafe.Add(c, uint32(l1)+144))
	if l&32 != 0 {
		e = k
		goto d
	}
	n = int32(uint32(l)>>6) & 2
	if n == 0 {
		goto a
	}
	e = n
d:
	if a&2 == 0 {
		d = e
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if s&32 != 0 {
		d = e
		goto b
	}
a:
	d = 0
b:
	return d
c:
	return f
e:
	o = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+140)))
	if o&4 == 0 {
		goto a
	}
	goto f
g:
	i = a & 2
	if i != 0 {
		goto h
	}
i:
	j = 1
	if a&j == 0 {
		goto j
	}
	if a&16 != 0 {
		f = j
		goto c
	}
	goto a
h:
	p = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if p&4 == 0 {
		goto a
	}
	goto i
j:
	b = 8256
	q = base.B2i32(a&b == b)
	if a&b == b {
		goto k
	}
	g = 4
l:
	if a&b == b {
		f = g
		goto c
	}
	if i != 0 {
		f = g
		goto c
	}
	h = 0
	if a&8 == h {
		d = h
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+144)))
	if r&2 == 0 {
		d = h
		goto b
	}
	f = 5
	goto c
k:
	g = 3
	goto l
}
func Fn16741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, l, e, n, g, o, d, p, h, q, r, i, s, j, t int32
	var k, b int32
	_ = n
	c = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	f = c & 2
	if l2 != 0 {
		goto c
	}
	d = 0
	if f == d {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if p&134 != 128 {
		b = d
		goto a
	}
	h = Fn16846(m, l1, 83, -1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if h < 0 {
		b = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	i = Fn16883(m, r, h)
	a = m.M
	if i == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = base.B2i32(0 < s)
f:
	if j == 0 {
		b = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+132)))
	if t&4 == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if k&8 == 0 {
		b = d
		goto a
	}
	b = base.B2i32(k&257 == 0)
a:
	return b
c:
	if f == 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+136)))
	if l&4 == 0 {
		return 0
	}
g:
	if c&1 != 0 {
		goto h
	}
	e = 8256
	n = base.B2i32(c&e == e)
	if c&e == e {
		goto i
	}
	g = 4
j:
	if c&e == e {
		b = g
		goto a
	}
	if f != 0 {
		b = g
		goto a
	}
	if c&8 == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+144)))
	if o&7 == 0 {
		goto b
	}
	return 5
h:
	return int32(uint32(c)>>4) & 1
i:
	g = 3
	goto j
b:
	return 0
d:
	return 0
e:
	j = 0
	goto f
}
func Fn16815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, p, q, f, r, g, c, s, h, b, d, t, u, v, w, i int32
	var j, k, x, y, l, z, n, o, A, B, C int32
	if l1 != 0 {
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		b = g
		goto b
	}
	c = Fn16444(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	if c != 0 {
		b = c
		goto b
	}
	h = 0
	i = h
	j = h
	k = 95
i:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8974970, k, 8580608)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 11, 524303, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = i
	o = j
j:
	Fn16966(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto k
	}
c:
	return 0
d:
	e = l0
	goto e
f:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8974970, 89, 8580608)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 11, 786690, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
b:
	d = Fn14168(m, 23564128, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	u = Fn16457(m, b, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto n
	}
o:
	return b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10679
	goto h
l:
	n = 0
	o = b
	goto j
m:
	i = d
	j = b
	k = 105
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto o
k:
	Fn16448(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, h, c, b, i, j, d, k, l, n, o, p, g, q, r int32
	var s int32
	e = 0
	if l0|l1 == e {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	f = Fn16084(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	return 0
c:
	return 0
b:
	b = Fn15839(m, 16, 8987555, 52)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	d = Fn16444(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
j:
	if c == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if l0 == 0 {
		goto l
	}
m:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
l:
	return b
d:
	c = e
	goto b
a:
	return 0
e:
	Fn14046(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10699
	goto g
h:
	Fn15841(m, b, 8987555, 59)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14046(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8987555, 61, 8425147)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 34, 524303, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 16
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto m
}
func Fn17436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, d, e, k, f, h, i, l, r, n, g, o, p, s, t int32
	var u, v, j, w, x, y, z, b int32
	c = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	if l0 == c {
		b = c
		goto b
	}
	e = 1
	if l1 == 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		b = e
		goto b
	}
	f = l1
	h = k
	i = c
	l = c
c:
	r = Fn27948(m, 8773011, h)
	a = m.M
	if r != 0 {
		goto d
	}
	if i != 0 {
		goto e
	}
	n = f
	g = f
f:
	o = f + 20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		f = o
		h = p
		i = n
		l = g
		goto c
	}
	if g == 0 {
		b = e
		goto b
	}
	s = Fn15912(m, g, l0+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = e
		goto b
	}
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8981216, 161, 8529525)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 103, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = j
b:
	m.G0 = d + 16
	return b
e:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8965566, 106, 8611379)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	Fn14961(m, 57, 252, 8908320, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = 0
	goto b
d:
	n = i
	g = l
	goto f
a:
	return 0
}
func Fn17557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, h, i, j, d, k, l, n, e, o, p, q, r, s, f, t int32
	var u, v, w, x, y, z, g, b, A int32
	c = 0
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < c {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = j&-2 | l6
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	if l3 != 0 {
		goto d
	}
e:
	if l1 != 0 {
		goto f
	}
g:
	y = Fn17553(m, l0, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
h:
	b = g
b:
	A = m.G0
	m.G0 = A + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 15-k != l4 {
		goto i
	}
	if l4 != 0 {
		goto j
	}
k:
	p = d | 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	goto e
i:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8980499, 236, 8474198)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 109, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = 0
		goto b
	}
a:
	return 0
j:
	base.MemoryCopy(m, l0+24, l3, l4)
	goto k
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != l2 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		g = c
		goto h
	}
	goto g
l:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8980499, 244, 8474198)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 105, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn17576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, d, e, k, f, h, i, l, r, n, g, o, p, s, t int32
	var u, v, w, j, x, y, z, A, b int32
	c = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	if l0 == c {
		b = c
		goto b
	}
	e = 1
	if l1 == 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		b = e
		goto b
	}
	f = l1
	h = k
	i = c
	l = c
c:
	r = Fn27948(m, 8773817, h)
	a = m.M
	if r != 0 {
		goto d
	}
	if i != 0 {
		goto e
	}
	n = f
	g = f
f:
	o = f + 20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		f = o
		h = p
		i = n
		l = g
		goto c
	}
	if g == 0 {
		b = e
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	t = Fn15914(m, g, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		b = e
		goto b
	}
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8974421, 192, 8530272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 104, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = j
b:
	m.G0 = d + 16
	return b
e:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8963997, 38, 8613451)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	Fn14961(m, 57, 252, 8908320, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = 0
	goto b
d:
	n = i
	g = l
	goto f
a:
	return 0
}
func Fn17587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, d, e, k, f, h, i, l, r, n, g, o, p, s, t int32
	var u, v, w, j, x, y, z, A, b int32
	c = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	if l0 == c {
		b = c
		goto b
	}
	e = 1
	if l1 == 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		b = e
		goto b
	}
	f = l1
	h = k
	i = c
	l = c
c:
	r = Fn27948(m, 8773817, h)
	a = m.M
	if r != 0 {
		goto d
	}
	if i != 0 {
		goto e
	}
	n = f
	g = f
f:
	o = f + 20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		f = o
		h = p
		i = n
		l = g
		goto c
	}
	if g == 0 {
		b = e
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
	t = Fn15914(m, g, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		b = e
		goto b
	}
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8974421, 193, 8530447)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 104, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = j
b:
	m.G0 = d + 16
	return b
e:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8963997, 38, 8613451)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	Fn14961(m, 57, 252, 8908320, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = 0
	goto b
d:
	n = i
	g = l
	goto f
a:
	return 0
}
func Fn17925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, i, c, j, g, k, e, l, n, o, p, q, r, s, t, u int32
	var v, w, f, x, h, y, d int32
	b = 0
	i = m.G0
	c = i - 4096
	m.G0 = c
	if l4 == b {
		d = b
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if j == 0 {
		d = b
		goto b
	}
	if l0 == 0 {
		d = b
		goto b
	}
	if l3 == 0 {
		d = b
		goto b
	}
	if l2 == 0 {
		d = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	k = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if l1 != k {
		d = b
		goto b
	}
	e = Fn15015(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		d = b
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+32))
	switch n - 1454 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
g:
	Fn15844(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
h:
	Fn15016(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = h
b:
	m.G0 = c + 4096
	return d
a:
	return 0
c:
	if f != 0 {
		h = 1
		goto h
	}
	goto g
f:
	u = Fn17926(m, l0, l2, l3, c, e, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15844(m, c, 4096)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = u
	goto c
e:
	r = Fn17926(m, l0, l2, l3, c, e, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15844(m, c, 3072)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = r
	goto c
d:
	o = Fn17926(m, l0, l2, l3, c, e, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15844(m, c, 2048)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = o
	goto c
}
func Fn18578(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, e, f, c, g, u int32
	var v, h, w, i, x, y, z, A, B, C, D, E, F int32
	var d int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15839(m, 28, 8984290, 68)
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
	e = 4
	f = b + e
	c = l0 + e
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	i = 1
g:
	if i != 0 {
		return b
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn17068(m, b+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15843(m, z, A, 8984290, 90)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15843(m, C, D, 8984290, 91)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn15841(m, b, 8984290, 80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
e:
	u = Fn15062(m, g)
	a = m.M
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(c)+4))
		h = v
		goto f
	}
	i = 0
	goto g
}
func Fn18615(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, e, f, c, g, u int32
	var v, h, w, i, x, y, z, A, B, C, D, E, F int32
	var d int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15839(m, 28, 8984046, 71)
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
	e = 4
	f = b + e
	c = l0 + e
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	i = 1
g:
	if i != 0 {
		return b
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn17071(m, b+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15843(m, z, A, 8984046, 113)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15843(m, C, D, 8984046, 114)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn15841(m, b, 8984046, 103)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
e:
	u = Fn15020(m, g)
	a = m.M
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(c)+4))
		h = v
		goto f
	}
	i = 0
	goto g
}
func Fn18649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, f, g, p, q, r, h, s, i, j, t, u, e, v, d int32
	var w, x, y, z, k, A, B, l, C, D, n, b int32
	o = m.G0
	c = o - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		goto c
	}
	g = l0 + 8
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = Fn17074(m, g, f, p, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = 1
	j = int32(uint32(s)>>(uint(i)%32)) & i
f:
	if j == 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8983966, 614, 8529362)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 183, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = e
b:
	m.G0 = c + 16
	return b
c:
	d = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Fn15938(m, w, l0+16, l0+20)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	k = 24
	A = Fn15939(m, z, l1+k, l0+k, l0+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		b = d
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l != 0 {
		goto g
	}
h:
	b = 1
	goto b
a:
	return 0
d:
	b = 0
	goto b
e:
	j = 0
	goto f
g:
	C = Fn15912(m, l, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		b = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n
	goto h
}
func Fn18696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, d, n, e, f, o, b, p, q, r, s, t, g, u, v int32
	var w, h, x, y, z, A, i, j, B, C, c int32
	k = Fn18686(m, l2, base.B2i32(l1 == 8192))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	d = Fn18687(m, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d <= 0 {
		c = d
		goto b
	}
	if l3 != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	B = Fn18688(m, l0, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
b:
	return c
a:
	return 0
d:
	return 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	b = Fn14312(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	if e == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	q = Fn14802(m, e, f, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
c:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8980145, 232, 8531238)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 203, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14316(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
g:
	return 0
h:
	Fn14316(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	x = Fn18686(m, l3, base.B2i32(l1 == 4096))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = h
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn14757(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = j + 1
	if base.B2i32(i < j) == 0 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	goto f
}
func Fn18903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, b, e, i, f, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, g, x, c int32
	h = m.G0
	d = h - 16
	m.G0 = d
	if l1 != 4 {
		g = 0
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if b == e {
		c = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if i != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+148))
	j = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if j != 0 {
		goto f
	}
	if f != 0 {
		goto d
	}
	c = b
b:
	m.G0 = d + 16
	return c
c:
	Fn17675(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
e:
	c = b
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+48))
	q = Fn17653(m, b, f, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8976031, 448, 8937033)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	Fn14961(m, 57, 158, 8408482, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = b
	goto c
f:
	if f != 0 {
		goto h
	}
i:
	l = Fn17678(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		g = b
		goto c
	}
	c = b
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if k&1 == 0 {
		goto d
	}
	goto i
a:
	return 0
g:
	c = b
	goto b
}
func Fn19230(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, b, B, d int32
	c = 0
	if l0 == c {
		d = c
		goto c
	}
	e = Fn15101(m, l0, 9201853)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		b = 23707760
		goto b
	}
	g = Fn15101(m, l0, 9181682)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		b = 23707768
		goto b
	}
	i = Fn15101(m, l0, 9171683)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		b = 23707776
		goto b
	}
	k = Fn15101(m, l0, 9180403)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		b = 23707784
		goto b
	}
	n = Fn15101(m, l0, 9193378)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		b = 23707792
		goto b
	}
	p = Fn15101(m, l0, 9181498)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		b = 23707800
		goto b
	}
	r = Fn15101(m, l0, 9171404)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = 23707808
		goto b
	}
	t = Fn15101(m, l0, 9181673)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		b = 23707816
		goto b
	}
	v = Fn15101(m, l0, 9171674)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		b = 23707824
		goto b
	}
	x = Fn15101(m, l0, 9180394)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		b = 23707832
		goto b
	}
	z = Fn15101(m, l0, 9193369)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		d = c
		goto c
	}
	b = 23707840
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	d = B
c:
	return d
a:
	return 0
}
func Fn19378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, c, k, d, e, i, f, s, t, b, j, l, n, o, p int32
	var q, u, v, w, x, y, g int32
	h = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	if l0 == h {
		goto e
	}
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto b
	}
	d = l1
	e = k
	i = h
	f = h
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s != 97 {
		b = i
		j = f
		goto d
	}
	t = Fn27948(m, 8893004, e+1)
	a = m.M
	if t != 0 {
		goto g
	}
	if f != 0 {
		goto h
	}
	b = d
	j = d
d:
	l = d + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		d = l
		e = n
		i = b
		f = j
		goto f
	}
	if b == 0 {
		goto b
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if p != 0 {
		goto i
	}
	q = o
j:
	u = Fn15929(m, b, q, p)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		g = o
		goto c
	}
b:
	g = 1
c:
	m.G0 = c + 16
	return g
e:
	g = 0
	goto c
h:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8966035, 45, 8613727)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	goto c
g:
	b = i
	j = f
	goto d
i:
	q = l0 + 8
	goto j
a:
	return 0
}
func Fn19428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, c, k, d, e, i, f, s, t, b, j, l, n, o, p int32
	var q, u, v, w, x, y, g int32
	h = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	if l0 == h {
		goto e
	}
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto b
	}
	d = l1
	e = k
	i = h
	f = h
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s != 97 {
		b = i
		j = f
		goto d
	}
	t = Fn27948(m, 8893004, e+1)
	a = m.M
	if t != 0 {
		goto g
	}
	if f != 0 {
		goto h
	}
	b = d
	j = d
d:
	l = d + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		d = l
		e = n
		i = b
		f = j
		goto f
	}
	if b == 0 {
		goto b
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if p != 0 {
		goto i
	}
	q = o
j:
	u = Fn15929(m, b, q, p)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		g = o
		goto c
	}
b:
	g = 1
c:
	m.G0 = c + 16
	return g
e:
	g = 0
	goto c
h:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8966135, 263, 8613785)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	goto c
g:
	b = i
	j = f
	goto d
i:
	q = l0 + 316
	goto j
a:
	return 0
}
func Fn19554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, c, k, d, e, i, f, s, t, b, j, l, n, o, p int32
	var q, u, v, w, x, y, g int32
	h = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	if l0 == h {
		goto e
	}
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto b
	}
	d = l1
	e = k
	i = h
	f = h
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s != 97 {
		b = i
		j = f
		goto d
	}
	t = Fn27948(m, 8893004, e+1)
	a = m.M
	if t != 0 {
		goto g
	}
	if f != 0 {
		goto h
	}
	b = d
	j = d
d:
	l = d + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		d = l
		e = n
		i = b
		f = j
		goto f
	}
	if b == 0 {
		goto b
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if p != 0 {
		goto i
	}
	q = o
j:
	u = Fn15929(m, b, q, p)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		g = o
		goto c
	}
b:
	g = 1
c:
	m.G0 = c + 16
	return g
e:
	g = 0
	goto c
h:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8966186, 129, 8613815)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	goto c
g:
	b = i
	j = f
	goto d
i:
	q = l0 + 324
	goto j
a:
	return 0
}
func Fn19575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, i, u, v, f, w, g, x, j, k, y, z, h, A, l int32
	var B, C, D, E, F, G, H, n, d, o, p, q, e, r, s, I int32
	var J, b int32
	_ = J
	t = m.G0
	c = t - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if i != 0 {
		g = i
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Fn15034(m, u, l0+13, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = f
	if f != 0 {
		g = f
		goto c
	}
	b = 0
b:
	m.G0 = c + 16
	return b
c:
	if g == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = 1
	k = int32(uint32(x)>>(uint(j)%32)) & j
e:
	if k != 0 {
		goto f
	}
	l = 1
	if l1 == 0 {
		b = l
		goto b
	}
	B = Fn27955(m, l1)
	a = m.M
	if uint32(B) <= 49 {
		goto g
	}
h:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8983556, 113, 8823607)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn14961(m, 57, 122, 8559855, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		b = 0
		goto b
	}
a:
	return 0
d:
	k = 0
	goto e
f:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8983556, 104, 8823607)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 183, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = h
	goto b
i:
	n = l0 + 13
	d = 0
j:
	o = n + d
	p = l1 + d
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if q == 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(q)
	e = d + 1
	if 49 != e {
		d = e
		goto j
	}
	r = n + e
	s = l1 + e
l:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(I)
	J = Fn27955(m, s)
	a = m.M
	b = l
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	D = Fn15101(m, C, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	goto h
k:
	r = o
	s = p
	goto l
}
func Fn19614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 8
	f = int32(uint32(e) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(h)
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = int32(uint32(j) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(uint32(p) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(s)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = int32(uint32(u) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(x)
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = int32(uint32(z) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(l1)+19)) = uint8(B)
	return
}
func Fn19652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, i, j, d, e, k, l, n, f, o, p, q, g, r, s, t int32
	var u, v, w, x, y, z, c, h, A int32
	b = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < b {
		goto d
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	k = e&253 | l6<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(k)
	if l3 != 0 {
		goto e
	}
	if e&4 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+32, l0, f)
b:
	if l1 != 0 {
		goto f
	}
g:
	y = Fn17540(m, l0, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
c:
	h = c
h:
	A = m.G0
	m.G0 = A + 32
	return h
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = Fn17550(m, l0, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	c = b
	goto c
a:
	return 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o != l2 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		c = b
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	x = w | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(x)
	goto g
i:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8977407, 94, 8473950)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 105, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	goto h
}
func Fn19786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, d, e, k, f, h, i, l, r, n, g, o, p, s, t int32
	var u, v, j, w, x, y, z, b int32
	c = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	if l0 == c {
		b = c
		goto b
	}
	e = 1
	if l1 == 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		b = e
		goto b
	}
	f = l1
	h = k
	i = c
	l = c
c:
	r = Fn27948(m, 8808771, h)
	a = m.M
	if r != 0 {
		goto d
	}
	if i != 0 {
		goto e
	}
	n = f
	g = f
f:
	o = f + 20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		f = o
		h = p
		i = n
		l = g
		goto c
	}
	if g == 0 {
		b = e
		goto b
	}
	s = Fn15912(m, g, l0+28)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = e
		goto b
	}
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8974469, 46, 8530071)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 103, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = j
b:
	m.G0 = d + 16
	return b
e:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8964047, 38, 8612576)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	Fn14961(m, 57, 252, 8908320, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = 0
	goto b
d:
	n = i
	g = l
	goto f
a:
	return 0
}
func Fn19799(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, e, f, d, g, u int32
	var v, h, w, i, x, y, z, A, B, C, D int32
	var E, c int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15839(m, 40, 8988793, 110)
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = Fn17078(m, l, n, b+20, b+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = Fn17078(m, q, r, b+12, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	i = 1
g:
	if i != 0 {
		E = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
		return b
	}
b:
	Fn17071(m, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15841(m, y, 8988793, 120)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15843(m, A, B, 8988793, 121)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn15841(m, b, 8988793, 131)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
e:
	u = Fn15020(m, g)
	a = m.M
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(d)+4))
		h = v
		goto f
	}
	i = 0
	goto g
}
func Fn19878(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_, _ = p, r
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto e
	}
	if l1 != 0 {
		goto f
	}
a:
	v = m.G0
	m.G0 = v + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l0 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(d) <= uint32(l1) {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(e) <= uint32(l1) {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(g) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	goto a
c:
	k = *(*int32)(unsafe.Add(a, _consts[99]))
	if k != 0 {
		goto h
	}
i:
	t = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[t].(func(*base.Module, int32))(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if i == 0 {
		goto c
	}
	Fn19856(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	goto a
b:
	return
h:
	l = *(*int32)(unsafe.Add(a, _consts[100]))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = 25702016
	q = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = q - n
	r = 25702052
	s = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = s - 1
	goto i
}
func Fn19930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, c, d, e, j, k, f, l, n, o, g, p, q, r, h int32
	var s, t int32
	_ = s
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	if l1 == 3082 {
		goto c
	}
	if l1&251 != 10 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if d != 0 {
		goto e
	}
	f = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
c:
	if l2 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if o == 0 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	q = Fn19933(m, l0, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if h == 0 {
		goto b
	}
	s = Fn19921(m, h, q, -1, 1, 14031)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	e = 0
	j = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, c, e, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		f = j
		goto f
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	if l1 == 0 {
		goto i
	}
j:
	Fn19925(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = -1
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if l == 0 {
		goto k
	}
	goto j
h:
	g = Fn19932(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = g
	if g == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn19983(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, l, f, g, n, o, h, p, q, r, s, i, t, d, e int32
	var u, v, j, w, x, y, z, k int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if b&18 != 0 {
		goto e
	}
	j = 514
	if b&j != j {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if w != 1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return x
b:
	return k
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&1024 == 0 {
		d = b
		e = c
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l + c
	if f <= 0 {
		goto f
	}
	g = f
g:
	n = Fn19918(m, l0, g, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if n != 0 {
		k = 0
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = r + s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	d = t & -1537
	e = i
c:
	u = d | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(u)
	if e == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return v
f:
	if b&16 == 0 {
		d = b
		e = c
		goto c
	}
	g = 1
	goto g
d:
	return 0
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, p+q, int32(0), h)
	goto i
j:
	return 0
a:
	if b&1 != 0 {
		goto k
	}
	y = Fn19870(m, l0, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	k = y
	goto b
k:
	return 0
}
func Fn20021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, g, h, p, b, d, q, r, i, s, t, u, c, j int32
	var k, l, v, w, x, n int32
	e = 23766712
	if l0 == 0 {
		b = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if f == 0 {
		goto c
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(o) <= uint32(l1) {
		goto c
	}
	b = f + l1*40
b:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if d&2 == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if q != 1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = r
a:
	if l0 != 0 {
		goto g
	}
h:
	return c
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 25
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = h
	Fn19925(m, g, h)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = e
		goto b
	}
e:
	return 0
d:
	if d&16 != 0 {
		goto i
	}
	if d&1 != 0 {
		c = 0
		goto a
	}
	t = Fn19987(m, b, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	c = t
	goto a
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d&1024 == 0 {
		c = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	c = s + i
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 0 {
		goto j
	}
f:
	w = Fn19916(m, j, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	n = w
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	goto h
j:
	l = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if v == l {
		n = l
		goto k
	}
	goto f
	goto f
}
func Fn20035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, j, k, l, n, o, p, q, g, h, e, c, d, i, r int32
	var s int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	if int32(uint32(b)>>2)&3 == l1 {
		goto c
	}
	f = 1
	if 2 < uint32(l1) {
		c = f
		d = b
		goto a
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+150)))
	if 0 <= j {
		c = f
		d = b
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	if k != 1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l < 10 {
		goto b
	}
	if base.B2i32(b&256 == 0)&base.B2i32(l1 == 2) != 0 {
		goto b
	}
	h = 0
	e = b&-13 | l1<<2
e:
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(e)
	c = h
	d = e
a:
	i = int32(uint32(d)>>2) & 3
	if i != 0 {
		goto f
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+146)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(s)
	return c
c:
	c = 0
	d = b
	goto a
d:
	c = 5
	d = b
	goto a
b:
	n = b&65523 | l1<<2
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(n)
	o = Fn19924(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	if l1 == 2 {
		goto h
	}
	g = 0
i:
	h = o
	e = q&-257 | g
	goto e
g:
	return 0
h:
	g = 256
	goto i
f:
	r = i<<2 ^ 12
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(r)
	return c
}
func Fn20082(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var f, q, r, s, t, g, h, i, j, u, d, b, v, w, x, y int32
	var k, z, l, A, n, o, e, B, p, c int32
	f = *(*int32)(unsafe.Add(a, _consts[104]))
	if f != 0 {
		goto d
	}
e:
	s = Fn19861(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto c
	}
	g = base.I32_wrap_i64(l1)
	h = 0
	if h < g {
		goto f
	}
	i = h
g:
	j = Fn19865(m, l0, base.I64_extend_i32_u(i))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if j != 0 {
		c = j
		goto a
	}
c:
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if v != 0 {
		c = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if w != 0 {
		c = d
		goto a
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < y {
		goto h
	}
i:
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(k)
	z = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = z + 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if l == k {
		c = d
		goto a
	}
	Fn19917(m, l, 8397341, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 7
	o = *(*int32)(unsafe.Add(a, uint32(n)+168))
	if o == 0 {
		c = d
		goto a
	}
	e = o
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7
	B = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = B + 1
	p = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if p != 0 {
		e = p
		goto j
	}
	c = d
a:
	return c
d:
	q = m.T0[f].(func(*base.Module, int32) int32)(m, 700)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto c
	}
	goto e
b:
	return 0
f:
	i = g
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto i
}
func Fn20132(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var r, b, d, s, t, e, u, c, f, g, h, i, j, v, w, x int32
	var k, l, y, n int32
	var o, p, z, q int64
	r = m.G0
	b = r - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < d {
		goto b
	}
	q = l1
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
d:
	t = *(*int32)(unsafe.Add(a, _consts[105]))
	e = m.T0[t].(func(*base.Module, int32, int64) int32)(m, s, q)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	if 0 <= e {
		goto e
	}
	if c == 27 {
		goto d
	}
e:
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = *(*int32)(unsafe.Add(a, _consts[106]))
	if g == 0 {
		goto g
	}
	i = g
h:
	if uint32(c) <= 76 {
		goto i
	}
	j = 0
j:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[107]))))
	w = *(*int32)(unsafe.Add(a, uint32(i)+20))
	x = Fn27816(m, v+24457136, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = x
	if f != 0 {
		goto k
	}
	k = 9355702
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8793154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 44176
	l = 1546
	Fn19851(m, l, 8578844, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = l
m:
	m.G0 = b + 32
	return n
b:
	o = base.I64_extend_i32_u(d)
	p = l1 + o - 1
	z = base.I64_rem_s(p, o)
	q = p - z
	goto c
a:
	return 0
f:
	n = 0
	goto m
g:
	h = 25709480
	*(*int32)(unsafe.Add(a, _consts[106])) = h
	i = h
	goto h
i:
	j = c
	goto j
k:
	k = f
	goto l
}
func Fn20363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, d, e, b, f, q, g, h, r, c, i, s, j, k, l, t int32
	var u, v, n, w, x, o, y int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(p)+21)))
	if l2 < d {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+(l2-d)<<2)+16))
	o = -1
	Fn19995(m, l1, x, o, 1, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
e:
	e = 23766712
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		c = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if f == 0 {
		goto c
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+144)))
	if uint32(q) <= uint32(l2) {
		goto c
	}
	c = f + l2*40
b:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if i&8192 != 0 {
		goto f
	}
g:
	if b != 0 {
		goto h
	}
i:
	Fn20006(m, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = 25
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = h
	Fn19925(m, g, h)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = e
		goto b
	}
a:
	return 0
f:
	s = i&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(s)
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if k == 0 {
		goto j
	}
d:
	u = Fn19916(m, j, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = u
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	goto i
j:
	l = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if t == l {
		n = l
		goto k
	}
	goto d
	goto d
}
func Fn20483(m *base.Module, l0 int32) {
	a := m.M
	var h, d, f, i, j, k, l, n, g, o, b, e, p, q, r, s int32
	var c, t, u, v, w, x, y int32
	_ = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto e
	}
	b = f
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p <= e {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = s + e*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = 4
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t | 1
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = y | 1
b:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+80)))
	if k&8 != 0 {
		goto c
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	n = l | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(n)
c:
	g = Fn20048(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if g == 0 {
		goto b
	}
	b = g
	goto f
d:
	return
g:
	q = Fn20060(m, b, 4, 0, d, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn20519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, d, g, k, l, n, o, h, e, p, q, r, s, t int32
	var u, v, i, f, w, x, y, z int32
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+5)))
	if j&320 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if b == 0 {
		goto a
	}
	c = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k != 169 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t <= c {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = *(*int32)(unsafe.Add(a, uint32(u+c*24)))
	if v != l1 {
		goto a
	}
	i = 0
	f = Fn20498(m, g, l1, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	x = Fn20515(m, d, 14106, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(z+c*24))) = f
a:
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l <= c {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = *(*int32)(unsafe.Add(a, uint32(n+c*20)+4))
	if o != l1 {
		goto a
	}
	h = 0
	e = Fn20498(m, g, l1, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	q = Fn20515(m, d, 14106, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(s+c*20)+4)) = e
	return 0
b:
	return 0
}
func Fn20584(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, h, e, i, j, k, b, l, f, n, o, p, q, c, r, s int32
	var t, u, v, w int32
	var g int64
	_, _, _ = i, o, v
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if h <= d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = k + d*20
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1)) = g
	l = 85
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(b)+9)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if n <= f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = q + f*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 86
f:
	Fn20606(m, l0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if t == 0 {
		goto g
	}
b:
	return
c:
	e = 0
	i = Fn20060(m, l0, 85, e, e, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto d
	}
a:
	return
e:
	o = Fn20060(m, l0, 86, l1, 1, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	v = Fn19996(m, u, l2, -1, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, g, k, l, n, c, d, o, p, q, r, h, s, e, t int32
	var i, u, v, w, f int32
	_ = u
	if l1 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j <= b {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = b + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = n + b*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = 118
	d = b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if p == 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t <= e {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = w + e*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967382
	goto c
d:
	g = 0
	k = Fn20060(m, l0, 118, g, 1, g)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = k
		goto e
	}
a:
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if d < 0 {
		goto i
	}
	h = d
j:
	Fn20051(m, l0, q+h*20, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = r - 1
	goto j
h:
	i = 1
	u = Fn20060(m, l0, 86, i, i, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
}
func Fn20611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, f, k, c, d, t, l, u, v, g, h, i, n, w, x, o int32
	var p, e, q, r, y, z, A, b, s int32
	_ = y
	j = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if j < k {
		goto c
	}
d:
	return
c:
	c = j
	d = k
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = t + c<<4
	u = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if u == 0 {
		b = d
		goto a
	}
	if l1 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	g = v
	h = l1
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i == n {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[108]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[108]))))
	if w != x {
		b = d
		goto a
	}
h:
	o = 1
	g = g + o
	h = h + o
	goto f
a:
	s = c + 1
	if s < b {
		c = s
		d = b
		goto e
	}
	goto d
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if p != 0 {
		goto i
	}
	e = l0
j:
	q = *(*int32)(unsafe.Add(a, uint32(e)+92))
	r = int32(1) << (uint(c) % 32)
	if q&r != 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = int32(int64(q) | int64(r))
	if c != 1 {
		b = d
		goto a
	}
	y = Fn19935(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b = A
	goto a
g:
	if i != 0 {
		goto h
	}
	goto b
i:
	e = p
	goto j
k:
	return
}
func Fn20753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, I, h, J, v, l, w, n, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, x, ab, o, ac, ad, e, y int32
	var c, ae, i, af, z, p, A, q, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, B, aw, r, ax, ay, f, az, aA int32
	var aB, aC, d, aD, j, aE, C, s, D, t, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, E, aV, u, aW, aX, g int32
	var F, G, k int32
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = H
b:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = I
w:
	switch h - 139 {
	case 0:
		goto x
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto e
	case 29:
		goto y
	case 31:
		goto z
	case 33:
		goto A
	case 38:
		goto i
	case 39:
		goto B
	default:
	}
	if h == 36 {
		goto C
	}
e:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if Z&1056 != 0 {
		goto D
	}
	if h == 176 {
		goto E
	}
F:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	o = ab
j:
	e = base.I32_extend8_s(o)
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y != 0 {
		goto G
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if az&16 != 0 {
		goto H
	}
	if e != 0 {
		k = e
		goto f
	}
	return 1
C:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = Fn20414(m, ac, 0)
	a = m.M
	e = base.I32_extend8_s(ad)
	goto k
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X+8)))
	b = Y
	goto b
A:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if W != 88 {
		goto e
	}
	goto i
B:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	U = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<4+8)))
	b = V
	goto b
x:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P+8)))
	b = Q
	goto b
l:
	w = 68
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if n < 0 {
		o = w
		goto j
	}
	K = int32(*(*int16)(unsafe.Add(a, uint32(l)+34)))
	if K <= n {
		o = w
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+n*12)+5)))
	e = base.I32_extend8_s(N)
	goto k
z:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v == 0 {
		goto e
	}
	l = v
	goto l
y:
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = J
	goto l
D:
	aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = aa
	goto b
E:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if x != 176 {
		h = x
		goto w
	}
	goto F
a:
	return base.B2i32(66 < l1)
f:
	if k < 66 {
		goto I
	}
	if k != 66 {
		goto a
	}
	return base.B2i32(l1 == 66)
m:
	if f < 65 {
		goto J
	}
	G = f
K:
	k = G | 64
	goto f
G:
	c = y
c:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = ae
L:
	switch i - 139 {
	case 0:
		goto M
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto g
	case 29:
		goto N
	case 31:
		goto O
	case 33:
		goto P
	case 38:
		goto n
	case 39:
		goto Q
	default:
	}
	if i == 36 {
		goto R
	}
g:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	if au&1056 != 0 {
		goto S
	}
	if i == 176 {
		goto T
	}
U:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	r = aw
o:
	f = base.I32_extend8_s(r)
p:
	if e < 65 {
		goto m
	}
	if f < 65 {
		goto m
	}
	if 66 < uint32(e) {
		goto a
	}
	if 66 < uint32(f) {
		goto a
	}
	return 1
R:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = Fn20414(m, ax, 0)
	a = m.M
	f = base.I32_extend8_s(ay)
	goto p
n:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as+8)))
	c = at
	goto c
P:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ar != 88 {
		goto g
	}
	goto n
Q:
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<4+8)))
	c = aq
	goto c
M:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	al = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	c = al
	goto c
q:
	A = 68
	q = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if q < 0 {
		r = A
		goto o
	}
	ag = int32(*(*int16)(unsafe.Add(a, uint32(p)+34)))
	if ag <= q {
		r = A
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+q*12)+5)))
	f = base.I32_extend8_s(ai)
	goto p
O:
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if z == 0 {
		goto g
	}
	p = z
	goto q
N:
	af = *(*int32)(unsafe.Add(a, uint32(c)+44))
	p = af
	goto q
S:
	av = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c = av
	goto c
T:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if B != 176 {
		i = B
		goto L
	}
	goto U
H:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	d = aC
d:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	j = aD
V:
	switch j - 139 {
	case 0:
		goto W
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto h
	case 29:
		goto X
	case 31:
		goto Y
	case 33:
		goto Z
	case 38:
		goto r
	case 39:
		goto aa
	default:
	}
	if j == 36 {
		goto ab
	}
h:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+5)))
	if aT&1056 != 0 {
		goto ac
	}
	if j == 176 {
		goto ad
	}
ae:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	u = aV
s:
	g = base.I32_extend8_s(u)
t:
	if e < 65 {
		goto u
	}
	if g < 65 {
		goto u
	}
	if 66 < uint32(e) {
		goto a
	}
	if 66 < uint32(g) {
		goto a
	}
	return 1
ab:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = Fn20414(m, aW, 0)
	a = m.M
	g = base.I32_extend8_s(aX)
	goto t
r:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	d = aS
	goto d
Z:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aQ != 88 {
		goto h
	}
	goto r
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	aP = *(*int32)(unsafe.Add(a, uint32(aN+aO<<4+8)))
	d = aP
	goto d
W:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	d = aK
	goto d
v:
	D = 68
	t = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if t < 0 {
		u = D
		goto s
	}
	aF = int32(*(*int16)(unsafe.Add(a, uint32(s)+34)))
	if aF <= t {
		u = D
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+t*12)+5)))
	g = base.I32_extend8_s(aH)
	goto t
Y:
	C = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if C == 0 {
		goto h
	}
	s = C
	goto v
X:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+44))
	s = aE
	goto v
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(d+12)))
	d = aU
	goto d
ad:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if E != 176 {
		j = E
		goto V
	}
	goto ae
u:
	if g < 65 {
		goto af
	}
	F = g
ag:
	k = F | 64
	goto f
af:
	F = e
	goto ag
J:
	G = e
	goto K
I:
	return 1
}
func Fn20787(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	_, _ = q, s
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(e) <= uint32(l0) {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(f) <= uint32(l0) {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l0) < uint32(h) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l0
a:
	w = m.G0
	m.G0 = w + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[99]))
	if l != 0 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if j == 0 {
		goto c
	}
	Fn19856(m, b, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l0
	goto a
b:
	return
g:
	n = *(*int32)(unsafe.Add(a, _consts[100]))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = 25702016
	r = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = r - o
	s = 25702052
	t = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = t - 1
	goto h
}
func Fn20915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, o, p, q, r, d, s int32
	var t, u, v, c, w, x, y int32
	_ = t
	e = m.G0
	b = e - 128
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	if f != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if i&16 != 0 {
		goto e
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	t = Fn20401(m, l1, d, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn20402(m, b, l1, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = 74
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(w)
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	y = x | 2048
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(y)
b:
	m.G0 = b + 128
	return
d:
	Fn19997(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
a:
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+38)))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn19995(m, l0, l, n, 0, 14031)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto b
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn19995(m, l0, p, q, 0, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, e, l, n, d, b, o, f, g, h, c int32
	var i, p, q int64
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 2 < j {
		c = 1
		goto a
	}
	k = Fn27955(m, l1)
	a = m.M
	e = 7
	l = Fn19861(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		c = e
		goto a
	}
	d = k + 1
	i = base.I64_extend_i32_u(d) + 48
	b = Fn19863(m, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if b == 0 {
		c = e
		goto a
	}
	f = base.I32_wrap_i64(i)
	if f != 0 {
		goto c
	}
d:
	g = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if d != 0 {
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
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14150
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14151
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14152
	c = 0
a:
	return c
b:
	return 0
c:
	base.MemoryFill(m, b, int32(0), f)
	goto d
e:
	base.MemoryCopy(m, g, l1, d)
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	goto h
}
func Fn21382(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, e, f, c, k, l, n, g, o, p, q, h, r int32
	var s, t, i, d int64
	j = m.G0
	b = j - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e + l1<<4
	c = l0 + 1056
	Fn22133(m, c)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f+232))) = s
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f+224))) = t
	i = *(*int64)(unsafe.Add(a, uint32(l0)+952))
	if i <= 0 {
		goto b
	}
	d = i
c:
	*(*int64)(unsafe.Add(a, uint32(e)+256)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto d
	}
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if n&8 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if g != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[109]))
	if q <= 0 {
		goto a
	}
g:
	if l1 != 0 {
		goto h
	}
	h = 9355702
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn21455(m, l0, 8653831, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto j
	}
a:
	m.G0 = b + 16
	return
b:
	d = 2000
	goto c
d:
	Fn21655(m, l0, 11, d, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto e
	}
j:
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if o <= 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[109]))
	if 0 < p {
		goto g
	}
	goto a
h:
	h = 8400356
	goto i
}
func Fn21576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, h, b, i, j, d, f, k, l int32
	var c int64
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i & -5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0
	if l1 != 0 {
		goto d
	}
e:
	return 0
a:
	return 43
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.T0[e].(func(*base.Module, int32))(m, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
f:
	return 0
d:
	if l2 == -1 {
		goto g
	}
	d = l2
h:
	f = Fn22113(m, l1, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 14666
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 14667
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 14668
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = base.I64_extend_i32_u(d)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l | 4
	goto e
g:
	j = Fn27955(m, l1)
	a = m.M
	d = j
	goto h
i:
	return 27
}
func Fn21789(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var q, x, ag, y, z, r, f, g, A, B, C, d, h, D, E, F int32
	var ah, G, H, ai, i, I, j, J, k, aj, K, ak, L, al, N, am int32
	var s, O, P, t, u, Q, an, R, S, ao, c, l, T, ap, U, n int32
	var V, aq, W, o, ar, b, v, e, X, as, p, at, Y, Z int32
	var aa, ab, ac, ad, w, ae, af int64
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	q = l0
	x = l1
i:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if ag == -1 {
		goto j
	}
	aa = 2147483647
	if uint64(aa) <= uint64(l2) {
		goto k
	}
	ab = l2
l:
	if 0 < l2 {
		goto m
	}
	ac = l2 >> 63
n:
	z = base.I32_wrap_i64(ac)
	r = 0
	if l1 == r {
		goto c
	}
	f = l0
	g = 1
o:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= A {
		goto p
	}
	if uint32(g) < uint32(l1) {
		goto d
	}
c:
	ao = Fn12024(m, l0, l1, z)
	a = m.M
	c = ao
e:
	if c <= 0 {
		goto q
	}
	l = l0
	T = l1
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if ap == -1 {
		goto f
	}
	U = l + 6
	n = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if n&12288 == 0 {
		goto f
	}
	if n&4096 != 0 {
		goto s
	}
	V = int32(uint32(n)>>13) & 1
t:
	aq = n | V
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(aq)
f:
	W = T - 1
	if W != 0 {
		l = l + 8
		T = W
		goto r
	}
	return c
q:
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	if at != 27 {
		goto u
	}
	Y = 0
v:
	if c == -1 {
		goto w
	}
	Z = c
x:
	return Z
a:
	o = 0
	ar = m.G0
	b = ar - 16
	m.G0 = b
	if l2 == 0 {
		p = o
		goto b
	}
	if l2 < 0 {
		goto y
	}
	if b == 0 {
		v = o
		goto g
	}
	if l2 < 0 {
		v = o
		goto g
	}
	if l2 != 0 {
		goto z
	}
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(b))) = af
A:
	v = b
g:
	e = 0
	X = Fn12025(m, e, e, e, e, v)
	a = m.M
	if X == e {
		p = o
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	p = 0 - (base.B2i32(X != -1) | base.B2i32(as != 27))
b:
	m.G0 = b + 16
	return p
j:
	y = x - 1
	if y != 0 {
		q = q + 8
		x = y
		goto i
	}
	goto a
k:
	ab = aa
	goto l
m:
	ac = ab
	goto n
d:
	f = f + 8
	g = g + 1
	goto o
h:
	if B == C {
		goto c
	}
	d = Fn27977(m, l1<<3)
	a = m.M
	if d != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 48
	c = -1
	goto e
p:
	B = Fn12031(m, A)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(l1) <= uint32(g) {
		goto h
	}
	if B != C {
		goto h
	}
	goto d
B:
	h = 0
	D = l1
C:
	E = h + d
	ad = *(*int64)(unsafe.Add(a, uint32(l0+h)))
	*(*int64)(unsafe.Add(a, uint32(E))) = ad
	F = base.I32_wrap_i64(ad)
	if 0 <= F {
		goto D
	}
E:
	G = D - 1
	if G != 0 {
		h = h + 8
		D = G
		goto C
	}
	H = l1 & 3
	ai = Fn12024(m, d, l1, z)
	a = m.M
	if 4 <= uint32(l1) {
		goto F
	}
	O = r
G:
	P = O<<3 | 6
	t = d + P
	u = l0 + P
	Q = H
H:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(an)
	R = 8
	S = Q - 1
	if S != 0 {
		t = t + R
		u = u + R
		Q = S
		goto H
	}
I:
	Fn27978(m, d)
	a = m.M
	c = ai
	goto e
D:
	ah = Fn12031(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	goto E
F:
	i = 0
	I = r
J:
	j = l0 + i
	J = 6
	k = i + d
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(k+J))))
	*(*uint16)(unsafe.Add(a, uint32(j+J))) = uint16(aj)
	K = 14
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(k+K))))
	*(*uint16)(unsafe.Add(a, uint32(j+K))) = uint16(ak)
	L = 22
	al = int32(*(*uint16)(unsafe.Add(a, uint32(k+L))))
	*(*uint16)(unsafe.Add(a, uint32(j+L))) = uint16(al)
	N = 30
	am = int32(*(*uint16)(unsafe.Add(a, uint32(k+N))))
	*(*uint16)(unsafe.Add(a, uint32(j+N))) = uint16(am)
	s = I + 4
	if l1&-4 != s {
		i = i + 32
		I = s
		goto J
	}
	if H == 0 {
		goto I
	}
	O = s
	goto G
s:
	V = 3
	goto t
y:
	*(*int32)(unsafe.Add(a, _consts[5])) = 28
	p = -1
	goto b
z:
	w = 1000
	ae = base.I64_div_u_s(l2, w)
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = (l2 - ae*w) * w
	goto A
u:
	Y = c
	goto v
w:
	Z = Y
	goto x
}
func Fn21836(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, d, c, o, p, q, r, s, t, e int32
	var u, v, w, x, y, f, z, g int32
	var A int64
	h = *(*int32)(unsafe.Add(a, _consts[110]))
	b = m.T0[h].(func(*base.Module, int32, int32) int32)(m, 1, 16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 23805756
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	n = l & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(n)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = b
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	A = m.T0[v].(func(*base.Module, int32, int32) int64)(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if x&64 == 0 {
		goto g
	}
c:
	f = Fn21833(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto h
	}
b:
	g = 0
h:
	return g
a:
	return 0
d:
	j = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[j].(func(*base.Module, int32))(m, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 27
e:
	c = d
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[s].(func(*base.Module, int32))(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if e != 0 {
		c = e
		goto i
	}
	goto f
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if y&32 == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn21868(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, e, b, p, q, f, r, s, c, t, j, g, k, h, l, u int32
	var v, d, n, w, x, y, z, A, o int32
	i = 0
	if l0 == i {
		goto b
	}
	e = l0
	b = i
c:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, _consts[112]))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[113]))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[u].(func(*base.Module, int32))(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	if b == 0 {
		goto f
	}
	d = b
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[x].(func(*base.Module, int32))(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	z = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[z].(func(*base.Module, int32))(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto g
	}
	o = 0
h:
	return o
b:
	return 0
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	if b == j {
		goto i
	}
	g = b
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if k != 0 {
		g = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	h = b
k:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l != 0 {
		e = l
		b = h
		goto c
	}
	o = h
	goto h
i:
	h = c
	goto k
f:
	return 0
}
func Fn21926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, c, n, h, e, s, f, i, t, o, u, g, j, v, p int32
	var q, k, r, d int32
	b = 0
	if l1 == b {
		d = b
		goto a
	}
	if l2 == 0 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == c {
		d = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(n) < uint32(c) {
		goto d
	}
	h = c
e:
	e = h + 1
	if uint32(e) < uint32(c) {
		goto f
	}
b:
	if e == 0 {
		d = b
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = u
	j = 0
g:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v == 0 {
		q = g
		k = j
		goto c
	}
	p = j + 1
	if e != p {
		g = g + 4
		j = p
		goto g
	}
	return 0
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + r
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	d = r
	goto a
d:
	h = n
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = s + h<<2 + 4
	i = e
h:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t == 0 {
		q = f
		k = i
		goto c
	}
	o = i + 1
	if c != o {
		f = f + 4
		i = o
		goto h
	}
	goto b
	goto b
}
func Fn21936(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, b, c, o, p, q, P, r, s, t, Q, R, e, u, v, S int32
	var f, g, w, T, x, h, y, U, V, W, X, Y, Z, aa, d, z int32
	var A, B, ab, C, D, E, ac, ad, i, F, G, ae, j, k, H, af int32
	var I, l, J, ag, ah, n, ai, aj, K int32
	var L, N int64
	O = m.G0
	b = O - 16
	m.G0 = b
	L = *(*int64)(unsafe.Add(a, uint32(l0)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = L
	if L == 0 {
		goto d
	}
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if U&4 != 0 {
		goto f
	}
g:
	N = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if N != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, _consts[112]))
	d = l0 + 780
	z = 40
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[114]))))
	D = C & z
	E = *(*int32)(unsafe.Add(a, uint32(B+D<<2)))
	if E == A {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = D
	F = E
	G = A
j:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i+ac))))
	if ae == z {
		l = F
		goto a
	}
	j = 0
	k = (i + 1) & C
	H = *(*int32)(unsafe.Add(a, uint32(B+k<<2)))
	if H == j {
		l = j
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k+ad))))
	I = G + 1
	if uint32(I&255) <= uint32(af) {
		i = k
		F = H
		G = I
		goto j
	}
	l = j
a:
	J = l
k:
	ag = m.T0[aa].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	n = ag
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+1876)) = n
	if n == 0 {
		K = 27
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = ai | 1536
n:
	K = 0
m:
	m.G0 = b + 16
	return K
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = aj & -513
	goto n
d:
	c = l0 + 780
	o = 40
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[114]))))
	s = r & o
	t = *(*int32)(unsafe.Add(a, uint32(q+s<<2)))
	if t == p {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = s
	u = t
	v = p
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e+Q))))
	if S == o {
		h = u
		goto c
	}
	f = 0
	g = (e + 1) & r
	w = *(*int32)(unsafe.Add(a, uint32(q+g<<2)))
	if w == f {
		h = f
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g+R))))
	x = v + 1
	if uint32(x&255) <= uint32(T) {
		e = g
		u = w
		v = x
		goto q
	}
	h = f
c:
	y = h
r:
	if y == 0 {
		goto o
	}
	goto e
p:
	y = 0
	goto r
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
	W = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[W].(func(*base.Module, int32))(m, V)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto g
	}
b:
	return 0
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	Y = Fn21620(m, 9225485, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	n = Y
	goto l
i:
	J = 0
	goto k
}
func Fn21954(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, i, j, c, d, b int32
	_ = g
	e = *(*int32)(unsafe.Add(a, _consts[115]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, 25702560, 80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 25702560
	*(*int32)(unsafe.Add(a, _consts[117])) = 9037465
	*(*int32)(unsafe.Add(a, _consts[118])) = 8961790
	*(*int32)(unsafe.Add(a, _consts[119])) = 9195003
	i = *(*int32)(unsafe.Add(a, _consts[115]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j&16 != 0 {
		*(*int32)(unsafe.Add(a, _consts[120])) = 8390058
		c = 3
		d = 1361576460
	} else {
		c = 2
		d = 1359479308
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = d
	b = c << 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = 8508316
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 8849854
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 9078541
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = 8389868
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 8829893
	return 25518972
}
func Fn22070(m *base.Module) int32 {
	a := m.M
	var w, x, g, y, z, b, A, c, l, h, d, n, i, j, o, B int32
	var C, D, p, q, r, s, E, k, t, u, F, G, e, H, I, J int32
	var v, K, L, f, N int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto g
	}
	g = 1
	y = *(*int32)(unsafe.Add(a, _consts[115]))
	if y != 23808756 {
		f = g
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[125]))
	if z == 0 {
		f = g
		goto a
	}
	b = Fn21677(m, 9119441)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[125]))
	if b == 0 {
		e = c
		goto c
	}
	if c == 0 {
		e = c
		goto c
	}
	l = c
	h = 25519140
h:
	d = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if n != 0 {
		goto i
	}
	s = d
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	k = base.B2i32(E == 0)
e:
	if k == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	e = F
c:
	*(*int32)(unsafe.Add(a, _consts[115])) = e
	H = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[H].(func(*base.Module, int32))(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[115]))
	v = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if v == 0 {
		f = g
		goto a
	}
	K = m.T0[v].(func(*base.Module) int32)(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
a:
	N = m.G0
	m.G0 = N + 32
	return f
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
f:
	G = *(*int32)(unsafe.Add(a, _consts[125]))
	e = G
	goto c
d:
	k = base.B2i32(b|d == 0)
	goto e
i:
	i = b + 1
	j = d
	o = n
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[126]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[126]))))
	if B != D {
		goto m
	}
	p = 1
	q = j + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r != 0 {
		i = i + p
		j = q
		o = r
		goto l
	}
	s = q
	goto j
m:
	k = 0
	goto e
k:
	t = h + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		l = u
		h = t
		goto h
	}
	goto f
	goto f
}
func Fn22077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, w, k, x, y, b, z, c, l, f, d, n, g, h, o, A int32
	var B, C, p, q, r, s, D, i, t, u, E, F, e, G, H, I int32
	var J, K, L, j, N int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto g
	}
	k = 2
	x = *(*int32)(unsafe.Add(a, _consts[115]))
	if x != 23808756 {
		j = k
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[125]))
	if y == 0 {
		j = k
		goto c
	}
	b = Fn21677(m, 9119441)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[125]))
	if b == 0 {
		e = c
		goto b
	}
	if c == 0 {
		e = c
		goto b
	}
	l = c
	f = 25519140
h:
	d = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if n != 0 {
		goto i
	}
	s = d
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	i = base.B2i32(D == 0)
e:
	if i == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	e = E
b:
	*(*int32)(unsafe.Add(a, _consts[115])) = e
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[115]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+80))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = K
c:
	N = m.G0
	m.G0 = N + 32
	return j
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	F = *(*int32)(unsafe.Add(a, _consts[125]))
	e = F
	goto b
d:
	i = base.B2i32(b|d == 0)
	goto e
i:
	g = b + 1
	h = d
	o = n
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[126]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[126]))))
	if A != C {
		goto m
	}
	p = 1
	q = h + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r != 0 {
		g = g + p
		h = q
		o = r
		goto l
	}
	s = q
	goto j
m:
	i = 0
	goto e
k:
	t = f + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		l = u
		f = t
		goto h
	}
	goto f
	goto f
}
func Fn22078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, w, k, x, y, b, z, c, l, f, d, n, g, h, o, A int32
	var B, C, p, q, r, s, D, i, t, u, E, F, e, G, H, I int32
	var J, K, L, j, N int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto g
	}
	k = 2
	x = *(*int32)(unsafe.Add(a, _consts[115]))
	if x != 23808756 {
		j = k
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[125]))
	if y == 0 {
		j = k
		goto c
	}
	b = Fn21677(m, 9119441)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[125]))
	if b == 0 {
		e = c
		goto b
	}
	if c == 0 {
		e = c
		goto b
	}
	l = c
	f = 25519140
h:
	d = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if n != 0 {
		goto i
	}
	s = d
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	i = base.B2i32(D == 0)
e:
	if i == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	e = E
b:
	*(*int32)(unsafe.Add(a, _consts[115])) = e
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[115]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+84))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = K
c:
	N = m.G0
	m.G0 = N + 32
	return j
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	F = *(*int32)(unsafe.Add(a, _consts[125]))
	e = F
	goto b
d:
	i = base.B2i32(b|d == 0)
	goto e
i:
	g = b + 1
	h = d
	o = n
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[126]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[126]))))
	if A != C {
		goto m
	}
	p = 1
	q = h + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r != 0 {
		g = g + p
		h = q
		o = r
		goto l
	}
	s = q
	goto j
m:
	i = 0
	goto e
k:
	t = f + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		l = u
		f = t
		goto h
	}
	goto f
	goto f
}
func Fn22538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, d, e, t, i, j, k, l, n, o, p, b, c, q, u int32
	var r, v, f, w, x, y, z, A, B, s int32
	g = l3 & 7
	if g != 0 {
		h = g
		d = l1
		e = l2
		for {
			t = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(t)
			i = 1
			j = e + i
			k = d + 4
			l = h - i
			if l != 0 {
				h = l
				d = k
				e = j
				continue
			}
			break
			break
		}
		n = k
		o = j
		p = l3 & -8
	} else {
		n = l1
		o = l2
		p = l3
	}
	if 7 <= uint32(l3-1) {
		b = n
		c = o
		q = p
		for {
			u = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(u)
			r = 4
			v = *(*int32)(unsafe.Add(a, uint32(b+r)))
			*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(v)
			f = 8
			w = *(*int32)(unsafe.Add(a, uint32(b+f)))
			*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(w)
			x = *(*int32)(unsafe.Add(a, uint32(b+12)))
			*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(x)
			y = *(*int32)(unsafe.Add(a, uint32(b+16)))
			*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(y)
			z = *(*int32)(unsafe.Add(a, uint32(b+20)))
			*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(z)
			A = *(*int32)(unsafe.Add(a, uint32(b+24)))
			*(*uint8)(unsafe.Add(a, uint32(c+6))) = uint8(A)
			B = *(*int32)(unsafe.Add(a, uint32(b+28)))
			*(*uint8)(unsafe.Add(a, uint32(c+7))) = uint8(B)
			s = q - f
			if s != 0 {
				b = b + 32
				c = c + f
				q = s
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, d, e, u, i, j, k, l, n, o, b, c, p, v, q int32
	var w, f, x, r, y, s, z, A, B, C, t int32
	g = l3 & 7
	if g != 0 {
		h = g
		d = l1
		e = l2
		for {
			u = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
			i = e + 2
			j = d + 4
			k = h - 1
			if k != 0 {
				h = k
				d = j
				e = i
				continue
			}
			break
			break
		}
		l = j
		n = i
		o = l3 & -8
	} else {
		l = l1
		n = l2
		o = l3
	}
	if 7 <= uint32(l3-1) {
		b = l
		c = n
		p = o
		for {
			v = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(v)
			q = 4
			w = *(*int32)(unsafe.Add(a, uint32(b+q)))
			*(*uint16)(unsafe.Add(a, uint32(c+2))) = uint16(w)
			f = 8
			x = *(*int32)(unsafe.Add(a, uint32(b+f)))
			*(*uint16)(unsafe.Add(a, uint32(c+q))) = uint16(x)
			r = 12
			y = *(*int32)(unsafe.Add(a, uint32(b+r)))
			*(*uint16)(unsafe.Add(a, uint32(c+6))) = uint16(y)
			s = 16
			z = *(*int32)(unsafe.Add(a, uint32(b+s)))
			*(*uint16)(unsafe.Add(a, uint32(c+f))) = uint16(z)
			A = *(*int32)(unsafe.Add(a, uint32(b+20)))
			*(*uint16)(unsafe.Add(a, uint32(c+10))) = uint16(A)
			B = *(*int32)(unsafe.Add(a, uint32(b+24)))
			*(*uint16)(unsafe.Add(a, uint32(c+r))) = uint16(B)
			C = *(*int32)(unsafe.Add(a, uint32(b+28)))
			*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(C)
			t = p - f
			if t != 0 {
				b = b + 32
				c = c + s
				p = t
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, f, q, r, s, t, u, v, g, w, x, d, h, i, j, y int32
	var k, l, e, z, A, n, c, B, C, D, E, F, o, p, G int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+28))
	g = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, r, s, t, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d = x
	h = g
c:
	i = 2
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = y - d
	l = l6 - j
	if uint32(k) < uint32(l) {
		goto d
	}
	e = l
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = z - A
	if uint32(e) < uint32(n) {
		goto f
	}
	c = n
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.T0[C].(func(*base.Module, int32, int32, int32, int32))(m, l0, h+d<<(uint(i)%32), l4+j<<(uint(i)%32), c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = E + c
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = F + c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(p) <= uint32(o) {
		goto h
	}
i:
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = f
	h = q
	goto c
a:
	return
d:
	e = k
	goto e
f:
	c = e
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + p
	goto i
}
func Fn22642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, f, q, r, s, t, u, v, g, w, x, d, h, i, j, y int32
	var k, l, e, z, A, n, c, B, C, D, E, F, o, p, G int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+28))
	g = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, r, s, t, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d = x
	h = g
c:
	i = 2
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = y - d
	l = l6 - j
	if uint32(k) < uint32(l) {
		goto d
	}
	e = l
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = z - A
	if uint32(e) < uint32(n) {
		goto f
	}
	c = n
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	m.T0[C].(func(*base.Module, int32, int32, int32, int32))(m, l0, h+d<<(uint(i)%32), l4+j<<(uint(i)%32), c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = E + c
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = F + c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(p) <= uint32(o) {
		goto h
	}
i:
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = f
	h = q
	goto c
a:
	return
d:
	e = k
	goto e
f:
	c = e
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + p
	goto i
}
func Fn22743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, v, w, c, i, x, y, b, d, j, z, k, l, e, A int32
	var n, B, o, C, p, q, r, D, s, f, E, t, u int32
	g = 0
	if l3 <= g {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if h == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+460))
			w = *(*int32)(unsafe.Add(a, uint32(v)+28))
			c = g
			for {
				i = c << 2
				x = *(*int32)(unsafe.Add(a, uint32(l2+i)))
				y = *(*int32)(unsafe.Add(a, uint32(l1+i)))
				b = y
				d = x
				j = h
				for {
					z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					k = 3
					l = int32(uint32(z) >> (uint(k) % 32))
					e = 2
					A = *(*int32)(unsafe.Add(a, uint32(w+l<<(uint(e)%32))))
					n = 1
					B = int32(*(*uint8)(unsafe.Add(a, uint32(b+n))))
					o = int32(uint32(B) >> (uint(e) % 32))
					C = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
					p = int32(uint32(C) >> (uint(k) % 32))
					q = A + o<<6 + p<<(uint(n)%32)
					r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
					if r != 0 {
						s = r
					} else {
						Fn22748(m, l0, l, o, p)
						a = m.M
						D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
						s = D
					}
					f = 1
					E = s - f
					*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
					t = j - f
					if t != 0 {
						b = b + 3
						d = d + f
						j = t
						continue
					}
					break
					break
				}
				u = c + 1
				if u != l3 {
					c = u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, c, g, w, x, b, d, h, y, i, j, k, z int32
	var l, A, n, o, p, B, q, r, C, s, t int32
	e = 0
	if l3 <= e {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if f == 0 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(l0)+460))
			v = *(*int32)(unsafe.Add(a, uint32(u)+28))
			c = e
			for {
				g = c << 2
				w = *(*int32)(unsafe.Add(a, uint32(l2+g)))
				x = *(*int32)(unsafe.Add(a, uint32(l1+g)))
				b = x
				d = w
				h = f
				for {
					y = int32(*(*int16)(unsafe.Add(a, uint32(b))))
					i = 7
					j = y >> (uint(i) % 32)
					k = 2
					z = *(*int32)(unsafe.Add(a, uint32(v+j<<(uint(k)%32))))
					l = int32(*(*int16)(unsafe.Add(a, uint32(b+k))))
					A = int32(*(*int16)(unsafe.Add(a, uint32(b+4))))
					n = A >> (uint(i) % 32)
					o = z + l&-64 + n<<1
					p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
					if p != 0 {
						q = p
					} else {
						Fn22755(m, l0, j, l>>6, n)
						a = m.M
						B = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
						q = B
					}
					r = 1
					C = q - r
					*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(C)
					s = h - r
					if s != 0 {
						b = b + 6
						d = d + 2
						h = s
						continue
					}
					break
					break
				}
				t = c + 1
				if t != l3 {
					c = t
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22841(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var e, i, f, j, b, k, l, n, o, p, q, r, s, g, c, t int32
	var u, v, w, x, y, z, A, d int32
	var h int64
	var B float64
	_, _ = x, z
	e = 0
	i = m.G0
	f = i - 32
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < j {
		d = e
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if b == 0 {
		goto d
	}
	k = Fn12103(m, b, 23938628, 23919884, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	n = Fn12103(m, b, 23938628, 23935408, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	p = Fn12103(m, b, 23938628, 23933520, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	r = Fn12103(m, b, 23938628, 23947904, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
c:
	g = 1
	c = f + 8
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 23941220
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+60))
	v = m.T0[u].(func(*base.Module, int32, float64, int32, int32) int32)(m, b, l1, g, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l2))) = B
	z = Fn24915(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = g
b:
	m.G0 = f + 32
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	d = e
	goto b
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	x = Fn24915(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn22857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, c, p, d, q, r, s, e, t, f, g, h, i, u, j int32
	var v, w, x, k, y, z, A, l, B, C, D, b, E int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	c = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c < p {
		b = c
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if d&1 == 0 {
		goto e
	}
	j = d
f:
	if j&2 == 0 {
		goto g
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[127])))
	b = D
a:
	E = m.G0
	m.G0 = E + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+124))
	m.T0[r].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	e = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < t {
		b = e
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if f&20 == 4 {
		goto h
	}
	g = -12
i:
	h = g&f | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(h)
	i = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < u {
		b = i
		goto a
	}
	j = h
	goto f
c:
	return 0
h:
	g = -10
	goto i
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+128))
	m.T0[w].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	k = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k < y {
		b = k
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	A = z | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(A)
	l = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l < B {
		b = l
		goto a
	}
	goto b
	goto b
}
func Fn22989(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	a := m.M
	var v, d, e, l, w, x, y, c, z, f, A, n, o, B, C, h int32
	var D, E, F, G, H, I, J, K, L, N, b, O, g, P, p, q int32
	var Q, R, i, S, T, U, V, W, X, Y, Z, aa, ab int32
	var r, s, j, t, u, k float64
	_, _, _ = I, K, X
	v = m.G0
	d = v - 272
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(l-4)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	y = *(*int32)(unsafe.Add(a, _consts[128]))
	if x == y {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b = m.T0[N].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	g = d + 268
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P <= 0 {
		goto i
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if U <= 0 {
		goto j
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.T0[aa].(func(*base.Module, int32))(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = d + 272
	return
h:
	c = Fn23253(m, d+8, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = d + 268
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A <= 0 {
		goto k
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if F <= 0 {
		goto l
	}
m:
	K = Fn22805(m, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto d
	}
a:
	return
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto c
k:
	r = float64(1.838821689216e+17)
	if base.F64_gt(l1, r) != 0 {
		goto o
	}
	s = float64(-1.84303902528e+17)
	if base.F64_lt(l1, s) != 0 {
		goto p
	}
	B = Fn25718(m, l1)
	a = m.M
	if B != 0 {
		goto n
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	j = l1
	h = C
f:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = j
	D = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(D)
	base.MemoryFill(m, c+4, int32(0), int32(120))
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(E)
	goto c
o:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if n&16 != 0 {
		j = r
		h = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto c
p:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if o&16 != 0 {
		j = s
		h = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto c
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+32))
	I = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto b
i:
	t = float64(1.838821689216e+17)
	if base.F64_gt(l1, t) != 0 {
		goto r
	}
	u = float64(-1.84303902528e+17)
	if base.F64_lt(l1, u) != 0 {
		goto s
	}
	Q = Fn25718(m, l1)
	a = m.M
	if Q != 0 {
		goto q
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	k = l1
	i = R
g:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = k
	S = i&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(S)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(T)
	goto b
r:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if p&16 != 0 {
		k = t
		i = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto b
s:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if q&16 != 0 {
		k = u
		i = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto b
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+32))
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, l2, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn23383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, c, t, u, v, h, w, x, i, y, z, f, A, j, k int32
	var B, l, n, C, D, g, o, p, E, F, G, d, q, r, H, b int32
	e = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < t {
		b = e
		goto a
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0+101))))
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
	if v < u {
		goto d
	}
	h = 19
e:
	if h != 19 {
		goto c
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0+100))))
	x = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
	if x < w {
		goto f
	}
	i = 19
g:
	if i != 19 {
		goto c
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if y <= 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b = z
a:
	m.G0 = c + 16
	return b
c:
	f = *(*int32)(unsafe.Add(a, _consts[129]))
	A = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	if A <= 0 {
		goto i
	}
	j = l0 + 4
j:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B <= 0 {
		goto k
	}
l:
	p = 2147483647
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < E {
		b = e
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if 0 < F {
		goto n
	}
	d = 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	q = p - 1
	r = d + q
	*(*int32)(unsafe.Add(a, uint32(c+12))) = r
	if base.B2i32(q < 0)^base.B2i32(r < d) != 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = H
	goto a
d:
	h = 1
	goto e
f:
	i = 0
	goto g
h:
	b = 1970
	goto a
i:
	j = 25703208
	goto j
k:
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if k < l {
		goto b
	}
	n = k - l
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C <= n {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(D+n<<2)))
	if g == 0 {
		goto b
	}
	if g == -2147483391 {
		goto q
	}
	o = g >> 16
r:
	p = o
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto l
q:
	o = -1
	goto r
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = G
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	b = 0
	goto a
}
func Fn23433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, n, c, e, o, i, f, j, k, p, q, r, s, t, d int32
	var u, v, l, w, g int32
	var x int64
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == n {
		goto d
	}
e:
	d = Fn25405(m, 12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(w+l<<2))) = d
	g = d
b:
	return g
d:
	if b == 8 {
		goto h
	}
	c = b << 1
i:
	if c <= 0 {
		g = h
		goto b
	}
	e = Fn25405(m, c<<2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	if b <= 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < i {
		goto j
	}
	f = i
k:
	if f < c {
		goto l
	}
	j = c
m:
	k = j << 2
	if k == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, e, p, k)
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if q != 0 {
		goto n
	}
o:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto e
h:
	c = 32
	goto i
a:
	return 0
j:
	f = b
	goto k
l:
	j = f
	goto m
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25407(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto o
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	goto g
}
func Fn23524(m *base.Module, l0 int32) int32 {
	var b, a int32
	if 128 <= l0 {
		goto c
	}
	if uint32(l0) < 33 {
		goto d
	}
b:
	a = 0
a:
	return a & 1
d:
	a = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(l0)) % 64)))
	goto a
c:
	b = 1
	if l0 <= 8191 {
		goto e
	}
	switch l0 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		a = b
		goto a
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto b
	default:
	}
	if l0 == 12288 {
		a = b
		goto a
	}
	if l0 != 65279 {
		goto b
	}
	a = b
	goto a
e:
	if l0 == 160 {
		a = b
		goto a
	}
	if l0 == 5760 {
		a = b
		goto a
	}
	if l0 != 6158 {
		goto b
	}
	a = b
	goto a
}
func Fn23538(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, p, q, r, s, c, g, h, i, t, j, d, u, v, w int32
	var k, l, n, x int32
	var e, y, o int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= f {
		goto b
	}
	g = f + b - 1
	if g < l1 {
		goto a
	}
	h = 1
	i = g - l1 + h
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == h {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	o = -1
	l = b - i
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = y & (o<<(uint(base.I64_extend_i32_u(l<<2))%64) ^ o)
	n = l
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	Fn23539(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
a:
	return
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 1 {
		goto f
	}
g:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25407(m, q)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(s)
		goto g
	}
e:
	return
c:
	j = b
h:
	d = j - 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = w - i
	if k < d {
		j = d
		goto h
	}
	n = k
	goto d
}
func Fn23770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, d, e, l, f, n, c, o, g, p, h, q, i, r, s int32
	var j, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	_, _, _, _, _, _, _ = r, t, v, x, C, E, G
	k = m.G0
	b = k - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	d = 44
	e = Fn22966(m, b+d, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = Fn25528(m, b+8, l1+1928)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn23679(m, b - -64, e, f, l1, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = c + 4
	Fn22969(m, l0+d, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = c + 24
	Fn25392(m, l0 - -64, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = c + 80
	r = Fn26655(m, l0+120, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = c + 144
	t = Fn26655(m, l0+184, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26647(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26647(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if z != 0 {
		goto c
	}
b:
	C = Fn23435(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn25523(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn23435(m, e)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+248)) = l4
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
		m.G0 = b + 272
		return
	}
a:
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn25407(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23866(m *base.Module, l0 int32) {
	a := m.M
	var f, s, t, u, v, w, x, g, h, b, i, y, j, z, A, c int32
	var k, B, C, D, E, F, l, n, o, d, p, G, q, H, I, e int32
	var r, J, K, L int32
	f = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Fn24872(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Fn24872(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Fn24872(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if 0 < g {
		goto c
	}
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if B != 0 {
		goto e
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn24872(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < l {
		goto g
	}
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if J != 0 {
		goto i
	}
b:
	return
a:
	return
c:
	h = g
	b = f
	i = f
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(a, uint32(y+b)))
	if j != 0 {
		goto k
	}
	c = h
l:
	k = i + 1
	if k < c {
		h = c
		b = b + 4
		i = k
		goto j
	}
	goto d
k:
	Fn24872(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	c = A
	goto l
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn25407(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
g:
	n = 0
	o = l
	d = n
	p = n
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(G+d)))
	if q != 0 {
		goto n
	}
	e = o
o:
	r = p + 1
	if r < e {
		o = e
		d = d + 4
		p = r
		goto m
	}
	goto h
n:
	Fn24872(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = I
	goto o
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25407(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, e, i, j, k, f, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, c, C, D, E, d, F, G, H int32
	_, _, _, _ = q, s, w, y
	g = m.G0
	b = g + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l1 + 72
	i = Fn23965(m, h, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = l1 + 136
	l = Fn23965(m, k, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	if o&1 != 0 {
		goto d
	}
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if u&1 != 0 {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = A | B
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto h
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.T0[G].(func(*base.Module, int32, int32))(m, d, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
d:
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	q = Fn26655(m, e, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn26647(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
f:
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	w = Fn26655(m, f, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn26647(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	m.T0[D].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, g, h, r, b, s, t, i, u, d, j, k, l, n, o int32
	var p, c int32
	var e int64
	f = -1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < q {
		c = f
		goto a
	}
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if 2 <= g {
		goto b
	}
	if 2 <= uint32(g) {
		goto c
	}
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(r)
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(b)+360))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s == t {
		goto e
	}
f:
	e = Fn24199(m, b, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	if e == 4311744768 {
		c = f
		goto a
	}
	d = base.I32_wrap_i64(e)
	j = 16
	k = 65280
	l = base.I32_wrap_i64(int64(uint64(e) >> 32))
	n = int32(uint32(d) >> 8)
	o = int32(uint32(d)>>(uint(j)%32))&k | l&-65536 | n&255
	p = d&63 | (n&k | l<<(uint(j)%32))
	if p == 0 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p | 192
	c = o
a:
	return c
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	return h
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 27
	return -1
e:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	goto f
g:
	return 0
}
func Fn24248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, d, h, i, r, s, j, k, l, n, e, o, t, c, u, v int32
	var w, x, y, b, z, A, p, B, C, D, E, F, f, G, H, I int32
	var g int32
	_ = w
	q = m.G0
	d = q - 48
	m.G0 = d
	h = 12
	i = l0 + h
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	switch r {
	case 0:
		l = 9355702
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
b:
	w = Fn25523(m, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < y {
		goto c
	}
	b = Fn25405(m, 20)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 23927620
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B <= p {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.T0[E].(func(*base.Module, int32))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	f = 0
	if c == f {
		g = f
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32))(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = f
e:
	m.G0 = d + 48
	return g
f:
	e = 0
	o = Fn25527(m, d+h, n, e, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = Fn24249(m, o, 0, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
d:
	n = l
	goto f
g:
	l = l0 + 31
	goto d
h:
	s = *(*int32)(unsafe.Add(a, uint32(i)+28))
	j = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if j != 0 {
		goto k
	}
	k = 9355702
l:
	n = k
	goto f
k:
	k = j
	goto l
a:
	return 0
i:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < A {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto c
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C + 1
	g = b
	goto e
}
func Fn24331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, h, p, i, q, r, s, c, j, t, d, e, u, v, w int32
	var x, y, f, z, A, k, B, g, C, D, l, E, n, F, G int32
	_, _ = x, F
	o = m.G0
	b = o - 48
	m.G0 = b
	h = Fn12103(m, l1, 24040952, 24041172, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if i&1 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = base.I32_extend16_s(i)
	if c < 0 {
		goto d
	}
	j = c >> 5
e:
	if j == 0 {
		goto b
	}
	t = c & 30
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(t)
b:
	d = 0
	e = Fn25527(m, b+12, 9355702, d, d, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+44))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, h, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = Fn24935(m, e, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if A <= 0 {
		goto f
	}
g:
	g = 0
	if f == g {
		n = g
		goto h
	}
	l = g
i:
	Fn25951(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = l
h:
	F = Fn25523(m, e)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 48
		return n
	}
a:
	return 0
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if q&1 != 0 {
		goto j
	}
k:
	goto b
j:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(r)
	goto k
d:
	j = s
	goto e
l:
	C = Fn24501(m, k, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = C
	goto i
f:
	k = Fn25405(m, 64)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto g
}
func Fn24445(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, n, b, h, j, o, c, p, q, d, i, r, s, t, g, u int32
	var v, k, w, x, y, z, l, A, B, C, e int32
	f = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	if l0 == f {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Fn25405(m, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if j == 0 {
		e = f
		goto b
	}
	c = Fn26997(m, j, 15796, 0, h, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < q {
		goto c
	}
	if h <= 0 {
		goto f
	}
	d = 0
g:
	i = 0
	if d < i {
		g = i
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r <= d {
		g = i
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s+d<<2)))
	g = t
d:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.T0[v].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < x {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
e:
	Fn27005(m, c, k, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < z {
		goto c
	}
	l = d + 1
	if h != l {
		d = l
		goto g
	}
	e = c
b:
	m.G0 = b + 16
	return e
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = f
	goto b
f:
	e = c
	goto b
}
func Fn24491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aj, b, ak, al, am, r, d, an, D, e, E, s, ao, ap, k, aq int32
	var F, t, ar, as, f, l, G, u, H, at, I, au, av, J, K, c int32
	var aw, n, g, v, L, N, O, ax, P, Q, R, S, T, w, U, V int32
	var W, X, ay, Y, x, o, Z, az, aa, aA, ab, aB, aC, aD, aE, aF int32
	var aG, ac, aH, h, y, aI, ad, i, ae, z, aJ, aK, p, aL, A, aM int32
	var aN, j, q, af, B, ag, aO, ah, aP, aQ, ai, C int32
	aj = m.G0
	b = aj - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+44))
	m.T0[al].(func(*base.Module, int32, int32, int32))(m, b+4, l2, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	d = b + 4
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if an <= r {
		K = r
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = 0
	t = *(*int32)(unsafe.Add(a, uint32(aq+F)))
	if F <= t {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = k
	l = as + t&2147483647
a:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G != 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(au+0)))
	J = av
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = J
	K = 1
h:
	if K != 0 {
		goto m
	}
n:
	m.G0 = b + 32
	return
d:
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(D+0))))
	if !(s < E) {
		ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
		f = e
		l = ap + s - E
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = e
	l = ao + s
	goto a
j:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = k
	l = ar + t
	goto a
k:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(G+0))))
	H = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if H <= u {
		goto o
	}
	I = u
p:
	J = I | 1610612736
	goto l
o:
	at = *(*int32)(unsafe.Add(a, uint32(f)+28))
	I = at + (u - H)
	goto p
m:
	c = 1
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = aw
e:
	g = n + 1
	v = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	L = v & 255
	if L == 32 {
		n = g
		goto e
	}
	if 4294967290 < uint32(v-14) {
		n = g
		goto e
	}
	N = 1
	switch L - 43 {
	case 0:
		O = N
		goto f
	default:
	case 2:
		goto r
	}
	P = g - 1
	Q = v
	R = N
s:
	S = 0
	T = Q - 48
	if uint32(T) <= 9 {
		goto t
	}
	x = S
u:
	if R != 0 {
		goto v
	}
	o = x
w:
	if o < -2 {
		goto b
	}
	Z = o + 2
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if az <= Z {
		goto b
	}
	aa = Z * 12
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = aa + aA
	aB = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = o
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l2, b, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = aG + aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aE
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aH
b:
	h = b + 4
	y = 0
	if c < y {
		C = y
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aI <= c {
		C = y
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if ad != 0 {
		goto x
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aL+c<<2)))
	if 0 <= A {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	j = p
	q = aN + A&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = q
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if af != 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+c<<2)))
	ai = aQ
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ai
	C = 1
g:
	if C != 0 {
		c = c + 1
		goto q
	}
	goto n
f:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	P = g
	Q = ax
	R = O
	goto s
r:
	O = 0
	goto f
t:
	w = P + 1
	U = T
	V = S
B:
	W = 10
	X = V*W - U
	ay = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	Y = ay - 48
	if uint32(Y) < uint32(W) {
		w = w + 1
		U = Y
		V = X
		goto B
	}
	x = X
	goto u
v:
	o = 0 - x
	goto w
x:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(ad+c<<1))))
	if !(z < ae) {
		aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
		j = i
		q = aK + z - ae
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = i
	q = aJ + z
	goto c
y:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = p
	q = aM + A
	goto c
z:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(af+c<<1))))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ag <= B {
		goto C
	}
	ah = B
D:
	ai = ah | 1610612736
	goto A
C:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ah = aO + (B - ag)
	goto D
}
func Fn24526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, n, o, c, d, p, j, e, f, q, g, k, l, r, h, s int32
	var t, i int32
	b = 0
	if l3 == b {
		i = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < n {
		i = b
		goto a
	}
	if l3 < 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if c < 0 {
		goto e
	}
	d = c >> 5
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	e = base.I32_extend16_s(j)
	if e < 0 {
		goto g
	}
	f = e >> 5
h:
	if j&17 != 0 {
		g = 0
		goto b
	}
	if e&2 != 0 {
		g = l1 + 6
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = q
b:
	if d < l3 {
		goto i
	}
	k = l3
j:
	if f < l3 {
		goto k
	}
	l = l3
l:
	if c&17 != 0 {
		h = b
		goto c
	}
	if c&2 != 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	h = r
c:
	s = Fn24523(m, l0, g, l, h, k, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto n
	}
	i = s
a:
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	return 0
e:
	d = o
	goto f
g:
	f = p
	goto h
i:
	k = d
	goto j
k:
	l = f
	goto l
m:
	h = l2 + 6
	goto c
n:
	return 0
}
func Fn24943(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, j, p, q, r, s, t, g, k, u, e, c, v, d, w int32
	var h, x, f, y, l, n, z, A, B, i int32
	_ = A
	o = m.G0
	b = o - 96
	m.G0 = b
	j = -1
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < p {
		i = j
		goto c
	}
	if l2 == 0 {
		goto g
	}
	if 0 <= l3 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	i = j
c:
	m.G0 = b + 96
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23895588
	Fn22989(m, l0, l1, b+32, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	g = b + 32
	k = b + 12
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if e < 0 {
		goto j
	}
	c = e >> 5
k:
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v <= 0 {
		goto l
	}
	l = c
m:
	n = l
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	A = Fn26647(m, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = n
	goto c
h:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24307284
	Fn26681(m, b+32, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
g:
	if l3 != 0 {
		goto i
	}
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24307284
	goto d
a:
	return 0
j:
	c = u
	goto k
l:
	if l3 < 0 {
		goto e
	}
	if e&1 != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if l3 == 0 {
		goto f
	}
	if d != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	n = c
	goto n
f:
	if c <= 0 {
		f = d
		goto b
	}
	if l3 < c {
		f = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if e&2 != 0 {
		goto o
	}
	h = w
p:
	if h == d {
		f = d
		goto b
	}
	Fn26902(m, d, h, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	f = x
b:
	y = Fn26906(m, f, l3, c, l4)
	a = m.M
	l = y
	goto m
o:
	h = b + 38
	goto p
}
func Fn24978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, o, b, p, e, q, r, s, t, f, g, c, d, u, h int32
	var v, i, w, x, y, j, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn25994(m, l, n, 4, 17127, l2, 0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b <= 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < p {
		goto a
	}
	e = l0 + 4
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = Fn24980(m, e, l1, r+8, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(s == f)&base.B2i32(g <= f) != 0 {
		goto c
	}
	if 0 < g {
		goto a
	}
	if b == 1 {
		goto a
	}
	c = 0
	d = b - 2
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = u + c
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = 8
	w = *(*int32)(unsafe.Add(a, uint32(h+4)))
	x = Fn24980(m, e, v+i, w+i, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(x == j)&base.B2i32(k <= j) != 0 {
		goto c
	}
	if 0 < k {
		goto a
	}
	if d != 0 {
		c = c + 4
		d = d - 1
		goto d
	}
a:
	return
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
}
func Fn24987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, c, u, v, w, x, d, y, z, f, A, i int32
	var B, C, D, g, j, k, l, n, E, o, h, F, p, e, G int32
	var H, I int64
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != 1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w == 30 {
		goto c
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 32
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	d = b + 8
	y = *(*int32)(unsafe.Add(a, _consts[130]))
	z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	f = *(*int32)(unsafe.Add(a, uint32(y+z<<2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto d
	}
	A = Fn27955(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
e:
	I = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	h = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < F {
		goto i
	}
	if h == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if p != 0 {
		goto k
	}
	e = 9355702
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e == 0 {
		goto m
	}
	G = Fn27955(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
n:
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = D
	j = i
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		goto p
	}
	n = 9355702
q:
	E = Fn27958(m, n, C, B)
	a = m.M
	if E == 0 {
		h = k
		goto h
	}
	o = j - 1
	if o != 0 {
		g = g + 4
		j = o
		goto o
	}
	goto g
p:
	n = l
	goto q
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto b
k:
	e = p
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto n
}
func Fn25264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, f, k, b, l, g, n, o, p, q, e, r, s, c, t int32
	var h, i, u, v, w, x, y, z, A, B, C, D int32
	_, _, _, _ = u, w, z, B
	j = m.G0
	d = j - 144
	m.G0 = d
	f = Fn25405(m, 220)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
d:
	m.G0 = d + 144
	return f
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 23946590
	b = d + 80
	l = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	g = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if g == 0 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	if o != 0 {
		goto f
	}
	q = 104
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
b:
	e = d + 12
	r = 59
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	s = 34
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	c = Fn25293(m, f, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(h)
	i = 24307284
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 23946460
	u = Fn26653(m, c+76, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26653(m, c+140, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 0
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+212)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 4294967312
	z = Fn26647(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn26647(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	goto d
e:
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(n)
	goto b
f:
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
}
func Fn25265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, f, k, b, l, g, n, o, p, q, e, r, s, c, t int32
	var h, i, u, v, w, x, y, z, A, B, C, D int32
	_, _, _, _ = u, w, z, B
	j = m.G0
	d = j - 144
	m.G0 = d
	f = Fn25405(m, 220)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
d:
	m.G0 = d + 144
	return f
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 23946598
	b = d + 80
	l = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	g = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if g == 0 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if o != 0 {
		goto f
	}
	q = 72
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
b:
	e = d + 12
	r = 59
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	s = 34
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	c = Fn25293(m, f, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(h)
	i = 24307284
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 23946460
	u = Fn26653(m, c+76, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26653(m, c+140, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 0
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+212)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 4294967306
	z = Fn26647(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn26647(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	goto d
e:
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(n)
	goto b
f:
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
}
func Fn25266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, f, k, b, l, g, n, o, p, q, e, r, s, c, t int32
	var h, i, u, v, w, x, y, z, A, B, C, D int32
	_, _, _, _ = u, w, z, B
	j = m.G0
	d = j - 144
	m.G0 = d
	f = Fn25405(m, 220)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
d:
	m.G0 = d + 144
	return f
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 23946604
	b = d + 80
	l = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	g = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if g == 0 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	if o != 0 {
		goto f
	}
	q = 104
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
b:
	e = d + 12
	r = 125
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	s = 34
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	c = Fn25293(m, f, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(h)
	i = 24307284
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 23946460
	u = Fn26653(m, c+76, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26653(m, c+140, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 0
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+212)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 4294967312
	z = Fn26647(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn26647(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	goto d
e:
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(n)
	goto b
f:
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
}
func Fn25370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, b, l, r, e, s, t, f, d, g, h, n, o, p, q int32
	var c, u, v, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(k+l1<<3)))
	if 0 <= b {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e+(b^-1)))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e-b))))
	f = e
	d = s<<8 | t
c:
	g = l3 + 1
	if g < d {
		goto d
	}
	h = g
e:
	if d <= g {
		i = h
		goto a
	}
	n = 31
	o = b >> (uint(n) % 32)
	p = *(*int32)(unsafe.Add(a, uint32(k+l2<<3)))
	q = p >> (uint(n) % 32)
	c = l3 + 2
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+(f+(b^o-o))))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+(f+(p^q-q))))))
	if u == v {
		goto g
	}
	i = c - 1
a:
	return i
b:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l+b))))
	f = l
	d = r
	goto c
d:
	h = d
	goto e
g:
	if base.B2i32(d <= c) == 0 {
		c = c + 1
		goto f
	}
	i = h
	goto a
}
func Fn25431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, f, o, p, q, g, h, r, s, i, t, j, u, v, w int32
	var e, x, y, k, z, A, d, B, b int32
	var l int64
	n = m.G0
	c = n - 16
	m.G0 = c
	f = -1
	if l1 == f {
		b = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	i = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, q, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = i
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < v {
		b = -1
		goto a
	}
	l = Fn26917(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if l == base.I64_extend_i32_s(l1) {
		goto f
	}
	e = l1
g:
	x = Fn25430(m, l0, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		b = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+52))
	d = m.T0[A].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if d == -1 {
		b = d
		goto a
	}
	if l != base.I64_extend_i32_s(d) {
		e = d
		goto g
	}
	b = d
a:
	m.G0 = c + 16
	return b
c:
	b = l1
	goto a
b:
	return 0
d:
	Fn26927(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto e
f:
	b = l1
	goto a
}
func Fn25434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, g, n, o, d, p, q, r, s, h, i, t, u, v, w int32
	var j, x, y, e, z, A, k, B, C, f, D, c int32
	l = m.G0
	b = l - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+64))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if uint32(d+1) < 2 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, i, s, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = v
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < y {
		c = -1
		goto b
	}
	e = d
g:
	z = Fn25430(m, l0, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+48))
	f = m.T0[C].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if uint32(f-1) < 4294967294 {
		e = f
		goto g
	}
	c = f
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	c = d
	goto b
e:
	c = d
	goto b
f:
	Fn26927(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25435(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, g, n, o, d, p, q, r, s, h, i, t, u, v, w int32
	var j, x, y, e, z, A, k, B, C, f, D, c int32
	l = m.G0
	b = l - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+48))
	d = m.T0[o].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if uint32(d+1) < 2 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, i, s, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = v
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < y {
		c = -1
		goto b
	}
	e = d
g:
	z = Fn25430(m, l0, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+48))
	f = m.T0[C].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if uint32(f-1) < 4294967294 {
		e = f
		goto g
	}
	c = f
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	c = d
	goto b
e:
	c = d
	goto b
f:
	Fn26927(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, e, q, b, r, i, s, t, L, u, j, v, w, d, x, k int32
	var N, y, l, O, z, f, A, B, n, C, P, o, D, E, F, p int32
	var G, g, Q, H, I, h, c, R, S, T, U, V, J, W, X int32
	_, _, _ = S, U, W
	K = m.G0
	e = K - 16
	m.G0 = e
	q = l1
d:
	b = q
	r = -1
e:
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	s = i >> 5
	t = 39
	if b < 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i < 0 {
		goto g
	}
	j = s
h:
	if b < j {
		goto i
	}
	v = j
j:
	w = u
	d = v
k:
	if i < 0 {
		goto l
	}
	x = s
m:
	k = x - d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if y&2 != 0 {
		goto n
	}
	l = N
o:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = base.I32_extend16_s(y)
	if z < 0 {
		goto p
	}
	f = z >> 5
q:
	if d < f {
		goto r
	}
	A = f
s:
	B = 0
	if B <= d {
		goto t
	}
	n = B
u:
	C = 0
	P = m.G0
	o = P - 16
	m.G0 = o
	*(*uint16)(unsafe.Add(a, uint32(o)+14)) = uint16(t)
	D = f - n
	if k < D {
		goto v
	}
	E = D
w:
	F = 0
	if F <= k {
		goto x
	}
	p = F
y:
	if p <= 0 {
		h = C
		goto a
	}
	G = p << 1
	g = l + n<<1
z:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if t == Q {
		goto A
	}
	H = 2
	I = G - H
	if I != 0 {
		G = I
		g = g + H
		goto z
	}
	h = C
a:
	m.G0 = o + 16
	if h != 0 {
		goto B
	}
	c = -1
C:
	if c < 0 {
		goto b
	}
	if l2 <= c {
		goto b
	}
	if c == r {
		goto D
	}
	U = Fn26686(m, l3, l0, b, c-b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	J = c + 1
	b = J
	r = J
	goto e
E:
	W = Fn26686(m, l3, l0, b, l2-b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	m.G0 = e + 16
	return
b:
	goto E
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = L
	d = 0
	goto k
g:
	j = u
	goto h
i:
	v = b
	goto j
l:
	x = w
	goto m
n:
	l = l0 + 6
	goto o
p:
	f = O
	goto q
r:
	A = d
	goto s
t:
	n = A
	goto u
v:
	E = k
	goto w
x:
	p = E
	goto y
A:
	h = g
	goto a
B:
	c = (h - l) >> 1
	goto C
D:
	R = 39
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(R)
	S = Fn26628(m, l3, e+14, 0, 1)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		q = b + 1
		goto d
	}
c:
	return
}
func Fn25793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, r, b, e, f, s, t, c, l, h, u, i, v, j, n, o int32
	var p, k, w, g, x, y, z, A, B, C, D int32
	var q int64
	_, _ = s, C
	d = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*uint16)(unsafe.Add(a, uint32(e)+536)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = q
	Fn21791(m, f+4)
	a = m.M
	s = Fn26929(m, l0+112, l1, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = l0 + 264
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	h = base.I32_extend16_s(l)
	if l&17 != 0 {
		i = 0
		goto b
	}
	if h&2 != 0 {
		i = l1 + 6
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = u
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h < 0 {
		goto d
	}
	j = h >> 5
e:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	o = 0
	if o < j {
		goto f
	}
	p = o
g:
	if n != 0 {
		goto h
	}
	k = 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	g = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if g == c {
		goto c
	}
	if g == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
d:
	j = v
	goto e
f:
	p = j
	goto g
h:
	k = p
	goto i
}
func Fn25877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, q, c, r, s, t, u, d, v, h, w, i, x, j, f, y int32
	var g, k, l, z, n, A, B, o, C, D, E, F, G, H, e, I int32
	var J, p int32
	_ = I
	b = 0
	q = m.G0
	c = q + -64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r <= b {
		goto c
	}
	p = b
d:
	m.G0 = c - -64
	return p
c:
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if h&1 != 0 {
		goto e
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if i&1 != 0 {
		e = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = base.I32_extend16_s(h)
	if j < 0 {
		goto f
	}
	f = j >> 5
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = base.I32_extend16_s(i)
	if g < 0 {
		goto h
	}
	k = g >> 5
i:
	if f != k {
		e = b
		goto a
	}
	l = l0 + 8
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g&2 != 0 {
		goto j
	}
	n = z
k:
	A = *(*int32)(unsafe.Add(a, uint32(l)+16))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if B&2 != 0 {
		goto l
	}
	o = A
m:
	C = Fn27942(m, o, n, f<<1)
	a = m.M
	if base.B2i32(C == 0) == 0 {
		e = b
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+56))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l2, D)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	e = G
a:
	I = Fn26647(m, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		p = e
		goto d
	}
b:
	return 0
e:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if w&1 != 0 {
		goto n
	}
	e = b
	goto a
f:
	f = x
	goto g
h:
	k = y
	goto i
j:
	n = d + 6
	goto k
l:
	o = l0 + 14
	goto m
}
func Fn25919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, o, b, p, q, r, g, h, i, j, e, s, t, u, v, c int32
	var w, x, y, z, A, B, C, D, k, E, F, G, H, I, J, l int32
	var K, L, N, f, O, P, n int32
	_, _, _ = G, I, O
	d = 0
	o = m.G0
	b = o - 128
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p <= d {
		goto f
	}
	n = d
g:
	m.G0 = b + 128
	return n
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch q {
	case 0:
		i = 9355702
		goto c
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
	O = Fn26647(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = f
	goto g
d:
	e = Fn26638(m, b - -64, j, -1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if t&1 != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+92))
	c = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, l2, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		f = d
		goto b
	}
	if l3 == 0 {
		goto k
	}
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+28))
	k = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, b, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k != 0 {
		goto l
	}
e:
	I = Fn26647(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = k
m:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.T0[L].(func(*base.Module, int32))(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = l
	goto b
c:
	j = i
	goto d
h:
	i = l1 + 19
	goto c
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if g != 0 {
		goto n
	}
	h = 9355702
o:
	j = h
	goto d
n:
	h = g
	goto o
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	f = d
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+28))
	z = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, 0, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = z
	goto m
l:
	Fn25873(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn25588(m, b, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn26048(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, g, h, i, b, j, c int32
	d = 1
	if uint32(l0) <= 55295 {
		f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[131]))))
		b = l0&31 + f<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				e = 640
			} else {
				e = 0
			}
			g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[131]))))
			b = l0&31 + g<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4756
			} else {
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[132]))))
				i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+h<<1)+uint32(_consts[131]))))
				b = l0&31 + i<<2
			}
		}
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[131]))))
	if d<<(uint(j)%32)&28672 != 0 {
		c = d
	} else {
		if 159 < l0 {
			c = 0
		} else {
			c = base.B2i32(l0&-4 == 28) | base.B2i32(l0 == 133) | base.B2i32(uint32(l0-9) < 5)
		}
	}
	return c
}
func Fn26057(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, h, b, i, j, d, k, l int32
	if l1 != 0 {
		if uint32(l0) <= 55295 {
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[133]))))
			b = l0&31 + e<<2
		} else {
			if uint32(l0) <= 65535 {
				if uint32(l0) < 56320 {
					c = 640
				} else {
					c = 0
				}
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[133]))))
				b = l0&31 + f<<2
			} else {
				if 1114111 < uint32(l0) {
					b = 6052
				} else {
					g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[134]))))
					h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[133]))))
					b = l0&31 + h<<2
				}
			}
		}
		i = 0
		*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(i)
		j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[133]))))
		d = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[135])))
		k = int32(uint32(d) >> 26)
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(k)
		l = int32(uint32(d)>>24) & 3
		*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(l)
	} else {
	}
	return
}
func Fn26116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, j, b, h, k, i, p, l, q, e, c, n, o, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 < d {
		goto c
	}
	j = d
d:
	if l1 < g {
		goto e
	}
	b = j
f:
	if b < d {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	f = 65535
a:
	return f
c:
	j = l1
	goto d
e:
	b = g
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = h + b<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if b <= g {
		e = b
		c = i
		goto b
	}
	if i&-1024 != 56320 {
		e = b
		c = i
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(k-2))))
	l = b - base.B2i32(p&64512 == 55296)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(h+l<<1))))
	e = l
	c = q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if c&64512 != 55296 {
		f = c
		goto a
	}
	n = e + 1
	if n == d {
		f = c
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h+n<<1))))
	if o&64512 != 56320 {
		f = c
		goto a
	}
	return c<<10 + o - 56613888
}
func Fn26118(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, i, b, g, n, o, j, c, e, k, l, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d <= f {
		goto c
	}
	i = 1
	b = f + i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(g+f<<(uint(i)%32)))))
	if n&64512 != 55296 {
		c = b
		goto b
	}
	if b == d {
		c = b
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g+b<<1))))
	if o&64512 != 56320 {
		c = b
		goto b
	}
	j = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	c = j
b:
	if d <= c {
		goto c
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(g+c<<1))))
	if e&64512 != 55296 {
		h = e
		goto a
	}
	k = c + 1
	if k == d {
		h = e
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(g+k<<1))))
	if l&64512 != 56320 {
		h = e
		goto a
	}
	return e<<10 + l - 56613888
a:
	return h
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	h = 65535
	goto a
}
func Fn26232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, k, l, n, o, f, g, p, q, r, s, d int32
	var h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) <= uint32(b) {
		d = 8
		goto a
	}
	c = e - b
	if c <= 3 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 4
	f = n<<16 | o<<24
	if uint32(f) <= 1114111 {
		goto d
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(p)+37)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 4
	*(*uint8)(unsafe.Add(a, uint32(r)+36)) = uint8(s)
	d = 12
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	h = 65535
e:
	return h
c:
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(c)
	d = 11
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, i+37, b, c)
	goto g
d:
	g = l<<8 | k | f
	if g&2095104 != 55296 {
		h = g
		goto e
	}
	goto b
	goto b
}
func Fn26330(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, w, c, l, x, d, y, z, n, A, f, g, h, o, p int32
	var q, i, r, j, k, B, C, D, e, s, E, F, G, H, I, t int32
	var J, K, L, N, O, u int32
	_ = H
	v = m.G0
	b = v - 80
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if w != 0 {
		goto e
	}
	u = 0
f:
	m.G0 = b + 80
	return u
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	c = b + 68
	l = 9130101
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	x = Fn27955(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d != y {
		goto g
	}
	if d != 0 {
		goto h
	}
i:
	k = 3
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k < B {
		goto j
	}
k:
	e = b + 60
	s = 9204158
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	E = Fn27955(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = Fn25397(m, l0, F, G, b+76)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	u = 1
	goto f
c:
	Fn26438(m, b+4, t, b+76)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn25392(m, l0, b+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if L == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25407(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = z
	goto c
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	f = 0
	if d == f {
		j = f
		goto d
	}
	g = n
	h = A
	o = d
l:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == q {
		goto m
	}
	j = p - q
d:
	if j != 0 {
		t = n
		goto c
	}
	goto i
m:
	i = 1
	r = o - i
	if r != 0 {
		g = g + i
		h = h + i
		o = r
		goto l
	}
	j = f
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(C+k))) = uint8(D)
	goto k
a:
	return 0
}
func Fn26361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, I, d, q, l, J, r, h, i, K, L, N, O, P, e, Q int32
	var s, t, n, f, u, o, p, v, R, w, x, y, z, A, B, C int32
	var b, c, D, S, E, T, F, U, G, V, j, W, X, Y, Z, H int32
	var k, aa int32
	g = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	k = g
a:
	if l1 != 0 {
		goto e
	}
f:
	m.G0 = d + 16
	return k
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	k = g
	goto a
d:
	l = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if l == 0 {
		k = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = r << 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto h
	}
	O = Fn25405(m, h+14)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	e = O
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 10
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = e
	t = Q
j:
	n = s + 4
	f = t + 1
	if f <= 0 {
		goto c
	}
	u = f & 7
	if u == 0 {
		goto k
	}
	o = l
	p = n
	v = u
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(R)
	w = p + 2
	x = 1
	y = o + x
	z = v - x
	if z != 0 {
		o = y
		p = w
		v = z
		goto l
	}
	A = y
	B = w
	C = f & -8
m:
	if uint32(f) < 8 {
		goto c
	}
	b = A
	c = B
	D = C + 8
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(S)
	E = 2
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	*(*uint16)(unsafe.Add(a, uint32(c+E))) = uint16(T)
	F = 4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+E))))
	*(*uint16)(unsafe.Add(a, uint32(c+F))) = uint16(U)
	G = 6
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint16)(unsafe.Add(a, uint32(c+G))) = uint16(V)
	j = 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b+F))))
	*(*uint16)(unsafe.Add(a, uint32(c+j))) = uint16(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint16)(unsafe.Add(a, uint32(c+10))) = uint16(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(Z)
	H = D - j
	if j < H {
		b = b + j
		c = c + 16
		D = H
		goto n
	}
c:
	k = n
	goto a
b:
	return 0
h:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if h+2 <= K {
		s = i
		t = r
		goto j
	}
	L = Fn25406(m, i, h+14)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	e = L
	goto i
k:
	A = l
	B = n
	C = f
	goto m
e:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	goto f
}
func Fn26565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, l, e, f, g, c, h, n, o, p, q, i, r, j, s int32
	var t, k, u int32
	d = 1114113
	if d <= l1 {
		goto e
	}
	b = l1
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l < b {
		goto g
	}
h:
	return 1
e:
	b = d
	goto f
g:
	if l1 <= 24 {
		c = b + 25
		goto b
	}
	if uint32(l1) <= 2500 {
		c = b * 5
		goto b
	}
	e = 1114113
	f = b << 1
	if uint32(e) <= uint32(f) {
		goto i
	}
	g = f
j:
	c = g
b:
	h = Fn25405(m, c<<2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if h == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != l0+52 {
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	goto h
i:
	g = e
	goto j
a:
	return 0
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o|p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i != 0 {
		goto m
	}
n:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto d
	}
	Fn27001(m, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(t)
	return 0
m:
	Fn25407(m, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto n
l:
	Fn25407(m, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26575(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, f, b, l, c, d, g, n, o, h, p, q, e, r int32
	var s, t, u int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i|j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if k&1 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = l0 + 52
	if f != b {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d <= 25 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o <= d+7 {
		goto b
	}
	h = Fn25406(m, c, d<<2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.T0[t].(func(*base.Module, int32))(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
a:
	return l0
d:
	Fn25407(m, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
		goto e
	}
c:
	return 0
f:
	g = d << 2
	if g != 0 {
		goto g
	}
h:
	Fn25407(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	goto b
g:
	base.MemoryCopy(m, b, c, g)
	goto h
}
func Fn26613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, p, q, r, s, j, g, c, t, k, u, v, l, b, h, d int32
	var w, x, n, y, z, e, f, o, A, B, C, D int32
	_, _, _ = q, y, A
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i < p {
		goto b
	}
	q = Fn26564(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	j = base.I32_div_s(s, int32(2))
	if j <= 0 {
		goto c
	}
	g = -1
	c = i
e:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = *(*int32)(unsafe.Add(a, uint32(t+c<<3)))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = *(*int32)(unsafe.Add(a, uint32(u+c<<3+4)))
	l = v - 1
	if k <= l {
		goto f
	}
	f = g
g:
	o = c + 1
	if o != j {
		g = f
		c = o
		goto e
	}
	if f < 0 {
		goto c
	}
	A = Fn26530(m, l0, f, 1114111)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if C&1 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < D {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
b:
	return
a:
	return
f:
	b = g
	h = k - 1
h:
	d = h + 1
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto i
	}
	if b < 0 {
		e = b
		goto d
	}
	y = Fn26530(m, l0, b, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = -1
d:
	if d != l {
		b = e
		h = d
		goto h
	}
	f = e
	goto g
i:
	if b < 0 {
		goto j
	}
	n = b
k:
	e = n
	goto d
j:
	n = d
	goto k
}
func Fn26672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, C, j, e, k, b, c, D, l, n, f, o, p, q, r, s int32
	var E, t, u, F, v, d, w, x, g, h, y, z, A, B, G, H int32
	_ = G
	i = 0
	if i <= l1 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
		if j < 0 {
			e = C
		} else {
			e = j >> 5
		}
		if l1 < e {
			k = l1
		} else {
			k = e
		}
		b = k
	} else {
		b = i
	}
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l2 < 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = c >> 5
		q = D
		r = 0
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		n = c >> 5
		if c < 0 {
			f = l
		} else {
			f = n
		}
		if l2 < f {
			o = l2
		} else {
			o = f
		}
		p = n
		q = l
		r = o
	}
	s = 0
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if t < s {
		u = E
	} else {
		u = t >> 5
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		v = l0 + 6
	} else {
		v = F
	}
	if c < 0 {
		d = q
	} else {
		d = p
	}
	if b < d {
		w = b
	} else {
		w = d
	}
	x = 0
	if x <= b {
		g = w
	} else {
		g = x
	}
	h = r - b
	y = d - g
	if h < y {
		z = h
	} else {
		z = y
	}
	A = 0
	if A <= h {
		B = z
	} else {
		B = A
	}
	G = Fn26644(m, l3, s, u, v, g, B)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		return
	}
	return
}
func Fn26919(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, g, h int64
	var i, j, k, l, n, f, o, p, q, r, s, c, b, t, u, v int32
	var w, x, y, z, d, A, B int32
	_, _ = k, y
	e = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if e <= l1 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	k = m.T0[j].(func(*base.Module, int32, int64, int32) int32)(m, l0, l1, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = n
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t <= b {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u+b<<1))))
	if v&64512 != 56320 {
		goto a
	}
	if b == 0 {
		goto g
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d <= 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A+d<<1-2))))
	if B&64512 != 55296 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d - 1
a:
	return
h:
	f = base.I32_wrap_i64(l1 - e)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o < f {
		goto i
	}
	c = f
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	b = c
	goto f
d:
	g = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if l1 < g {
		goto h
	}
	goto e
b:
	return
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = *(*int32)(unsafe.Add(a, uint32(p)+44))
	r = m.T0[q].(func(*base.Module, int32, int64) int32)(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r
	goto j
g:
	h = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(w)+24))
	y = m.T0[x].(func(*base.Module, int32, int64, int32) int32)(m, l0, h, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn27006(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, d, n, f, g, h, c, o, e, p, q, i, j, k, r int32
	var s, t int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l <= 0 {
		goto a
	}
b:
	return
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b <= -2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < d {
		goto d
	}
	if 1073741824 <= d {
		goto e
	}
	f = 1
	g = d << (uint(f) % 32)
	h = b + f
	if h < g {
		goto f
	}
	c = h
g:
	if 536870912 <= uint32(c) {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = Fn25406(m, o, c<<2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto i
	}
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = q
	j = e
k:
	k = 2
	*(*int32)(unsafe.Add(a, uint32(j+i<<(uint(k)%32)))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(r+s<<(uint(k)%32)))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t + 1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = b
	j = n
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
f:
	c = g
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
i:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return
}
func Fn27013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, p, b, d, q, j, e, f, r, k, s, t, u, v, l, w int32
	var n, x, g, h, y, o, c int32
	i = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q != 0 {
		goto b
	}
	n = -1
	if d <= 0 {
		c = n
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = x
	h = i
c:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y == l1 {
		goto d
	}
	o = h + 1
	if d != o {
		g = g + 4
		h = o
		goto c
	}
	c = n
a:
	m.G0 = b + 16
	return c
b:
	j = -1
	if d <= 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	e = 0
	f = i
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(r+e)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	u = m.T0[s].(func(*base.Module, int32, int32) int32)(m, b+4, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	if u != 0 {
		goto g
	}
	l = f + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l < w {
		e = e + 4
		f = l
		goto e
	}
	c = j
	goto a
f:
	return 0
g:
	c = f
	goto a
d:
	c = h
	goto a
}
func Fn27076(m *base.Module, l0 int32) {
	a := m.M
	var d, k, b, l, c, g, h, e, n, o, p, q, r, s, i, t int32
	var j, u, v, f, w, x int32
	_ = q
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	if l0 == d {
		goto a
	}
	if l0 == 25521520 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if 0 < l {
		goto b
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	Fn27978(m, v)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if f != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn27978(m, x)
	a = m.M
	Fn27978(m, l0)
	a = m.M
a:
	m.G0 = b + 16
	return
b:
	c = d
	g = d
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	e = h + c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if n == 1 {
		goto g
	}
	i = h
h:
	t = *(*int32)(unsafe.Add(a, uint32(i+c+4)))
	Fn27978(m, t)
	a = m.M
	j = g + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j < u {
		c = c + 20
		g = j
		goto f
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, 5, b+12, o)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		i = s
		goto h
	}
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = w
	Fn27978(m, f)
	a = m.M
	goto d
}
func Fn27085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, e, f, g, c, p, h, q, r, i, j, s, t, u, k int32
	var v, w, d, l, x, n int32
	if l0 == 0 {
		goto e
	}
	if l1 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if o != 0 {
		goto b
	}
	b = l0 + 724
	if b != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = 0
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if q != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if j != 0 {
		goto h
	}
	if i != 0 {
		n = 1
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	Fn27076(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = k
	v = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27076(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+280)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = d
	return 1
e:
	return 0
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 24330144 {
		goto i
	}
	g = 256
	c = Fn27977(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c == 0 {
		goto j
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(p)
	h = g
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	goto c
i:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 24330144
	h = 0
	goto k
g:
	Fn27161(m, l0, 8596269, 0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
d:
	return n
l:
	if 2 < uint32(j-4) {
		goto m
	}
	l = 0
	Fn27161(m, l0, 9008316, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = l
	goto d
h:
	if i != 0 {
		goto l
	}
	Fn27161(m, l0, 8510238, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
m:
	return 1
}
func Fn27153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, h, D, f, i, q, b, E, r, F, k, s, c, G, t, u int32
	var l, H, I, v, J, K, L, g, j, w, d, N, x, O, n, y int32
	var e, P, z, A, o, Q, R, B, S, T, p int32
	C = m.G0
	h = C - 16
	m.G0 = h
	switch l1 - 2 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	Fn27078(m, l2+228, 8470986, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto k
	}
e:
	p = -1
f:
	m.G0 = h + 16
	return p
j:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+668))
	g = L + 4
	j = *(*int32)(unsafe.Add(a, uint32(l2)+656))
	if uint32(j) < uint32(g) {
		goto l
	}
	A = 0
m:
	o = A
g:
	if o != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+652))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+668))
	B = 8
	*(*int32)(unsafe.Add(a, uint32(Q+R))) = int32(uint32((l0^base.I32_rotr(l0, int32(16)))&-16711936)>>(uint(B)%32)) ^ base.I32_rotr(l0, B)
	S = *(*int32)(unsafe.Add(a, uint32(l2)+668))
	*(*int32)(unsafe.Add(a, uint32(l2)+668)) = S + 4
	p = 0
	goto f
i:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+668))
	f = D + 2
	i = *(*int32)(unsafe.Add(a, uint32(l2)+656))
	if uint32(i) < uint32(f) {
		goto n
	}
	u = 0
o:
	l = u
h:
	if l != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+652))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+668))
	v = 8
	J = l0<<(uint(v)%32) | int32(uint32(l0&65280)>>(uint(v)%32))
	*(*uint16)(unsafe.Add(a, uint32(H+I))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(l2)+668))
	*(*int32)(unsafe.Add(a, uint32(l2)+668)) = K + 2
	p = 0
	goto f
n:
	q = i
p:
	b = q << 1
	if 0 < b {
		goto q
	}
r:
	if uint32(b) < uint32(f) {
		k = i
		goto a
	}
	if b <= 0 {
		k = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+652))
	r = Fn27980(m, E, b)
	a = m.M
	if r == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+656)) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+652)) = r
	l = 0
	goto h
q:
	if uint32(b) < uint32(f) {
		q = b
		goto p
	}
	goto r
a:
	s = k
t:
	c = s - -8192
	if 0 < c {
		goto u
	}
v:
	if uint32(c) < uint32(f) {
		goto b
	}
	if c <= 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+652))
	t = Fn27980(m, G, c)
	a = m.M
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+656)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+652)) = t
	l = 0
	goto h
s:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+656))
	k = F
	goto a
u:
	if uint32(c) < uint32(f) {
		s = c
		goto t
	}
	goto v
b:
	Fn27193(m, l2+724, 9314235)
	a = m.M
	u = -1
	goto o
l:
	w = j
w:
	d = w << 1
	if 0 < d {
		goto x
	}
y:
	if uint32(d) < uint32(g) {
		n = j
		goto c
	}
	if d <= 0 {
		n = j
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+652))
	x = Fn27980(m, N, d)
	a = m.M
	if x == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+656)) = d
	*(*int32)(unsafe.Add(a, uint32(l2)+652)) = x
	o = 0
	goto g
x:
	if uint32(d) < uint32(g) {
		w = d
		goto w
	}
	goto y
c:
	y = n
A:
	e = y - -8192
	if 0 < e {
		goto B
	}
C:
	if uint32(e) < uint32(g) {
		goto d
	}
	if e <= 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+652))
	z = Fn27980(m, P, e)
	a = m.M
	if z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+656)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+652)) = z
	o = 0
	goto g
z:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+656))
	n = O
	goto c
B:
	if uint32(e) < uint32(g) {
		y = e
		goto A
	}
	goto C
d:
	Fn27193(m, l2+724, 9314235)
	a = m.M
	A = -1
	goto m
k:
	return 0
}
func Fn27184(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, d, q, c, r, s, e, f, t, g, u, v, h, i int32
	var w, x, y, z, A, B, C, D int32
	var j, k, l, E, n, F, G int64
	_, _, _, _, _ = r, u, w, z, C
	o = m.G0
	b = o - 256
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if p&1 == 0 {
		goto b
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 8799456
	C = Fn27316(m, B, 9325895, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = b + 256
	return
b:
	d = b + 240
	q = m.G0
	c = q - 16
	m.G0 = c
	if d != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	e = b + 184
	n = *(*int64)(unsafe.Add(a, uint32(b+232)))
	if 18310926899920143615 <= uint64(n-67908586878892801) {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[5])) = 61
	g = 0
h:
	u = Fn27791(m, b+48, 128, 9051573, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = b + 48
	i = Fn27955(m, h)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(G)
	w = Fn27314(m, i+h, 128-i, 8430026, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	z = Fn27316(m, y, 9355165, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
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
f:
	f = 0
	Fn27785(m, b+216, b+220, f, b+224)
	a = m.M
	F = int64(*(*int32)(unsafe.Add(a, uint32(e)+36)))
	t = Fn27782(m, n+F, e)
	a = m.M
	if f <= t {
		g = e
		goto h
	}
	goto g
a:
	return
}
func Fn27216(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, o, d, h, i, j, p, e, q, f, c, r, b, k, s int32
	var g, t int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	d = *(*int32)(unsafe.Add(a, uint32(o)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == 0 {
		goto f
	}
	i = l0 + 512
	j = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	switch j {
	case 0:
		b = 8922654
		goto a
	default:
	case 3:
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r != -1 {
		g = j
		goto c
	}
	b = 8760000
a:
	k = 0
	Fn27161(m, l0, b, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	g = k
c:
	t = m.G0
	m.G0 = t + 32
	return g
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = 8725040
	goto a
b:
	return 0
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e == 0 {
		goto h
	}
	q = Fn27955(m, e)
	a = m.M
	f = q + 1
	c = Fn27977(m, f)
	a = m.M
	if c == 0 {
		goto d
	}
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, c, e, f)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = c
	if c != 0 {
		g = 3
		goto c
	}
	b = 8397341
	goto a
h:
	b = 8686509
	goto a
}
func Fn27255(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var c, a, g, f, j, k, l, n, e, h, i, b int32
	if l1 <= 0 {
		b = l0
		goto a
	}
	c = l1
	a = l0
c:
	g = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	f = base.I32_extend8_s(g)
	if 0 <= f {
		goto d
	}
	switch g - 142 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if c == 1 {
		b = a
		goto a
	}
	if 93 < uint32((f+95)&255) {
		b = a
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
	if 93 < uint32((n+95)&255) {
		b = a
		goto a
	}
g:
	e = 2
b:
	h = e + a
	i = c - e
	if 0 < i {
		c = i
		a = h
		goto c
	}
	b = h
a:
	return b - l0
d:
	if f == 0 {
		b = a
		goto a
	}
	e = 1
	goto b
f:
	if uint32(c) < 3 {
		b = a
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
	if 93 < uint32((k+95)&255) {
		b = a
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(d, uint32(a)+2)))
	if 94 <= uint32((l+95)&255) {
		b = a
		goto a
	}
	e = 3
	goto b
e:
	if c == 1 {
		b = a
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
	if 193 <= uint32((j+32)&255) {
		goto g
	}
	b = a
	goto a
}
func Fn27284(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, a, c, g, l, n, o, h, i, d, j, k, b int32
	if l1 <= 0 {
		b = l0
		goto a
	}
	f = l1
	a = l0
c:
	c = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	g = base.I32_extend8_s(c)
	if 0 <= g {
		goto d
	}
	if 4 <= uint32(f) {
		goto e
	}
	if f == 1 {
		b = a
		goto a
	}
f:
	if c == 128 {
		b = a
		goto a
	}
	if c == 255 {
		b = a
		goto a
	}
	h = 2
	i = int32(*(*int8)(unsafe.Add(e, uint32(a)+1)))
	if i < -1 {
		d = h
		goto b
	}
	if uint32((i-127)&255) < 193 {
		b = a
		goto a
	}
	d = h
b:
	j = d + a
	k = f - d
	if 0 < k {
		f = k
		a = j
		goto c
	}
	b = j
a:
	return b - l0
d:
	if g == 0 {
		b = a
		goto a
	}
	d = 1
	goto b
e:
	l = int32(*(*uint8)(unsafe.Add(e, uint32(a)+1)))
	if 9 < uint32((l-48)&255) {
		goto f
	}
	if c == 128 {
		b = a
		goto a
	}
	if c == 255 {
		b = a
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(e, uint32(a)+2)))
	if uint32((n+1)&255) < 130 {
		b = a
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(e, uint32(a)+3)))
	if 10 <= uint32((o-48)&255) {
		b = a
		goto a
	}
	d = 4
	goto b
}
func Fn27390(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var k, l, b, T, U, V, W, n, X, Y, Z, o, h, aa, p, ab int32
	var q, ac, ad, ae, af, r, c, s, t, i, u, v, d, w, x, y int32
	var z, A, B, C, D, E, F, G, e, H, f, I, J, ag, K, L int32
	var N, O, P int32
	var g, ah, j, ai, aj, ak, Q, R, S, al int64
	k = 0
	l = m.G0
	b = (l - 128) & -64
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T & 67108863
	U = *(*int32)(unsafe.Add(a, uint32(l3+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	ah = *(*int64)(unsafe.Add(a, uint32(l3+20)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ah
	V = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l3+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(W)>>2) & 67108611
	n = 6
	X = *(*int32)(unsafe.Add(a, uint32(l3+n)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(X)>>4) & 67092735
	Y = *(*int32)(unsafe.Add(a, uint32(l3+9)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(Y)>>(uint(n)%32)) & 66076671
	Z = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(Z)>>8) & 1048575
	Fn27391(m, b, l1, l2)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if j != g {
		o = b - -64
		h = base.I32_wrap_i64(j)
		aa = 1
		*(*uint8)(unsafe.Add(a, uint32(o+h))) = uint8(aa)
		if 15 < uint64(j+1) {
		} else {
			p = 15 - h
			if p == 0 {
			} else {
				base.MemoryFill(m, b+h+65, int32(0), p)
			}
		}
		ab = 1
		*(*uint8)(unsafe.Add(a, uint32(b+80))) = uint8(ab)
		Fn27397(m, b, o, 16)
		a = m.M
	} else {
	}
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(b+52))))
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(b+48))))
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(b+44))))
	q = 20
	ac = *(*int32)(unsafe.Add(a, uint32(b+q)))
	ad = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ae = *(*int32)(unsafe.Add(a, uint32(b+32)))
	af = *(*int32)(unsafe.Add(a, uint32(b+28)))
	r = *(*int32)(unsafe.Add(a, uint32(b+24)))
	c = 26
	s = af + int32(uint32(r)>>(uint(c)%32))
	t = ae + int32(uint32(s)>>(uint(c)%32))
	i = ad + int32(uint32(t)>>(uint(c)%32))
	u = 5
	v = ac + int32(uint32(i)>>(uint(c)%32))*u
	d = 67108863
	w = v & d
	x = w + u
	y = r&d + int32(uint32(v)>>(uint(c)%32))
	z = int32(uint32(x)>>(uint(c)%32)) + y
	A = s & d
	B = int32(uint32(z)>>(uint(c)%32)) + A
	C = t & d
	D = int32(uint32(B)>>(uint(c)%32)) + C
	E = int32(uint32(D)>>(uint(c)%32)) + i&d
	F = E - 67108864
	G = 31
	e = F >> (uint(G) % 32)
	H = int32(uint32(F)>>(uint(G)%32)) - 1
	f = H & d
	I = e&y | f&z
	J = I<<(uint(c)%32) | (f&x | e&w)
	ag = *(*int32)(unsafe.Add(a, uint32(b+40)))
	K = J + ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	L = e&A | f&B
	Q = base.I64_extend_i32_u(base.B2i32(uint32(K) < uint32(J))) + (ak + base.I64_extend_i32_u(int32(uint32(I)>>6)|L<<(uint(q)%32)))
	*(*uint32)(unsafe.Add(a, uint32(l0+4))) = uint32(Q)
	N = 8
	O = e&C | f&D
	P = 12
	R = 32
	S = aj + base.I64_extend_i32_u(O<<14|int32(uint32(L)>>(uint(P)%32))) + int64(uint64(Q)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+N))) = uint32(S)
	al = ai + base.I64_extend_i32_u((H&E|e&i)<<(uint(N)%32)|int32(uint32(O)>>18)) + int64(uint64(S)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+P))) = uint32(al)
	Fn27483(m, b, 88)
	a = m.M
	m.G0 = l
	return 0
}
func Fn27564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, F, e, g, h, o, p, c, q, G, i, b, d, H, I, J int32
	var r, K, L, s, t, N, u, O, P, v, w, Q, R, j, x, S int32
	var T, U, V, W, y, f, X, Y, z int32
	var A, B, Z, k, C, aa, l, D, ab, E int64
	n = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	g = e + 12
	A = 4
	if g == 0 {
		goto i
	}
	p = Fn27977(m, 24)
	a = m.M
	if p == 0 {
		i = n
		goto b
	}
	c = p
	q = g
j:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(base.B2i32(g == 0))
	i = c
b:
	b = i
k:
	if b == 0 {
		goto l
	}
	if l1 != 0 {
		goto m
	}
n:
	f = 0
a:
	if b != 0 {
		goto o
	}
p:
	z = f
q:
	m.G0 = e + 16
	return z
i:
	h = Fn27977(m, base.I32_wrap_i64(A))
	a = m.M
	if h == 0 {
		i = n
		goto b
	}
	o = Fn27977(m, 24)
	a = m.M
	if o != 0 {
		c = o
		q = h
		goto j
	}
	Fn27978(m, h)
	a = m.M
	b = 0
	goto k
l:
	z = -1
	goto q
m:
	d = l1
r:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l2&768&H == 0 {
		goto c
	}
	B = 0
	Z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(Z) < uint64(B) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(J)
t:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if K != 1 {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(k) {
		goto d
	}
	C = k + 2
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(C) <= uint64(aa) {
		goto u
	}
d:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
e:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if O != 1 {
		goto f
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(l) {
		goto f
	}
	D = l + 2
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(D) <= uint64(ab) {
		goto v
	}
f:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
g:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R == 0 {
		goto w
	}
	x = -1
	S = Fn27591(m, l0, e+12, 4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	if S < 0 {
		f = x
		goto a
	}
	E = int64(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if E == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = Fn27591(m, l0, U, E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto h
	}
	if V < 0 {
		f = x
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y != 0 {
		d = y
		goto r
	}
	goto n
s:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(I)
	goto t
u:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	t = s + base.I32_wrap_i64(k)
	N = int32(uint32(r) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(r)
	goto e
v:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	w = v + base.I32_wrap_i64(l)
	Q = int32(uint32(u) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(u)
	goto g
w:
	j = l0 + 8
	if j != 0 {
		goto x
	}
y:
	f = -1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 20
	goto y
h:
	return 0
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if X == 1 {
		goto z
	}
A:
	Fn27978(m, b)
	a = m.M
	goto p
z:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, Y)
	a = m.M
	goto A
}
func Fn27838(m *base.Module, l0 float32) float32 {
	a := m.M
	var c int32
	var d, e, f float32
	var k, l, g, h, i, b, n, o float64
	var j, p int64
	c = int32(uint32(base.I32_reinterpret_f32(l0))>>20) & 2047
	if uint32(c) < 1067 {
		goto a
	}
	if base.F32_eq(l0, math.Float32frombits(uint32(0xff800000))) != 0 {
		f = float32(0)
		goto b
	}
	if 2040 <= uint32(c) {
		goto c
	}
	if base.F32_gt(l0, float32(88.72283)) != 0 {
		goto d
	}
	if base.F32_lt(l0, float32(-103.97208)) == 0 {
		goto a
	}
	e = float32(2.524355e-29)
	return base.F32_mul(e, e)
b:
	return f
a:
	k = *(*float64)(unsafe.Add(a, _consts[136]))
	l = *(*float64)(unsafe.Add(a, _consts[137]))
	g = base.F64_mul(l, base.F64_promote_f32(l0))
	h = *(*float64)(unsafe.Add(a, _consts[138]))
	i = base.F64_add(g, h)
	b = base.F64_sub(g, base.F64_sub(i, h))
	n = *(*float64)(unsafe.Add(a, _consts[139]))
	o = *(*float64)(unsafe.Add(a, _consts[140]))
	j = base.I64_reinterpret_f64(i)
	p = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(j)&31<<3)+uint32(_consts[141])))
	f = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(k, b), n), base.F64_mul(b, b)), base.F64_add(base.F64_mul(o, b), float64(1))), base.F64_reinterpret_i64(j<<47+p)))
	goto b
c:
	return base.F32_add(l0, l0)
d:
	d = float32(1.5845633e+29)
	return base.F32_mul(d, d)
}
func Fn27856(m *base.Module, l0 float64) float64 {
	var i, d, U, v, w, V, a, F, W, j, X, Y, Z, r, aa, ab float64
	var G, ac, ad, ae, H, k, e, af, x, y, ag, b, I, ah, l, ai float64
	var aj, ak, s, al, am, J, an, ao, ap, K, g, f, aq, z, A, ar float64
	var c, L, as, n, at, au, av, t, aw, ax, M, ay, az, aA, N, h float64
	var u, aB float64
	var B, O, P, Q int64
	var C, aC, R, o, D, aD, S, p, E, aE, T, q int32
	i = base.F64_abs(l0)
	B = base.I64_reinterpret_f64(i)
	if 4603122931675955200 <= uint64(B) {
		goto n
	}
	if 4598272728187797504 <= uint64(B) {
		goto o
	}
	if uint64(B) < 4503599627370496 {
		u = i
		goto d
	}
	f = base.F64_mul(i, float64(-2))
	Q = base.I64_reinterpret_f64(f)
	E = base.I32_wrap_i64(int64(uint64(Q)>>32)) & 2147483647
	if 1078159482 <= uint32(E) {
		goto p
	}
	if uint32(E) < 1071001155 {
		goto q
	}
	if 1072734897 < uint32(E) {
		goto e
	}
	if 0 <= Q {
		goto r
	}
	T = -1
	z = float64(-1.9082149292705877e-10)
	A = base.F64_add(f, float64(0.6931471803691238))
f:
	ar = base.F64_sub(A, z)
	c = ar
	q = T
	L = base.F64_sub(base.F64_sub(A, ar), z)
s:
	as = base.F64_mul(c, float64(0.5))
	n = base.F64_mul(c, as)
	at = base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	au = base.F64_sub(float64(3), base.F64_mul(at, as))
	av = base.F64_mul(n, base.F64_div(base.F64_sub(at, au), base.F64_sub(float64(6), base.F64_mul(c, au))))
	if q == 0 {
		goto t
	}
	t = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(av, L)), L), n)
	switch q + 1 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	ax = base.F64_reinterpret_i64(base.I64_extend_i32_u(q+1023) << 52)
	if 57 <= uint32(q) {
		goto w
	}
	az = base.F64_reinterpret_i64(base.I64_extend_i32_u(q^1023) << 52)
	if uint32(q) <= 19 {
		goto x
	}
	aA = base.F64_add(base.F64_sub(c, base.F64_add(t, az)), float64(1))
y:
	N = base.F64_mul(aA, ax)
g:
	h = N
a:
	u = base.F64_div(base.F64_neg(h), base.F64_add(h, float64(2)))
d:
	if base.I64_reinterpret_f64(l0) < 0 {
		goto z
	}
	aB = u
A:
	return aB
n:
	if 4626322721511309312 <= uint64(B) {
		goto B
	}
	d = base.F64_add(i, i)
	O = base.I64_reinterpret_f64(d)
	C = base.I32_wrap_i64(int64(uint64(O)>>32)) & 2147483647
	if 1078159482 <= uint32(C) {
		goto C
	}
	if uint32(C) < 1071001155 {
		goto D
	}
	if 1072734897 < uint32(C) {
		goto h
	}
	if 0 <= O {
		goto E
	}
	R = -1
	v = float64(-1.9082149292705877e-10)
	w = base.F64_add(d, float64(0.6931471803691238))
i:
	V = base.F64_sub(w, v)
	a = V
	o = R
	F = base.F64_sub(base.F64_sub(w, V), v)
F:
	W = base.F64_mul(a, float64(0.5))
	j = base.F64_mul(a, W)
	X = base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	Y = base.F64_sub(float64(3), base.F64_mul(X, W))
	Z = base.F64_mul(j, base.F64_div(base.F64_sub(X, Y), base.F64_sub(float64(6), base.F64_mul(a, Y))))
	if o == 0 {
		goto G
	}
	r = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(Z, F)), F), j)
	switch o + 1 {
	case 0:
		goto H
	default:
	case 2:
		goto I
	}
	ab = base.F64_reinterpret_i64(base.I64_extend_i32_u(o+1023) << 52)
	if 57 <= uint32(o) {
		goto J
	}
	ad = base.F64_reinterpret_i64(base.I64_extend_i32_u(o^1023) << 52)
	if uint32(o) <= 19 {
		goto K
	}
	ae = base.F64_add(base.F64_sub(a, base.F64_add(r, ad)), float64(1))
L:
	H = base.F64_mul(ae, ab)
j:
	k = H
b:
	u = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(k, float64(2))))
	goto d
B:
	u = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), i), float64(1))
	goto d
D:
	if uint32(C) < 1016070144 {
		H = d
		goto j
	}
	a = d
	o = 0
	F = float64(0)
	goto F
h:
	aC = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), d)))
	U = base.F64_convert_i32_s(aC)
	R = aC
	v = base.F64_mul(U, float64(1.9082149292705877e-10))
	w = base.F64_add(d, base.F64_mul(U, float64(-0.6931471803691238)))
	goto i
C:
	if base.F64_ne(d, d) != 0 {
		H = d
		goto j
	}
	if O < 0 {
		goto M
	}
	if base.F64_gt(d, float64(709.782712893384)) == 0 {
		goto h
	}
	k = base.F64_mul(d, float64(8.98846567431158e+307))
	goto b
M:
	k = float64(-1)
	goto b
E:
	R = 1
	v = float64(1.9082149292705877e-10)
	w = base.F64_add(d, float64(-0.6931471803691238))
	goto i
G:
	k = base.F64_sub(a, base.F64_sub(base.F64_mul(a, Z), j))
	goto b
I:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto N
	}
	aa = base.F64_sub(a, r)
	k = base.F64_add(base.F64_add(aa, aa), float64(1))
	goto b
H:
	k = base.F64_add(base.F64_mul(base.F64_sub(a, r), float64(0.5)), float64(-0.5))
	goto b
N:
	k = base.F64_mul(base.F64_sub(r, base.F64_add(a, float64(0.5))), float64(-2))
	goto b
J:
	G = base.F64_add(base.F64_sub(a, r), float64(1))
	if o == 1024 {
		goto O
	}
	ac = base.F64_mul(G, ab)
P:
	k = base.F64_add(ac, float64(-1))
	goto b
O:
	ac = base.F64_mul(base.F64_add(G, G), float64(8.98846567431158e+307))
	goto P
K:
	ae = base.F64_add(base.F64_sub(float64(1), ad), base.F64_sub(a, r))
	goto L
o:
	e = base.F64_add(i, i)
	P = base.I64_reinterpret_f64(e)
	D = base.I32_wrap_i64(int64(uint64(P)>>32)) & 2147483647
	if 1078159482 <= uint32(D) {
		goto Q
	}
	if uint32(D) < 1071001155 {
		goto R
	}
	if 1072734897 < uint32(D) {
		goto k
	}
	if 0 <= P {
		goto S
	}
	S = -1
	x = float64(-1.9082149292705877e-10)
	y = base.F64_add(e, float64(0.6931471803691238))
l:
	ag = base.F64_sub(y, x)
	b = ag
	p = S
	I = base.F64_sub(base.F64_sub(y, ag), x)
T:
	ah = base.F64_mul(b, float64(0.5))
	l = base.F64_mul(b, ah)
	ai = base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aj = base.F64_sub(float64(3), base.F64_mul(ai, ah))
	ak = base.F64_mul(l, base.F64_div(base.F64_sub(ai, aj), base.F64_sub(float64(6), base.F64_mul(b, aj))))
	if p == 0 {
		goto U
	}
	s = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(ak, I)), I), l)
	switch p + 1 {
	case 0:
		goto V
	default:
	case 2:
		goto W
	}
	am = base.F64_reinterpret_i64(base.I64_extend_i32_u(p+1023) << 52)
	if 57 <= uint32(p) {
		goto X
	}
	ao = base.F64_reinterpret_i64(base.I64_extend_i32_u(p^1023) << 52)
	if uint32(p) <= 19 {
		goto Y
	}
	ap = base.F64_add(base.F64_sub(b, base.F64_add(s, ao)), float64(1))
Z:
	K = base.F64_mul(ap, am)
m:
	g = K
c:
	u = base.F64_div(g, base.F64_add(g, float64(2)))
	goto d
R:
	if uint32(D) < 1016070144 {
		K = e
		goto m
	}
	b = e
	p = 0
	I = float64(0)
	goto T
k:
	aD = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(e, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), e)))
	af = base.F64_convert_i32_s(aD)
	S = aD
	x = base.F64_mul(af, float64(1.9082149292705877e-10))
	y = base.F64_add(e, base.F64_mul(af, float64(-0.6931471803691238)))
	goto l
Q:
	if base.F64_ne(e, e) != 0 {
		K = e
		goto m
	}
	if P < 0 {
		goto aa
	}
	if base.F64_gt(e, float64(709.782712893384)) == 0 {
		goto k
	}
	g = base.F64_mul(e, float64(8.98846567431158e+307))
	goto c
aa:
	g = float64(-1)
	goto c
S:
	S = 1
	x = float64(1.9082149292705877e-10)
	y = base.F64_add(e, float64(-0.6931471803691238))
	goto l
U:
	g = base.F64_sub(b, base.F64_sub(base.F64_mul(b, ak), l))
	goto c
W:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto ab
	}
	al = base.F64_sub(b, s)
	g = base.F64_add(base.F64_add(al, al), float64(1))
	goto c
V:
	g = base.F64_add(base.F64_mul(base.F64_sub(b, s), float64(0.5)), float64(-0.5))
	goto c
ab:
	g = base.F64_mul(base.F64_sub(s, base.F64_add(b, float64(0.5))), float64(-2))
	goto c
X:
	J = base.F64_add(base.F64_sub(b, s), float64(1))
	if p == 1024 {
		goto ac
	}
	an = base.F64_mul(J, am)
ad:
	g = base.F64_add(an, float64(-1))
	goto c
ac:
	an = base.F64_mul(base.F64_add(J, J), float64(8.98846567431158e+307))
	goto ad
Y:
	ap = base.F64_add(base.F64_sub(float64(1), ao), base.F64_sub(b, s))
	goto Z
q:
	if uint32(E) < 1016070144 {
		N = f
		goto g
	}
	c = f
	q = 0
	L = float64(0)
	goto s
e:
	aE = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(f, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), f)))
	aq = base.F64_convert_i32_s(aE)
	T = aE
	z = base.F64_mul(aq, float64(1.9082149292705877e-10))
	A = base.F64_add(f, base.F64_mul(aq, float64(-0.6931471803691238)))
	goto f
p:
	if base.F64_ne(f, f) != 0 {
		N = f
		goto g
	}
	if Q < 0 {
		goto ae
	}
	if base.F64_gt(f, float64(709.782712893384)) == 0 {
		goto e
	}
	h = base.F64_mul(f, float64(8.98846567431158e+307))
	goto a
ae:
	h = float64(-1)
	goto a
r:
	T = 1
	z = float64(1.9082149292705877e-10)
	A = base.F64_add(f, float64(-0.6931471803691238))
	goto f
t:
	h = base.F64_sub(c, base.F64_sub(base.F64_mul(c, av), n))
	goto a
v:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto af
	}
	aw = base.F64_sub(c, t)
	h = base.F64_add(base.F64_add(aw, aw), float64(1))
	goto a
u:
	h = base.F64_add(base.F64_mul(base.F64_sub(c, t), float64(0.5)), float64(-0.5))
	goto a
af:
	h = base.F64_mul(base.F64_sub(t, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
w:
	M = base.F64_add(base.F64_sub(c, t), float64(1))
	if q == 1024 {
		goto ag
	}
	ay = base.F64_mul(M, ax)
ah:
	h = base.F64_add(ay, float64(-1))
	goto a
ag:
	ay = base.F64_mul(base.F64_add(M, M), float64(8.98846567431158e+307))
	goto ah
x:
	aA = base.F64_add(base.F64_sub(float64(1), az), base.F64_sub(c, t))
	goto y
z:
	aB = base.F64_neg(u)
	goto A
}
func Fn27935(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, q, c, i, j, k int64
	var l, n, d, r, s, t, e, o, b, f, g, p int32
	h = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = q + base.I64_extend_i32_s(l-n)
	if base.B2i32(h != 0)&base.B2i32(h <= c) == 0 {
		goto b
	}
	e = l
	o = n
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = c + base.I64_extend_i32_s(o-e)
	return -1
d:
	i = c + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if j == 0 {
		g = f
		goto a
	}
	k = j - i
	if base.I64_extend_i32_s(f-b) <= k {
		g = f
		goto a
	}
	g = b + base.I32_wrap_i64(k)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = i + base.I64_extend_i32_s(p-b)
	if uint32(b) <= uint32(p) {
		goto e
	}
f:
	return d
b:
	d = Fn27891(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	if 0 <= d {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = t
	o = s
	goto c
g:
	return 0
e:
	*(*uint8)(unsafe.Add(a, uint32(b-1))) = uint8(d)
	goto f
}
func Fn27962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, d, t, e, f, l, u, n, o, p, g, h, v, i, q int32
	var j, k, r, w int32
	var c int64
	s = m.G0
	b = s - 32
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if t != 0 {
		goto c
	}
	k = 0
d:
	r = k + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k))))
	if w == d {
		k = r
		goto d
	}
	return r - 1
b:
	return 0
c:
	e = l1 + 1
	f = d
e:
	l = b + int32(uint32(f)>>3)&28
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(int64(u) | int64(n<<(uint(f)%32)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != 0 {
		e = e + n
		f = o
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 0 {
		j = l0
		goto a
	}
	g = l0
	h = p
f:
	v = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(h)>>3)&28)))
	if int32(uint32(v)>>(uint(h)%32))&1 == 0 {
		j = g
		goto a
	}
	i = g + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != 0 {
		g = i
		h = q
		goto f
	}
	j = i
a:
	return j - l0
}
