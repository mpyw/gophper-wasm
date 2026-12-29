//go:build !arm64 && !amd64

package p182

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p181"
	"math"
	"unsafe"
)

func Fn157(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, c, n, d, o, e, f, p, g, h, i, j, q, r, s int32
	var t, u, v, w, x, k, y int32
	_ = t
	l = m.G0
	b = l - 16
	m.G0 = b
	c = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != c {
		goto c
	}
	f = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 7 {
		goto d
	}
	g = 6
	h = f
	i = 9
	j = 1
e:
	Fn9530(m, i, j, 0, g, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Fn9574(m, l1, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v - 8
	w = Fn158(m, b+12, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	k = 0
	Fn11878(m, k, 8491776, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
c:
	d = 1
	Fn9529(m, d, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = 0
		g = e
		h = 0
		i = c
		j = e
		goto e
	}
a:
	return
}
func Fn159(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, c, n, d, o, e, f, p, g, h, i, j, q, r, s int32
	var t, u, v, w, x, k, y int32
	_ = t
	l = m.G0
	b = l - 16
	m.G0 = b
	c = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != c {
		goto c
	}
	f = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 7 {
		goto d
	}
	g = 6
	h = f
	i = 9
	j = 1
e:
	Fn9530(m, i, j, 0, g, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Fn9574(m, l1, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v - 8
	w = Fn158(m, b+12, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	k = 0
	Fn11878(m, k, 8491864, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
c:
	d = 1
	Fn9529(m, d, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = 0
		g = e
		h = 0
		i = c
		j = e
		goto e
	}
a:
	return
}
func Fn162(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, c, p, d, q, e, f, r, g, h, i, j, s, k, t int32
	var l, u, v, n, w, x int32
	o = m.G0
	b = o - 16
	m.G0 = b
	c = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != c {
		goto c
	}
	f = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 7 {
		goto d
	}
	g = f
	h = 9
	i = 6
	j = 1
e:
	Fn9530(m, h, j, 0, i, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	k = l0 + 16
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t - 8
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	u = Fn158(m, b+12, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	Fn163(m, k, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
c:
	d = 1
	Fn9529(m, d, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = 0
		g = e
		h = c
		i = 0
		j = e
		goto e
	}
a:
	return
f:
	n = 0
	Fn11878(m, n, 8491776, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn165(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, c, p, d, q, e, f, r, g, h, i, j, s, k, t int32
	var l, u, v, n, w, x int32
	o = m.G0
	b = o - 16
	m.G0 = b
	c = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != c {
		goto c
	}
	f = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 7 {
		goto d
	}
	g = f
	h = 9
	i = 6
	j = 1
e:
	Fn9530(m, h, j, 0, i, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	k = l0 + 16
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t - 8
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	u = Fn158(m, b+12, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	Fn163(m, k, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
c:
	d = 1
	Fn9529(m, d, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = 0
		g = e
		h = c
		i = 0
		j = e
		goto e
	}
a:
	return
f:
	n = 0
	Fn11878(m, n, 8491864, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn176(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, q, g, r, b, s, t, h, i, u, j, k, l, n, v int32
	var c, o, p, w, x, y, d, z int32
	e = 0
	f = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != f {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 6 {
		goto e
	}
	h = 1
	i = Fn9547(m, b, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto b
	}
	j = 9
	k = b
	l = h
	n = 4
f:
	Fn9530(m, j, l, 0, n, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	return
b:
	o = 16
	p = l0 + o
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = Fn175(m, p, c+o, w, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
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
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	c = t
	goto b
}
func Fn180(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l, n, o, p, c, q int32
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if g == 8 {
		goto b
	}
	d = 0
c:
	j = Fn9566(m, f, d, 9067960, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto d
	}
e:
	m.G0 = b + 32
	return
b:
	d = l0 + 16
	goto c
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn181(m, l, n, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto e
}
func Fn182(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l, n, o, p, c, q int32
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if g == 8 {
		goto b
	}
	d = 0
c:
	j = Fn9566(m, f, d, 9067960, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto d
	}
e:
	m.G0 = b + 32
	return
b:
	d = l0 + 16
	goto c
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn181(m, l, n, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto e
}
func Fn366(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, d, i, j, k, l, c, n, e, o, p, q int32
	var f int64
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if g != 0 {
		goto d
	}
e:
	return 0
d:
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	d = h - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&-1008 != 0 {
		goto c
	}
	Fn11215(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	Fn9628(m, 25528284)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p&-1008 != 0 {
		goto b
	}
	Fn11215(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, _consts[6])) = f
	*(*int64)(unsafe.Add(a, _consts[3])) = f
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	goto e
f:
	Fn11600(m, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return 0
g:
	Fn11600(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn370(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, c, i, b, j, k, l, n, o, p, q, e, r, f, s int32
	var d int64
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	f = c
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
a:
	s = m.G0
	m.G0 = s + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	b = m.T0[i].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	if b == 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 18
	l = Fn12689(m, 8874834)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l
	p = Fn12689(m, 8709409)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
		f = e
		goto e
	}
b:
	return
}
func Fn390(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, g, q, r, s, h, c, d, t, i, u, v, w int32
	var x, y, j, k, e, l, f, z int32
	_ = w
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	if g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
a:
	m.G0 = b + 16
	return
c:
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	r = Fn11264(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = c
	if c != 0 {
		goto e
	}
	d = 0
f:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	if t != 0 {
		goto a
	}
	i = d
g:
	Fn389(m, b, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = Fn11308(m, v, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	j = y + 24
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	if e != 0 {
		goto i
	}
	l = 0
j:
	f = l
k:
	if f == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	if z == 0 {
		i = f
		goto g
	}
	goto a
e:
	d = c + 8
	goto f
h:
	f = 0
	goto k
i:
	l = e + 8
	goto j
}
func Fn392(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, r, f, g, h, i, j, k, s, l, n, o, p, t int32
	var b, u, v, q int32
	_ = u
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(c) {
		goto c
	}
	f = 1
	if c == 0 {
		b = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g == 3 {
		b = f
		goto a
	}
	h = 2
	if g == h {
		goto d
	}
	i = 1
	j = l0 + 48
	k = Fn9550(m, j, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if k != 2 {
		goto e
	}
	l = j
	n = 9
	o = i
	p = h
f:
	Fn9530(m, n, o, 0, p, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return
a:
	u = 25528304
	v = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(b)
	if v != 0 {
		goto g
	}
	q = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	return
e:
	b = base.B2i32(k != 0)
	goto a
d:
	b = 0
	goto a
c:
	d = 1
	e = 0
	Fn9529(m, e, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		l = e
		n = d
		o = 0
		p = 0
		goto f
	}
b:
	return
g:
	q = 3
	goto h
}
func Fn414(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, k, a, d, h, e, i, f, j, b int32
	g = 0
	k = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if 9 < uint32((k-48)&255) {
		b = g
		goto a
	}
	a = l0 + 1
b:
	d = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if d == 0 {
		goto c
	}
	if uint32((d-48)&255) < 10 {
		a = a + 1
		goto b
	}
	if 25 < uint32((d&223-65)&255) {
		b = g
		goto a
	}
c:
	*(*int32)(unsafe.Add(c, uint32(l1))) = a
	h = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if h == 0 {
		b = 1
		goto a
	}
	e = a + 1
	i = h
d:
	f = base.B2i32(uint32((i&223-65)&255) < 26)
	if f == 0 {
		b = f
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if j != 0 {
		e = e + 1
		i = j
		goto d
	}
	b = f
a:
	return b
}
func Fn428(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, f, k, l, n, d, o, e, b, c, p, g, q int32
	_ = l
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if f == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+716))
	if d == 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = o
f:
	b = Fn28022(m, e)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(q)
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
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = Fn9987(m, k, 8892710, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
e:
	e = 9247697
	goto f
g:
	base.MemoryCopy(m, g, e, b)
	goto h
}
func Fn522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, j, k, l, d, n, o, p, q, r, c, s, t, e, u, b int32
	var f, v, g, w, h, x int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i == 8 {
		goto d
	}
	d = 0
e:
	if d != 0 {
		goto f
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if r == 6 {
		goto g
	}
	e = Fn11650(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e != 0 {
		b = e
		goto b
	}
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	d = base.B2i32(k == l)
	goto e
f:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o-8)))
	return p
b:
	f = Fn520(m, b, l2, l3, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	h = w - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto c
	}
	if g&128 != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	return f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		b = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	b = c
	goto b
a:
	return 0
h:
	Fn28045(m, b)
	a = m.M
	return f
}
func Fn682(m *base.Module, l0 int32) {
	a := m.M
	var c, b, h, j, d, k, e, i, l, f, n, g, o, p, q, r int32
	var s, t, u int32
	c = m.G0
	b = c + -64
	m.G0 = b
	h = 11
	j = Fn617(m, h, 0)
	a = m.M
	d = Fn28044(m, j+1)
	a = m.M
	k = Fn617(m, h, d)
	a = m.M
	if k != 0 {
		goto b
	}
	Fn28045(m, d)
	a = m.M
	e = 0
c:
	i = 10
	l = Fn617(m, i, 0)
	a = m.M
	f = Fn28044(m, l+1)
	a = m.M
	n = Fn617(m, i, f)
	a = m.M
	if n != 0 {
		goto d
	}
	Fn28045(m, f)
	a = m.M
	g = 0
e:
	Fn7601(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8447865
	Fn7603(m, 2, c+-16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8671386
	Fn7603(m, 2, c+-32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn28045(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8671537
	Fn7603(m, 2, c+-48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn28045(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8677031
	*(*int32)(unsafe.Add(a, uint32(b))) = 8447634
	Fn7603(m, 2, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9033(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.G0 = b - -64
	return
b:
	e = d
	goto c
d:
	g = f
	goto e
a:
	return
}
func Fn766(m *base.Module) int32 {
	a := m.M
	var f, g, h, i, j, k, l, n, b, o, p, q, c, r, s, d int32
	var t, e int32
	f = *(*int32)(unsafe.Add(a, _consts[13]))
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if g != 1 {
		e = 0
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if h != 7 {
		goto d
	}
e:
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	b = Fn11258(m, n, 9098484, 20)
	a = m.M
	if b == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o != 6 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	c = q + 16
	r = Fn28030(m, c, 8628604)
	a = m.M
	if r != 0 {
		goto h
	}
	s = Fn28030(m, c, 8791784)
	a = m.M
	if s == 0 {
		goto a
	}
	d = 15
i:
	*(*int32)(unsafe.Add(a, _consts[13])) = d
a:
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	e = t
c:
	return e
d:
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+292))
	k = Fn9860(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	goto e
b:
	return 0
f:
	Fn11647(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto g
h:
	d = 31
	goto i
}
func Fn812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, e, b, j, o, k, c, d, p, f, g, q, r, h, s, t int32
	var u, l, n, v int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l1
	b = l2
	j = 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	k = 2147483647
	if uint32(k) <= uint32(b) {
		goto e
	}
	c = b
f:
	d = Fn13376(m, o, e, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	if g == f {
		h = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if q != 7247 {
		h = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+76))
	h = r
b:
	if h != 0 {
		goto g
	}
h:
	if d < 0 {
		goto i
	}
	l = d + j
	n = b - c
	if n != 0 {
		goto j
	}
c:
	return l
e:
	c = k
	goto f
a:
	return 0
g:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	t = s | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(t)
	goto h
i:
	Fn811(m, l0, c, 8949888)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return d
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if v&8 == 0 {
		e = e + d
		b = n
		j = l
		goto d
	}
	goto c
	goto c
}
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, d, c, r, j, e, f, g, k, l, n, h, o, i int32
	var s, t, u, v, w, x int32
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	d = *(*int32)(unsafe.Add(a, uint32(q)+92))
	if l1 == d {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == r {
		goto e
	}
f:
	if c != 5 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if s^1818321779|(t^101) != 0 {
		goto b
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11878(m, 0, 9032678, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
g:
	m.G0 = b + 16
	return
b:
	Fn11573(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	goto g
e:
	j = 16
	e = 0
	if c == e {
		i = e
		goto d
	}
	f = l1 + j
	g = d + j
	k = c
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l == n {
		goto i
	}
	i = l - n
d:
	if i == 0 {
		goto a
	}
	goto f
i:
	h = 1
	o = k - h
	if o != 0 {
		f = f + h
		g = g + h
		k = o
		goto h
	}
	i = e
	goto d
c:
	return
}
func Fn975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, d, e, f, p, g, h, q, r, s, i, b, t, u, c, v int32
	var w, j, x, y, k, l, n int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e == 10 {
		goto d
	}
	g = l0
	h = e
e:
	switch h&255 - 2 {
	case 0, 1, 16:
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
	case 7:
		goto l
	case 8, 9, 13, 15:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 14:
		goto q
	case 17:
		goto r
	default:
		i = 8710982
	}
s:
	b = i
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn8929(m, 0, 8192, 8802729, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u == 4 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	return
f:
	i = 8705109
	goto s
m:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b = 8493992
	goto a
q:
	b = 8896023
	goto a
p:
	b = 8891287
	goto a
j:
	b = 8414685
	goto a
o:
	b = 8839066
	goto a
n:
	b = 8839331
	goto a
l:
	b = 8869551
	goto a
i:
	b = 8758555
	goto a
h:
	b = 8494133
	goto a
g:
	b = 8459864
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b = s + 16
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = p
	goto e
c:
	return
t:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(c) <= 255 {
		goto u
	}
	if 4294967168 <= uint32(c) {
		goto v
	}
	if 0 <= c {
		goto w
	}
	if l4 != 0 {
		goto x
	}
	n = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto b
u:
	v = m.T0[l2].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if v != 0 {
		goto z
	}
	j = 2
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto b
z:
	j = 3
	goto A
v:
	x = m.T0[l2].(func(*base.Module, int32) int32)(m, c+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x != 0 {
		goto B
	}
	k = 2
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto b
B:
	k = 3
	goto C
w:
	if l3 != 0 {
		goto D
	}
	l = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto b
D:
	l = 3
	goto E
x:
	n = 3
	goto y
}
func Fn1171(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, e, k, l, n, o, p, f, q, r int32
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	i = Fn9565(m, h, 8702610, b+16)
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
	f = Fn1170(m, o, d, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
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
	Fn1206(m, 13, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1236(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, c, d, n, o, p, q, r, s int32
	var t, e, u, v int32
	_ = r
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	h = Fn9565(m, g, 9067644, b+16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = c - 16
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		goto d
	}
	r = Fn9574(m, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1449(m, d, t-16, e, u, e, 9908056)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9538(m, 1, 8751287, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn11878(m, 0, 9036108, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, y, c, d, z, Y, A, Z, B, e, C, f, aa, g, D int32
	var E, h, i, F, ab, G, ac, H, j, I, k, ad, l, J, K, n int32
	var o, L, ae, N, af, O, p, P, q, ag, Q, R, S, T, r, s int32
	var U, ah, V, ai, W, t, X, u, b, v int32
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w == 11 {
		goto h
	}
	g = w
i:
	if g == 10 {
		goto j
	}
	l = g
k:
	if l == 9 {
		goto l
	}
	Q = l
m:
	R = -1
	if Q != 8 {
		v = R
		goto b
	}
	S = l1 + 16
	T = 8884569
	if S == T {
		goto n
	}
	r = S
	s = T
	U = 8
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[18]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[18]))))
	if V == W {
		goto p
	}
	u = V - W
c:
	if u != 0 {
		v = R
		goto b
	}
	b = 4
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	v = 0
b:
	return v
h:
	x = l1 + 16
	y = 8674942
	if x == y {
		goto q
	}
	c = x
	d = y
	z = 11
r:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[18]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[18]))))
	if A == B {
		goto s
	}
	f = A - B
d:
	if f == 0 {
		b = 1
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = aa
	goto i
q:
	f = 0
	goto d
t:
	f = 0
	goto d
s:
	e = 1
	C = z - e
	if C != 0 {
		c = c + e
		d = d + e
		z = C
		goto r
	}
	goto t
j:
	D = l1 + 16
	E = 8674931
	if D == E {
		goto u
	}
	h = D
	i = E
	F = 10
v:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[18]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[18]))))
	if G == H {
		goto w
	}
	k = G - H
e:
	if k == 0 {
		b = 2
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = ad
	goto k
u:
	k = 0
	goto e
x:
	k = 0
	goto e
w:
	j = 1
	I = F - j
	if I != 0 {
		h = h + j
		i = i + j
		F = I
		goto v
	}
	goto x
l:
	J = l1 + 16
	K = 8884912
	if J == K {
		goto y
	}
	n = J
	o = K
	L = 9
z:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[18]))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[18]))))
	if N == O {
		goto A
	}
	q = N - O
f:
	if q == 0 {
		b = 3
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = ag
	goto m
y:
	q = 0
	goto f
B:
	q = 0
	goto f
A:
	p = 1
	P = L - p
	if P != 0 {
		n = n + p
		o = o + p
		L = P
		goto z
	}
	goto B
n:
	u = 0
	goto c
g:
	u = 0
	goto c
p:
	t = 1
	X = U - t
	if X != 0 {
		r = r + t
		s = s + t
		U = X
		goto o
	}
	goto g
	goto g
}
func Fn1294(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, p, b, e, q, f, r, c, s, t, g, h, u, i, j, k int32
	var l, v, n, w, x, o, y, z int32
	d = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	e = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != e {
		goto d
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 6 {
		goto e
	}
	g = 1
	h = Fn9547(m, c, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h != 0 {
		n = h
		goto c
	}
	i = 9
	j = c
	k = g
	l = 4
f:
	Fn9530(m, i, k, 0, l, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn1295(m, b+8, n, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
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
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	n = t
	goto c
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1511(m, o, l1, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1345(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, d, e, l, n, o, p int32
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	h = Fn9565(m, g, 9053373, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if l != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1451(m, c, n, o, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	return
b:
	return
}
func Fn1382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, p, b, q, r, e, s, j, k, f, g, l, t, c, h int32
	var u, n, o int32
	d = 0
	if l0 == d {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	b = p
a:
	if b == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 18 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if f == 0 {
		goto b
	}
	g = 0
	if f == g {
		c = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		c = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	c = t
c:
	if c == 0 {
		goto b
	}
	h = c
f:
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch u - 9 {
	case 0, 4:
		o = 3
		goto g
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if n != 0 {
		h = n
		goto f
	}
b:
	o = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	return 0
d:
	Fn1206(m, 11, 1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return -1
	}
	return 0
e:
	e = b
h:
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch s - 9 {
	case 0, 4:
		k = 3
		goto i
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if j != 0 {
		e = j
		goto h
	}
	k = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	return 0
}
func Fn1392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, k, b, l, d, n, g, o, h, p, e, i, j, q, r int32
	var s, t, u, v, w int32
	_ = u
	c = 0
	if l0 == c {
		b = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		b = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	b = k
b:
	if b == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = n + 1
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o == 1 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e = h + 16
	i = p
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 11 < uint32(j) {
		goto d
	}
	if int32(1)<<(uint(j)%32)&2054 == 0 {
		goto d
	}
	Fn1560(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s = Fn12502(m, r, e, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn12514(m, b, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
e:
	Fn1206(m, 11, 1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return -1
	}
a:
	return 0
f:
	e = 9357320
	i = 0
	goto g
d:
	Fn12540(m, b, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
}
func Fn1466(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, p, d, j, k, q, b, r, l, s, t, u, f, v, w, e int32
	var n, o, i, g, c, x, y, z int32
	h = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == h {
		b = h
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		b = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	b = q
b:
	if l1 < 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	Fn1458(m, d+8, l0, b, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l == 0 {
		goto e
	}
	e = l
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n <= 0 {
		c = e
		goto a
	}
	if e == 0 {
		c = e
		goto a
	}
	o = e
	i = n
g:
	g = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(i) < 2 {
		c = g
		goto a
	}
	if g != 0 {
		o = g
		i = i - 1
		goto g
	}
	c = g
a:
	if c != 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
i:
	m.G0 = d + 16
	return
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn1511(m, c, l2, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	Fn1459(m, l0, c, l1, l2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto i
	}
d:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 5 {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = w
	goto f
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = Fn12235(m, t, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if f == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
m:
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto m
}
func Fn1533(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, aj, e, ak, al, h, am, an, ao, z, ap, d, A, aq, ar, q int32
	var r, as, B, s, C, i, j, at, D, au, av, E, t, F, u, k int32
	var aw, G, v, ax, H, l, w, ay, I, az, aA, J, n, K, aB, f int32
	var g, L, aC, x, N, O, aD, P, aE, Q, R, S, o, T, p, U int32
	var V, W, X, Y, Z, b, c, aa, ab, ac, ad, ae, af, ag, ah int32
	var y, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	_, _ = ap, aq
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = Fn9490(m, (ai-int32(uint32(aj^-1)>>30)&1)<<4+72)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	al = *(*int32)(unsafe.Add(a, _consts[19]))
	h = l0
g:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if am == 1 {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if z != 0 {
		h = z
		goto g
	}
j:
	ap = 25535564
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A == 0 {
		goto k
	}
	q = A
l:
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	as = *(*int32)(unsafe.Add(a, _consts[21]))
	B = *(*int32)(unsafe.Add(a, uint32(r+(as|q)<<2)))
	if B == -1 {
		goto m
	}
	s = B + r
	C = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if C == d {
		u = s
		goto d
	}
	i = s
	j = C
n:
	at = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if at != q {
		goto a
	}
	if j == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != au {
		goto a
	}
	av = Fn28009(m, j+16, d+16, D)
	a = m.M
	if av == 0 {
		u = i
		goto d
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if E == -1 {
		goto o
	}
	t = E + r
	F = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if F != d {
		i = t
		j = F
		goto n
	}
	u = t
d:
	k = u
e:
	if k != 0 {
		goto p
	}
	G = 0
q:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	v = e + 24
	Fn11602(m, v, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = H
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == H {
		goto b
	}
	w = e + 56
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ay&2 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if I == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, _consts[22]))
	aA = *(*int32)(unsafe.Add(a, uint32(az+I)))
	J = aA
r:
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	K = n + l<<4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aB != 1 {
		goto s
	}
	S = l & 3
	if S != 0 {
		goto t
	}
	Y = w
	Z = n
u:
	if uint32((l-1)&268435455) < 3 {
		goto b
	}
	b = Y
	c = Z
v:
	aH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aa = 24
	aJ = *(*int64)(unsafe.Add(a, uint32(c+aa)))
	*(*int64)(unsafe.Add(a, uint32(b+aa))) = aJ
	ab = 16
	aK = *(*int64)(unsafe.Add(a, uint32(c+ab)))
	*(*int64)(unsafe.Add(a, uint32(b+ab))) = aK
	ac = 40
	aL = *(*int64)(unsafe.Add(a, uint32(c+ac)))
	*(*int64)(unsafe.Add(a, uint32(b+ac))) = aL
	ad = 32
	aM = *(*int64)(unsafe.Add(a, uint32(c+ad)))
	*(*int64)(unsafe.Add(a, uint32(b+ad))) = aM
	ae = 48
	aN = *(*int64)(unsafe.Add(a, uint32(c+ae)))
	*(*int64)(unsafe.Add(a, uint32(b+ae))) = aN
	af = 56
	aO = *(*int64)(unsafe.Add(a, uint32(c+af)))
	*(*int64)(unsafe.Add(a, uint32(b+af))) = aO
	ag = -64
	ah = c - ag
	if ah != K {
		b = b - ag
		c = ah
		goto v
	}
b:
	return v
c:
	return 0
h:
	an = *(*int32)(unsafe.Add(a, uint32(h)+324))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+84))
	if ao == al {
		goto j
	}
	goto i
k:
	aq = Fn11774(m, d)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = ar
	goto l
m:
	k = 0
	goto e
o:
	k = 0
	goto e
p:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	G = aw
	goto q
f:
	J = l0 + 32
	goto r
s:
	f = w
	g = n
w:
	L = 4
	aC = *(*int32)(unsafe.Add(a, uint32(g+L)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	N = 8
	O = *(*int32)(unsafe.Add(a, uint32(g+N)))
	*(*int32)(unsafe.Add(a, uint32(f+N))) = O
	*(*int32)(unsafe.Add(a, uint32(f+L))) = aC
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if O&65280 != 0 {
		goto x
	}
y:
	P = 12
	aE = *(*int32)(unsafe.Add(a, uint32(g+P)))
	*(*int32)(unsafe.Add(a, uint32(f+P))) = aE
	Q = 16
	R = g + Q
	if R != K {
		f = f + Q
		g = R
		goto w
	}
	goto b
x:
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aD + 1
	goto y
t:
	o = w
	T = S
	p = n
z:
	aF = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aG
	U = 16
	V = o + U
	W = p + U
	X = T - 1
	if X != 0 {
		o = V
		T = X
		p = W
		goto z
	}
	Y = V
	Z = W
	goto u
}
func Fn1596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, c, o, d, p, h, i, q, r, s, e, t, j, f, g int32
	var u, k, v, w, l, x int32
	_ = v
	n = m.G0
	b = n - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if o&8 != 0 {
		goto c
	}
	h = l0 + 48
	if c != 0 {
		goto d
	}
	i = 0
e:
	q = Fn1597(m, i, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = s - 72
	Fn1589(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	Fn1598(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	d = 0
	Fn9530(m, 10, c, d, d, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return
d:
	i = h
	goto e
f:
	j = c
	f = h
h:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if u&64 != 0 {
		goto i
	}
	k = 262
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	v = Fn11291(m, e, g, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = j - 1
	if l != 0 {
		j = l
		f = f + 16
		goto h
	}
	goto g
i:
	k = 6
	goto j
}
func Fn1717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, b, i, n, o, c, p, q, r, s, j, t, u, v, e int32
	var w, x, f, k, y, g, z, A, h int32
	_ = z
	d = 0
	l = m.G0
	b = l - 160
	m.G0 = b
	i = l1 + 16
	n = Fn9264(m, i, b+156, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		h = d
		goto b
	}
	c = Fn9269(m, i, 8992232, 8, 0, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		h = d
		goto b
	}
	q = Fn9247(m, c, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
g:
	j = Fn1768(m, l0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j != 0 {
		g = j
		goto c
	}
	if l0 == 0 {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if u&1 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = v
d:
	if l0 == 0 {
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if w&1 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = x
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	k = 0
	Fn8929(m, k, 2, 8561913, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = k
c:
	z = Fn9235(m, c, 3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = g
b:
	m.G0 = b + 160
	return h
a:
	return 0
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if s&64 != 0 {
		g = 8396824
		goto c
	}
	goto g
h:
	e = 28
	goto d
i:
	e = 0
	goto d
j:
	f = 8685773
	goto e
k:
	f = 0
	goto e
}
func Fn1757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, e, d, f, o, p, q, r, c, s, t, g, h int32
	var i, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) < uint32(l) {
		goto c
	}
	e = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	d = e << 4
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto d
	}
	q = Fn9491(m, f, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	if c != 0 {
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	s = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn1749(m, l0, s, 8540154, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = -1
f:
	m.G0 = b + 16
	return j
b:
	h = g + l1<<4
	i = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	j = i
	goto f
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = n
	goto b
d:
	o = Fn9490(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = o
		goto e
	}
a:
	return 0
}
func Fn1775(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var b, e, r, I, ae, J, f, af, K, s, c, ag, ah, ai, d, t int32
	var aj, ak, u, v, L, al, N, O, P, w, x, am, y, Q, g, an int32
	var h, z, ao, i, j, A, B, R, C, S, T, D, k, l, n, U int32
	var V, W, o, p, X, Y, E, Z, aa, ab, F, G, ap, aq, ac int32
	var ar, H, ad, as, at, q int64
	_, _ = ah, aq
	b = m.G0
	e = b + -64
	m.G0 = e
	if l2&2 != 0 {
		goto e
	}
	H = l1
f:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = H
	if 253402318799 < H {
		goto a
	}
	if l2&1 != 0 {
		goto g
	}
	f = b + -56
	at = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	af = Fn27849(m, at, f)
	a = m.M
	if af < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 24460886
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	K = f
i:
	s = K
j:
	if s == 0 {
		goto a
	}
	c = Fn27848(m, s, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto k
	}
	if c == 0 {
		goto a
	}
	ah = 9356698
	ai = m.G0
	d = ai - 32
	m.G0 = d
	t = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if t != 0 {
		goto l
	}
m:
	ak = Fn28014(m, c, base.I32_extend8_s(t))
	a = m.M
	g = ak
b:
	m.G0 = d + 32
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(g-c+c))) = uint8(an)
	ac = c
n:
	m.G0 = e - -64
	return ac
e:
	Fn1739(m, b+-56, l1)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(e)+8))
	H = ar
	goto f
a:
	h = 9227628
	z = 25
	if (l0^h)&3 != 0 {
		goto o
	}
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if ao == 0 {
		k = l0
		l = h
		n = z
		goto c
	}
	i = l0
	j = h
	A = z
p:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	R = -2139062144
	if (16843008-B|B)&R != R {
		U = i
		V = j
		W = A
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 4
	S = i + C
	T = j + C
	D = A - C
	if 3 < uint32(D) {
		i = S
		j = T
		A = D
		goto p
	}
	k = S
	l = T
	n = D
c:
	if n == 0 {
		F = k
		G = l
		goto d
	}
	U = k
	V = l
	W = n
q:
	o = U
	p = V
	X = W
r:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(Y)
	if Y == 0 {
		F = o
		G = p
		goto d
	}
	E = 1
	Z = o + E
	aa = p + E
	ab = X - E
	if ab != 0 {
		o = Z
		p = aa
		X = ab
		goto r
	}
	F = Z
	G = aa
d:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ap)
	aq = Fn28022(m, G)
	a = m.M
	ac = l0
	goto n
g:
	r = b + -56
	ad = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	if 18310926899920143615 <= uint64(ad-67908586878892801) {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[23])) = 61
	J = 0
u:
	s = J
	goto j
s:
	I = 0
	Fn27852(m, b+-24, b+-20, I, b+-16)
	a = m.M
	as = int64(*(*int32)(unsafe.Add(a, uint32(r)+36)))
	ae = Fn27849(m, ad+as, r)
	a = m.M
	if I <= ae {
		J = r
		goto u
	}
	goto t
h:
	*(*int32)(unsafe.Add(a, _consts[23])) = 61
	K = 0
	goto i
k:
	return 0
v:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	u = 9356699
	v = t
w:
	L = d + int32(uint32(v)>>3)&28
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = int32(int64(al) | int64(N<<(uint(v)%32)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O != 0 {
		u = u + N
		v = O
		goto w
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if P == 0 {
		g = c
		goto b
	}
	w = c
	x = P
x:
	am = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(x)>>3)&28)))
	if int32(uint32(am)>>(uint(x)%32))&1 != 0 {
		g = w
		goto b
	}
	y = w + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if Q != 0 {
		w = y
		x = Q
		goto x
	}
	g = y
	goto b
l:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if aj != 0 {
		goto v
	}
	goto m
o:
	k = l0
	l = h
	n = z
	goto c
}
func Fn1981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, c, f, e, j, k, l, n, o, p, q, r, g, s, t int32
	var u, h, d int32
	i = m.G0
	b = i - 16
	m.G0 = b
	if 0 < l2 {
		goto d
	}
e:
	d = 0
a:
	m.G0 = b + 16
	return d
d:
	c = l0 + 3088
	f = l2
f:
	e = 1
	j = Fn2052(m, b+4, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		d = e
		goto a
	}
	l = Fn2052(m, b+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		d = e
		goto a
	}
	o = Fn2052(m, b+12, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		d = e
		goto a
	}
	if l3 != 0 {
		goto g
	}
c:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c-3072))) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c-2048))) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c-1024))) = u
	h = f - g
	if h != 0 {
		c = c + 4
		f = h
		goto f
	}
	goto e
b:
	return 0
g:
	q = Fn2052(m, b, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		d = e
		goto a
	}
	goto c
	goto c
}
func Fn2372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, l, a, d, g, n, o, c, h, i, j, k, e int32
	f = 0
	l = m.G0
	a = l - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	if l2 < f {
		e = l2
	} else {
		if l1 < l2 {
			e = l2
		} else {
			d = 0
			if l2 == d {
				c = d
			} else {
				if l1 <= l2 {
					c = l2
				} else {
					g = l0 + l2<<1
					n = int32(*(*uint16)(unsafe.Add(b, uint32(g-2))))
					if n&64512 != 55296 {
						c = l2
					} else {
						o = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
						c = l2 - base.B2i32(o&64512 == 56320)
					}
				}
			}
			Fn26979(m, d, d, a+12, l0, c, -1, a+8)
			b = m.M
			h = *(*int32)(unsafe.Add(b, uint32(a)+12))
			i = *(*int32)(unsafe.Add(b, uint32(a)+8))
			if 0 < i {
				j = c
			} else {
				j = h
			}
			if i != 15 {
				k = j
			} else {
				k = h
			}
			e = k
		}
	}
	m.G0 = a + 16
	return e
}
func Fn2494(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, b, j, k, l, n, d, o, p, q, e, r, f, g, s int32
	var t, u, h int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2376(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if l == 8 {
		goto c
	}
	d = 0
d:
	o = Fn9566(m, k, d, 9069318, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn2376(m, e-32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e-24)))
	if f == 0 {
		goto e
	}
	t = Fn25012(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	h = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = b + 16
	return
a:
	return
c:
	d = l0 + 16
	goto d
e:
	g = 0
	Fn11878(m, g, 8598238, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	h = 3
	goto g
}
func Fn2548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, b, f, d, g, p, h, c, q, r, s, i, t, u, j int32
	var k, v, w, l, x, n int32
	e = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	if f == e {
		goto b
	}
	h = f
c:
	c = Fn25038(m, h, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r <= 0 {
		goto d
	}
	n = -1
e:
	m.G0 = b + 16
	return n
b:
	d = 0
	g = Fn26086(m, d, d, d, b+12)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, _consts[28])) = g
		h = g
		goto c
	}
a:
	return 0
d:
	Fn26087(m, c, l0, l1, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	t = Fn26090(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != -1 {
		goto f
	}
	l = i
g:
	Fn23998(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = l
	goto e
f:
	j = i
h:
	k = j + 1
	v = Fn26090(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		j = k
		goto h
	}
	l = k
	goto g
}
func Fn2567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, l, c, n, o, d, p, q, r, s, b, e, f, t int32
	var u, v, w, x, y, g, h, z int32
	_ = t
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k != 8 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 8 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)+96))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if o == q {
		goto e
	}
b:
	r = Fn11590(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
f:
	z = m.G0
	m.G0 = z + 32
	return h
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if b != 0 {
		goto g
	}
c:
	f = 0
	t = Fn9987(m, f, 8885322, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
h:
	g = 1
i:
	h = g
	goto f
a:
	return 0
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		g = 0
		goto i
	}
	goto h
g:
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e != 0 {
		goto j
	}
	goto c
	goto c
}
func Fn2586(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, j, k, l, n, e, o, p, q, f, r, c, g, s int32
	var t, u, v, w, h int32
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
	n = *(*int32)(unsafe.Add(a, _consts[29]))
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
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn2376(m, f-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if c == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	h = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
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
	Fn11878(m, g, 8818437, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	h = 3
	goto g
}
func Fn2637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, b, j, k, l, n, d, o, p, q, e, r, f, g, s int32
	var t, h int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2376(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if l == 8 {
		goto c
	}
	d = 0
d:
	o = Fn9566(m, k, d, 9069318, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn2376(m, e-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+140)))
	if int32(uint32(t)>>4)&1 != 0 {
		goto f
	}
	h = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = b + 16
	return
a:
	return
c:
	d = l0 + 16
	goto d
e:
	g = 0
	Fn11878(m, g, 8622578, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	h = 3
	goto g
}
func Fn2687(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, b, i, j, k, l, d, n, o, p, e, f, q, r, g int32
	var s, t, u int32
	c = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn2376(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if k == 8 {
		goto c
	}
	d = 0
d:
	n = Fn9566(m, j, d, 9005873, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	f = e - 32
	Fn2376(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e-24)))
	if r == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2688(m, f, t, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	d = l0 + 16
	goto d
e:
	g = 0
	Fn11878(m, g, 8598378, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2707(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, d, c, k, l, n, e, b, f, o, g, p, q, r int32
	var s int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	Fn11805(m, l0-24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = l0 - 32
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != 0 {
		goto d
	}
e:
	e = l0 - 8
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b != 0 {
		goto f
	}
g:
	Fn2376(m, l0-40)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn11604(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = m.G0
	m.G0 = s + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto e
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto g
h:
	Fn28045(m, b)
	a = m.M
	goto b
}
func Fn2815(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, g, b, h, c, q, i, r, s, d, e, t, u, D, j int32
	var v, k, E, l, F, G, w, H, f, x, y, I, z, n, J, K int32
	var L, A, N, B, C, O, P int32
	_, _ = F, K
	o = 8789122
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p == 0 {
		goto c
	}
	g = l1 + 1
	b = o
	h = 6
	c = p
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c != q {
		d = b
		e = c
		goto a
	}
	if q == 0 {
		d = b
		e = c
		goto a
	}
	if h == 0 {
		d = b
		e = c
		goto a
	}
	i = 1
	r = b + i
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if s != 0 {
		g = g + i
		b = r
		h = h - i
		c = s
		goto d
	}
	d = r
	e = 0
a:
	t = d
	u = e
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u-D == 0 {
		goto f
	}
g:
	return
c:
	t = o
	u = 0
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = v + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(E) {
		f = k
		x = j
		y = v
		goto i
	}
	l = k
j:
	F = Fn11745(m, l0, l, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(w)+12))
	f = l
	x = w
	y = H
i:
	I = 95
	*(*uint8)(unsafe.Add(a, uint32(x+y)+16)) = uint8(I)
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	n = f + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) <= uint32(n) {
		goto k
	}
	B = z
	C = f
l:
	O = 120
	*(*uint8)(unsafe.Add(a, uint32(C+B)+16)) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = n
	goto g
h:
	l = 1
	goto j
b:
	return
k:
	K = Fn11745(m, l0, n, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = A
	C = N
	goto l
}
func Fn2823(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, j, k, l, n, e, o, p, q, f, r, c, g, s int32
	var t, h int32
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
	n = *(*int32)(unsafe.Add(a, _consts[32]))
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
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn2376(m, f-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if c == 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+108))
	h = t
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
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
	Fn11878(m, g, 8835144, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	h = 0
	goto g
}
func Fn2861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, c, h, j, d, k, l, e, n, o, f, p, q, g, r int32
	var s int32
	i = m.G0
	b = i - 48
	m.G0 = b
	c = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if j&c == 0 {
		f = h
		goto a
	}
	d = Fn9474(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, d, l, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if n&64 != 0 {
		f = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	f = d
a:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	Fn10039(m, f, p, q, g, 3, b, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, _consts[33]))
		m.G0 = b + 48
		return base.B2i32(s == 0)
	}
b:
	return 0
}
func Fn2972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, h, r, s, i, j, k, t, u, l, d, e, n, o int32
	var v, w, p, q, f int32
	b = 0
	if l1 != 0 {
		goto a
	}
	f = 0
b:
	return (f ^ int32(uint32(f)>>11)) * 32769
a:
	if l1 != 1 {
		goto c
	}
	n = b
	o = b
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[34]))))
	p = (n + w) * 1025
	q = int32(uint32(p)>>6) ^ p
e:
	f = q * 9
	goto b
c:
	g = b
	c = b
f:
	h = l0 + c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[34]))))
	i = 1025
	j = (g + s) * i
	k = 6
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[34]))))
	l = (int32(uint32(j)>>(uint(k)%32)) ^ j + u) * i
	d = int32(uint32(l)>>(uint(k)%32)) ^ l
	e = c + 2
	if l1&-2 != e {
		g = d
		c = e
		goto f
	}
	if l1&1 == 0 {
		q = d
		goto e
	}
	n = d
	o = e
	goto d
}
func Fn2980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, k, g, d, h, e, i, l, f, n, j int32
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	c = (l1 + 3) & -4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	b = Fn3536(m, 1, 20)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(d) <= uint32(c^-1) {
		goto f
	}
	h = g
g:
	if uint32(d) < uint32(c) {
		goto h
	}
	e = d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	i = Fn3534(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto j
	}
	f = Fn3537(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f != 0 {
		j = f
		goto b
	}
	return 2
c:
	return 3
d:
	return 9
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return 2
f:
	h = d
	goto g
h:
	e = h + c
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	j = b
	goto b
}
func Fn3097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, i, j, k, l, h int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch b - 43 {
	case 0, 2:
		goto c
	default:
	}
	if uint32((b-48)&255) < 10 {
		goto b
	}
	e = b
	f = l2
d:
	if e&255 != 46 {
		goto a
	}
	g = f + 1
	if uint32(l3) <= uint32(g) {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 9 < uint32((i-48)&255) {
		goto a
	}
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(j)
	k = Fn3092(m, l0, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	return k
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 46
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	return l2 + h
c:
	c = l2 + 1
	if uint32(l3) <= uint32(c) {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 10 <= uint32((d-48)&255) {
		e = d
		f = c
		goto d
	}
	goto b
e:
	return 0
}
func Fn3324(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, e, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, d, b, A int32
	c = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < c {
		goto d
	}
	if l0 == 0 {
		d = c
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch h - 1 {
	case 0, 2, 7, 8, 9:
		goto e
	case 1:
		goto f
	case 3:
		goto g
	default:
		d = c
	case 6:
		goto h
	case 10:
		goto i
	}
c:
	b = d
a:
	A = m.G0
	m.G0 = A + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	y = Fn3153(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = y
	goto c
i:
	w = Fn3135(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = w
	goto a
g:
	u = Fn3130(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = u
	goto a
f:
	s = Fn3127(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = s
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 198 <= uint32(e) {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(e<<5+o<<2)+uint32(_consts[35])))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = q
	goto a
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 2 {
		goto k
	}
	l = Fn3143(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = l
	goto a
k:
	j = Fn3135(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto a
	}
b:
	return 0
}
func Fn3366(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, e, j, b, k, l, n, f, o, c, p, q, r, s, t, u int32
	var g, v, h, d int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == 0 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = Fn2968(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	if g != 0 {
		goto i
	}
	h = 2
j:
	d = h
b:
	return d
c:
	e = Fn2974(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	b = Fn2975(m, e, 256)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = b
	if b != 0 {
		d = b
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = l | 1
	goto d
a:
	return 0
e:
	f = Fn2974(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	c = Fn2975(m, f, 256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = c
	if c != 0 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = q | 2
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = t | 4
	goto h
i:
	h = 0
	goto j
}
func Fn3428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, j, k, f, g, d, h, c, l, e, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[36])))
	if j != 255 {
		goto a
	}
	f = 2567
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(g) < uint32(b+1) {
		goto c
	}
	e = b
d:
	n = 47
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e + 1
	return l1
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b - k + 1
	f = 2572
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = g - d + 4097
	c = Fn3535(m, d, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c + h
	e = c + (b - d)
	goto d
f:
	return 0
}
func Fn3483(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, b, k, g, c, l, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto a
	}
	f = e
	b = d
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(k+f<<2-4)))
	c = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch c - 113 {
	case 0, 29, 30, 32, 41, 42, 43, 44:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 31, 33, 34, 35, 36, 37, 38, 39, 40:
		goto a
	default:
	}
	switch c - 44 {
	case 0, 9:
		goto b
	default:
	}
a:
	return
b:
	if l1 == c {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h - 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j != 0 {
		f = j
		b = i
		goto d
	}
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l == l2 {
		goto a
	}
	goto f
	goto c
}
func Fn3605(m *base.Module, l0 int32) {
	a := m.M
	var b, d int64
	var e, c int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	e = 22738196
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = b
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = c
	d = 270582939649
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 21955232
	*(*uint8)(unsafe.Add(a, uint32(l0)+104)) = uint8(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+96)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+123)) = c
	return
}
func Fn3607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, k, l, g, c, h, d, n, i, o, p, e, f, q, r int32
	var z, s, t, A, u, B, C, v, w, x, D, j int32
	y = m.G0
	b = y - 16
	m.G0 = b
	if l1 != 4 {
		goto b
	}
	k = 8512598
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 0 {
		goto e
	}
	g = l0 + 1
	c = k
	h = 3
	d = l
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d != n {
		e = c
		f = d
		goto a
	}
	if n == 0 {
		e = c
		f = d
		goto a
	}
	if h == 0 {
		e = c
		f = d
		goto a
	}
	i = 1
	o = c + i
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p != 0 {
		g = g + i
		c = o
		h = h - i
		d = p
		goto f
	}
	e = o
	f = 0
a:
	q = e
	r = f
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if r-z != 0 {
		goto b
	}
	s = 1
	t = Fn9519(m, s, 4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 22738196
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	w = s
h:
	x = *(*int32)(unsafe.Add(a, _consts[37]))
	if x != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[38])) = w
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[37])) = D
	j = 0
d:
	m.G0 = b + 16
	return j
b:
	u = -1
	B = Fn3615(m, l0, l1, b+12, b+8, 1, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B == -1 {
		j = u
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == 0 {
		j = u
		goto d
	}
	w = v
	goto h
e:
	q = k
	r = 0
	goto g
c:
	return 0
i:
	Fn28045(m, x)
	a = m.M
	goto j
}
func Fn3681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, b, d, e, j, k, l, f, g, h, n, o, c int32
	i = m.G0
	b = i - 16
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	e = -1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = Fn3615(m, l1+16, j, b+12, b+8, 1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		c = e
		goto a
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[39]))
	if h != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[40])) = f
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[39])) = n
	if l5 != 16 {
		c = g
		goto a
	}
	Fn3602(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
c:
	d = *(*int32)(unsafe.Add(a, _consts[39]))
	if d != 0 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, _consts[39])) = 0
	c = 0
	goto a
f:
	Fn28045(m, d)
	a = m.M
	goto g
b:
	return 0
d:
	Fn28045(m, h)
	a = m.M
	goto e
}
func Fn3822(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, i, c, j, k, l, n, o, p, q, r, s, t, u int32
	var v, d, e, w, x, y, b, z int32
	_ = x
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = -1
	switch i - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
c:
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == d {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = m.T0[e].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	b = d
a:
	z = m.G0
	m.G0 = z + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 61, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q < 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, h, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u < 0 {
		b = c
		goto a
	}
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, 61, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if 0 <= l {
		goto c
	}
	b = c
	goto a
b:
	return 0
}
func Fn3852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, g, h, k, l, n, o, p, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	if i == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	k = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = k & 255
	if k < 0 {
		goto e
	}
	p = l
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	d = g + 4
	e = h + 1
	if uint32(j) <= uint32(e) {
		f = d
		b = e
		goto a
	}
	if uint32(d) < uint32(l2+l3<<2) {
		g = d
		h = e
		goto d
	}
	f = d
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - b
	return (f - l2) >> 2
b:
	f = l2
	b = c
	goto a
c:
	f = l2
	b = c
	goto a
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[41]))))
	if n != 0 {
		goto g
	}
	o = -1
h:
	p = o
	goto f
g:
	o = n
	goto h
}
func Fn3854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, g, h, k, l, n, o, p, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	if i == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	k = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = k & 255
	if k <= -97 {
		goto e
	}
	p = l
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	d = g + 4
	e = h + 1
	if uint32(j) <= uint32(e) {
		f = d
		b = e
		goto a
	}
	if uint32(d) < uint32(l2+l3<<2) {
		g = d
		h = e
		goto d
	}
	f = d
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - b
	return (f - l2) >> 2
b:
	f = l2
	b = c
	goto a
c:
	f = l2
	b = c
	goto a
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[42]))))
	if n != 0 {
		goto g
	}
	o = -1
h:
	p = o
	goto f
g:
	o = n
	goto h
}
func Fn3856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, g, h, k, l, n, o, p, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	if i == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	k = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = k & 255
	if k < 0 {
		goto e
	}
	p = l
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	d = g + 4
	e = h + 1
	if uint32(j) <= uint32(e) {
		f = d
		b = e
		goto a
	}
	if uint32(d) < uint32(l2+l3<<2) {
		g = d
		h = e
		goto d
	}
	f = d
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - b
	return (f - l2) >> 2
b:
	f = l2
	b = c
	goto a
c:
	f = l2
	b = c
	goto a
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[43]))))
	if n != 0 {
		goto g
	}
	o = -1
h:
	p = o
	goto f
g:
	o = n
	goto h
}
func Fn3858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, g, h, k, l, n, o, p, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	if i == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	k = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = k & 255
	if k < 0 {
		goto e
	}
	p = l
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	d = g + 4
	e = h + 1
	if uint32(j) <= uint32(e) {
		f = d
		b = e
		goto a
	}
	if uint32(d) < uint32(l2+l3<<2) {
		g = d
		h = e
		goto d
	}
	f = d
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - b
	return (f - l2) >> 2
b:
	f = l2
	b = c
	goto a
c:
	f = l2
	b = c
	goto a
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[44]))))
	if n != 0 {
		goto g
	}
	o = -1
h:
	p = o
	goto f
g:
	o = n
	goto h
}
func Fn3860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, g, h, k, l, n, o, p, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	if i == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	k = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = k & 255
	if k < 0 {
		goto e
	}
	p = l
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	d = g + 4
	e = h + 1
	if uint32(j) <= uint32(e) {
		f = d
		b = e
		goto a
	}
	if uint32(d) < uint32(l2+l3<<2) {
		g = d
		h = e
		goto d
	}
	f = d
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - b
	return (f - l2) >> 2
b:
	f = l2
	b = c
	goto a
c:
	f = l2
	b = c
	goto a
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[45]))))
	if n != 0 {
		goto g
	}
	o = -1
h:
	p = o
	goto f
g:
	o = n
	goto h
}
func Fn3862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, g, h, k, l, n, o, p, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	if i == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	k = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = k & 255
	if k < 0 {
		goto e
	}
	p = l
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	d = g + 4
	e = h + 1
	if uint32(j) <= uint32(e) {
		f = d
		b = e
		goto a
	}
	if uint32(d) < uint32(l2+l3<<2) {
		g = d
		h = e
		goto d
	}
	f = d
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - b
	return (f - l2) >> 2
b:
	f = l2
	b = c
	goto a
c:
	f = l2
	b = c
	goto a
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[46]))))
	if n != 0 {
		goto g
	}
	o = -1
h:
	p = o
	goto f
g:
	o = n
	goto h
}
func Fn3864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, g, h, k, l, n, o, p, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	if i == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	k = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = k & 255
	if k < 0 {
		goto e
	}
	p = l
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	d = g + 4
	e = h + 1
	if uint32(j) <= uint32(e) {
		f = d
		b = e
		goto a
	}
	if uint32(d) < uint32(l2+l3<<2) {
		g = d
		h = e
		goto d
	}
	f = d
	b = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - b
	return (f - l2) >> 2
b:
	f = l2
	b = c
	goto a
c:
	f = l2
	b = c
	goto a
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[47]))))
	if n != 0 {
		goto g
	}
	o = -1
h:
	p = o
	goto f
g:
	o = n
	goto h
}
func Fn3962(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, h, f, b, c, i, d, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, g, z, A, B int32
	var C int64
	_ = p
	e = 0
	h = m.G0
	f = 560
	b = h - f
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(i)+80))
	base.MemoryCopy(m, b, d, f)
	*(*int32)(unsafe.Add(a, uint32(d)+532)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+524)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+84))
	C = *(*int64)(unsafe.Add(a, uint32(l)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+48))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Fn4116(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	Fn11524(m, u+524)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l1)))
		x = *(*int32)(unsafe.Add(a, uint32(w)))
		y = *(*int32)(unsafe.Add(a, uint32(x)+128))
		g = 560
		base.MemoryCopy(m, y, b, g)
		z = *(*int32)(unsafe.Add(a, uint32(l1)))
		A = *(*int32)(unsafe.Add(a, uint32(z)))
		B = *(*int32)(unsafe.Add(a, uint32(A)+84))
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = C
		m.G0 = b + g
		return
	}
a:
	return
}
func Fn4148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, x, n, o, y, z, p, A, B, q, b, C, d, e, D int32
	var f, g, h, r, s, t, i, u, j, v, E, F, w, k int32
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == c {
		goto d
	}
	o = l
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, _consts[48]))
	p = z ^ o
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = base.I32_rem_u_s(p, A)
	q = *(*int32)(unsafe.Add(a, uint32(y+B<<2)))
	if q == 0 {
		k = c
		goto a
	}
	b = q
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C != p {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 != d {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if E != 1 {
		k = v
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+12))
	return F
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11775(m, l1+16, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	o = n
	goto e
a:
	return k
i:
	k = c
	goto a
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != 0 {
		b = w
		goto f
	}
	goto i
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != D {
		goto b
	}
	f = 0
	if e == f {
		j = f
		goto c
	}
	g = d + 16
	h = l1 + 16
	r = e
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s == t {
		goto k
	}
	j = s - t
c:
	if j != 0 {
		goto b
	}
	goto h
k:
	i = 1
	u = r - i
	if u != 0 {
		g = g + i
		h = h + i
		r = u
		goto j
	}
	j = f
	goto c
}
func Fn4241(m *base.Module, l0 int32) {
	a := m.M
	var b float64
	var c, d, e, f int32
	b = *(*float64)(unsafe.Add(a, _consts[49]))
	c = *(*int32)(unsafe.Add(a, _consts[50]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, _consts[51]))
	if base.F64_le(b, base.F64_div(base.F64_convert_i32_u(d), base.F64_convert_i32_s(e))) != 0 {
		goto a
	}
b:
	return
a:
	Fn4242(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
	return
}
func Fn4326(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, d, k, l, n int32
	e = m.G0
	b = e - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 20240423 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 20240423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn11874(m, 1, 8957562, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11874(m, 1, 8516113, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = Fn11258(m, 25637252, 8640482, 3)
	a = m.M
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	i = Fn11298(m, 25546200, h, g, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.G0 = b + 32
	if i != 0 {
		goto d
	}
	d = -1
e:
	return d
a:
	return 0
d:
	d = 0
	goto e
}
func Fn4471(m *base.Module, l0 int32) {
	a := m.M
	var b, c, h, e, i, j, k, l, d, n, f, o, p, q, r, s int32
	var g int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b != 0 {
		goto d
	}
e:
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	e = h - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&-1008 != 0 {
		goto c
	}
	Fn11215(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	Fn9628(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&-1008 != 0 {
		goto b
	}
	Fn11215(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn9443(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto e
f:
	Fn11600(m, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
g:
	Fn11600(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, b, h, p, q, f, r, g, e, s, i, j, k, t, u int32
	var v, w, l, x, y, n, c int32
	_ = s
	d = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 - 1002 {
	case 0:
		goto d
	case 1, 2:
		c = d
		goto a
	case 3:
		goto e
	default:
	}
	if l1 != 2 {
		c = d
		goto a
	}
	p = Fn4343(m, b+12, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = r * 1000
	e = 0
	*(*int32)(unsafe.Add(a, uint32(f)+456)) = e
	s = base.B2i32(e < g)
	if e < g {
		goto f
	}
	i = e
g:
	*(*int32)(unsafe.Add(a, uint32(f)+500)) = i
	if e < g {
		goto h
	}
	j = 0
i:
	*(*int32)(unsafe.Add(a, uint32(f)+452)) = j
	if e < g {
		goto j
	}
	k = 0
k:
	*(*int32)(unsafe.Add(a, uint32(f)+448)) = k
c:
	c = 1
a:
	m.G0 = b + 16
	return c
e:
	x = Fn4343(m, b+12, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 2 < uint32(n) {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = n
	goto c
d:
	t = Fn4343(m, b+12, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != 0 {
		goto l
	}
	l = 255
m:
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = l
	goto c
b:
	return 0
f:
	i = g
	goto g
h:
	j = f
	goto i
j:
	k = 14069
	goto k
l:
	l = -1
	goto m
}
func Fn4546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, j, f, k, l, n, g, o, b, c, p, h, q, r, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto b
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	f = j
c:
	if f <= l1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = Fn19993(m, n, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = Fn28022(m, g)
	a = m.M
	c = Fn9490(m, b&-8+24)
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
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = r + l1*12
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	return 1
b:
	f = 0
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4517(m, k, l0, 8977132, 245)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
e:
	base.MemoryCopy(m, h, g, b)
	goto f
}
func Fn4733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, d, n, o, p, q, r int32
	_ = o
	c = 0
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	g = Fn9565(m, f, 9291206, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k = Fn4844(m, i, j, b+36)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
b:
	m.G0 = b + 48
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	n = *(*int32)(unsafe.Add(a, _consts[52]))
	o = Fn10008(m, n, 0, 8580673, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9443(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, l, n, o, d, e, p, q, r int32
	var s, t int32
	_ = q
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	h = Fn9565(m, g, 9291175, b+16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	Fn4834(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = Fn4815(m, c+16, k, l, 8, 0, b+36)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	d = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	q = Fn10008(m, p, 0, 8580673, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9443(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	d = 2
	goto d
}
func Fn4756(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, e, k, l, d, n, f, o, p, g, b, c, q, h, r int32
	_ = o
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = *(*int32)(unsafe.Add(a, uint32(e-l)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto d
	}
e:
	return
b:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	f = 0
	o = Fn10008(m, n, f, 8490653, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = Fn9490(m, b&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	if b != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(r)
	goto e
f:
	base.MemoryCopy(m, h, g, b)
	goto g
}
func Fn4865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, i, j, k, c, l, n, o, p, q, r, s, t, u, v int32
	var w, e, f, x, y, z, A, B, g, C, D, h, E int32
	_ = s
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if i != 0 {
		goto b
	}
	c = d
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+106)))
	if l&4 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = Fn9253(m, p, q+r, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = v - w
	if uint32(l2) < uint32(e) {
		goto e
	}
	f = e
f:
	x = Fn9240(m, u, l1, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+104))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = A - B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == D {
		goto g
	}
	h = 0
h:
	E = C&65527 | h
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(E)
	return x
b:
	j = Fn4874(m, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = j
		goto c
	}
a:
	return 0
d:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	o = n | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(o)
	return -1
e:
	f = l2
	goto f
g:
	h = 8
	goto h
}
func Fn4868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, j, k, l, f, d, n, o, c, h, p, q, r, s, t int32
	var u, v, i, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if j != 0 {
		goto c
	}
	f = e
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		c = 0
	}
a:
	h = -1
	if c < d {
		g = h
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p+d < c {
		g = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = Fn9253(m, q, c, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+104))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = u - v
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	g = r
b:
	return g
c:
	k = Fn4874(m, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		f = k
		goto d
	}
h:
	return 0
e:
	c = l1 + d
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = o + (l1 + d)
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	c = n + (l1 + d)
	goto a
}
func Fn4923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, e, g, n, o, h, f, p, c, d, q, i, r int32
	j = m.G0
	b = j - 4096
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[54]))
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
	if f == 0 {
		goto g
	}
	c = Fn28022(m, b)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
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
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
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
	*(*int32)(unsafe.Add(a, _consts[23])) = 48
	f = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[23])) = 68
	f = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	p = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[55])) = p
	goto b
i:
	base.MemoryCopy(m, i, b, c)
	goto j
}
func Fn4927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, o, e, p, b, q, r, f, g, s, h, i, j, k, t int32
	var l, n, u, v, w, x, y int32
	c = 0
	d = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != d {
		goto c
	}
	b = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 6 {
		goto d
	}
	f = 1
	g = Fn9547(m, b, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		l = g
		goto b
	}
	h = b
	i = 9
	j = f
	k = 4
e:
	Fn9530(m, i, j, 0, k, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
b:
	n = Fn12068(m, l+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	w = Fn11261(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	Fn4928(m, n, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		h = c
		i = d
		j = c
		k = 0
		goto e
	}
a:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	l = r
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	v = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[55])) = v
	return
}
func Fn4930(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, o, e, p, b, q, r, f, g, s, h, i, j, k, t int32
	var l, n, u, v, w, x, y int32
	c = 0
	d = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != d {
		goto c
	}
	b = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 6 {
		goto d
	}
	f = 1
	g = Fn9547(m, b, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		l = g
		goto b
	}
	h = b
	i = 9
	j = f
	k = 4
e:
	Fn9530(m, i, j, 0, k, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
b:
	n = Fn12067(m, l+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	w = Fn11261(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	Fn4931(m, n, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		h = c
		i = d
		j = c
		k = 0
		goto e
	}
a:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	l = r
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	v = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[55])) = v
	return
}
func Fn5027(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, n, f, b, o, p, q, g, r, s, h, t, u, e, v, w int32
	var i, x, j, d, k, y, z, l int32
	c = 0
	n = m.G0
	f = 16
	b = n - f
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if p == 8 {
		goto c
	}
	g = c
d:
	r = Fn9566(m, o, g, 9069318, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if t != 8 {
		d = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if e == 0 {
		d = c
		goto a
	}
	v = Fn5550(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v < 0 {
		d = c
		goto a
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if i < x {
		goto e
	}
	j = i
f:
	d = j
a:
	k = 1
	y = Fn5452(m, d, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto g
	}
	l = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	m.G0 = b + 16
	return
c:
	g = l0 + f
	goto d
b:
	return
e:
	j = e
	goto f
g:
	l = 2
	goto h
}
func Fn5252(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, b, i, j, k, e, l, n, f, o, p, c, q, r, s int32
	var t, g int32
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9566(m, i, e, 9069318, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o != 8 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if c == 0 {
		goto a
	}
	q = Fn5550(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q < 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if s <= 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	g = 4
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	m.G0 = b + 16
	return
a:
	g = 2
	goto e
c:
	e = l0 + d
	goto d
b:
	return
}
func Fn5255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, b, i, j, k, e, l, n, f, o, p, c, q, r, s int32
	var t, g int32
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9566(m, i, e, 9069318, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o != 8 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if c == 0 {
		goto a
	}
	q = Fn5550(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q < 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if s <= 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	g = 4
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	m.G0 = b + 16
	return
a:
	g = 2
	goto e
c:
	e = l0 + d
	goto d
b:
	return
}
func Fn5258(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, b, i, j, k, e, l, n, f, o, p, c, q, r, s int32
	var g int32
	var t float64
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9566(m, i, e, 9069318, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o != 8 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if c == 0 {
		goto a
	}
	q = Fn5550(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q < 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if s <= 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(l1))) = t
	g = 5
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	m.G0 = b + 16
	return
a:
	g = 2
	goto e
c:
	e = l0 + d
	goto d
b:
	return
}
func Fn5259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, b, i, j, k, e, l, n, f, o, p, c, q, r, s int32
	var g int32
	var t float64
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9566(m, i, e, 9069318, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o != 8 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if c == 0 {
		goto a
	}
	q = Fn5550(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q < 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if s <= 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(l1))) = t
	g = 5
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	m.G0 = b + 16
	return
a:
	g = 2
	goto e
c:
	e = l0 + d
	goto d
b:
	return
}
func Fn5363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, n, c int32
	d = m.G0
	a = d - 48
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = a + 32
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = a + 40
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 36
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a + 44
	f = Fn9565(m, e, 8514543, a+16)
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
	m.G0 = a + 48
	return c
a:
	return 0
b:
	h = *(*int32)(unsafe.Add(b, uint32(a)+44))
	*(*int32)(unsafe.Add(b, uint32(a))) = h
	i = *(*int32)(unsafe.Add(b, uint32(a)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = i
	j = *(*int32)(unsafe.Add(b, uint32(a)+40))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = j
	k = *(*int32)(unsafe.Add(b, uint32(a)+32))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = k
	l = Fn5476(m, l1, l4, l2, 9075449, 8534330, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = l
	c = 0
	goto c
}
func Fn5376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, n, c int32
	d = m.G0
	a = d - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = a + 36
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = a + 32
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 40
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a + 44
	f = Fn9565(m, e, 8702503, a+16)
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
	m.G0 = a + 48
	return c
a:
	return 0
b:
	h = *(*int32)(unsafe.Add(b, uint32(a)+44))
	*(*int32)(unsafe.Add(b, uint32(a))) = h
	i = *(*int32)(unsafe.Add(b, uint32(a)+40))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = i
	j = *(*int32)(unsafe.Add(b, uint32(a)+36))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = j
	k = *(*int32)(unsafe.Add(b, uint32(a)+32))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = k
	l = Fn5476(m, l1, l4, l2, 9078386, 8427133, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = l
	c = 0
	goto c
}
func Fn5383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, c int32
	var n float64
	d = m.G0
	a = d - 80
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = a + 60
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = a + 76
	f = Fn9565(m, e, 8389837, a+32)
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
	j = *(*int32)(unsafe.Add(b, uint32(a)+72))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = j
	n = *(*float64)(unsafe.Add(b, uint32(a)+64))
	*(*float64)(unsafe.Add(b, uint32(a)+8)) = n
	k = Fn5476(m, l1, l4, l2, 9013292, 8427048, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = k
	c = 0
	goto c
}
func Fn5472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, e, f, c, n, o, p, q, r, s, t int32
	var u, g, d int32
	_ = s
	h = m.G0
	b = h - 32
	m.G0 = b
	i = Fn5461(m, l0, b+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		goto d
	}
	k = Fn11261(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e <= 0 {
		d = l1
		goto b
	}
	f = e
e:
	c = Fn5463(m, l0, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5464(m, l0, c, p, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = Fn11309(m, r, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	g = f - 1
	if g != 0 {
		f = g
		goto e
	}
	d = l1
b:
	m.G0 = b + 32
	return d
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	d = 0
	goto b
f:
	Fn9593(m, l1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, A, b, i, j, B, C, D, d, c, e, k, l, n, E, o int32
	var p, q, r, f, s, F, t, G, H, u, I, J, K, L, N int32
	var v, w, x, y, g, z, O int64
	_ = L
	h = 0
	A = m.G0
	b = A - 1056
	m.G0 = b
	i = b + 32
	j = 1024
	base.MemoryFill(m, i, h, j)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	B = Fn5449(m, l2, i, j, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 <= B {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	u = -1
f:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if I == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = Fn11309(m, K, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
h:
	m.G0 = b + 1056
	return u
a:
	return 0
d:
	D = int32(*(*int8)(unsafe.Add(a, uint32(b)+32)))
	w = 0
	d = b + 32 | 1
b:
	c = d + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	k = e & 255
	if k == 32 {
		d = c
		goto b
	}
	if 4294967290 < uint32(e-14) {
		d = c
		goto b
	}
	l = 1
	switch k - 43 {
	case 0:
		n = l
		goto c
	default:
	case 2:
		goto i
	}
	o = c - 1
	p = e
	q = l
j:
	r = p - 48
	if uint32(r) <= 9 {
		goto k
	}
	g = w
l:
	if q != 0 {
		goto m
	}
	z = g
n:
	G = Fn5506(m, b+16, l2, D, z, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 <= G {
		u = h
		goto f
	}
	goto e
c:
	E = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	o = c
	p = E
	q = n
	goto j
i:
	n = 0
	goto c
k:
	f = o + 1
	s = r
	x = w
o:
	y = x*10 - base.I64_extend_i32_u(s)
	F = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	t = F - 48
	if uint32(t) < 10 {
		f = f + 1
		s = t
		x = y
		goto o
	}
	g = y
	goto l
m:
	z = 0 - g
	goto n
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = O
	goto h
}
func Fn5530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, o, p, q, r, c int32
	var d, s int64
	_ = o
	e = m.G0
	b = e - 32
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	f = Fn5461(m, l2, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = Fn5529(m, l2, h, base.B2i32(l4 == -559038242), b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if k == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = Fn11309(m, n, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
c:
	m.G0 = b + 32
	return c
b:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if q == 0 {
		goto e
	}
	Fn9593(m, l3, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	c = -1
	goto c
a:
	return 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	c = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
}
func Fn5536(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, q, r, s, c int32
	var d, e int64
	_ = r
	f = m.G0
	b = f - 32
	m.G0 = b
	g = Fn11264(m, base.I32_wrap_i64(l2))
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if 0 < l2 {
		goto c
	}
d:
	c = 0
e:
	m.G0 = b + 32
	return c
a:
	return 0
c:
	d = l2
f:
	i = Fn5461(m, l0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		c = -1
		goto e
	}
	k = Fn11261(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5462(m, l0, b+16, n, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if base.B2i32(l3 != -559038242) == 0 {
		goto g
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn11308(m, q, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = d - 1
	if e != 0 {
		d = e
		goto f
	}
	goto d
g:
	Fn5511(m, b+16, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, i, j, k, d, b, l, e, f, g, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if c == 0 {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
		if h&64 != 0 {
			return l1
		}
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
		return l1
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = j + k
	b = Fn9490(m, d&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		base.MemoryCopy(m, e, c+16, f)
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		base.MemoryCopy(m, e+f, l1+16, g)
	} else {
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d))) = uint8(n)
	return b
}
func Fn5573(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, n, h, i, j, d, f, c, o, p, q, r, s, e, t int32
	var k, l, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto d
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = base.I32_rem_u_s(n, h)
	j = b
	d = 0
	f = h
f:
	c = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(i) < uint32(d) {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(o+d) <= uint32(i) {
		e = f
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Fn5550(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	e = s
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = t + d
	if uint32(k) < uint32(e) {
		j = c
		d = k
		f = e
		goto f
	}
a:
	Fn5572(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto e
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == 0 {
		goto a
	}
	Fn5574(m, l, b+12)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto a
	}
c:
	return 0
}
func Fn5910(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, k, l, n, e, f, c, g, h, o, p, b, q, r, s int32
	var t, i, j, u int64
	d = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < d {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch n - 36 {
	case 0, 7, 9:
		goto e
	default:
	case 6:
		goto f
	}
a:
	Fn9443(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = m.G0
	m.G0 = s + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn9443(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if t <= 0 {
		b = f
		goto b
	}
	c = d
	i = 0
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(g+c)))
	if h == 0 {
		b = g
		goto b
	}
	Fn5910(m, h, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	j = i + 1
	u = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if j < u {
		c = c + 4
		i = j
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b = p
	goto b
e:
	if l1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		b = e
		goto b
	}
	goto a
c:
	return
}
func Fn6041(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, c, i, j, k, e, f, l, n, o, d, p, q int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9565(m, h, 9069318, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto c
	}
d:
	m.G0 = b + 16
	return
a:
	return
c:
	e = c - 32
	f = c - 12
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l != 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c-8))) = 2
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(c-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	q = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto d
e:
	Fn11805(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6166(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, t, u, v, w, b, i, x, y, j, z, A, B, d, C int32
	var k, D, g, h, l, n, o, e, p, f, q, r int32
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	u = Fn9565(m, t, 8640985, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if u == -1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if b == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	d = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if b != d {
		goto e
	}
f:
	r = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
a:
	m.G0 = c + 16
	return
c:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[33]))
	if i != 0 {
		goto h
	}
i:
	j = 0
	Fn11878(m, j, 8491231, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	y = *(*int32)(unsafe.Add(a, _consts[58]))
	if x == y {
		goto a
	}
	goto i
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto j
	}
	o = d
k:
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = base.B2i32(e == b)
	if e == b {
		f = p
		goto b
	}
	if e != 0 {
		o = e
		goto k
	}
	f = p
b:
	q = f
l:
	if q == 0 {
		r = 2
		goto g
	}
	goto f
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if k == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+288))
	g = D
	h = k - 1
n:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	n = base.B2i32(l == b)
	if l == b {
		f = n
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h - 1
		goto n
	}
	f = n
	goto b
m:
	q = 0
	goto l
}
func Fn6168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, d, c, h, b, e, i, j, f, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	_, _ = t, v
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(h-d)))
	if b == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if o != 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if p == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if q&32 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = *(*int32)(unsafe.Add(a, _consts[58]))
	t = Fn10008(m, s, 0, 8584087, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[33]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, _consts[58]))
	if i == j {
		goto a
	}
	goto g
b:
	return
e:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
c:
	v = Fn9574(m, l1, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, v, b, i, w, x, j, y, z, k, l, c, A, n, B int32
	var f, g, o, p, q, d, r, e, s, h int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(v-16)))
	if b == 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if z&83 != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if k != 3179 {
		goto f
	}
	l = 0
g:
	if l != 0 {
		h = 3
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[59]))
	if c != b {
		goto h
	}
i:
	h = 3
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
j:
	return
c:
	Fn9528(m)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return
	}
k:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[33]))
	if i != 0 {
		goto l
	}
m:
	j = 0
	Fn11878(m, j, 8491231, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto k
	}
	return
l:
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	x = *(*int32)(unsafe.Add(a, _consts[58]))
	if w == x {
		goto j
	}
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	l = k
	goto g
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if A&1 != 0 {
		goto n
	}
	q = b
o:
	d = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(d == c)
	if d == c {
		e = r
		goto a
	}
	if d != 0 {
		q = d
		goto o
	}
	e = r
a:
	s = e
p:
	if s == 0 {
		h = 2
		goto b
	}
	goto i
n:
	n = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if n == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+288))
	f = B
	g = n - 1
r:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = base.B2i32(o == c)
	if o == c {
		e = p
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g - 1
		goto r
	}
	e = p
	goto a
q:
	s = 0
	goto p
}
func Fn6269(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, y, z, A, B, l, n, C, D, o, E, p, b, q, F int32
	var G, g, h, H, r, i, s, d, e, I, t, J, K, u, j, v int32
	var k, f, L, N, w int32
	_ = F
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	z = Fn9565(m, y, 9053415, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == -1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(B-16)))
	if l == 0 {
		goto f
	}
	p = l + 132
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto g
	}
	g = q
h:
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h+(H|g)<<2)))
	if r == -1 {
		goto i
	}
	i = r + h
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s == b {
		k = i
		goto d
	}
	d = i
	e = s
j:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if I != g {
		goto b
	}
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != J {
		goto b
	}
	K = Fn28009(m, e+16, b+16, t)
	a = m.M
	if K == 0 {
		k = d
		goto d
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == -1 {
		goto k
	}
	j = u + h
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v != b {
		d = j
		e = v
		goto j
	}
	k = j
d:
	f = k
e:
	if f == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if N&64 != 0 {
		goto m
	}
	w = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
a:
	m.G0 = c + 16
	return
c:
	return
f:
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	if n != 0 {
		goto o
	}
p:
	o = 0
	Fn11878(m, o, 8491231, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(n)+16))
	D = *(*int32)(unsafe.Add(a, _consts[58]))
	if C == D {
		goto a
	}
	goto p
g:
	F = Fn11774(m, b)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = G
	goto h
i:
	f = 0
	goto e
k:
	f = 0
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
m:
	w = 3
	goto n
}
func Fn6442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, d, n, o, e, p, q, r, s, g, f, h, c, i, j int32
	var t, u, b int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k != 8 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 8 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if o == q {
		goto c
	}
b:
	r = Fn11590(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	return r
c:
	g = 72
	f = *(*int32)(unsafe.Add(a, uint32(e-g)))
	h = *(*int32)(unsafe.Add(a, uint32(d-g)))
	if h != 0 {
		goto e
	}
	c = 1
	if f != 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d-68)))
	if i == 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e-68)))
	if j == 0 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if t != u {
		b = c
		goto a
	}
	b = 0
a:
	return b
d:
	return 0
e:
	if f != 0 {
		return base.B2i32(f != h)
	}
	return 1
}
func Fn6485(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s, d, t, u, v, w, x, e, y, c int32
	var f, z, A, i, B, C, j, D, E, F, k, G, H, I, g, h int32
	var J, K, L, N, O, P, Q, l int32
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	p = Fn9565(m, o, 8514543, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != t {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = 0
	y = m.G0
	c = y - 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(e)
	if d == e {
		goto b
	}
	if d != 1 {
		goto f
	}
	h = e
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+h))))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+h))))
	P = J | (L ^ O)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(P)
b:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(Q-l)>>31) - l
c:
	m.G0 = b + 32
	return
a:
	return
d:
	r = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn6481(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
e:
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn9541(m, u, 1, 8737624, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
f:
	f = e
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = A + f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = C + f
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	E = z | (B ^ D)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	k = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i+k))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	I = F | (G ^ H)
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(I)
	g = f + 2
	if d&-2 != g {
		f = g
		goto h
	}
	if d&1 == 0 {
		goto b
	}
	h = g
	goto g
}
func Fn6724(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, b, d, j, k, l, n, e, o, f, p, q, r, g, s int32
	var t, h int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	k = Fn9565(m, j, 8496133, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d-4128)))
	if n == 0 {
		goto c
	}
	f = d - 4104
	p = Fn28022(m, f)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = Fn7859(m, f, p, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t&64 != 0 {
		goto d
	}
	h = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = b + 16
	return
a:
	return
c:
	e = 0
	Fn11878(m, e, 8895340, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	h = 6
	goto e
}
func Fn6804(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, d, c, j, e, k, f, g, l, n, o, b, p, q, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	d = l0 + 16
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(c-4128)))
	if j == 0 {
		goto c
	}
	f = c - 4096
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto d
	}
	b = g
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p&64 != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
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
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	r = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	return
d:
	l = Fn6773(m, d, c-4168)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	b = o
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6824(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, n, b, o, p, q, r, d, f, g, h, s, e, i int32
	var t, c, u int32
	var v int64
	_ = q
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l-24)))
	b = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto c
	}
d:
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	q = Fn9987(m, p, 8802803, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	return
b:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
e:
	return
f:
	d = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&65280 == 0 {
		c = d
		goto a
	}
	if f&255 == 10 {
		goto g
	}
	e = d
h:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	c = e
a:
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	return
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if o != 0 {
		goto f
	}
	goto d
g:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	h = g + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if s == 0 {
		c = h
		goto a
	}
	e = h
	goto h
}
func Fn6825(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, n, b, o, p, q, r, d, f, g, h, s, e, i int32
	var t, c, u int32
	var v int64
	_ = q
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l-24)))
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if b != 0 {
		goto c
	}
d:
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	q = Fn9987(m, p, 8802803, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	return
b:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
e:
	return
f:
	d = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&65280 == 0 {
		c = d
		goto a
	}
	if f&255 == 10 {
		goto g
	}
	e = d
h:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	c = e
a:
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	return
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if o != 0 {
		goto f
	}
	goto d
g:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	h = g + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if s == 0 {
		c = h
		goto a
	}
	e = h
	goto h
}
func Fn6840(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, d, e, f, n, g, o, p, q, h, i, c, r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b-12)))
	d = *(*int32)(unsafe.Add(a, uint32(b-24)))
	e = b - 20
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	if g != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn9443(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
a:
	if l&2 != 0 {
		goto d
	}
	h = 0
	i = d
e:
	*(*int32)(unsafe.Add(a, uint32(b-16))) = h
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	if c != 0 {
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
c:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = q - 1
	i = d + 4
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r + 1
	goto g
}
func Fn6957(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, e, f, g, p, q, h, c, i, j, k, r, d, l, s int32
	var b, t int32
	var u int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e-88)))
	if f == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e-84)))
	h = f + q*40
	c = h + 8
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if i&65280 == 0 {
		b = c
		goto a
	}
	if i&255 == 10 {
		goto d
	}
	d = c
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
	b = d
a:
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	return
b:
	Fn9528(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
f:
	return
c:
	g = 0
	Fn11878(m, g, 8923822, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if r == 0 {
		b = k
		goto a
	}
	d = k
	goto e
}
func Fn6966(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, e, c, f, n, g, o, d, p, q int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	k = Fn9565(m, j, 9053415, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != -1 {
		goto c
	}
d:
	m.G0 = b + 16
	return
b:
	return
c:
	e = i - 8
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto e
	}
	Fn9443(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto d
e:
	Fn28045(m, c)
	a = m.M
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	goto g
}
func Fn6974(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, c, o, f, p, g, q, d, h, i, j, r, e, k, s int32
	var b, t int32
	var u int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if o == -1 {
		goto c
	}
	g = c - 112
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
b:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
e:
	return
c:
	f = 0
	Fn11878(m, f, 8923822, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	return
d:
	d = c - 120
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h&65280 == 0 {
		b = d
		goto a
	}
	if h&255 == 10 {
		goto f
	}
	e = d
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	b = e
a:
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if r == 0 {
		b = j
		goto a
	}
	e = j
	goto g
}
func Fn6978(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, c, o, f, p, g, q, d, h, i, j, r, e, k, s int32
	var b, t int32
	var u int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if o == -1 {
		goto c
	}
	g = c + -64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
b:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
e:
	return
c:
	f = 0
	Fn11878(m, f, 8923822, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	return
d:
	d = c - 72
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h&65280 == 0 {
		b = d
		goto a
	}
	if h&255 == 10 {
		goto f
	}
	e = d
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	b = e
a:
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if r == 0 {
		b = j
		goto a
	}
	e = j
	goto g
}
func Fn6979(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, c, o, f, p, g, q, d, h, i, j, r, e, k, s int32
	var b, t int32
	var u int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if o == -1 {
		goto c
	}
	g = c - 80
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
b:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
e:
	return
c:
	f = 0
	Fn11878(m, f, 8923822, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	return
d:
	d = c - 88
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h&65280 == 0 {
		b = d
		goto a
	}
	if h&255 == 10 {
		goto f
	}
	e = d
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	b = e
a:
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if r == 0 {
		b = j
		goto a
	}
	e = j
	goto g
}
func Fn7026(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, c, o, f, p, g, q, d, h, i, j, r, e, k, s int32
	var b, t int32
	var u int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if o == -1 {
		goto c
	}
	g = c - 24
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
b:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
e:
	return
c:
	f = 0
	Fn11878(m, f, 8923822, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	return
d:
	d = c - 32
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h&65280 == 0 {
		b = d
		goto a
	}
	if h&255 == 10 {
		goto f
	}
	e = d
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	b = e
a:
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if r == 0 {
		b = j
		goto a
	}
	e = j
	goto g
}
func Fn7043(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, l, b, n, d, o, e, f, c, p, q, r, s, t int32
	var g, u, v, w, h, x, y, z int32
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
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if n == -1 {
		goto f
	}
	e = b - 120
	f = b - 96
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+64))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	Fn6976(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+64))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.T0[v].(func(*base.Module, int32))(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = b - 56
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
c:
	Fn7040(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = m.G0
	m.G0 = z + 32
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
	d = 0
	Fn11878(m, d, 8923822, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, f, s, g, t, e, u, h, i, v, w, j, k, l, n int32
	var x, y, d, z, A, c, o, p, q int32
	r = m.G0
	b = r - 16
	m.G0 = b
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != f {
		goto d
	}
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto e
	}
	i = 1
	v = Fn9553(m, e, b+12, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	j = i
	k = e
	l = 9
g:
	n = 0
	Fn9530(m, l, j, n, n, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if d < 0 {
		goto h
	}
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = 1000000
	p = base.I32_div_u_s(d, o)
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(p)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = (d - p*o) * 1000
	q = Fn27774(m, c)
	a = m.M
	if q != 0 {
		goto i
	}
j:
	m.G0 = c + 16
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = y
	goto c
d:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		j = 0
		k = 0
		l = f
		goto g
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = h
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	Fn9538(m, 1, 8432941, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[23])) = q
	goto j
}
func Fn7336(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, n, e, f, g, h, o, i, p, q, j, r, b, k, l int32
	var s int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c-3) <= 4294967293 {
		goto d
	}
	e = l0 + 48
	if c == 1 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if f == 3 {
		goto e
	}
	if f == 2 {
		goto b
	}
	g = l0 - -64
	h = Fn9550(m, g, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	switch h {
	case 0:
		goto b
	default:
	case 2:
		b = h
		k = 9
		l = g
		goto c
	}
e:
	i = Fn11855(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if q&64 != 0 {
		goto f
	}
	j = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	return
c:
	Fn9530(m, k, b, 0, b, l)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
d:
	d = 1
	Fn9529(m, d, 2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = 0
		k = d
		l = 0
		goto c
	}
a:
	return
b:
	Fn11858(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
f:
	j = 6
	goto g
}
func Fn7616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, d, e, f, n, c, o, p, g, q, r, h, i, j, k int32
	var s, t, u, v, w, x int32
	_ = t
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(d) {
		goto c
	}
	if d == 0 {
		goto b
	}
	c = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o == 4 {
		goto d
	}
	g = 1
	q = Fn9553(m, c, b+12, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	h = g
	i = 9
	j = c
e:
	k = 0
	Fn9530(m, i, h, k, k, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	t = Fn9000(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn7607(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn8994(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto f
c:
	e = 1
	f = 0
	Fn9529(m, f, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		h = f
		i = e
		j = 0
		goto e
	}
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	goto b
}
func Fn7725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, s, g, t, b, u, h, v, c, w, i, x, j, k, l, n int32
	var o, p, y int32
	var z, d, q, A, e, r float64
	f = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 2 {
		goto c
	}
	b = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 5 {
		goto d
	}
	h = 1
	d = Fn9556(m, b, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if base.F64_ne(d, d) != 0 {
		j = b
		k = h
		goto e
	}
	q = d
f:
	c = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 5 {
		goto g
	}
	i = 2
	e = Fn9556(m, c, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if base.F64_eq(e, e) != 0 {
		r = e
		goto b
	}
	j = c
	k = i
e:
	l = 20
	n = j
	o = k
	p = 9
h:
	Fn9530(m, p, o, 0, l, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_div(q, r)
	return
c:
	g = 2
	Fn9529(m, g, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		l = 0
		n = f
		o = f
		p = 1
		goto h
	}
a:
	return
d:
	z = *(*float64)(unsafe.Add(a, uint32(b)))
	q = z
	goto f
g:
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	r = A
	goto b
}
func Fn7744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, d, k, e, l, f, c int32
	var n, o int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	b = Fn9107(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[63]))
	if j != -1 {
		goto d
	}
e:
	if b != 0 {
		goto f
	}
	l = Fn12060(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[63])) = l
	f = Fn12061(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[64])) = f
	c = f
a:
	if c < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return
b:
	Fn9528(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
c:
	return
d:
	d = *(*int32)(unsafe.Add(a, _consts[64]))
	if d != -1 {
		c = d
		goto a
	}
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[63])) = k
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[64])) = e
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*uint32)(unsafe.Add(a, _consts[65])) = uint32(n)
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, _consts[66])) = o
	c = e
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7798(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, e, p, f, g, h, q, i, j, k, l, r, b, s, t int32
	var c, u, n, v int32
	d = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != d {
		goto b
	}
	g = l0 + 48
	h = 9
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == h {
		goto c
	}
	i = 1
	j = h
	k = g
	l = 14
d:
	Fn9530(m, j, i, 0, l, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
c:
	b = Fn7799(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if n&65280 != 0 {
		goto f
	}
g:
	return
b:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = 0
		i = f
		j = d
		k = 0
		l = f
		goto d
	}
a:
	return
e:
	Fn9537(m, 1, 8433668, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	goto g
}
func Fn7802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, g, n, h, i, b, o, j, p, c, d, e, f, q, r, k int32
	var s, t, u, v int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 2 {
		goto c
	}
	i = l0 + 48
	b = 9
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o != b {
		goto d
	}
	j = l0 - -64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if p == 7 {
		goto e
	}
	c = 2
	d = j
	e = b
	f = 6
b:
	Fn9530(m, e, c, 0, f, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	k = Fn7799(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	u = Fn7801(m, k, r)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != -1 {
		goto g
	}
h:
	return
c:
	g = 2
	Fn9529(m, g, g)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		h = 0
		c = h
		d = 0
		e = 1
		f = h
		goto b
	}
a:
	return
d:
	c = 1
	d = i
	e = b
	f = 14
	goto b
f:
	Fn9537(m, 1, 8433668, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto h
}
func Fn7803(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, g, n, h, i, b, o, j, p, c, d, e, f, q, r, k int32
	var s, t, u, v int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 2 {
		goto c
	}
	i = l0 + 48
	b = 9
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o != b {
		goto d
	}
	j = l0 - -64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if p == 7 {
		goto e
	}
	c = 2
	d = j
	e = b
	f = 6
b:
	Fn9530(m, e, c, 0, f, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	k = Fn7799(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	u = Fn7804(m, k, r)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != -1 {
		goto g
	}
h:
	return
c:
	g = 2
	Fn9529(m, g, g)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		h = 0
		c = h
		d = 0
		e = 1
		f = h
		goto b
	}
a:
	return
d:
	c = 1
	d = i
	e = b
	f = 14
	goto b
f:
	Fn9537(m, 1, 8433668, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto h
}
func Fn7806(m *base.Module, l0 int32) {
	a := m.M
	var b, c, h, e, i, j, k, l, d, n, f, o, p, q, r, s int32
	var g int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	e = h - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&-1008 != 0 {
		goto c
	}
	Fn11215(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	Fn9628(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&-1008 != 0 {
		goto b
	}
	Fn11215(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9443(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	return
d:
	Fn11600(m, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
e:
	Fn11600(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, p, f, q, b, r, s, g, h, t, i, j, k, l, u int32
	var c, n, o, v, w int32
	d = 0
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != e {
		goto c
	}
	b = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 6 {
		goto d
	}
	g = 1
	h = Fn9547(m, b, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	i = b
	j = 9
	k = g
	l = 4
e:
	Fn9530(m, j, k, 0, l, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != 1 {
		goto f
	}
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	return
c:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		i = d
		j = e
		k = d
		l = 0
		goto e
	}
a:
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	c = s
	goto b
f:
	if n != 0 {
		goto h
	}
	o = 8912612
i:
	Fn8929(m, 0, 8192, o, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	o = 8944307
	goto i
}
func Fn7908(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, p, f, q, b, r, s, g, h, t, i, j, k, l, u int32
	var c, v, w, n, x, y, o int32
	d = 0
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != e {
		goto c
	}
	b = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 6 {
		goto d
	}
	g = 1
	h = Fn9547(m, b, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	i = b
	j = 9
	k = g
	l = 4
e:
	Fn9530(m, j, k, 0, l, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == 0 {
		goto f
	}
	n = Fn7909(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if y&64 != 0 {
		goto g
	}
	o = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	return
c:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		i = d
		j = e
		k = d
		l = 0
		goto e
	}
a:
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	c = s
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	return
g:
	o = 6
	goto h
}
func Fn7997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, f, c, i, j, d, e, k, l, q, n, g, o, p, h, r int32
	if l2 != 0 {
		goto b
	}
	h = l0
c:
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(r)
	return h - l0
b:
	a = l1
	f = l2
	c = l0
d:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	j = f - 1
	if uint32(j) < 2 {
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
	k = 6
	l = 9
	q = int32(uint32(e)>>(uint(k)%32))*l + (e&15 | (int32(uint32(d)>>(uint(k)%32))*l+d)<<4)
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(q)
	n = a + 2
	g = f - 3
e:
	o = 1
	p = c + o
	if g != 0 {
		a = n + o
		f = g
		c = p
		goto d
	}
	h = p
	goto c
a:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(i)
	n = a
	g = j
	goto e
}
func Fn8023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, d, e, p, f, g, h, c, i, j, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn8024(m, l0, l1, l2, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	if e == 0 {
		goto e
	}
f:
	return e
c:
	n = Fn8024(m, l0, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
d:
	return 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f <= d {
		goto a
	}
	g = (f - d) << 2
	if g == 0 {
		goto a
	}
	base.MemoryFill(m, b+d<<2+8, int32(0), g)
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == 0 {
		goto g
	}
	c = h
h:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i <= 0 {
		goto b
	}
	j = i << 2
	if j == 0 {
		goto b
	}
	base.MemoryFill(m, c+8, int32(0), j)
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k != 0 {
		c = k
		goto h
	}
	goto f
g:
	return 0
}
func Fn8136(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, f, g, c, n, h, o, d, p, e, i, q, r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if f != 0 {
		goto b
	}
	d = b
c:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 6
	p = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if i&65280 != 0 {
		goto d
	}
e:
	return
a:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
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
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	h = c + 16
	if h != g+f<<4 {
		c = h
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = o
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	goto e
}
func Fn8167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, c, h, i, d, j, k, e, l, n, f, o, p, q, r int32
	var s, t, u, v int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = m.T0[i].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c-8)))
	e = *(*int32)(unsafe.Add(a, uint32(k+l2<<3+24)))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(d-4)))
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, s, l3, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != -1 {
		goto b
	}
	Fn11805(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = 16
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[67]))))
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	Fn10068(m, n+f, q+f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, i, d, e, j, k, l, b, n, o, p, q, r, s int32
	var t, u, v, w, x, f int32
	_, _, _ = o, r, w
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = d + 16
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = Fn8300(m, l0, e, e+j)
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
	case 12:
		goto g
	}
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	if t != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[69]))
	w = Fn9987(m, v, 8635965, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	f = -1
e:
	return f
f:
	q = *(*int32)(unsafe.Add(a, _consts[68]))
	r = Fn9987(m, q, 8923251, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	n = *(*int32)(unsafe.Add(a, _consts[68]))
	o = Fn9987(m, n, 8439116, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	c = 0
	h = Fn8300(m, l0, c, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto d
	}
a:
	return 0
h:
	Fn9518(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var a, f, c, g, b, d int32
	if uint32(l1) < uint32(l2) {
		goto b
	}
c:
	d = l2
d:
	return d
b:
	a = l1
e:
	f = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	switch f - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto f
	default:
		d = a
		goto d
	case 14, 30:
		goto g
	}
h:
	goto c
a:
	if uint32(b) < uint32(l2) {
		a = b
		goto e
	}
	goto h
g:
	b = a + 1
	goto a
f:
	c = Fn8277(m, l0, a, l2, l3)
	e = m.M
	g = m.ExcPending
	if g != 0 {
		goto i
	}
	if c != 0 {
		b = c
		goto a
	}
	return 0
i:
	return 0
}
func Fn8312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, b, g, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t, u int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if f != 7 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(g) < 2 {
		goto c
	}
	h = Fn11286(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j&64 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k - 1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = Fn11297(m, n, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p == 1 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	Fn9591(m, d, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = u + 1
b:
	return
a:
	return
d:
	q = Fn11261(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	goto e
}
func Fn8363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, c, l, n, o, p, q, r, d int32
	var s, t, u, v, w int32
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto c
	}
	d = Fn8362(m, l0, l1, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.T0[u].(func(*base.Module, int32, int32))(m, t, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto b
	}
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	j = Fn11852(m, b+28, 0, 9139986, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, l, n, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9443(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	h = Fn11852(m, b+28, 0, 9139977, b+16)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = h
		goto e
	}
a:
	return
}
func Fn8433(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, o, d, e, p, q, r, s int32
	var f int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if i == 8 {
		goto c
	}
	c = 0
d:
	k = Fn9566(m, h, c, 8556841, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(o-8)))
	if d == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = Fn13202(m, d, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto f
	}
	f = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
b:
	m.G0 = b + 32
	return
c:
	c = l0 + 16
	goto d
a:
	return
e:
	e = 0
	Fn11878(m, e, 8490611, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	f = 2
	goto g
}
func Fn8473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, c, j, e, k, l, n, o, p, q, d, r, s int32
	var f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = Fn28022(m, l0)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[71]))
	c = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = Fn11291(m, 25635256, c, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	Fn28045(m, c)
	a = m.M
b:
	m.G0 = b + 16
	return
a:
	return
c:
	l = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if l&128 != 0 {
		goto e
	}
	p = Fn9463(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	goto d
e:
	n = Fn9441(m, 12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto f
}
func Fn8486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, b, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t, e int32
	c = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	h = Fn9565(m, g, 8496113, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	d = Fn11510(m, k, 8395300, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, _consts[74]))
	r = Fn11510(m, p, 8396881, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
b:
	m.G0 = b + 32
	return
a:
	return
c:
	e = 3
	goto d
}
func Fn8497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, d, c, r, s, g, t, u, e, v, w int32
	var h, i, f, j, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	o = Fn9565(m, n, 8580701, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == -1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(q-32)))
	if d != 0 {
		goto e
	}
f:
	Fn11882(m, 8491047, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if s == 1 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		f = -1
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn28045(m, v)
	a = m.M
	if e == 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if w == 0 {
		goto d
	}
	h = Fn28018(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	if h != 0 {
		f = 0
		goto c
	}
	Fn27619(m, c+8, 14, 0)
	a = m.M
	j = -1
j:
	if j != 0 {
		goto k
	}
	k = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != 0 {
		goto g
	}
	goto f
h:
	g = 0
	Fn11878(m, g, 8917025, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
c:
	j = f
	goto j
d:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	f = i
	goto c
k:
	k = 2
	goto l
}
func Fn8533(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, c, d, n, o, e, p, f, q, r, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9565(m, i, 8720096, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-32)))
	if c != 0 {
		goto c
	}
d:
	Fn11882(m, 8491047, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if o == 1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f < 0 {
		goto g
	}
	q = Fn27597(m, d, base.I64_extend_i32_u(f))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto h
	}
	g = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto e
	}
	goto d
f:
	e = 0
	Fn11878(m, e, 8917025, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	g = 2
	goto i
}
func Fn8537(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, d, l, c, e, n, o, f, p, q, r, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9565(m, i, 8720096, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-32)))
	if c != 0 {
		goto d
	}
e:
	Fn11882(m, 8491047, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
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
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if o == 1 {
		goto g
	}
	q = Fn27742(m, e, base.I64_extend_i32_u(d))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto h
	}
	g = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto f
	}
	goto e
g:
	f = 0
	Fn11878(m, f, 8917025, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
h:
	g = 2
	goto i
}
func Fn8554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, c, d, g, j, b, f, k, l, n, o, p, q, h, r, s int32
	var t, e int32
	var u int64
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g == 0 {
		goto c
	}
	u = Fn27646(m, g, l1, base.I64_extend_i32_u(l2))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = base.I32_wrap_i64(u)
	if b < 0 {
		goto d
	}
	if l2 <= b {
		goto e
	}
	h = 0
f:
	if h == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t + b
	e = b
b:
	m.G0 = c + 16
	return e
c:
	e = 0
	goto b
a:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	l = k | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(l)
	n = Fn27623(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	Fn8929(m, 0, 2, 8571797, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn28045(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	e = -1
	goto b
e:
	h = b
	goto f
g:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	s = r | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(s)
	e = b
	goto b
}
func Fn8586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, p, q, c, r, s, t int32
	var u, v, w, d, e, x, y, z, A int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	p = *(*int32)(unsafe.Add(a, uint32(o)+180))
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 2, i, j, 0, l0+692, k, l, n, p, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = c
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	x = *(*int32)(unsafe.Add(a, uint32(e)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = m.G0
	m.G0 = A + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, s, 4, 0, 2, 1, t, u, l0+120)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto d
}
func Fn8615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, l, n, f, o, d, g, p, q, r, s, t, h, u int32
	var v, w, i, x, y, z, e, A, B, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	if l1 != 0 {
		goto c
	}
d:
	d = 0
e:
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	s = Fn11852(m, b+12, 0, 8569380, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, u, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 1 {
		e = h
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	z = *(*int32)(unsafe.Add(a, uint32(y)+520))
	if z != 0 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	e = i
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = e
g:
	m.G0 = b + 16
	return j
c:
	c = 23111200
h:
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = Fn28011(m, l, l1)
	a = m.M
	if n == 0 {
		goto i
	}
	f = c + 28
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		c = f
		goto h
	}
	goto d
i:
	d = c
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	p = *(*int32)(unsafe.Add(a, uint32(g)+556))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32, int32, int32, int32))(m, g, 2019, 9210829, 8935541)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = 1
		goto g
	}
a:
	return 0
}
func Fn8628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, b, d, j, k, l, e, n, o, p, c, q, r, s, t, f int32
	var g, h, u, v int32
	var w int64
	i = m.G0
	b = i - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	j = *(*int32)(unsafe.Add(a, uint32(d)+556))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = *(*int32)(unsafe.Add(a, uint32(e)+24))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32))(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l3 != 0 {
		goto b
	}
	c = 9357320
c:
	q = Fn28022(m, c)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	w = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	if l1 != 0 {
		goto d
	}
	f = 9357320
e:
	if l2 != 0 {
		goto f
	}
	g = 9357320
g:
	if l2 != 0 {
		goto h
	}
	h = 0
i:
	u = Fn8570(m, l0, f, g, h, c, q, b+8, t, 0, r, l4, 1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 16
		return u
	}
a:
	return 0
b:
	c = l3
	goto c
d:
	f = l1
	goto e
f:
	g = l2
	goto g
h:
	h = l5
	goto i
}
func Fn8764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, e, f, j, b, c, k, g, l, n, o, p, q, r, d int32
	var s, t, u int32
	var v int64
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	e = 1
	if l0 == 0 {
		d = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		d = e
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if j != 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[77]))
	if b == 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
	c = 63
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == k {
		goto a
	}
	g = b + c<<3
	v = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = v + 1
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+44))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[q].(func(*base.Module, int32))(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = o
c:
	s = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = m.G0
	m.G0 = u + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = 64
	goto f
b:
	return 0
}
func Fn8768(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, d, b, f, n, g, o, p, q, h, r, s, t, i, u int32
	var v, w, e, x, y, c, j, z int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	d = 1
	if l0 == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	r = *(*int32)(unsafe.Add(a, uint32(h)+556))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.T0[s].(func(*base.Module, int32))(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+128))
	u = *(*int32)(unsafe.Add(a, uint32(i)+556))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.T0[v].(func(*base.Module, int32))(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == e {
		c = e
		goto a
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(y)
	c = e
a:
	j = c
e:
	z = m.G0
	m.G0 = z + 32
	return j
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = *(*int32)(unsafe.Add(a, uint32(g)+556))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, g, 2030, 9210829, 8919842)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		j = 1
		goto e
	}
b:
	return 0
}
func Fn8851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = -2
	if l1 == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(e) <= 250 {
		goto b
	}
	switch e - 251 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	if uint32(l1) < 9 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 9
	j = *(*int32)(unsafe.Add(a, uint32(b)+1))
	c = j
a:
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	return f
e:
	if uint32(l1) < 4 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 4
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	return h | i<<16
d:
	if uint32(l1) < 3 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 3
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	return -1
}
func Fn8891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, c, l, n, o, p, q, d, r, e, s int32
	var t, u, v, f, w int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = Fn8877(m, l1, b, i, j, k, l0+692, c, l, 10)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	f = 1
d:
	w = m.G0
	m.G0 = w + 32
	return f
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, _consts[78]))
	d = m.T0[q].(func(*base.Module, int32) int32)(m, p+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(s+t))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = v
	f = 0
	goto d
e:
	base.MemoryCopy(m, d, c, e)
	goto f
}
func Fn8937(m *base.Module) {
	a := m.M
	var b, d, h, e, i, c, f, j, g, k int32
	b = *(*int32)(unsafe.Add(a, _consts[79]))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, _consts[80]))
	if c != 0 {
		goto f
	}
g:
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = h - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, _consts[79])) = 0
	goto e
h:
	Fn28045(m, b)
	a = m.M
	goto a
c:
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	g = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto i
	}
	Fn9443(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	goto g
i:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn9049(m *base.Module, l0 int32) {
	a := m.M
	var b, e, o, c, f, p, g, q, h, i, r, j, d, k, s, t int32
	var l, u, v, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		if e != 0 {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			c = b + o<<2
			f = e
			for {
				p = *(*int32)(unsafe.Add(a, uint32(c)))
				Fn28045(m, p)
				a = m.M
				g = f - 1
				if g != 0 {
					c = c + 4
					f = g
					continue
				}
				break
				break
			}
			q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			h = q
		} else {
			h = b
		}
		Fn28045(m, h)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l0)))
		if r != 0 {
			j = 0
			d = j
			k = j
			for {
				s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				t = *(*int32)(unsafe.Add(a, uint32(s+d)))
				Fn28045(m, t)
				a = m.M
				l = k + 1
				u = *(*int32)(unsafe.Add(a, uint32(l0)))
				if uint32(l) < uint32(u) {
					d = d + 4
					k = l
					continue
				}
				break
				break
			}
			v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			n = v
		} else {
			n = i
		}
		Fn28045(m, n)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	} else {
	}
	return
}
func Fn9091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, q, d, h, i, j, r, k, s, l, t, u, e, f, g int32
	var n, o, v, w, p int32
	c = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != q {
		goto a
	}
	if b == 0 {
		goto b
	}
	if b != 1 {
		goto c
	}
	g = c
	n = c
d:
	o = 16
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o+g))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o+g))))
	p = n | (v ^ w)
e:
	return p
a:
	return -1
b:
	return 0
c:
	d = c
	h = c
f:
	i = l0 + d
	j = 16
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i+j))))
	k = l1 + d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k+j))))
	l = 17
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	e = h | (r ^ s) | (t ^ u)
	f = d + 2
	if b&-2 != f {
		d = f
		h = e
		goto f
	}
	if b&1 == 0 {
		p = e
		goto e
	}
	g = f
	n = e
	goto d
}
func Fn9243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, n, f, g, o, h, i, j, c, d, b, e, p int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if f != 0 {
		goto d
	}
e:
	switch l1 - 2 {
	case 0:
		goto f
	default:
		b = -2
	case 3:
		goto g
	}
a:
	e = b
b:
	p = m.G0
	m.G0 = p + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	if g != -2 {
		b = g
		goto a
	}
	goto e
h:
	return 0
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if l2 == 0 {
		goto i
	}
	d = 0
	if c&2 == d {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c & -3
	b = d
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = l2
	i = 2147483647
	if uint32(i) <= uint32(h) {
		goto j
	}
	j = h
k:
	e = j
	goto b
j:
	j = i
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c | 2
	e = 0
	goto b
}
func Fn9314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, i, f, j, g, h, k, d, l, n, o, p, c int32
	var q, r int64
	e = -1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		c = e
		goto a
	}
	switch l1 {
	case 0:
		goto b
	case 1, 2, 3, 5:
		goto c
	case 4:
		goto d
	default:
		c = e
	}
a:
	return c
d:
	d = 0
	if l2 == d {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 2
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = r
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	p = n | o&254
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(p)
	c = d
	goto a
c:
	h = 0
	if l2 == h {
		c = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	return 0
b:
	if l2 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	f = Fn27944(m, i, l0+66)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if f != 0 {
		goto g
	}
	g = -1
h:
	return g
e:
	return 0
f:
	return 0
g:
	g = 0
	goto h
}
func Fn9351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, g, f, h, i, j, k, l, c int32
	d = -1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 5 < uint32(e) {
		c = d
		goto a
	}
	if int32(1)<<(uint(e)%32)&50 == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if f&65280 != 0 {
		goto d
	}
e:
	switch l1 - 34 {
	case 0, 2:
		goto b
	case 1:
		goto f
	default:
	}
	switch l1 - 132 {
	case 0, 2:
		goto b
	default:
	}
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if j == 1 {
		goto g
	}
	Fn11704(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
h:
	c = 0
a:
	return c
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
	goto e
b:
	Fn11702(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto h
	}
c:
	return 0
g:
	Fn11805(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return -1
}
func Fn9362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, C, f, D, l, g, n, o, p, b, q, r, E, F, h, G int32
	var s, i, t, u, v, c, w, H, I, x, j, y, d, J, z, k int32
	var A, e, K int32
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto c
	}
	if l0 == l1 {
		e = 1
		goto a
	}
	f = 0
	D = *(*int32)(unsafe.Add(a, _consts[81]))
	l = *(*int32)(unsafe.Add(a, uint32(l1+D<<2+132)))
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	n = l2 + int32(uint32(g)>>3)&536870908
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if int32(uint32(o)>>(uint(g)%32))&1 != 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(int64(int32(1)<<(uint(g)%32)) | int64(o))
	p = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if p == 0 {
		e = f
		goto a
	}
	b = p
	q = f
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto e
	}
	if l0 == r {
		d = 1
		goto b
	}
	h = 0
	G = *(*int32)(unsafe.Add(a, _consts[81]))
	s = *(*int32)(unsafe.Add(a, uint32(r+G<<2+132)))
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	t = l2 + int32(uint32(i)>>3)&536870908
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if int32(uint32(u)>>(uint(i)%32))&1 != 0 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = int32(int64(int32(1)<<(uint(i)%32)) | int64(u))
	v = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if v == 0 {
		d = h
		goto b
	}
	c = v
	w = h
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = Fn9362(m, l0, H, l2)
	a = m.M
	if I != 0 {
		goto g
	}
	j = w
h:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y != 0 {
		c = y
		w = j
		goto f
	}
	d = j
b:
	J = m.G0
	m.G0 = J + 32
	if d != 0 {
		goto i
	}
	k = q
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if A != 0 {
		b = A
		q = k
		goto d
	}
	e = k
a:
	K = m.G0
	m.G0 = K + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(x)
	j = x
	goto h
i:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(z)
	k = z
	goto j
}
func Fn9423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, c, C, D, q, E, b, r, F, G, h, i, H, s, j int32
	var t, d, e, I, u, J, K, v, k, w, l, f, n, g, L, x int32
	var N, O, y, z, A, B int32
	_ = F
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o != 0 {
		goto e
	}
f:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = p
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if C != 61 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = D + 160
	E = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto h
	}
	h = r
i:
	i = *(*int32)(unsafe.Add(a, uint32(q)+16))
	H = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(i+(H|h)<<2)))
	if s == -1 {
		goto j
	}
	j = s + i
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t == b {
		l = j
		goto c
	}
	d = j
	e = t
k:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if I != h {
		goto a
	}
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u != J {
		goto a
	}
	K = Fn28009(m, e+16, b+16, u)
	a = m.M
	if K == 0 {
		l = d
		goto c
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v == -1 {
		goto l
	}
	k = v + i
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w != b {
		d = k
		e = w
		goto k
	}
	l = k
c:
	f = l
d:
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+16)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+44))
	x = n + L + 3
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if N != 1 {
		goto m
	}
	A = x
n:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = A << 4
b:
	B = c + 28
	if uint32(B) < uint32(p+o*28) {
		c = B
		goto g
	}
	goto f
h:
	F = Fn11774(m, b)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = G
	goto i
j:
	f = 0
	goto d
l:
	f = 0
	goto d
m:
	O = *(*int32)(unsafe.Add(a, uint32(g)+60))
	y = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(y) < uint32(n) {
		goto o
	}
	z = n
p:
	A = O + x - z
	goto n
o:
	z = y
	goto p
}
func Fn9469(m *base.Module) int32 {
	a := m.M
	var b, j, k, l, n, o, d, g, h, c, e, p, q, f, i, r int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, _consts[82]))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = o - -64
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(g) {
		goto d
	}
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c != 0 {
		goto f
	}
	r = Fn9452(m, b, 7)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
d:
	h = g
	goto e
g:
	Fn9440(m, 8904480)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	return c
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+60))
	f = p ^ (q ^ (c + 60))
	i = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(f, i) {
		goto g
	}
	goto b
	goto b
}
func Fn9473(m *base.Module) int32 {
	a := m.M
	var b, j, k, l, n, o, d, g, h, c, e, p, q, f, i, r int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, _consts[82]))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = o + 128
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(g) {
		goto d
	}
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c != 0 {
		goto f
	}
	r = Fn9452(m, b, 11)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
d:
	h = g
	goto e
g:
	Fn9440(m, 8904480)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	return c
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+124))
	f = p ^ (q ^ (c + 124))
	i = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(f, i) {
		goto g
	}
	goto b
	goto b
}
func Fn9478(m *base.Module) int32 {
	a := m.M
	var b, j, k, l, n, o, d, g, h, c, e, p, q, f, i, r int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, _consts[82]))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = o + 320
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(g) {
		goto d
	}
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c != 0 {
		goto f
	}
	r = Fn9452(m, b, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, 320)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
d:
	h = g
	goto e
g:
	Fn9440(m, 8904480)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	return c
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+316))
	f = p ^ (q ^ (c + 316))
	i = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(f, i) {
		goto g
	}
	goto b
	goto b
}
func Fn9479(m *base.Module) int32 {
	a := m.M
	var b, j, k, l, n, o, d, g, h, c, e, p, q, f, i, r int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, _consts[82]))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = o + 384
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(g) {
		goto d
	}
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c != 0 {
		goto f
	}
	r = Fn9452(m, b, 17)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, 384)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
d:
	h = g
	goto e
g:
	Fn9440(m, 8904480)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	return c
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+380))
	f = p ^ (q ^ (c + 380))
	i = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(f, i) {
		goto g
	}
	goto b
	goto b
}
func Fn9480(m *base.Module) int32 {
	a := m.M
	var b, j, k, l, n, o, d, g, h, c, e, p, q, f, i, r int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, _consts[82]))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = o + 1024
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(g) {
		goto d
	}
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c != 0 {
		goto f
	}
	r = Fn9452(m, b, 23)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, 1024)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
d:
	h = g
	goto e
g:
	Fn9440(m, 8904480)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	return c
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+1020))
	f = p ^ (q ^ (c + 1020))
	i = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(f, i) {
		goto g
	}
	goto b
	goto b
}
func Fn9481(m *base.Module) int32 {
	a := m.M
	var b, j, k, l, n, o, d, g, h, c, e, p, q, f, i, r int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, _consts[82]))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = o + 1280
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(g) {
		goto d
	}
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c != 0 {
		goto f
	}
	r = Fn9452(m, b, 24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, 1280)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
d:
	h = g
	goto e
g:
	Fn9440(m, 8904480)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	return c
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+1276))
	f = p ^ (q ^ (c + 1276))
	i = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(i)%32))^base.I32_rotr(f, i) {
		goto g
	}
	goto b
	goto b
}
func Fn9503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, b, g, h, k, l, n, c, d, o, p, e int32
	var i int64
	f = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+164)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+164)) = uint8(k)
	i = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(l0)
	if int64(uint64(i)>>32) != 0 {
		goto b
	}
	c = base.I32_wrap_i64(i)
	d = Fn9490(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*uint8)(unsafe.Add(a, uint32(p)+164)) = uint8(h)
	if d == 0 {
		e = f
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	e = d
a:
	m.G0 = b + 16
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn9438(m, 1, 9229755, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[82]))
		*(*uint8)(unsafe.Add(a, uint32(n)+164)) = uint8(h)
		e = f
		goto a
	}
c:
	return 0
d:
	base.MemoryFill(m, d, int32(0), c)
	goto e
}
func Fn9600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, c, b, i, d, e, f, j, k, l, n, o, p, g, q int32
	_ = l
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	b = Fn9490(m, l2&-8+24)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = b + 16
	if l2 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+d))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+24))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, b, c, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	g = p - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
c:
	base.MemoryCopy(m, d, l1, l2)
	goto d
}
func Fn9617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, c, d, g, h, i, j, k, l int32
	var n int64
	e = m.G0
	b = e - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	c = f + l0*20
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d&33554431 == 0 {
		goto a
	}
	if l4&d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	j = Fn9856(m, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn11872(m, l3, 8919902, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
b:
	return
}
func Fn9644(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, c, d, l, g, h, n, i, j, o, e, p, q int32
	_ = p
	f = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	c = Fn28022(m, l1)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto c
	}
d:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	n = *(*int32)(unsafe.Add(a, _consts[83]))
	i = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if i == h {
		e = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		e = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = int32(uint32(o) >> 31)
a:
	p = Fn9636(m, l0, b, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 16
		return
	}
b:
	return
c:
	base.MemoryCopy(m, g, l1, c)
	goto d
}
func Fn9660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, g, c, d, h, i, e, j, k, l, n, o, p, f, q int32
	_ = h
	b = Fn9490(m, l3&-8+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	c = b + 16
	if l3 != 0 {
		goto c
	}
d:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+c))) = uint8(d)
	h = 25638380
	i = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = l0
	if l4 != 0 {
		goto e
	}
	e = d
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b, e, 0, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = i
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	return l
a:
	return 0
c:
	base.MemoryCopy(m, c, l2, l3)
	goto d
e:
	e = 3
	goto f
}
func Fn9667(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, e, h, i, f, b, j, c, k int32
	var l, n, o int64
	d = *(*int32)(unsafe.Add(a, _consts[85]))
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
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[85])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	c = b + 16
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 67
	k = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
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
func Fn9703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, c, d, b, e, h, f, p, g, q, r, i, s, j, k, l int32
	var t, u, v, n, w int32
	_ = q
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 0 {
		goto b
	}
c:
	return
b:
	c = l1 + 12
	d = 0
d:
	if d != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9707(m, l0, u, 0, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = d + 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(n) < uint32(w) {
		c = c + 4
		d = n
		goto d
	}
	goto c
e:
	b = Fn28022(m, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto g
	}
	g = b
h:
	q = Fn11745(m, l0, g, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = g
	k = i
	l = s
i:
	if b != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = h + b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(p) {
		j = f
		k = e
		l = h
		goto i
	}
	g = f
	goto h
a:
	return
j:
	base.MemoryCopy(m, k+l+16, l3, b)
	goto k
}
func Fn9735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h int32
	var i, j, k, l, n, o int64
	d = *(*int32)(unsafe.Add(a, _consts[87]))
	if d != 0 {
		b = Fn9470(m)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 210453397504
		*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(f)
		i = *(*int64)(unsafe.Add(a, _consts[88]))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		j = *(*int64)(unsafe.Add(a, _consts[89]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
		k = *(*int64)(unsafe.Add(a, _consts[90]))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
		l = *(*int64)(unsafe.Add(a, _consts[91]))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
		n = *(*int64)(unsafe.Add(a, _consts[92]))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
		o = *(*int64)(unsafe.Add(a, _consts[93]))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
		g = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
		*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(g)
		return b
	}
	c = *(*int32)(unsafe.Add(a, _consts[95]))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h | 536870912
	return 0
}
func Fn9783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, q, f, r, c, s, t, g, h, u, i, j, k, l, v int32
	var b, n, w, x, y, z, A, B, o, p int32
	d = 0
	e = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != e {
		goto c
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	g = 1
	h = Fn9547(m, c, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h != 0 {
		b = h
		goto b
	}
	i = c
	j = 9
	k = g
	l = 4
e:
	Fn9530(m, j, k, 0, l, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
b:
	n = *(*int32)(unsafe.Add(a, _consts[96]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if w == 92 {
		goto f
	}
	A = Fn11259(m, n, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = A
g:
	if o != 0 {
		goto h
	}
	p = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	return
c:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		i = d
		j = e
		k = d
		l = 0
		goto e
	}
a:
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	b = t
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = Fn11257(m, n, b+17, x-1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = y
	goto g
h:
	p = 3
	goto i
}
func Fn9987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, c, b, j, d, k, e, l, f, n, g, o int32
	if l1 == 0 {
		goto c
	}
	c = Fn28022(m, l1)
	a = m.M
	b = Fn9490(m, c&-8+24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = b + 16
	if c != 0 {
		goto d
	}
e:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(k)
	e = Fn9988(m, l0, b, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto f
	}
	Fn9443(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	return e
c:
	h = Fn9988(m, l0, 0, l2)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return h
	}
a:
	return 0
d:
	base.MemoryCopy(m, d, l1, c)
	goto e
f:
	Fn28045(m, b)
	a = m.M
	return e
}
func Fn9995(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, f, w, x, j, c, b, y, k, z, g, h, l, n, o, d int32
	var p, e, q, r, A, B, s, t, C, D, i, E, F, G, H, I int32
	var u int32
	v = m.G0
	f = v - 16
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b = *(*int32)(unsafe.Add(a, _consts[97]))
	if c != b {
		goto d
	}
	s = j
	t = b
e:
	C = *(*int32)(unsafe.Add(a, _consts[17]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = Fn9659(m, t, s, D, 0, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if F == 4 {
		goto f
	}
	H = Fn11642(m, i, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	u = H
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
h:
	m.G0 = f + 16
	return
c:
	Fn9528(m)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto h
	}
b:
	return
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if y&1 != 0 {
		goto i
	}
	o = c
j:
	d = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = base.B2i32(d == b)
	if d == b {
		e = p
		goto a
	}
	if d != 0 {
		o = d
		goto j
	}
	e = p
a:
	q = e
k:
	if q&1 != 0 {
		goto l
	}
	r = 25640016
m:
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = B
	t = A
	goto e
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if k == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+288))
	g = z
	h = k - 1
o:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	n = base.B2i32(l == b)
	if l == b {
		e = n
		goto a
	}
	if h != 0 {
		g = g + 4
		h = h - 1
		goto o
	}
	e = n
	goto a
n:
	q = 0
	goto k
l:
	r = 25639892
	goto m
f:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	u = G
	goto g
}
func Fn10010(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, e, k, l, n, f, o, p, q, r int32
	_ = j
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	h = Fn11853(m, 0, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 25638736
	c = *(*int32)(unsafe.Add(a, _consts[33]))
	d = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = d
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == d {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l&-1008 != 0 {
		goto b
	}
	Fn11215(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, _consts[83]))
	if f != 0 {
		goto d
	}
e:
	p = Fn11655(m, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn11874(m, 1, 9034145, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	Fn11600(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	goto e
}
func Fn10061(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, d, n, e, o, p, f, q, c, g, h, i, r, j, s int32
	var k, t int32
	l = m.G0
	b = l - 32
	m.G0 = b
	d = Fn10027(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	if l0 == e {
		c = e
		goto b
	}
	if l1 == 0 {
		c = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(o) < uint32(l1) {
		c = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = 20
	q = *(*int32)(unsafe.Add(a, uint32(p+l1*f-f)))
	c = q + 16
b:
	if c != 0 {
		goto d
	}
	g = 9357320
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if c != 0 {
		goto f
	}
	h = 9357320
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if c != 0 {
		goto h
	}
	i = 9357320
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	Fn11878(m, 0, 8871644, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	k = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto j
	}
	Fn9443(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
a:
	return
d:
	g = 9260179
	goto e
f:
	h = c
	goto g
h:
	i = 9273926
	goto i
j:
	Fn28045(m, d)
	a = m.M
	goto c
}
func Fn10385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, i, e, j, k, l, c, n, o, p, q, r, f, s, d int32
	var t, b, u int32
	var v int64
	Fn11872(m, 8, 8871805, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[33]))
	if h != 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if i != 0 {
		goto d
	}
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if k == 0 {
		b = l0
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l == 10 {
		goto f
	}
	d = l0
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	b = d
b:
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	return b
a:
	return 0
c:
	return 25638056
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j + 1
	goto e
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n != 0 {
		goto h
	}
	f = c + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if s == 0 {
		b = f
		goto b
	}
	d = f
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	q = Fn10107(m, l0, l1, 2, int32(uint32(p)>>31), l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn10400(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, e, f, g, o, p, h, q, c, r, s, t, d int32
	var u, i, v, j, w, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if l == 12 {
		goto c
	}
	e = b
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + f
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o == 0 {
		goto e
	}
	h = g
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 0 {
		goto g
	}
h:
	Fn10397(m, e, h, c, l1, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return y + 56
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	e = n
	goto d
e:
	Fn10105(m, f, l0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		h = 25638056
		goto f
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto h
}
func Fn10404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, e, o, p, c, q, f, r, g, s, t, u int32
	var d, v, h, w, i, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if l == 12 {
		goto d
	}
	e = b
e:
	Fn10405(m, l0+16, l0+j, e, l1, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 56
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	e = n
	goto e
a:
	return 0
}
func Fn10411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, b, n, o, e, p, q, c, r, f, s, g, t, u int32
	var v, d, w, h, x, i, y, z, A int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n == 12 {
		goto d
	}
	e = b
e:
	Fn10397(m, l0+j, l0+k, e, l1, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	i = x - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	return A + 56
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	e = o
	goto e
a:
	return 0
}
func Fn10500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, c, o, p, d, q, e, r, f, s, t int32
	var u, v, g, w, h int32
	var x int64
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = Fn10124(m, l0+4, k, b+12, l+n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + v
	x = *(*int64)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	h = l1 + 28
d:
	m.G0 = b + 16
	return h
a:
	return 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if q == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	f = r - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = u
	goto d
}
func Fn10680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, j, k, b, l, e, n, f, o, p, q, r, c, s, g int32
	var t, h, u, v, w, x int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn11878(m, d, 8434816, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if j&6 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if l == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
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
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if s == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	return x
a:
	return 0
}
func Fn10683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, j, k, b, l, e, n, f, o, p, q, r, c, s, g int32
	var t, h, u, v, w, x int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn11878(m, d, 8765215, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if j&6 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if l == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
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
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if s == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	return x
a:
	return 0
}
func Fn10755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q, d, r, s, c, t int32
	var e, u, f, v, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch h - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	d = 0
	Fn11878(m, d, 8757869, d)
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
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	f = u - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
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
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = Fn10051(m, l, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+q))) = o
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+i))) = k
	goto b
a:
	return 0
}
func Fn10757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, c int32
	var s, t int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + d
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch e {
	case 0:
		goto d
	default:
	case 6:
		goto e
	case 8:
		goto f
	case 10:
		goto g
	}
h:
	c = 0
	Fn11878(m, c, 8757869, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t + 28
d:
	Fn10101(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[33]))
	if q == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	return r
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	b = o + 8
	goto c
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = Fn10051(m, i, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+n))) = k
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+f))) = h
	goto b
a:
	return 0
}
func Fn10765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, b, i, e, j, f, k, l, c, n, o, p, q, r int32
	var s int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11872(m, 8, 8871748, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + h
	if d == 0 {
		goto c
	}
	c = Fn9465(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = c
b:
	Fn10763(m, l0, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn10491(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return q
	}
a:
	return 0
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if i == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	f = j - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, d, n, b, e, o, p, g, h, q, f, i, r, c, s int32
	var j int32
	var t int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = k + l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + n
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto b
	}
	if e&65280 == 0 {
		c = b
		goto a
	}
	if e&255 == 10 {
		goto c
	}
	f = b
d:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = f
a:
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(d))) = t
	j = l1
e:
	return j + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
		p = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = p
		goto e
	}
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = g + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if q == 0 {
		c = h
		goto a
	}
	f = h
	goto d
}
func Fn10879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, c, j, d, e, k, l, n, b, o, f, p, q, r, s int32
	var t, g, u, v, w int32
	_, _ = l, q
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j == 6 {
		goto e
	}
	b = Fn11655(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto f
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = m.G0
	m.G0 = w + 32
	return v + 28
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[99]))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, d+16, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return 0
f:
	p = *(*int32)(unsafe.Add(a, _consts[99]))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, b+16, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn10956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, g, l, n, b, h, i, j, o, e, k, p, c, q, r int32
	var s int32
	var t int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + f
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l == 0 {
		goto b
	}
	b = g
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h&65280 == 0 {
		c = b
		goto a
	}
	if h&255 == 10 {
		goto d
	}
	e = b
e:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
	c = e
a:
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = t
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[83])) = r
	Fn11228(m, d, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	return 1
b:
	Fn10105(m, f, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = 25638056
		goto c
	}
f:
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if o == 0 {
		c = j
		goto a
	}
	e = j
	goto e
}
func Fn11243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, k, l, n, o, p, d, q, r, c, s int32
	var e, t int32
	_ = q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j != 0 {
		goto a
	}
	Fn11235(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	n = l | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(n)
a:
	o = *(*int32)(unsafe.Add(a, _consts[33]))
	if o != 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if p == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if e&65280 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
c:
	return
d:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
b:
	return
e:
	d = 0
	q = Fn9987(m, d, 8921026, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	return
}
func Fn11253(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, q, f, g, c, h, i, j, d, r, s int32
	var t, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if n != 0 {
		goto a
	}
	Fn11235(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	q = p | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(q)
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g == 0 {
		goto e
	}
	d = g
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if r != 0 {
		e = d
		goto c
	}
	s = Fn11234(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = s
c:
	return e + 56
b:
	return 0
d:
	e = b
	goto c
e:
	c = f
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if h != 0 {
		c = h
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if i != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	d = c
	goto f
h:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = j
	goto i
}
func Fn11450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, b, j, k, c, l, e, d, f, n, o, p, q, r, g, h int32
	_ = o
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn9574(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	c = Fn9490(m, l3&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if l3 != 0 {
		goto c
	}
d:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+e))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = Fn11440(m, f, n, d, 8774894, 11, d, 1, b, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[33]))
	if r != 0 {
		goto e
	}
	g = 0
f:
	h = g
g:
	m.G0 = b + 16
	return h
a:
	return 0
b:
	h = -1
	goto g
c:
	base.MemoryCopy(m, e, l2, l3)
	goto d
e:
	g = -1
	goto f
}
func Fn11670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, f, c, g, h, e, d, i, o, p, j, q, r, s, t int32
	var k, b, u int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto d
	}
	f = 3
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if uint32(c) < uint32(f) {
		b = f
		goto a
	}
	if c == 3 {
		b = 2
		goto a
	}
	if c == 10 {
		goto e
	}
	d = l1
	i = c
f:
	if i != 8 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	j = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if j == 0 {
		goto b
	}
	q = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, 14, l0, d, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		goto g
	}
b:
	s = Fn11668(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s != 0 {
		goto h
	}
	k = 3
i:
	b = k
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
g:
	u = m.G0
	m.G0 = u + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = 3
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if uint32(e) < uint32(g) {
		b = g
		goto a
	}
	if e == 3 {
		b = 2
		goto a
	}
	d = h + 8
	i = e
	goto f
c:
	return 0
h:
	k = 2
	goto i
}
func Fn11739(m *base.Module, l0 int32) {
	a := m.M
	var ao, N, ap, O, aq, P, ar, as, Q, at, b, t, c, j, au, R int32
	var av, u, v, aw, S, ax, w, x, ay, T, e, U, az, aA, y, z int32
	var aB, V, A, B, aC, W, k, h, i, aD, X, aE, C, D, aF, Y int32
	var Z, aG, E, F, aH, aa, l, aI, G, aJ, aK, ab, n, ac, aL, aM int32
	var o, aN, d, ad, f, p, ae, af, H, aO, ag, aP, ah, aQ, aR, ai int32
	var aS, s, aj, aT, ak, aU, q, g, aV, aW, I, J, aX, al, aY, K int32
	var L, aZ, am, r, a0, an, a1, a2 int32
	var a3 int64
	_ = aI
	Fn11805(m, l0+128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto f
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = N
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if ap == N {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aq - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn11804(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto f
	}
g:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = Q
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if at == Q {
		goto m
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if aM != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	ad = *(*int32)(unsafe.Add(a, _consts[100]))
	f = ad + o*12
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if d != p {
		goto n
	}
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = a0
p:
	a1 = *(*int32)(unsafe.Add(a, _consts[100]))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(a1+a2*12)+4)) = an + 1
h:
	return
f:
	return
m:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	t = b + 32
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = au & 4
	if R != 0 {
		goto q
	}
	if uint32(c) <= uint32(j) {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = j
	x = ax + j*24 + 8
r:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ay != 0 {
		e = w
		goto i
	}
	T = w + 1
	if c != T {
		w = T
		x = x + 24
		goto r
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = aD & 4
	if X == 0 {
		goto s
	}
	Z = 3
	if uint32(h) <= uint32(i) {
		n = Z
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = i
	F = aG + i<<4 + 8
t:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aH != 0 {
		l = E
		goto e
	}
	aa = E + 1
	if h != aa {
		E = aa
		F = F + 16
		goto t
	}
	n = Z
c:
	ac = n
u:
	if ac != 3 {
		goto h
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+73)) = uint8(aL)
	return
i:
	if uint32(c) <= uint32(e) {
		goto a
	}
	U = c - 1
	if R != 0 {
		goto v
	}
	if e == U {
		k = c
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = aA + e*24 + 32
	B = e + 1
w:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aC == 0 {
		goto x
	}
	k = B
b:
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	goto a
q:
	if uint32(c) <= uint32(j) {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = j
	v = av + j<<4 + 8
y:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aw != 0 {
		e = u
		goto i
	}
	S = u + 1
	if c != S {
		u = S
		v = v + 16
		goto y
	}
	goto a
z:
	y = az + e<<4 + 24
	z = e + 1
A:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aB == 0 {
		goto B
	}
	k = z
	goto b
v:
	if e == U {
		k = c
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto z
B:
	V = z + 1
	if V != c {
		y = y + 16
		z = V
		goto A
	}
	k = c
	goto b
x:
	W = B + 1
	if W != c {
		A = A + 24
		B = W
		goto w
	}
	k = c
	goto b
e:
	aI = base.B2i32(uint32(h) <= uint32(l))
	if uint32(h) <= uint32(l) {
		goto C
	}
	G = 2
D:
	if X != 0 {
		n = G
		goto c
	}
	if uint32(h) <= uint32(l) {
		n = G
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+l*24)+20))
	if aK != 0 {
		goto E
	}
	ab = 2
F:
	n = ab
	goto c
s:
	if uint32(h) <= uint32(i) {
		l = i
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = i
	D = aE + i*24 + 8
G:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aF != 0 {
		l = C
		goto e
	}
	Y = C + 1
	if h != Y {
		C = Y
		D = D + 24
		goto G
	}
	ac = 3
	goto u
C:
	G = 3
	goto D
E:
	ab = 1
	goto F
n:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if o != ae {
		goto H
	}
	s = p
I:
	if 4294967293 < uint32(s-1) {
		goto j
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+10)))
	if aj == 255 {
		goto j
	}
	aT = aj - 1
	*(*uint8)(unsafe.Add(a, uint32(s)+10)) = uint8(aT)
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ak != 255 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aV&4 != 0 {
		goto L
	}
	if uint32(q) <= uint32(g) {
		r = g
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = g
	L = aY + g*24 + 8
M:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aZ != 0 {
		r = K
		goto d
	}
	am = K + 1
	if q != am {
		K = am
		L = L + 24
		goto M
	}
k:
	r = q
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	goto o
H:
	af = ae
N:
	H = ad + af*12
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	if d == aO {
		goto O
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if ai != o {
		af = ai
		goto N
	}
	Fn11284(m, o)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	s = aS
	goto I
O:
	if 4294967293 < uint32(p-1) {
		goto l
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+10)))
	if ag == 255 {
		goto l
	}
	aP = ag - 1
	*(*uint8)(unsafe.Add(a, uint32(p)+10)) = uint8(aP)
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ah != 255 {
		goto P
	}
Q:
	a3 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(f))) = a3
	Fn11284(m, o)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = aR
	goto p
P:
	aQ = ah + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aQ)
	goto Q
J:
	aU = ak + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aU)
	goto K
L:
	if uint32(q) <= uint32(g) {
		r = g
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = g
	J = aW + g<<4 + 8
R:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aX != 0 {
		r = I
		goto d
	}
	al = I + 1
	if q != al {
		I = al
		J = J + 16
		goto R
	}
	goto k
	goto k
}
func Fn11852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, b, i, j, k, e, l, f, g, n, o, p, d int32
	c = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	if l0 == c {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[101]))
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, b+16, l2, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(k) <= uint32(l1) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = n
a:
	m.G0 = b + 32
	return d
b:
	return 0
d:
	o = Fn9500(m, 9357320, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	d = c
	goto a
}
func Fn12050(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, C, c, D, E, j, F, o, d, p, G, f, q, r, s, g int32
	var k, t, l, H, u, e, v, I, h, w, x, y, i, n, z, J int32
	var K, A, L, N, B int32
	_, _, _, _, _ = E, J, K, L, N
	b = Fn12042(m, 8484166, 67108864, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 <= b {
		goto b
	}
	B = -1
c:
	return B
a:
	return 0
b:
	c = Fn12042(m, 8484166, 67108864, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[102]))
	if b < j {
		goto e
	}
	if j != 0 {
		goto f
	}
	o = 64
g:
	d = o
h:
	if d <= b {
		d = d << 1
		goto h
	}
	p = 0
	G = *(*int32)(unsafe.Add(a, _consts[103]))
	f = Fn28047(m, G, d*12)
	a = m.M
	if f == p {
		t = p
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[102]))
	r = (d - q) * 12
	if r != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[102])) = d
	*(*int32)(unsafe.Add(a, _consts[103])) = f
	s = f
l:
	g = s + b*12
	*(*int64)(unsafe.Add(a, uint32(g))) = 12884901888
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 6
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(k)
	t = k
i:
	if t != 0 {
		goto m
	}
n:
	J = Fn12030(m, b)
	a = m.M
	K = Fn12030(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = 48
	return -1
d:
	E = Fn27779(m, b)
	a = m.M
	return -1
o:
	A = m.Gophper.Pipe_open(m, b, c)
	a = m.M
	if A != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	B = 0
	goto c
e:
	F = *(*int32)(unsafe.Add(a, _consts[103]))
	s = F
	goto l
f:
	o = j
	goto g
j:
	base.MemoryFill(m, f+q*12, int32(0), r)
	goto k
m:
	l = *(*int32)(unsafe.Add(a, _consts[102]))
	if c < l {
		goto q
	}
	if l != 0 {
		goto r
	}
	u = 64
s:
	e = u
t:
	if e <= c {
		e = e << 1
		goto t
	}
	v = 0
	I = *(*int32)(unsafe.Add(a, _consts[103]))
	h = Fn28047(m, I, e*12)
	a = m.M
	if h == v {
		z = v
		goto u
	}
	w = *(*int32)(unsafe.Add(a, _consts[102]))
	x = (e - w) * 12
	if x != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, _consts[102])) = e
	*(*int32)(unsafe.Add(a, _consts[103])) = h
	y = h
x:
	i = y + c*12
	*(*int64)(unsafe.Add(a, uint32(i))) = 12884901888
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 6
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(n)
	z = n
u:
	if z != 0 {
		goto o
	}
	goto n
q:
	H = *(*int32)(unsafe.Add(a, _consts[103]))
	y = H
	goto x
r:
	u = l
	goto s
v:
	base.MemoryFill(m, h+w*12, int32(0), x)
	goto w
p:
	L = Fn12030(m, b)
	a = m.M
	N = Fn12030(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = A
	return -1
}
func Fn12103(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	_ = c
	b = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[106])) = b
	*(*int32)(unsafe.Add(a, _consts[107])) = b
	*(*int32)(unsafe.Add(a, _consts[108])) = b
	*(*int32)(unsafe.Add(a, _consts[109])) = b
	c = 25494736
	d = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = d + 1
	*(*int32)(unsafe.Add(a, _consts[111])) = b
	*(*int32)(unsafe.Add(a, _consts[112])) = b
	*(*int32)(unsafe.Add(a, _consts[113])) = b
	*(*int32)(unsafe.Add(a, _consts[114])) = b
	*(*int32)(unsafe.Add(a, _consts[115])) = b
	*(*int32)(unsafe.Add(a, _consts[116])) = b
	*(*int32)(unsafe.Add(a, _consts[117])) = b
	*(*int32)(unsafe.Add(a, _consts[118])) = b
	m.Gophper.Fn_request(m, b)
	a = m.M
	return b
}
func Fn12134(m *base.Module, l0 int32) int32 {
	a := m.M
	var ab, d, ac, h, ad, i, u, j, r, ae, v, af, ag, w, k, x int32
	var ah, e, f, y, ai, s, z, A, aj, B, ak, C, D, E, l, F int32
	var n, G, H, I, J, K, L, b, c, N, O, P, Q, R, S, T int32
	var U, g, o, V, al, am, an, W, ao, X, ap, Y, Z, p, aq, ar int32
	var aa, t, q, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	_ = ay
	ab = m.G0
	d = ab - 32
	m.G0 = d
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = Fn11606(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = u
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j == u {
		goto b
	}
	r = h + 32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i)+19)))
	if ae&2 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+176))
	if v == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[22]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+v)))
	w = ag
i:
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	x = k + j<<4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ah != 1 {
		goto j
	}
	E = j & 3
	if E != 0 {
		goto k
	}
	K = r
	L = k
l:
	if uint32((j-1)&268435455) < 3 {
		goto b
	}
	b = K
	c = L
m:
	aD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	N = 24
	aF = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = aF
	O = 16
	aG = *(*int64)(unsafe.Add(a, uint32(c+O)))
	*(*int64)(unsafe.Add(a, uint32(b+O))) = aG
	P = 40
	aH = *(*int64)(unsafe.Add(a, uint32(c+P)))
	*(*int64)(unsafe.Add(a, uint32(b+P))) = aH
	Q = 32
	aI = *(*int64)(unsafe.Add(a, uint32(c+Q)))
	*(*int64)(unsafe.Add(a, uint32(b+Q))) = aI
	R = 48
	aJ = *(*int64)(unsafe.Add(a, uint32(c+R)))
	*(*int64)(unsafe.Add(a, uint32(b+R))) = aJ
	S = 56
	aK = *(*int64)(unsafe.Add(a, uint32(c+S)))
	*(*int64)(unsafe.Add(a, uint32(b+S))) = aK
	T = -64
	U = c - T
	if U != x {
		b = b - T
		c = U
		goto m
	}
b:
	g = *(*int32)(unsafe.Add(a, _consts[111]))
	if g != 0 {
		goto n
	}
o:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 16
	Fn11878(m, 0, 8907045, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	m.G0 = d + 32
	return h
a:
	return 0
d:
	w = i + 32
	goto i
j:
	e = r
	f = k
p:
	y = 4
	ai = *(*int32)(unsafe.Add(a, uint32(f+y)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	z = 8
	A = *(*int32)(unsafe.Add(a, uint32(f+z)))
	*(*int32)(unsafe.Add(a, uint32(e+z))) = A
	*(*int32)(unsafe.Add(a, uint32(e+y))) = ai
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if A&65280 != 0 {
		goto q
	}
r:
	B = 12
	ak = *(*int32)(unsafe.Add(a, uint32(f+B)))
	*(*int32)(unsafe.Add(a, uint32(e+B))) = ak
	C = 16
	D = f + C
	if D != x {
		e = e + C
		f = D
		goto p
	}
	goto b
q:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	goto r
k:
	l = r
	F = E
	n = k
s:
	aB = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aC
	G = 16
	H = l + G
	I = n + G
	J = F - 1
	if J != 0 {
		l = H
		F = J
		n = I
		goto s
	}
	K = H
	L = I
	goto l
t:
	aL = int64(*(*int32)(unsafe.Add(a, uint32(q))))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	Fn12123(m, d+24, aL)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn12113(m, -1, d+24, d+8)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto e
	}
	aM = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	ay = Fn12130(m, h, aM)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn11608(m, h, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if al&4 != 0 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X+(ap|o)<<2)))
	if Y == -1 {
		t = V
		goto c
	}
	Z = Y
v:
	p = Z + X
	aq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aq != o {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if ar != 0 {
		goto f
	}
	q = p
g:
	if q != 0 {
		goto t
	}
	goto o
c:
	q = t
	goto g
u:
	am = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(o) < uint32(am) {
		goto w
	}
x:
	q = 0
	goto g
w:
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	W = an + o<<4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if ao != 0 {
		t = W
		goto c
	}
	goto x
h:
	t = V
	goto c
f:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aa != -1 {
		Z = aa
		goto v
	}
	goto h
	goto h
}
func Fn12140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, n, y, z, A, d, o, B, b, C, p, D, g, h, q int32
	var r, s, e, t, f, u, v, i, E, j, F, k, G, H, I, l int32
	var w, J int32
	_, _ = z, G
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(x)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	z = Fn12125(m, l0, n+16, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	o = Fn9632(m, l1, d, d, d, d, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[59]))
	if b != c {
		goto c
	}
d:
	v = o | 2
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(F) {
		l = j
		w = i
		goto g
	}
	k = j
h:
	G = Fn11745(m, l0, k, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = k
	w = I
g:
	*(*uint8)(unsafe.Add(a, uint32(l+w+15))) = uint8(v)
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = l
	return
a:
	return
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto i
	}
	s = c
j:
	e = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(e == b)
	if e == b {
		f = t
		goto b
	}
	if e != 0 {
		s = e
		goto j
	}
	f = t
b:
	u = f
k:
	if u == 0 {
		v = o
		goto e
	}
	goto d
i:
	p = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if p == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+288))
	g = D
	h = p - 1
m:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = base.B2i32(q == b)
	if q == b {
		f = r
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h - 1
		goto m
	}
	f = r
	goto b
l:
	u = 0
	goto k
f:
	k = 1
	goto h
}
func Fn12155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, b, i, e, g, f, j, d, k, l, n, o int32
	var p, q int64
	h = m.G0
	c = h - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	Fn12123(m, c+24, p)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = *(*int32)(unsafe.Add(a, _consts[109]))
	if j != b {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = f
	d = f
b:
	if d != 0 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	k = Fn12153(m, l0, -6, c+24, c+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn11805(m, c+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	m.Gophper.Obj_release(m, q)
	a = m.M
	Fn9443(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = c + 32
		return k - 1
	}
a:
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	d = g
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	goto e
}
func Fn12230(m *base.Module) {
	a := m.M
	var j, b, f, g, d, k, h, l, e, n, c, o int32
	var i, p, q int64
	_ = o
	j = m.G0
	b = j - 16
	m.G0 = b
	f = Fn27788(m, 25697460, 8)
	a = m.M
	if f != 0 {
		goto b
	}
	g = 0
c:
	if g == 0 {
		goto a
	}
d:
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	if d != 27 {
		goto e
	}
	e = Fn27788(m, 25697460, 8)
	a = m.M
	if e != 0 {
		goto f
	}
g:
	if e != 0 {
		goto d
	}
a:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, _consts[23])) = f
	g = -1
	goto c
h:
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	i = 1000000000
	o = Fn27780(m, 0, i, c+8)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = base.I64_div_u_s(p, i)
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, _consts[119])) = base.I32_rotl(b+12, int32(24)) ^ 481296776
	*(*int32)(unsafe.Add(a, _consts[120])) = base.I32_wrap_i64(q) ^ 2247680
	goto a
e:
	if d == 52 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	k = m.G0
	h = k - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	Fn12283(m, 9326974, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	return
f:
	*(*int32)(unsafe.Add(a, _consts[23])) = e
	goto g
}
func Fn12406(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var i, d, j, b, k, l, g, f, h, a, e, n int32
	i = m.G0
	d = i - 16
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	b = Fn12405(m, j, l1)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	switch b - 1524 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto d
	case 19:
		f = 2
		goto e
	default:
	}
	if b == 0 {
		goto b
	}
	if b != 1500 {
		goto d
	}
g:
	l = *(*int32)(unsafe.Add(c, uint32(l0)+104))
	if l != 0 {
		goto h
	}
	g = 1
i:
	f = g
e:
	switch b - 1 {
	case 0:
		goto j
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		h = 8783152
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
		goto f
	case 115:
		goto as
	case 116:
		goto at
	case 117:
		goto au
	default:
	}
	switch b - 1500 {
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
		goto f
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
	h = 8849150
n:
	a = h
a:
	e = 0
	*(*int32)(unsafe.Add(c, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(c, uint32(d))) = a
	Fn12393(m, l0, 8, b, f, e, e, e, e, 9315432, d)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
b:
	m.G0 = d + 16
	return
d:
	f = 3
	goto e
c:
	return
h:
	g = 2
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
f:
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
}
func Fn12418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var t, d, e, u, c, v, n, g, h, i, w, x, o, y, p, j int32
	var q, r, s, a, f, z, A, B, k, C, D, l int32
	t = m.G0
	d = t - 16
	m.G0 = d
	if l0 == 0 {
		goto g
	}
	e = Fn12413(m, l2, l0, l1)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if e != 0 {
		goto h
	}
	c = l0
i:
	if l2 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+361)))
	if v&8 == 0 {
		goto c
	}
	n = 9215595
	if c == n {
		goto d
	}
	if c == 0 {
		goto j
	}
	g = c
	h = n
	i = 6
k:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[121]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[121]))))
	p = x - y
	if p != 0 {
		q = p
		goto l
	}
	if i == 0 {
		goto d
	}
	j = 1
	if o != 0 {
		g = g + j
		h = h + j
		i = i - j
		goto k
	}
d:
	q = 0
l:
	r = q
m:
	if r != 0 {
		goto c
	}
	switch int32(1542) {
	case 0:
		goto n
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		s = 8783152
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 17:
		goto v
	case 18:
		goto w
	case 19:
		goto x
	case 20:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 31:
		goto C
	case 32:
		goto D
	case 33:
		goto E
	case 35, 36:
		goto F
	case 37:
		goto G
	case 38:
		goto H
	case 42:
		goto I
	case 43:
		goto J
	case 45:
		goto K
	case 47:
		goto L
	case 48:
		goto M
	case 49:
		goto N
	case 50:
		goto O
	case 51:
		goto P
	case 53:
		goto Q
	case 54:
		goto R
	case 55:
		goto S
	case 56:
		goto T
	case 58:
		goto U
	case 59:
		goto V
	case 60:
		goto W
	case 61:
		goto X
	case 63:
		goto Y
	case 66:
		goto Z
	case 68:
		goto aa
	case 69:
		goto ab
	case 70:
		goto ac
	case 72:
		goto ad
	case 73:
		goto ae
	case 74:
		goto af
	case 77:
		goto ag
	case 78:
		goto ah
	case 79:
		goto ai
	case 80:
		goto aj
	case 81:
		goto ak
	case 82:
		goto al
	case 83:
		goto am
	case 84:
		goto an
	case 85:
		goto ao
	case 87:
		goto ap
	case 88:
		goto aq
	case 91:
		goto ar
	case 94:
		goto as
	case 95:
		goto at
	case 109:
		goto au
	case 113:
		goto av
	case 114:
		goto e
	case 115:
		goto aw
	case 116:
		goto ax
	case 117:
		goto ay
	default:
	}
	switch int32(43) {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto aE
	case 6:
		goto aF
	case 7:
		goto aG
	case 8:
		goto aH
	case 9:
		goto aI
	case 10:
		goto aJ
	case 11:
		goto aK
	case 12:
		goto aL
	case 13:
		goto aM
	case 14:
		goto aN
	case 15:
		goto e
	case 16:
		goto aO
	case 17:
		goto aP
	case 18:
		goto aQ
	case 19:
		goto aR
	case 20:
		goto aS
	case 21:
		goto aT
	case 22:
		goto aU
	case 23:
		goto aV
	case 24:
		goto aW
	case 25:
		goto aX
	case 26:
		goto aY
	case 27:
		goto aZ
	case 28:
		goto a0
	case 29:
		goto a1
	case 30:
		goto a2
	case 31:
		goto a3
	case 32:
		goto a4
	case 33:
		goto a5
	case 34:
		goto a6
	case 35:
		goto a7
	case 36:
		goto a8
	case 37:
		goto a9
	case 38:
		goto ba
	case 39:
		goto bb
	case 40:
		goto bc
	case 41:
		goto bd
	case 42:
		goto be
	case 43:
		goto bf
	case 44:
		goto bg
	case 45:
		goto bh
	case 46:
		goto bi
	case 47:
		goto bj
	case 48:
		goto bk
	case 49:
		goto bl
	case 50:
		goto bm
	case 51:
		goto bn
	case 52:
		goto bo
	case 53:
		goto bp
	case 54:
		goto bq
	case 55:
		goto br
	case 56:
		goto bs
	case 57:
		goto bt
	default:
	}
o:
	s = 8849150
r:
	a = s
a:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = a
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	f = 0
	Fn12393(m, l2, 8, 1543, 2, c, f, f, f, 9314640, d)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = f
bu:
	if e == 0 {
		l = k
		goto f
	}
	C = *(*int32)(unsafe.Add(b, _consts[122]))
	m.T0[C].(func(*base.Module, int32))(m, e)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = k
f:
	m.G0 = d + 16
	return l
g:
	l = 0
	goto f
b:
	return 0
h:
	c = e
	goto i
c:
	A = Fn12417(m, l2, c)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = A
	goto bu
j:
	r = -1
	goto m
bt:
	a = 8705372
	goto a
bs:
	a = 8403390
	goto a
br:
	a = 8797792
	goto a
bq:
	a = 8797866
	goto a
bp:
	a = 8720747
	goto a
bo:
	a = 8914424
	goto a
bn:
	a = 8908609
	goto a
bm:
	a = 8484656
	goto a
bl:
	a = 8591578
	goto a
bk:
	a = 8711045
	goto a
bj:
	a = 8436836
	goto a
bi:
	a = 8591656
	goto a
bh:
	a = 8591383
	goto a
bg:
	a = 8589915
	goto a
bf:
	a = 8392765
	goto a
be:
	a = 8722360
	goto a
bd:
	a = 8438022
	goto a
bc:
	a = 8511833
	goto a
bb:
	a = 8723254
	goto a
ba:
	a = 8698931
	goto a
a9:
	a = 8844622
	goto a
a8:
	a = 8817127
	goto a
a7:
	a = 8899119
	goto a
a6:
	a = 8510796
	goto a
a5:
	a = 8660561
	goto a
a4:
	a = 8903238
	goto a
a3:
	a = 8391061
	goto a
a2:
	a = 8396221
	goto a
a1:
	a = 8905222
	goto a
a0:
	a = 8873814
	goto a
aZ:
	a = 8875556
	goto a
aY:
	a = 8839939
	goto a
aX:
	a = 8589450
	goto a
aW:
	a = 8395835
	goto a
aV:
	a = 8873838
	goto a
aU:
	a = 8698858
	goto a
aT:
	a = 8751694
	goto a
aS:
	a = 8736943
	goto a
aR:
	a = 8533830
	goto a
aQ:
	a = 8547924
	goto a
aP:
	a = 8396347
	goto a
aO:
	a = 8589069
	goto a
aN:
	a = 8712721
	goto a
aM:
	a = 8510709
	goto a
aL:
	a = 8845017
	goto a
aK:
	a = 8510917
	goto a
aJ:
	a = 8501176
	goto a
aI:
	a = 8590756
	goto a
aH:
	a = 8935961
	goto a
aG:
	a = 8543838
	goto a
aF:
	a = 8929153
	goto a
aE:
	a = 8394606
	goto a
aD:
	a = 8849449
	goto a
aC:
	a = 8583321
	goto a
aB:
	a = 8839376
	goto a
aA:
	a = 8931064
	goto a
az:
	a = 8592838
	goto a
u:
	a = 8602389
	goto a
C:
	a = 8763428
	goto a
ax:
	a = 8392796
	goto a
aw:
	a = 8552143
	goto a
e:
	a = 8464349
	goto a
av:
	a = 8936248
	goto a
aj:
	a = 8763089
	goto a
au:
	a = 8751793
	goto a
at:
	a = 8670256
	goto a
ao:
	a = 8721832
	goto a
an:
	a = 8937337
	goto a
q:
	a = 8464831
	goto a
p:
	a = 8391081
	goto a
ag:
	a = 9266922
	goto a
ah:
	a = 8827326
	goto a
D:
	a = 9287843
	goto a
E:
	a = 9272893
	goto a
af:
	a = 9270200
	goto a
ae:
	a = 8881637
	goto a
W:
	a = 8908880
	goto a
z:
	a = 9270217
	goto a
ak:
	a = 8818044
	goto a
T:
	a = 8908325
	goto a
S:
	a = 8918549
	goto a
U:
	a = 8916617
	goto a
as:
	a = 8907959
	goto a
V:
	a = 8481290
	goto a
ay:
	a = 8481430
	goto a
al:
	a = 8908250
	goto a
ad:
	a = 9270187
	goto a
y:
	a = 8481369
	goto a
R:
	a = 8908404
	goto a
Q:
	a = 8908442
	goto a
aa:
	a = 8908287
	goto a
P:
	a = 8908364
	goto a
O:
	a = 8661045
	goto a
Z:
	a = 8661005
	goto a
N:
	a = 8660963
	goto a
ar:
	a = 8896529
	goto a
am:
	a = 8918363
	goto a
M:
	a = 8661506
	goto a
L:
	a = 8807457
	goto a
Y:
	a = 8827872
	goto a
K:
	a = 8826295
	goto a
ai:
	a = 9236958
	goto a
ac:
	a = 8753954
	goto a
ab:
	a = 8754105
	goto a
X:
	a = 8460419
	goto a
J:
	a = 8908507
	goto a
I:
	a = 8908477
	goto a
G:
	a = 8539076
	goto a
H:
	a = 8908583
	goto a
ap:
	a = 8481327
	goto a
F:
	a = 8908554
	goto a
aq:
	a = 8626875
	goto a
B:
	a = 9270242
	goto a
A:
	a = 8826919
	goto a
x:
	a = 8746451
	goto a
w:
	a = 8746413
	goto a
v:
	a = 8464776
	goto a
n:
	a = 8591181
	goto a
t:
	a = 8784159
	goto a
s:
	a = 8783187
	goto a
}
func Fn12465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, d, h, i, o, j, p, k, q, l, r, e, n, s int32
	var t, b int32
	c = 0
	if l1 == c {
		b = c
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if l0 == f {
		b = c
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if g == 58 {
		b = c
		goto a
	}
	d = 1
	h = g
c:
	i = h & 255
	if i == 0 {
		b = c
		goto a
	}
	if i != 58 {
		goto d
	}
	j = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if p == 0 {
		b = c
		goto a
	}
	k = Fn12688(m, l0, d-1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if k == 0 {
		b = c
		goto a
	}
	l = Fn12689(m, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l != 0 {
		b = l
		goto a
	}
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == e {
		b = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[122]))
	m.T0[s].(func(*base.Module, int32))(m, n)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = e
a:
	return b
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	d = d + 1
	h = o
	goto c
b:
	return 0
}
func Fn12468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, C, o, d, p, q, D, b, r, s, t, u, v, w, E, g int32
	var e, h, x, y, z, A, F, i, c, j, k, B, G, l, n int32
	if l0 == 0 {
		goto f
	}
	if l1 == 0 {
		d = l0
		goto b
	}
	f = l0
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	o = C - 9
	if 23 < uint32(o) {
		d = f
		goto b
	}
	if int32(1)<<(uint(o)%32)&8388627 == 0 {
		d = f
		goto b
	}
	f = f + 1
	goto g
f:
	return -1
b:
	p = 1
	q = -1
	D = m.G0
	b = D - 16
	m.G0 = b
	r = 58
	s = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if s < 0 {
		goto h
	}
	u = s & 255
	if r == u {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	v = u
i:
	w = 0
	E = Fn12326(m, v, w)
	a = m.M
	if E == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(q) < uint32(g) {
		goto d
	}
	e = d + g
	h = q - g
j:
	x = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	z = Fn12706(m, e, b+12)
	a = m.M
	if z < 0 {
		c = e
		goto a
	}
	A = z
l:
	F = Fn12325(m, A, w)
	a = m.M
	if F == 0 {
		c = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(h) < uint32(i) {
		goto d
	}
	e = e + i
	h = h - i
	goto j
c:
	return n
m:
	if c == 0 {
		n = p
		goto c
	}
	if d == c {
		n = p
		goto c
	}
	if l1 != 0 {
		goto n
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = G
e:
	n = base.B2i32(l&255 != 0)
	goto c
a:
	m.G0 = b + 16
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	t = Fn12706(m, d, b+12)
	a = m.M
	if 0 <= t {
		v = t
		goto i
	}
	c = d
	goto a
d:
	c = 0
	goto a
k:
	y = x & 255
	if r == y {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	A = y
	goto l
n:
	j = c
o:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = k - 9
	if 23 < uint32(B) {
		l = k
		goto e
	}
	if int32(1)<<(uint(B)%32)&8388627 == 0 {
		l = k
		goto e
	}
	j = j + 1
	goto o
}
func Fn12470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, C, p, d, q, r, g, D, b, s, t, u, v, w, E, h int32
	var e, i, x, y, z, A, F, j, c, k, l, B, G, n, o int32
	if l0 == 0 {
		goto f
	}
	if l1 == 0 {
		d = l0
		goto b
	}
	f = l0
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	p = C - 9
	if 23 < uint32(p) {
		d = f
		goto b
	}
	if int32(1)<<(uint(p)%32)&8388627 == 0 {
		d = f
		goto b
	}
	f = f + 1
	goto g
f:
	return -1
b:
	q = 1
	r = -1
	g = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	s = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if s < g {
		goto h
	}
	u = s & 255
	if g == u {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	v = u
i:
	w = 0
	E = Fn12326(m, v, w)
	a = m.M
	if E == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(r) < uint32(h) {
		goto d
	}
	e = d + h
	i = r - h
j:
	x = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	z = Fn12706(m, e, b+12)
	a = m.M
	if z < 0 {
		c = e
		goto a
	}
	A = z
l:
	F = Fn12325(m, A, w)
	a = m.M
	if F == 0 {
		c = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) < uint32(j) {
		goto d
	}
	e = e + j
	i = i - j
	goto j
c:
	return o
m:
	if c == 0 {
		o = q
		goto c
	}
	if d == c {
		o = q
		goto c
	}
	if l1 != 0 {
		goto n
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = G
e:
	o = base.B2i32(n&255 != 0)
	goto c
a:
	m.G0 = b + 16
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	t = Fn12706(m, d, b+12)
	a = m.M
	if 0 <= t {
		v = t
		goto i
	}
	c = d
	goto a
d:
	c = 0
	goto a
k:
	y = x & 255
	if g == y {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	A = y
	goto l
n:
	k = c
o:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	B = l - 9
	if 23 < uint32(B) {
		n = l
		goto e
	}
	if int32(1)<<(uint(B)%32)&8388627 == 0 {
		n = l
		goto e
	}
	k = k + 1
	goto o
}
func Fn12645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, c, b, j, k, l, e, n, g, h, o, p, q, r, f int32
	_ = j
	d = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 == d {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if l&2 != 0 {
		goto d
	}
	g = d
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	Fn12300(m, o, 8851, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if q&2 != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = r
a:
	m.G0 = c + 16
	return f
b:
	f = 0
	goto a
c:
	b = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	j = Fn12600(m, l0, b, 521, 2, b, b, b, b, 9328901, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		f = b
		goto a
	}
f:
	return 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	g = e
	h = n
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = h
	goto h
}
func Fn12650(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aH, k, aI, b, l, K, i, e, L, N, O, P, Q, R, n, S int32
	var T, o, U, V, p, W, X, Y, Z, q, r, s, t, aa, ab, u int32
	var ac, ad, ae, c, af, v, ag, aJ, aK, aL, aM, aN, aO, ah, w, x int32
	var ai, aP, f, aj, j, g, ak, al, am, an, ao, ap, y, aq, ar, z int32
	var as, at, A, au, av, aw, ax, B, C, D, E, ay, az, F, aA, aB int32
	var aC, d, aD, G, aE, aQ, aR, aS, aT, aU, aV, aF, H, I, aG, aW int32
	var h, J, aX, aY int32
	_ = aX
	aH = m.G0
	k = aH - 16
	m.G0 = k
	if l0 == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aI != 3 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if K == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if i != 0 {
		goto l
	}
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if aj == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	if j == 0 {
		goto i
	}
	g = 0
	if j == g {
		h = g
		goto a
	}
	if b == 0 {
		h = g
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ak == 0 {
		h = g
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+16))
	am = base.I32_rotl(al, int32(15))
	an = al ^ 15104
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ao != 0 {
		goto n
	}
	A = an
	au = am
o:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = A * 81
	ax = 7
	B = 5
	C = base.I32_rotl(aw+base.I32_rotl(au+A*9, ax)*B, ax) * B
	D = C ^ aw + base.I32_rotl(C, int32(14))
	E = D ^ C + base.I32_rotl(D, int32(26))
	ay = E ^ D + base.I32_rotl(E, B)
	az = ay ^ E + base.I32_rotl(ay, int32(24))
	F = ak - 1
	aA = az & F
	aB = av + aA*20
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		h = g
		goto a
	}
	d = aB
	aD = aC
	G = 0
p:
	if aD != az|-2147483648 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aQ == 0 {
		goto e
	}
	if b != aE {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aS == 0 {
		goto j
	}
e:
	aT = Fn28015(m, aE, b)
	a = m.M
	if aT != 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU != 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aV == 0 {
		goto j
	}
d:
	aF = G + (aA + 1)
	if aF&F != 0 {
		goto q
	}
	H = av
r:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		h = g
		goto a
	}
	aG = G + 1
	if uint32(aG) <= uint32((aF-I)&F) {
		d = H
		aD = I
		G = aG
		goto p
	}
	h = g
a:
	if h != 0 {
		goto c
	}
i:
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	J = 0
	aX = Fn12600(m, l1, l, 537, 2, b, J, J, J, 9325145, k)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto s
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
c:
	m.G0 = k + 16
	return
l:
	e = 0
	if i == e {
		f = e
		goto b
	}
	if b == 0 {
		f = e
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if L == 0 {
		f = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+16))
	O = base.I32_rotl(N, int32(15))
	P = N ^ 15104
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Q != 0 {
		goto t
	}
	p = P
	W = O
u:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = p * 81
	Z = 7
	q = 5
	r = base.I32_rotl(Y+base.I32_rotl(W+p*9, Z)*q, Z) * q
	s = r ^ Y + base.I32_rotl(r, int32(14))
	t = s ^ r + base.I32_rotl(s, int32(26))
	aa = t ^ s + base.I32_rotl(t, q)
	ab = aa ^ t + base.I32_rotl(aa, int32(24))
	u = L - 1
	ac = ab & u
	ad = X + ac*20
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 0 {
		f = e
		goto b
	}
	c = ad
	af = ae
	v = 0
v:
	if af != ab|-2147483648 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aJ == 0 {
		goto g
	}
	if b != ag {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK != 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aL == 0 {
		goto k
	}
g:
	aM = Fn28015(m, ag, b)
	a = m.M
	if aM != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aN != 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO == 0 {
		goto k
	}
f:
	ah = v + (ac + 1)
	if ah&u != 0 {
		goto w
	}
	w = X
x:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		f = e
		goto b
	}
	ai = v + 1
	if uint32(ai) <= uint32((ah-x)&u) {
		c = w
		af = x
		v = ai
		goto v
	}
	f = e
b:
	if f != 0 {
		goto c
	}
	goto m
t:
	R = Q
	n = b + 1
	S = P
	T = O
y:
	o = (S + R&255) * 9
	U = base.I32_rotl(o+T, int32(7)) * 5
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if V != 0 {
		R = V
		n = n + 1
		S = o
		T = U
		goto y
	}
	p = o
	W = U
	goto u
z:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = aP
	goto b
k:
	goto z
w:
	w = c + 20
	goto x
n:
	ap = ao
	y = b + 1
	aq = an
	ar = am
A:
	z = (aq + ap&255) * 9
	as = base.I32_rotl(z+ar, int32(7)) * 5
	at = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if at != 0 {
		ap = at
		y = y + 1
		aq = z
		ar = as
		goto A
	}
	A = z
	au = as
	goto o
B:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = aW
	goto a
j:
	goto B
q:
	H = d + 20
	goto r
s:
	return
}
func Fn12791(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, k, h, i, e, l, c, f, n, g, j int32
	if l0 == 0 {
		goto b
	}
	a = l0
c:
	d = *(*int32)(unsafe.Add(b, uint32(a)+16))
	k = *(*int32)(unsafe.Add(b, uint32(a)+28))
	if d == k {
		goto d
	}
e:
	if d == 0 {
		goto f
	}
	h = d - 1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = h
	i = h
g:
	e = *(*int32)(unsafe.Add(b, uint32(a)+8))
	if e <= 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+20))
	c = e - 1
	f = l + e<<3 - 4
h:
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	if n <= i {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	g = 1
	if uint32(g) < uint32(c+g) {
		c = c - g
		f = f - 8
		goto h
	}
a:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if j != 0 {
		a = j
		goto c
	}
	return 0
b:
	return -1
d:
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = -1
	goto e
f:
	i = 0
	goto g
}
func Fn12792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, k, h, c, l, n, d, o, p, i, e, f, j int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g < b {
		goto b
	}
	if b <= 0 {
		goto c
	}
	if 178956970 < uint32(b) {
		goto a
	}
	h = 1
	c = int32(uint32(b+h)>>(uint(h)%32)) + b
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	n = *(*int32)(unsafe.Add(a, _consts[123]))
	d = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l, c*12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = d
	e = p
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e + 1
	f = i + e*12
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	return 0
a:
	j = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	return j
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	i = k
	e = g
	goto f
c:
	c = 10
	goto d
e:
	return 0
}
func Fn12825(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, c, k, h, l, i, n, j, o, d, p, q, r, s int32
	var b int32
	e = 0
	if l0 == e {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f == 0 {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if g != 0 {
		goto d
	}
	c = f
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch k - 1 {
	case 0, 1:
		goto f
	default:
	case 17:
		goto g
	}
	q = Fn12826(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	return q
a:
	return b
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = s
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		b = h
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = Fn12225(m, l, 8527647, -1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if i != 0 {
		b = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto h
	}
	d = 0
	Fn12269(m, d, d, d, 1, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return 0
d:
	c = g
	goto e
b:
	return 0
h:
	Fn12391(m, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, e, b, j, k, s, l, f, t, n, d, u, v, w, x int32
	var o, y, g, h, p, z, A, B, C, q, r int32
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == i {
		goto c
	}
	if e != 0 {
		goto g
	}
h:
	d = 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d == 0 {
		goto c
	}
	if l1 == 0 {
		r = -1
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12931(m, l0, 26, v, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	return -1
d:
	return r
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < o {
		goto i
	}
j:
	r = 0
	goto d
g:
	b = e
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 20 < uint32(j) {
		d = b
		goto b
	}
	k = int32(1) << (uint(j) % 32)
	if k&1573248 != 0 {
		goto a
	}
	if k&24 == 0 {
		d = b
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if s&4 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l == 0 {
		goto a
	}
	f = l
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch t {
	case 0:
		goto a
	default:
		d = b
		goto b
	case 9, 10, 13, 32:
		goto m
	}
n:
	goto h
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n != 0 {
		b = n
		goto k
	}
	goto n
m:
	f = f + 1
	goto l
e:
	return 0
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = y
	h = i
o:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != 0 {
		goto p
	}
	q = h + 1
	if o != q {
		g = g + 4
		h = q
		goto o
	}
	goto j
p:
	if l1 != 0 {
		goto q
	}
f:
	return h ^ -1
q:
	z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Fn12931(m, l0, 27, z, B, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	goto f
	goto f
}
func Fn12956(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, s, T, U, V, W, X, e, d, t, u, v, w, x, y, f int32
	var z, A, g, B, C, h, D, E, F, G, i, j, k, l, H, I int32
	var n, J, K, L, b, N, o, O, Y, Z, aa, ab, ac, ad, P, p int32
	var q, Q, ae, c, r, R, af, ag, ah, ai int32
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+51)))
	if S&1 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if s == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if V != 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if e != 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12912(m, l1, ah, 1101, 9316574, l2, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
b:
	return
g:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12912(m, l1, T, 1, 9313165, l2, 0)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return
	}
c:
	return
h:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12912(m, l1, W, 1, 9313105, l2, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	return
i:
	d = 0
	if e == d {
		c = d
		goto a
	}
	if l2 == 0 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t == 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = base.I32_rotl(u, int32(15))
	w = u ^ 15104
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if x != 0 {
		goto j
	}
	h = w
	D = v
k:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = h * 81
	G = 7
	i = 5
	j = base.I32_rotl(F+base.I32_rotl(D+h*9, G)*i, G) * i
	k = j ^ F + base.I32_rotl(j, int32(14))
	l = k ^ j + base.I32_rotl(k, int32(26))
	H = l ^ k + base.I32_rotl(l, i)
	I = H ^ l + base.I32_rotl(H, int32(24))
	n = t - 1
	J = I & n
	K = E + J*20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		c = d
		goto a
	}
	b = K
	N = L
	o = 0
l:
	if N != I|-2147483648 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Y == 0 {
		goto e
	}
	if l2 != O {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aa == 0 {
		goto f
	}
e:
	ab = Fn28015(m, O, l2)
	a = m.M
	if ab != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ad == 0 {
		goto f
	}
d:
	P = o + (J + 1)
	if P&n != 0 {
		goto m
	}
	p = E
n:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		c = d
		goto a
	}
	Q = o + 1
	if uint32(Q) <= uint32((P-q)&n) {
		b = p
		N = q
		o = Q
		goto l
	}
	c = d
a:
	if c != 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12912(m, l1, af, 1101, 9316574, l2, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	return
j:
	y = x
	f = l2 + 1
	z = w
	A = v
p:
	g = (z + y&255) * 9
	B = base.I32_rotl(g+A, int32(7)) * 5
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C != 0 {
		y = C
		f = f + 1
		z = g
		A = B
		goto p
	}
	h = g
	D = B
	goto k
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = ae
	goto a
f:
	goto q
m:
	p = b + 20
	goto n
o:
	r = l0
r:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = c
	R = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if R != 0 {
		r = R
		goto r
	}
	goto b
	goto b
}
func Fn13055(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, i, f, j, k, l, d, n, e, o, p int32
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 204)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	base.MemoryFill(m, b+4, int32(0), int32(200))
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f = Fn12218(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	d = m.T0[l].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	return b
a:
	return 0
b:
	c = 0
	Fn12269(m, c, c, c, 17, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
c:
	Fn12989(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
d:
	e = 0
	Fn12269(m, e, e, e, 16, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	Fn12989(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
}
func Fn13190(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, i, d, f, j, b, k, l, g, n, a, o, p, q, r, h int32
	_, _, _ = k, o, q
	e = 0
	i = m.G0
	d = i - 32
	m.G0 = d
	f = Fn12671(m, l0, e, e)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	g = Fn13184(m, f)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(c, uint32(g)+16)) = 0
	h = g
b:
	m.G0 = d + 32
	return h
a:
	return 0
c:
	*(*int32)(unsafe.Add(c, uint32(d))) = 9318517
	b = 0
	k = Fn12280(m, b, b, b, b, b, 25, 1516, 3, b, b, b, b, b, 8580673, d)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = e
	goto b
d:
	*(*int32)(unsafe.Add(c, uint32(d)+16)) = 9349613
	a = 0
	o = Fn12280(m, a, a, a, a, a, 25, 2, 3, a, a, a, a, a, 8580673, d+16)
	c = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn12663(m, f)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = a
	goto b
}
func Fn13310(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, A, h, d, o, B, b, p, q, r, s, t, u, C, j, e int32
	var k, v, w, x, y, D, l, c, E, n, z, F, i, G, H, I int32
	var g int32
	f = 0
	A = m.G0
	h = A - 16
	m.G0 = h
	if l0 == f {
		g = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		g = f
		goto b
	}
	o = 50000
	B = m.G0
	b = B - 16
	m.G0 = b
	p = 58
	q = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if q < 0 {
		goto f
	}
	s = q & 255
	if p == s {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	t = s
g:
	u = 0
	C = Fn12326(m, t, u)
	a = m.M
	if C == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(o) < uint32(j) {
		goto c
	}
	e = d + j
	k = o - j
h:
	v = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= v {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	x = Fn12706(m, e, b+12)
	a = m.M
	if x < 0 {
		c = e
		goto a
	}
	y = x
j:
	D = Fn12325(m, y, u)
	a = m.M
	if D == 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(k) < uint32(l) {
		goto c
	}
	e = e + l
	k = k - l
	goto h
b:
	m.G0 = h + 16
	return g
k:
	if c == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == n {
		g = f
		goto b
	}
	z = Fn12688(m, n, c-n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if z != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+132))
	H = *(*int32)(unsafe.Add(a, uint32(i)+128))
	Fn12269(m, G, 0, H, 12, i+136)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	g = z
	goto b
a:
	m.G0 = b + 16
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	r = Fn12706(m, d, b+12)
	a = m.M
	if 0 <= r {
		t = r
		goto g
	}
	c = d
	goto a
c:
	c = 0
	goto a
i:
	w = v & 255
	if p == w {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	y = w
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8667436
	Fn13230(m, l0, 7, 9315432, h)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		g = f
		goto b
	}
d:
	return 0
}
func Fn13311(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, A, h, d, p, j, B, b, q, r, s, t, u, C, k, e int32
	var l, v, w, x, y, D, n, c, E, o, z, F, i, G, H, I int32
	var g int32
	f = 0
	A = m.G0
	h = A - 16
	m.G0 = h
	if l0 == f {
		g = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		g = f
		goto b
	}
	p = 50000
	j = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	q = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if q < j {
		goto f
	}
	s = q & 255
	if j == s {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	t = s
g:
	u = 0
	C = Fn12326(m, t, u)
	a = m.M
	if C == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(p) < uint32(k) {
		goto c
	}
	e = d + k
	l = p - k
h:
	v = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= v {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	x = Fn12706(m, e, b+12)
	a = m.M
	if x < 0 {
		c = e
		goto a
	}
	y = x
j:
	D = Fn12325(m, y, u)
	a = m.M
	if D == 0 {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(l) < uint32(n) {
		goto c
	}
	e = e + n
	l = l - n
	goto h
b:
	m.G0 = h + 16
	return g
k:
	if c == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == o {
		g = f
		goto b
	}
	z = Fn12688(m, o, c-o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if z != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+132))
	H = *(*int32)(unsafe.Add(a, uint32(i)+128))
	Fn12269(m, G, 0, H, 12, i+136)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	g = z
	goto b
a:
	m.G0 = b + 16
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	r = Fn12706(m, d, b+12)
	a = m.M
	if 0 <= r {
		t = r
		goto g
	}
	c = d
	goto a
c:
	c = 0
	goto a
i:
	w = v & 255
	if j == w {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	y = w
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8667436
	Fn13230(m, l0, 7, 9315432, h)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		g = f
		goto b
	}
d:
	return 0
}
func Fn13365(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, i, j, e, k, l, f, g, n, o, p, q, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124])))
	if b == 16 {
		goto a
	}
	if b < 8 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(g+n))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124])))
	h = q - 8
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = h
b:
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(l)
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = uint16(f)
	h = f
	goto c
}
func Fn13390(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, b, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto c
	}
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	if f != 0 {
		goto d
	}
e:
	b = l0 + 2708
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o != 0 {
		goto f
	}
g:
	Fn13432(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	Fn15908(m, w, 8989043, 161)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+940)) = 0
b:
	y = m.G0
	m.G0 = y + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn13391(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	i = *(*int32)(unsafe.Add(a, uint32(h)+272))
	Fn13416(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	l = *(*int32)(unsafe.Add(a, uint32(k)+276))
	Fn13416(m, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto e
	}
a:
	return
f:
	Fn13758(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn13416(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn15908(m, t, 8990385, 47)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto g
}
func Fn13443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, j, k, f, l, n, g, o, p, q, c, r, s, d, t int32
	var u, h, v, w, x, y, z, e, A int32
	b = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < b {
		goto e
	}
	if l0 == 0 {
		e = b
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		e = b
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if l == f {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto a
	}
	g = l0 + 2708
	o = Fn13768(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if q != 0 {
		goto a
	}
	c = 0
	if l0 == c {
		d = c
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		d = c
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = s
d:
	if d != 0 {
		goto a
	}
	Fn13996(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = u + h
	v = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = v + h
a:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+76))
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, 23, l1, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = y
c:
	A = m.G0
	m.G0 = A + 32
	return e
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn13568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, t, u, v, g, h, c, i, d, w, x int32
	var y, e, z, j, k, A, l, B, C, f, D, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	b = Fn13503(m, l0, o, l0+8, l0+12, l1, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+104))
	t = m.T0[s].(func(*base.Module) int32)(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 0 < t {
		goto d
	}
	n = 1
e:
	return n
a:
	return 0
c:
	return 0
d:
	if b == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	g = v
g:
	if g <= 0 {
		goto h
	}
	h = 0
	c = h
	i = h
i:
	d = 0
	if b == d {
		e = d
		goto b
	}
	if c < 0 {
		e = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w <= c {
		e = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x+c<<2)))
	e = y
b:
	z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	j = i + base.B2i32(z < 772)
	k = c + 1
	if b == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	l = A
k:
	if k < l {
		c = k
		i = j
		goto i
	}
	if j != 0 {
		return 1
	}
h:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8988676, 3563, 8441961)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 20, 185, f, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = f
	goto e
f:
	g = -1
	goto g
j:
	l = -1
	goto k
}
func Fn13607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, c, o, d, e, p, f, i, q, r, g, s, t int32
	var h, u, v int32
	var j, w, x int64
	_, _ = l, u
	k = m.G0
	b = k - 80
	m.G0 = b
	l = Fn15030(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn15145(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	h = 0
c:
	u = Fn15031(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = b + 80
		return h
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = b + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8402082
	e = b + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e))) = j
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = x
	f = 0
	if c == f {
		g = f
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if i == 0 {
		g = f
		goto d
	}
	q = m.T0[i].(func(*base.Module, int32) int32)(m, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
d:
	if g == 0 {
		h = c
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s == 0 {
		h = c
		goto c
	}
	Fn15124(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13747(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, e int32
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	*(*int32)(unsafe.Add(a, uint32(d)+716)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = Fn13495(m, h, d, b+12, b+8, b+4, b, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	Fn13575(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	Fn13574(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+672)) = r
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+676)) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = t
	e = 1
c:
	m.G0 = b + 16
	return e
a:
	return 0
b:
	Fn13997(m, l0, 80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = c
	goto c
}
func Fn14131(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, k, b, l, n, i, o, p, q, j, r, s, c, t, f, d int32
	var u, v, w, e, x, y, g int32
	_ = p
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	if l0 <= h {
		goto e
	}
	p = Fn15883(m, 64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	j = *(*int32)(unsafe.Add(a, _consts[127]))
	if j == 0 {
		goto c
	}
	Fn16531(m, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[127]))
	c = Fn16522(m, s, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c < 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[127]))
	d = 0
	if f == d {
		e = d
		goto b
	}
	if c < 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u <= c {
		e = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v+c<<2)))
	e = w
b:
	g = e
d:
	m.G0 = b + 32
	return g
e:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8987422, 133, 8486249)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 13, 524550, i, i)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		g = h
		goto d
	}
a:
	return 0
c:
	x = Fn16146(m, b+12, 23329120, 28, 20, 9414)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
	goto d
}
func Fn14358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, b, e, c, i, j, k, l, n, f, o, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(d^-1)>>7)&4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d & -16
	if 0 <= l2 {
		goto b
	}
c:
	c = l2
d:
	if l1 == 0 {
		goto a
	}
	if c <= 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = j - c
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k - c
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + c
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(e) < uint32(l2) {
		c = e
		goto d
	}
	goto c
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == 0 {
		goto g
	}
	g = c
h:
	return g
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, l1, i, c)
	goto f
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o | 9
		g = f
		goto h
	}
	return 0
}
func Fn14369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, g, e, h, i, b, j, f, k, l int32
	c = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(g)+116))
	if e == c {
		h = Fn12027(m, d, l1, l2)
		a = m.M
		b = h
	} else {
		i = Fn12025(m, d, l1, l2, e)
		a = m.M
		b = i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j & -16
	f = 1
	if uint32(f) < uint32(b+f) {
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[23]))
		switch k - 6 {
		case 0, 1, 20, 21, 47, 59:
			l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l | 10
		default:
		}
	}
	return b
}
func Fn14557(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, h, i, a, e, j, k, f, l, n, o, p, q, g, d, r int32
	_, _ = j, l
	c = 0
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < c {
		goto d
	}
	if l0 == 0 {
		d = c
		goto b
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if a == 0 {
		d = c
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+36))
	if e != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(b, uint32(a)+44))
	if f != 0 {
		goto g
	}
c:
	o = *(*int32)(unsafe.Add(b, uint32(a)+4))
	Fn15908(m, o, 8990222, 146)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15908(m, a, 8990222, 147)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = g
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
	d = 1
b:
	r = m.G0
	m.G0 = r + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, a+48, a+52, a+60)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		goto f
	}
a:
	return 0
g:
	l = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, a+48, a+52, a+60)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn14847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, c, k, d, b, l, n, o, e, p, f, q, r, s, t int32
	var g, u, v, h int32
	if l2 < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		f = d
		goto b
	}
	b = Fn14408(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	if b != 0 {
		f = b
		goto b
	}
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8974425, 978, 8426782)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 16, 524291, e, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
c:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8974425, 972, 8426782)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 16, 524550, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
b:
	q = Fn14416(m, l1, l2, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		h = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = v + h
		return h
	}
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8974425, 982, 8426782)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 16, 524291, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
}
func Fn14873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, c, d, k, l, e, n, o, f, g, p, q, h, r, s int32
	var t, b, u int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if d == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == c {
		goto g
	}
c:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1036, 8775700)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 16, 101, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = 0
d:
	u = m.G0
	m.G0 = u + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1032, 8775700)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 16, 786689, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = 0
		goto d
	}
a:
	return 0
b:
	s = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = s
	goto d
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == 0 {
		goto b
	}
	if f == g {
		goto b
	}
	goto c
	goto c
}
func Fn14875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, c, d, k, l, e, n, o, f, g, p, q, h, r, s int32
	var t, b, u int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if d == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == c {
		goto g
	}
c:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1015, 8393258)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 16, 101, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = 0
d:
	u = m.G0
	m.G0 = u + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8988868, 1011, 8393258)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 16, 786689, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = 0
		goto d
	}
a:
	return 0
b:
	s = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = s
	goto d
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == 0 {
		goto b
	}
	if f == g {
		goto b
	}
	goto c
	goto c
}
func Fn14914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, A, B, h, C, b, q, D, e, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, r, S, d, s, T, t, i, U, f, u int32
	var g, j, k, v, w, V, W, l, n, o, x, X, Y, p, Z, aa int32
	var y, z, ab int32
	c = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if A == c {
		goto g
	}
	if l3 != 0 {
		b = l3
		q = c
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = Fn14381(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h != 0 {
		b = h
		q = h
		goto c
	}
	return 0
g:
	return 0
c:
	Fn14384(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = Fn14386(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	F = Fn14415(m, e, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		d = c
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = Fn14450(m, e, H, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		d = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	N = Fn14398(m, l1, l2, e, K, b, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		d = c
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(P == 0) == 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8976894, 255, 8426434)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 16, 165, r, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = c
b:
	if b != 0 {
		goto i
	}
d:
	Fn14383(m, q)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		return d
	}
a:
	return 0
h:
	d = 1
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s != 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = T - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(U+t<<2)))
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
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	l = w
	n = 15
f:
	if i == f+j {
		goto e
	}
	o = n
	x = l
k:
	if o == 0 {
		goto l
	}
	p = o - 1
m:
	if p != 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	y = 15
o:
	z = x - 2
	if z != 0 {
		o = y
		x = z
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s - 1
	goto d
l:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	p = 15
	goto m
n:
	y = p - 1
	goto o
}
func Fn14921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, j, k, l, f, n, o, p, c, q, r, d, g, s, t int32
	var u, v, w, x, h, y, e, z int32
	b = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < b {
		goto e
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l2 != 0 {
		goto f
	}
b:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8976571, 160, 8582782)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 16, 134, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14383(m, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
c:
	z = m.G0
	m.G0 = z + 32
	return e
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l3 != 0 {
		d = l3
		g = b
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = Fn14379(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		d = c
		g = c
		goto d
	}
	Fn14383(m, 0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = 0
		goto c
	}
a:
	return 0
d:
	s = Fn14490(m, l1, l2, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
	h = b
h:
	Fn14383(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = h
	goto c
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l1, u, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = base.B2i32(w != 0)
	goto h
}
func Fn15009(m *base.Module) int32 {
	a := m.M
	var f, i, j, k, l, n, c, o, p, q, g, r, d, s, t, e int32
	var u, v, w, h, x, b int32
	_, _ = p, v
	f = 0
	i = Fn16111(m, 25698460, 9773)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		b = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[128]))
	if k == 0 {
		b = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[129]))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 1 {
		goto d
	}
c:
	d = 1
	s = *(*int32)(unsafe.Add(a, _consts[129]))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t == d) == 0 {
		b = d
		goto b
	}
	e = 23373168
e:
	u = *(*int32)(unsafe.Add(a, _consts[130]))
	v = Fn15803(m, u, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = e + 8
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 0 {
		e = h
		goto e
	}
	b = d
b:
	return b
a:
	return 0
d:
	c = 23372816
f:
	o = *(*int32)(unsafe.Add(a, _consts[130]))
	p = Fn15803(m, o, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = c + 8
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r != 0 {
		c = g
		goto f
	}
	goto c
	goto c
}
func Fn15054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, h, i, j, c, k, l, n, f, g, o, p, d, q, r, s int32
	var t, b int32
	e = -1
	h = Fn15053(m, l0, 0, l2, l4, l5)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h <= 0 {
		b = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = Fn15905(m, j, 8979728, 297)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if c == 0 {
		b = e
		goto b
	}
	l = Fn15053(m, l0, c, l2, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l <= 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f == 0 {
		goto c
	}
	g = 1
	if l3 == 0 {
		b = g
		goto b
	}
	if l3 == f {
		b = g
		goto b
	}
c:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8979728, 302, 8964409)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 6, 524294, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn15910(m, r, s, 8979728, 303)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = d
b:
	return b
a:
	return 0
}
func Fn15100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, j, c, b, k, g, e, l, n, h, i, o, p, q, r, s int32
	var d, t int32
	f = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	b = Fn15147(m, l0, 1, 9194721, f, 9810, 9811, 9812)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	if b == g {
		d = f
		goto b
	}
	e = Fn15099(m, l1, l2, l3, c+12, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n != 0 {
		d = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h - i
	if i < h {
		d = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15908(m, o, 8976636, 1011)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn16042(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15908(m, b, 8976636, 1014)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = e
b:
	if l4 != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	goto d
}
func Fn15277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, s, b, i, d, j, t, k, l, e, n, f, o, u, p, q int32
	var g, v, w, x, y, z, r, A, B, C, D, E, F, G, h int32
	c = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if l0 == c {
		h = c
		goto b
	}
	if l1 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		goto c
	}
	d = l1
	j = i
g:
	t = Fn28015(m, 8426841, j)
	a = m.M
	if t == 0 {
		goto h
	}
	k = d + 20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		d = k
		j = l
		goto g
	}
c:
	e = 0
i:
	if l1 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == 0 {
		goto d
	}
	f = l1
	o = n
j:
	u = Fn28015(m, 8991905, o)
	a = m.M
	if u == 0 {
		goto k
	}
	p = f + 20
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		f = p
		o = q
		goto j
	}
d:
	g = 0
l:
	if l2 == 0 {
		goto e
	}
	if e == 0 {
		goto e
	}
	v = Fn15988(m, e, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto f
	}
e:
	if g != 0 {
		goto m
	}
	r = 0
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = Fn15252(m, l0, r, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		h = 1
		goto b
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14404(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14406(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
b:
	m.G0 = b + 16
	return h
h:
	e = d
	goto i
k:
	g = f
	goto l
a:
	return 0
m:
	x = Fn15988(m, g, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = z
	goto n
}
func Fn15497(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, d, k, e, c, l, n, o, p, f, q, r, s, t int32
	var u, g, v, w, h int32
	if l0 != 0 {
		goto c
	}
	h = 0
d:
	return h
c:
	b = Fn15906(m, 8, 8988799, 31)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8988799, 35, 8425303)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 524294, g, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	Fn15908(m, b, 8988799, 38)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	h = b
	goto d
a:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+108))
	e = k
h:
	c = m.T0[j].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8988799, 35, 8425303)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 524294, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
g:
	e = 0
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n + 1
	goto b
	goto b
}
func Fn15709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, c, j, k, l, e, n, o, p, q, r, s, t int32
	var u, f, d int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13249
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)+148))
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+8, 10077, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
c:
	m.G0 = b + 16
	return d
d:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8981214, 386, 8446651)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 6, 786690, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = c
		goto c
	}
a:
	return 0
b:
	if l0 != 0 {
		goto e
	}
	f = 0
f:
	d = f
	goto c
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = Fn15540(m, r, s, l1, 13249, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
	goto f
}
func Fn15791(m *base.Module, l0 int32) int32 {
	var d, e, a, f, g, h, b, i, c int32
	switch l0 {
	case 0:
		goto c
	default:
	case 16:
		c = 23447824
		goto b
	case 17:
		goto d
	case 18:
		goto e
	case 32:
		goto f
	case 33:
		goto g
	}
	Fn15026(m)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8982889, 188, 8894026)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 176, b, b)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
b:
	return c
g:
	c = 23447968
	goto b
f:
	return 23447932
e:
	return 23447896
d:
	return 23447860
c:
	Fn15026(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8982889, 181, 8894026)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn15028(m, 57, 176, a, a)
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn16005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, b, g, i, j, k, l, n, o, d, e, p, q, r, f int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if l0 == c {
		goto d
	}
	g = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == g {
		d = c
		e = g
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	k = Fn15992(m, l0, b+8, b+12, b+4, 5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		f = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = n
	e = o
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn15910(m, p, q, 8978721, 1580)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	f = 1
c:
	m.G0 = b + 16
	return f
d:
	f = -1
	goto c
e:
	d = c
	e = 0
	goto a
b:
	return 0
}
func Fn16310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, v, e, q, r, w, x, f, g, y, i, s, t, j, h, z int32
	var c, A, k, B, C, D, E, F, G, l, d int32
	var n, H, u, o, p int64
	b = 0
	v = m.G0
	e = v - 32
	m.G0 = e
	if l0 == b {
		d = b
		goto a
	}
	if l2 <= 0 {
		d = b
		goto a
	}
	if l3 == 0 {
		d = b
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		d = b
		goto a
	}
	r = q + l2&3<<4
	w = *(*int32)(unsafe.Add(a, uint32(r)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	n = base.I64_extend_i32_u(l2)
	g = 0
	if f == g {
		c = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if y == 0 {
		c = g
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if uint64(H) < uint64(n) {
		c = g
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if i == 0 {
		h = i
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s < 2 {
		h = i
		goto c
	}
	u = base.I64_extend_i32_u(s)
	t = i
	o = u
	p = u<<2 - 4
f:
	j = *(*int32)(unsafe.Add(a, uint32(t+base.I32_wrap_i64(int64(uint64(n)>>(uint(p)%64)))&15<<2)))
	if j == 0 {
		h = j
		goto c
	}
	if 2 < uint64(o) {
		t = j
		o = o - 1
		p = p - 4
		goto f
	}
	h = j
c:
	if h == 0 {
		c = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(n)&15<<2)))
	c = z
b:
	if c == 0 {
		l = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = Fn15805(m, A, e+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	if k == 0 {
		l = b
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	D = *(*int32)(unsafe.Add(a, uint32(k)+12))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	if E == 0 {
		l = b
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = G
	l = 1
d:
	d = l
a:
	m.G0 = e + 32
	return d
e:
	return 0
}
func Fn16460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, j, k, l, n, o, p, q, r, s, t, u, v, w, x, h int32
	var y, e, c, f, d, z, A, B, b, C, D, E, F, G, H, I int32
	var J, K, i int32
	_, _, _, _, _, _, _, _ = j, n, q, t, w, D, G, J
	if l0 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto e
	}
	j = Fn16524(m, l1, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = Fn16524(m, l1, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = Fn16524(m, l2, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = Fn16524(m, l2, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = Fn16524(m, l3, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if h == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	e = y
g:
	if 0 < e {
		goto h
	}
c:
	return
d:
	return
e:
	return
a:
	return
f:
	e = -1
	goto g
h:
	c = 0
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = 0
	if f == d {
		b = d
		goto b
	}
	if c < 0 {
		b = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z <= c {
		b = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+c<<2)))
	b = B
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = Fn16524(m, l1, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = Fn16524(m, l2, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = Fn16524(m, l3, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = c + 1
	if e != i {
		c = i
		goto i
	}
	goto c
	goto c
}
func Fn16470(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, v, f, c, w, l, n, d, x, y, g, e, z, A, B int32
	var b, o, p, h, C, q, D, E, r, s, i, t, u, F int32
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if k == j {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	f = v
f:
	if f <= 0 {
		goto d
	}
	c = Fn14380(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	l = l0 + 28
	n = l0 + 32
	d = j
g:
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = 0
	if g == e {
		b = e
		goto b
	}
	if d < 0 {
		b = e
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z <= d {
		b = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+d<<2)))
	b = B
b:
	o = b + 12
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		goto h
	}
	q = p
i:
	D = Fn14480(m, q, y, x, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		i = c
		goto c
	}
	r = 1
	s = d + r
	if s != f {
		l = o
		n = b
		d = s
		goto g
	}
	t = r
	u = c
j:
	Fn14383(m, u)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return t
c:
	t = 0
	u = i
	goto j
d:
	i = 0
	goto c
e:
	f = -1
	goto f
a:
	return 0
h:
	h = Fn14408(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	if h == 0 {
		i = c
		goto c
	}
	q = h
	goto i
}
func Fn16520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, o, c, e, f, h, i, j, k, p, l, n, g int32
	d = 0
	if l0 == d {
		g = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b <= 0 {
		g = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = o
	e = b<<2 - 4
	f = d
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == h {
		goto c
	}
	l = 4
	n = f + 1
	if b != n {
		c = c + l
		e = e - l
		f = n
		goto b
	}
	g = 0
a:
	return g
c:
	if f != b-1 {
		goto d
	}
	j = b
	k = f
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.B2i32(p != 0) | base.B2i32(j < 3)
	return h
d:
	if e != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = i
	k = i - 1
	goto e
f:
	base.MemoryCopy(m, c, c+4, e)
	goto g
}
func Fn16787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, l, n, i, j, b, o, h, d, p, q, r, e, f, s int32
	var t, u, g int32
	k = m.G0
	c = k - 32
	m.G0 = c
	l = Fn16788(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		g = -1
		goto b
	}
	if l1 == -1 {
		g = 1
		goto b
	}
	i = l1 - 1
	if 10 <= uint32(i) {
		goto f
	}
	f = i*28 + 25511280
d:
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, f, l0, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
b:
	m.G0 = c + 32
	return g
a:
	return 0
g:
	if 2147483637 < uint32(b) {
		f = 0
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[131]))
	d = 0
	if h == d {
		e = d
		goto c
	}
	if b < 0 {
		e = d
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if p <= b {
		e = d
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q+b<<2)))
	e = r
c:
	f = e
	goto d
f:
	j = *(*int32)(unsafe.Add(a, _consts[131]))
	if j != 0 {
		goto h
	}
e:
	g = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	b = Fn16522(m, j, c+4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 <= b {
		goto g
	}
	goto e
	goto e
}
func Fn16844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, b, f, k, l, g, n, o, h, p, q, r, s, d int32
	var e, t, i, u, v int64
	c = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == c {
		d = c
		goto a
	}
	k = Fn14096(m, b+40, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int64)(unsafe.Add(a, uint32(b+16))) = i
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	r = Fn14335(m, l1, 8886641, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = base.B2i32(0 < r)
a:
	m.G0 = b + 48
	return d
b:
	return 0
c:
	n = Fn14096(m, b+32, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		d = c
		goto a
	}
	goto d
e:
	p = Fn14096(m, b+24, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		d = c
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	i = t
	goto f
}
func Fn16939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, f, k, c, l, n, o, p, d, q, r, s, t, g int32
	var u, h, v, w, x, y, e int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = Fn16880(m, j, l1, -1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f < 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = Fn16881(m, n, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = Fn16889(m, o, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
b:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8979965, 133, 8891500)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 11, 122, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = b + 16
	return e
a:
	return 0
d:
	c = Fn16511(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	e = c
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10712
	goto g
h:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	x = Fn14179(m, 0, b+12, w, 23566764)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
	goto c
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 16 {
		goto h
	}
	goto b
	goto b
}
func Fn17024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, af, l, ag, e, b, ah, r, c, g, H, ai, s, h, I, aj int32
	var f, i, t, u, n, J, o, K, ak, v, L, al, w, N, O, am int32
	var x, P, an, y, z, Q, ao, R, ap, aq, S, A, d, j, T, U int32
	var V, ar, B, W, as, C, X, Y, at, D, Z, au, E, aa, ab, ac int32
	var ad, F, av, aw, ax, k, p, ay, az, ae, aA, aB, aC, aD, aE, G int32
	q = 0
	af = m.G0
	l = af - 16
	m.G0 = l
	if l1 <= q {
		goto i
	}
	e = l1
j:
	b = Fn15905(m, e+1, 8983563, 38)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if b == 0 {
		G = q
		goto d
	}
	r = 0
	if e <= 0 {
		goto k
	}
	c = e
	g = l0
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if H < 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[132]))))
	if ai != 224 {
		goto e
	}
	s = 1
	if s < c {
		c = c - s
		g = g + s
		goto l
	}
	p = 0
f:
	if p < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	aC = Fn14179(m, 0, l+12, p, 23331064)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15908(m, b, 8983563, 48)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	G = aC
d:
	m.G0 = l + 16
	return G
i:
	ag = Fn28022(m, l0)
	a = m.M
	e = ag
	goto j
a:
	return 0
b:
	p = k
	goto f
c:
	t = -1
	if f&3 != 0 {
		k = t
		goto b
	}
	if f == 0 {
		goto n
	}
	if 5 <= f {
		goto o
	}
	d = b
	j = i
	T = 3
p:
	U = 255
	V = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= V {
		goto q
	}
	B = U
r:
	W = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if 0 <= W {
		goto s
	}
	C = U
t:
	X = 255
	Y = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if 0 <= Y {
		goto u
	}
	D = X
v:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	if 0 <= Z {
		goto w
	}
	E = X
x:
	if base.I32_extend8_s(B|C|D|E) < 0 {
		k = t
		goto b
	}
	aa = 255
	ab = C&aa<<12 | B&aa<<18
	ac = D << 6 & 16320
	ad = ab | ac
	F = int32(uint32(ab) >> 16)
	switch int32(-1) {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	aw = E | ac
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aw)
	ax = int32(uint32(ad) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ax)
g:
	k = T - r
	goto b
k:
	f = e
	i = l0
	goto c
e:
	if uint32(c) < 4 {
		goto A
	}
	h = 0
B:
	I = int32(*(*int8)(unsafe.Add(a, uint32(l0+e-1+h))))
	if I < 0 {
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[132]))))
	if aj&236 != 224 {
		goto h
	}
	if 4 < c+h {
		h = h - 1
		goto B
	}
	k = -1
	goto b
A:
	f = c
	i = g
	goto c
C:
	f = c + h
	i = g
	goto c
h:
	goto C
n:
	p = 0
	goto f
o:
	u = r
	n = r
D:
	J = 255
	o = i + u
	K = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= K {
		goto E
	}
	v = J
F:
	L = int32(*(*int8)(unsafe.Add(a, uint32(o+1))))
	if 0 <= L {
		goto G
	}
	w = J
H:
	N = 255
	O = int32(*(*int8)(unsafe.Add(a, uint32(o+2))))
	if 0 <= O {
		goto I
	}
	x = N
J:
	P = int32(*(*int8)(unsafe.Add(a, uint32(o+3))))
	if 0 <= P {
		goto K
	}
	y = N
L:
	if base.I32_extend8_s(v|w|x|y) < 0 {
		k = t
		goto b
	}
	z = b + n
	Q = x << 6
	ao = y | Q
	*(*uint8)(unsafe.Add(a, uint32(z+2))) = uint8(ao)
	R = w << 12
	ap = int32(uint32(R|Q&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(z+1))) = uint8(ap)
	aq = int32(uint32(R&983040|v<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aq)
	S = n + 3
	A = u + 4
	if A < f-4 {
		u = A
		n = S
		goto D
	}
	d = b + S
	j = i + A
	T = n + 6
	goto p
E:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[132]))))
	v = ak
	goto F
G:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[132]))))
	w = al
	goto H
I:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[132]))))
	x = am
	goto J
K:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[132]))))
	y = an
	goto L
q:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[132]))))
	B = ar
	goto r
s:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[132]))))
	C = as
	goto t
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[132]))))
	D = at
	goto v
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[132]))))
	E = au
	goto x
y:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	av = int32(uint32(ad) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(av)
	goto g
z:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	goto g
m:
	Fn15026(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15027(m, 8983563, 42, 8866312)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ae = 0
	Fn15028(m, 11, 118, ae, ae)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15908(m, b, 8983563, 43)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = q
	goto d
}
func Fn17280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, aE, W, aF, aG, d, X, u, n, o, e, p, v, w, x, y int32
	var z, A, B, Y, C, f, aH, k, D, aI, aJ, Z, aK, aL, E, aM int32
	var aa, aN, ab, ac, F, ad, ae, q, G, af, r, h, ag, ah, ai, aj int32
	var H, g, aO, I, aP, aQ, aR, aS, J, K, L, N, aT, ak, al, O int32
	var am, an, s, P, ao, ap, t, i, aq, ar, as, at, Q, c, aU, R int32
	var aV, aW, aX, aY, S, T, U, j, aZ, a0, V, a1, a2, a3, au, a4 int32
	var av, a5, aw, ax, l, ay, az, aA, a6, aB, a7, a8, aC, a9, aD int32
	b = l0 + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = 1
	if uint32(W) < uint32(aE-W) {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if aF&2 != 0 {
		goto c
	}
	aG = Fn17226(m, l1, l2<<3, b)
	a = m.M
	az = 10979
	aA = aG
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = az
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if a6 == 2 {
		goto h
	}
	aB = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aB
	if aA < 0 {
		goto j
	}
	aD = 1
k:
	return aD
c:
	d = l2 << 3
	X = -1
	if l1 == 0 {
		l = X
		goto a
	}
	if b == 0 {
		l = X
		goto a
	}
	if d == 128 {
		goto b
	}
	if d == 256 {
		goto b
	}
	if d == 192 {
		goto b
	}
	ay = -2
l:
	az = 10919
	aA = ay
	goto g
a:
	ay = l
	goto l
b:
	if d == 128 {
		goto m
	}
	if d == 192 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 14
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 16
	o = -16711936
	e = 8
	p = int32(uint32((u^base.I32_rotr(u, n))&o)>>(uint(e)%32)) ^ base.I32_rotr(u, e)
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = int32(uint32((v^base.I32_rotr(v, n))&o)>>(uint(e)%32)) ^ base.I32_rotr(v, e)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(uint32((x^base.I32_rotr(x, n))&o)>>(uint(e)%32)) ^ base.I32_rotr(x, e)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = int32(uint32((z^base.I32_rotr(z, n))&o)>>(uint(e)%32)) ^ base.I32_rotr(z, e)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	if d == 128 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = 16
	ae = -16711936
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32((F^base.I32_rotr(F, ad))&ae)>>(uint(q)%32)) ^ base.I32_rotr(F, q)
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	af = int32(uint32((G^base.I32_rotr(G, ad))&ae)>>(uint(q)%32)) ^ base.I32_rotr(G, q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	if d == 192 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = 16
	an = -16711936
	s = 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(uint32((O^base.I32_rotr(O, am))&an)>>(uint(s)%32)) ^ base.I32_rotr(O, s)
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ao = int32(uint32((P^base.I32_rotr(P, am))&an)>>(uint(s)%32)) ^ base.I32_rotr(P, s)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	ap = 0
	if d != 256 {
		l = ap
		goto a
	}
	t = -192
	i = ao
	aq = A
	ar = p
	as = w
	at = y
	Q = 23603104
q:
	c = t + b
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 1020
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&R)+uint32(_consts[133]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&R)+uint32(_consts[134]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&R)+uint32(_consts[135]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[136]))))
	S = aU ^ (aV ^ (aW<<24 ^ ar ^ aX<<16 ^ aY<<8))
	*(*int32)(unsafe.Add(a, uint32(c+224))) = S
	T = S ^ as
	*(*int32)(unsafe.Add(a, uint32(c+228))) = T
	U = T ^ at
	*(*int32)(unsafe.Add(a, uint32(c+232))) = U
	j = aq ^ U
	*(*int32)(unsafe.Add(a, uint32(c+236))) = j
	if t == 0 {
		l = ap
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[133]))))
	a0 = *(*int32)(unsafe.Add(a, uint32(c+208)))
	V = 1020
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&V)+uint32(_consts[134]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&V)+uint32(_consts[135]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&V)+uint32(_consts[136]))))
	au = aZ ^ (a0 ^ a1<<24 ^ a2<<16 ^ a3<<8)
	*(*int32)(unsafe.Add(a, uint32(c+240))) = au
	a4 = *(*int32)(unsafe.Add(a, uint32(c+212)))
	av = a4 ^ au
	*(*int32)(unsafe.Add(a, uint32(c+244))) = av
	a5 = *(*int32)(unsafe.Add(a, uint32(c+216)))
	aw = a5 ^ av
	*(*int32)(unsafe.Add(a, uint32(c+248))) = aw
	ax = i ^ aw
	*(*int32)(unsafe.Add(a, uint32(c+252))) = ax
	t = t + 32
	i = ax
	aq = j
	ar = S
	as = T
	at = U
	Q = Q + 4
	goto q
m:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 10
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 12
	goto d
e:
	l = 0
	goto a
o:
	B = -160
	Y = p
	C = 23603104
r:
	f = b + B
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	k = *(*int32)(unsafe.Add(a, uint32(f+172)))
	D = 1020
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&D)+uint32(_consts[134]))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&D)+uint32(_consts[135]))))
	Z = 16
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[136]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&D)+uint32(_consts[133]))))
	E = aH ^ (aI<<24 ^ Y ^ aJ<<(uint(Z)%32) ^ aK<<8 ^ aL)
	*(*int32)(unsafe.Add(a, uint32(f+176))) = E
	aM = *(*int32)(unsafe.Add(a, uint32(f+164)))
	aa = aM ^ E
	*(*int32)(unsafe.Add(a, uint32(f+180))) = aa
	aN = *(*int32)(unsafe.Add(a, uint32(f+168)))
	ab = aN ^ aa
	*(*int32)(unsafe.Add(a, uint32(f+184))) = ab
	*(*int32)(unsafe.Add(a, uint32(f+188))) = k ^ ab
	ac = B + Z
	if ac != 0 {
		B = ac
		Y = E
		C = C + 4
		goto r
	}
	goto e
p:
	r = -168
	h = af
	ag = A
	ah = p
	ai = w
	aj = y
	H = 23603104
s:
	g = r + b
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 1020
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>22)&I)+uint32(_consts[133]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>14)&I)+uint32(_consts[134]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&I)+uint32(_consts[135]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h&255<<2)+uint32(_consts[136]))))
	J = aO ^ (aP ^ (aQ<<24 ^ ah ^ aR<<16 ^ aS<<8))
	*(*int32)(unsafe.Add(a, uint32(g+192))) = J
	K = J ^ ai
	*(*int32)(unsafe.Add(a, uint32(g+196))) = K
	L = K ^ aj
	*(*int32)(unsafe.Add(a, uint32(g+200))) = L
	N = ag ^ L
	*(*int32)(unsafe.Add(a, uint32(g+204))) = N
	if r == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+184)))
	ak = aT ^ N
	*(*int32)(unsafe.Add(a, uint32(g+208))) = ak
	al = h ^ ak
	*(*int32)(unsafe.Add(a, uint32(g+212))) = al
	r = r + 24
	h = al
	ag = N
	ah = J
	ai = K
	aj = L
	H = H + 4
	goto s
h:
	aB = 10980
	goto i
j:
	Fn15026(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto f
	}
	Fn15027(m, 8975031, 121, 8405454)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto f
	}
	aC = 0
	Fn15028(m, 57, 101, aC, aC)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		aD = 0
		goto k
	}
f:
	return 0
}
func Fn17728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, c, e, g, d, f, o, p, q, h, i, r, s int32
	var t, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = Fn15934(m, l1, 128, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if l == 0 {
		j = 0
	} else {
		c = 0
		for {
			e = 1
			g = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + e
			d = l0 + c
			f = 4
			o = *(*int32)(unsafe.Add(a, uint32(d+f)))
			p = *(*int32)(unsafe.Add(a, uint32(d)))
			q = o<<(uint(f)%32) | p
			*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(q)
			h = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + e
			i = 8
			r = *(*int32)(unsafe.Add(a, uint32(d+i)))
			s = *(*int32)(unsafe.Add(a, uint32(d+12)))
			t = r | s<<(uint(f)%32)
			*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(t)
			if uint32(c+i) < 1016 {
				c = c + 16
				continue
			}
			break
			break
		}
		j = e
	}
	m.G0 = b + 16
	return j
}
func Fn18096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, b, n, d, o, p, q, r, s, t, h, u, e, v, i int32
	var j, k, f, w, x, g int32
	c = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = Fn17074(m, b+12, l1, c, c, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		g = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = Fn15488(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1087 {
		goto d
	}
	e = Fn15671(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		f = 0
		goto c
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = j + 1
	if i < j {
		goto e
	}
	k = i
f:
	f = k
c:
	Fn15665(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		g = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	g = f
b:
	m.G0 = b + 16
	return g
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8988551, 876, 9010986)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 219, h, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	goto c
e:
	k = e
	goto f
}
func Fn18159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, j, k, b, l int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	if l4&2 != 0 {
		goto d
	}
	Fn15026(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1502, 8856588)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1502, 8856588)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn15028(m, 57, 524550, a, a)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	f = Fn18164(m, l0, l1, l2, 6, 9012196, 11831, 11832, l5, l6, 11833, 11834)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
d:
	h = Fn18164(m, l0, l1, l2, 6, 9012861, 11831, 11832, l5, l6, 11833, 11835)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
}
func Fn18411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, j, k, b, l int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	if l4&2 != 0 {
		goto d
	}
	Fn15026(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1726, 8860780)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1726, 8860780)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn15028(m, 57, 524550, a, a)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	f = Fn18164(m, l0, l1, l2, 6, 9012196, 11831, 11832, l5, l6, 11833, 11834)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
d:
	h = Fn18164(m, l0, l1, l2, 6, 9012861, 11831, 11832, l5, l6, 11833, 11835)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
}
func Fn18421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, j, k, b, l int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	if l4&2 != 0 {
		goto d
	}
	Fn15026(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1748, 8860921)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1748, 8860921)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn15028(m, 57, 524550, a, a)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	f = Fn18164(m, l0, l1, l2, 6, 9012196, 11831, 11832, l5, l6, 11833, 11834)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
d:
	h = Fn18164(m, l0, l1, l2, 6, 9012861, 11831, 11832, l5, l6, 11833, 11835)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
}
func Fn18423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, j, k, b, l int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	if l4&2 != 0 {
		goto d
	}
	Fn15026(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1750, 8860894)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 524550, b, b)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1750, 8860894)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn15028(m, 57, 524550, a, a)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	f = Fn18164(m, l0, l1, l2, 912, 9012118, 11831, 11832, l5, l6, 11833, 11834)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
d:
	h = Fn18164(m, l0, l1, l2, 912, 9012808, 11831, 11832, l5, l6, 11833, 11835)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
}
func Fn18830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, i, j, b, k, f, g, l, h, n, o, e, p, q, r, s int32
	var c, t, d, u int32
	a = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < a {
		goto f
	}
	if l1&7 == 0 {
		d = a
		goto c
	}
	if l0 == 0 {
		d = a
		goto c
	}
	b = Fn15956(m)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		d = a
		goto c
	}
	if l1&132 != 0 {
		goto g
	}
	if l1&3 == 0 {
		goto d
	}
e:
	h = 0
	n = Fn15279(m, l0, b, h, h, l1&1)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = a
		goto b
	}
d:
	e = Fn15966(m, b)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		c = a
		goto b
	}
	q = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, e, l3)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn16015(m, e)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = q
b:
	Fn15957(m, b)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = c
c:
	u = m.G0
	m.G0 = u + 32
	return d
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	f = 0
	g = Fn15278(m, l0, b, f, f)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l1&3 != 0 {
		goto h
	}
	if g == 0 {
		c = a
		goto b
	}
	goto d
h:
	if g == 0 {
		c = a
		goto b
	}
	goto e
	goto e
}
func Fn19147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var k, a, d, e, l, n, h, i, j, o, p, f, g, q, r, b int32
	k = m.G0
	a = k - 16
	m.G0 = a
	if l2 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if 0 <= l2 {
		f = l1
		g = l2
		goto c
	}
	e = 0
	l = Fn15132(m, d, e, a+12, l1, 2147483647)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		b = e
		goto b
	}
	h = 2147483647
	i = l1 + h
	j = l2 - h
	if 0 <= j {
		goto e
	}
	o = Fn15132(m, d, 0, a+12, i, 2147483647)
	c = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		b = e
		goto b
	}
	f = l1 - 2
	g = 1
c:
	q = Fn15132(m, d, 0, a+12, f, g)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
b:
	m.G0 = a + 16
	return b
d:
	b = 1
	goto b
a:
	return 0
e:
	f = i
	g = j
	goto c
}
func Fn19307(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, b, f, o, p, q, r, g, h, i, s, j, k, e, l int32
	var t, u, v, d int32
	c = 0
	n = m.G0
	b = n - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if f == 0 {
		d = c
		goto a
	}
	o = Fn15092(m, f, b+16, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if h != 0 {
		goto c
	}
	e = 0
d:
	if e != g {
		goto e
	}
	l = 0
f:
	if l != 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = Fn15313(m, b+16, g, r, q, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = u
a:
	m.G0 = b + 80
	return d
b:
	return 0
c:
	i = Fn15178(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	j = 0
	if j < i {
		goto g
	}
	k = j
h:
	e = k
	goto d
g:
	k = i
	goto h
e:
	l = e
	goto f
}
func Fn19523(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, i, j, k, l, n, o, p, q, c, r, s int32
	var t, u, v, w, d, x, y, z, A, B int32
	b = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < b {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	B = m.G0
	m.G0 = B + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15083(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15079(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn15079(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	Fn15908(m, n, 8984821, 1355)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, p, 8984821, 1356)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if c != 0 {
		goto e
	}
	d = b
f:
	Fn15908(m, d, 8984821, 639)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn16445(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15910(m, l0, 168, 8984821, 1360)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto d
	}
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = Fn14403(m, s)
	a = m.M
	u = base.I32_div_s(t+7, int32(8))
	Fn15911(m, c, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	d = w
	goto f
}
func Fn19837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var s, c, k, l, n, e, f, g, h, o, i, a, j, t, p, u int32
	var d, q, v, r int32
	s = m.G0
	c = s - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	if l3 != 0 {
		goto a
	}
	r = k
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = r
	m.G0 = c + 16
	return 1
a:
	l = 1073741824
	if uint32(l) <= uint32(l3) {
		goto c
	}
	n = l3
d:
	f = l1
	h = l2
	i = l3
	j = n
	e = f
	g = h
	o = i
	a = j
e:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	p = 1
	Fn19830(m, g, e, a, l0+128, l0+32, c+12, int32(uint32(t)>>(uint(p)%32))&p, 13999)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	d = o - a
	if uint32(d) < uint32(a) {
		goto g
	}
	q = a
h:
	if d != 0 {
		f = e + a
		h = g + a
		i = d
		j = q
		e = f
		g = h
		o = i
		a = j
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	r = v
	goto b
c:
	n = l
	goto d
f:
	return 0
g:
	q = d
	goto h
}
func Fn19948(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, h, a, i, j, k, l, d, n, f, o, g, p, q, r, s int32
	var t, c int32
	e = 0
	h = m.G0
	a = h - 112
	m.G0 = a
	i = Fn19928(m)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l1
	k = Fn19928(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = e
		goto b
	}
	d = 0
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 32
	Fn19933(m, a+8, l0, l1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if f == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+24))
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(f+o))) = uint8(g)
	p = *(*int32)(unsafe.Add(b, uint32(a)+20))
	if p == g {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+29)))
	if q&4 != 0 {
		goto c
	}
	r = Fn19946(m, a+8)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	m.G0 = a + 112
	return c
a:
	return 0
c:
	t = *(*int32)(unsafe.Add(b, uint32(a)+12))
	c = t
	goto b
}
func Fn20035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, f, c, g, h, d, i, j, k, l, n, o, p, q, e int32
	a = l0
c:
	if a == l2 {
		goto a
	}
	if l1 != 0 {
		goto d
	}
e:
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch c {
	case 0, 2:
		goto f
	default:
	}
	Fn20280(m, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(b, uint32(a)+24))
	if e != 0 {
		a = e
		goto c
	}
	return 0
d:
	f = *(*int32)(unsafe.Add(b, uint32(a)+64))
	if f != l1 {
		goto a
	}
	goto e
f:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if g&64 != 0 {
		goto g
	}
	if c == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 0
i:
	d = Fn20279(m, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if d == 0 {
		goto j
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	p = o & 241
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(p)
	return d
g:
	return 2835
h:
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(h)
	goto i
b:
	return 0
j:
	Fn20280(m, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = 3
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	n = l & 241
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(n)
	goto a
}
func Fn20170(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, e, f, h, i, j, k, l, c int32
	g = m.G0
	b = g - 32
	m.G0 = b
	d = 7
	if l0 == 0 {
		c = d
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	switch e - 109 {
	case 0, 9:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto d
	default:
	}
	if e == 186 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8892582
	f = 21
	Fn19918(m, f, 8599197, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 190208
	*(*int32)(unsafe.Add(a, uint32(b))) = 8796958
	Fn19918(m, 21, 9006668, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if j != 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = k & l
	goto a
c:
	return 0
}
func Fn20203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, d, e, j, k, f, l, n, o, p, q, r, s, c, g int32
	var h int32
	i = m.G0
	b = i - 48
	m.G0 = b
	d = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if uint32(d) < uint32(j) {
		c = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	if k != 0 {
		c = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	l = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(l + f)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	o = *(*int32)(unsafe.Add(a, _consts[138]))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, n, 7, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		goto c
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	c = base.B2i32(s != 2)
a:
	g = c
	h = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	m.G0 = b + 48
	return h
b:
	return 0
c:
	r = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	g = 0
	h = 3594
	goto d
}
func Fn20225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < l1 {
		goto b
	}
c:
	return 0
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 < 2 {
		goto d
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if d&4 != 0 {
		return 8
	}
d:
	switch l1 - 1 {
	case 0:
		goto e
	case 1, 2:
		goto f
	default:
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 1 < h {
		goto g
	}
	if c != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	goto c
f:
	if c != 1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < g {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if !(0 < e) {
		f = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = f + 1
		goto a
	}
	return 5
h:
	return 5
g:
	return 5
}
func Fn20348(m *base.Module, l0 int32) {
	a := m.M
	var g, i, j, c int64
	var b, k, l, h, e, n, o, p, q, r, d, s int32
	var f float64
	_ = q
	g = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if b&36 != 0 {
		i = *(*int64)(unsafe.Add(a, uint32(l0)))
		c = i
		d = b
	} else {
		if b&8 != 0 {
			f = *(*float64)(unsafe.Add(a, uint32(l0)))
			if base.F64_lt(f, float64(-9.223372036854775e+18)) != 0 {
				c = int64(-9223372036854775807 - 1)
				d = b
			} else {
				if base.F64_gt(f, float64(9.223372036854775e+18)) != 0 {
					c = 9223372036854775807
					d = b
				} else {
					c = base.I64_trunc_sat_f64_s(f)
					d = b
				}
			}
		} else {
			if b&18 == 0 {
				c = g
				d = b
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				if k == 0 {
					c = g
					d = b
				} else {
					l = m.G0
					h = 16
					e = l - h
					m.G0 = e
					*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
					n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
					q = Fn20109(m, n, e+8, o, p)
					a = m.M
					j = *(*int64)(unsafe.Add(a, uint32(e)+8))
					m.G0 = e + h
					r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
					c = j
					d = r
				}
			}
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	s = d&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(s)
	return
}
func Fn20630(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, G, b, k, e, H, f, l, n, o, I, J, c, p, g, K int32
	var h, q, r, L, s, t, N, O, u, P, v, w, Q, x, R, S int32
	var d, y, i, T, j, z, A, U, B, C, V, W, D, X, E, Y int32
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto e
	}
	if l0 != 0 {
		goto f
	}
g:
	Y = m.G0
	m.G0 = Y + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = l0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k | l2
	if k&4096 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H <= 0 {
		goto a
	}
	f = 8
	l = e
	n = 0
i:
	o = *(*int32)(unsafe.Add(a, uint32(f+l)))
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto j
	}
	if o != 0 {
		goto k
	}
l:
	P = m.G0
	m.G0 = P + 32
	v = n + 1
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if v < Q {
		f = f + 16
		l = w
		n = v
		goto i
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < 0 {
		goto m
	}
	if x != 0 {
		goto n
	}
d:
	X = m.G0
	m.G0 = X + 32
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E != 0 {
		b = E
		goto h
	}
	goto g
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c = o
o:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p | l2
	if p&4096 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K <= 0 {
		goto b
	}
	h = 8
	q = g
	r = 0
p:
	L = *(*int32)(unsafe.Add(a, uint32(h+q)))
	Fn20630(m, L, l1, l2)
	a = m.M
	s = r + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if s < N {
		h = h + 16
		q = t
		r = s
		goto p
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn20630(m, O, l1, l2)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != 0 {
		c = u
		goto o
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = x
q:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l1
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y | l2
	if y&4096 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T <= 0 {
		goto c
	}
	j = 8
	z = i
	A = 0
r:
	U = *(*int32)(unsafe.Add(a, uint32(j+z)))
	Fn20630(m, U, l1, l2)
	a = m.M
	B = A + 1
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if B < V {
		j = j + 16
		z = C
		A = B
		goto r
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn20630(m, W, l1, l2)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D != 0 {
		d = D
		goto q
	}
	goto d
	goto d
}
func Fn20741(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, C, D, b, i, j, E, F, k, d, l, G, f, n, o, p int32
	var H, I, c, q, r, J, K, s, e, t, L, g, u, v, N, w int32
	var x, y, O, z, A, B, P int32
	h = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < h {
		goto e
	}
	b = l0
	i = h
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&131072 != 0 {
		d = 52
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != 0 {
		d = 28
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F != 0 {
		goto g
	}
	k = 12
h:
	d = k
a:
	if j&2048 != 0 {
		f = d
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
		f = d
		goto b
	}
	G = Fn28022(m, l)
	a = m.M
	f = G&1073741823 + d + 1
b:
	n = (f + 7) & -8
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 0 {
		goto i
	}
	z = n
j:
	A = z + i
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B != 0 {
		b = B
		i = A
		goto f
	}
	P = m.G0
	m.G0 = P + 32
	return A
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = 28
	goto h
i:
	p = 0
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < p {
		goto k
	}
	c = o
	q = p
l:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r&131072 != 0 {
		e = 52
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J != 0 {
		e = 28
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if K != 0 {
		goto m
	}
	s = 12
n:
	e = s
c:
	if r&2048 != 0 {
		g = e
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t == 0 {
		g = e
		goto d
	}
	L = Fn28022(m, t)
	a = m.M
	g = L&1073741823 + e + 1
d:
	u = (g + 7) & -8
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v != 0 {
		goto o
	}
	w = u
p:
	x = w + q
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y != 0 {
		c = y
		q = x
		goto l
	}
	O = m.G0
	m.G0 = O + 32
	z = x + n
	goto j
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	s = 28
	goto n
o:
	N = Fn20741(m, v)
	a = m.M
	w = N + u
	goto p
}
func Fn20815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, j, k, l, c, n, o, d, p, g, q, r, b, h, e, s int32
	var t, u, v, w, x, i, y, z int32
	f = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < f {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 44 {
		goto e
	}
	g = l0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if 0 < q {
		goto g
	}
a:
	z = m.G0
	m.G0 = z + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = l0
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn20815(m, n, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p == 44 {
		c = d
		goto h
	}
	g = d
	goto f
b:
	return
g:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	b = r
	h = f
i:
	e = b + 10
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s&4 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = Fn20718(m, 0, t, g, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto c
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	x = w | 4
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(x)
c:
	i = h + 1
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if i < y {
		b = b + 48
		h = i
		goto i
	}
	goto a
	goto a
}
func Fn20900(m *base.Module, l0 int32) {
	a := m.M
	var e, i, j, k, l, b, n, c, o, p, q, r int32
	var f, g, h, d float64
	var s int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(e)+16)))
	if 0 <= i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = l
c:
	if b == 0 {
		d = float64(0)
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if n != 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	d = base.F64_convert_i64_s(s)
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if o&144 != 0 {
		goto e
	}
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(q)
f:
	if base.F64_eq(d, d) != 0 {
		goto g
	}
h:
	return
b:
	j = Fn20083(m, l0, 0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto c
	}
i:
	return
d:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	g = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto j
	}
	h = f
k:
	d = h
	goto a
j:
	h = base.F64_add(f, g)
	goto k
e:
	Fn19989(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto i
	}
	goto f
g:
	r = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(r)
	*(*float64)(unsafe.Add(a, uint32(c))) = d
	goto h
}
func Fn20906(m *base.Module, l0 int32) {
	a := m.M
	var e, f, d, g, h, i, j, b, k, c, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	_, _ = q, s
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	if 0 <= g {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = j
e:
	if b == 0 {
		goto b
	}
	Fn20857(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[139]))
	if l != 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[u].(func(*base.Module, int32))(m, c)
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
	h = Fn20083(m, l0, 0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto e
	}
a:
	return
f:
	n = *(*int32)(unsafe.Add(a, _consts[141]))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 25704416
	r = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = r - o
	s = 25704452
	t = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = t - 1
	goto g
}
func Fn20930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, n, g, c, h, o, f, d, p, e, i, q, r int32
	var s int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j != 168 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if k&3 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if l != n {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(g)+280))
	if c == 0 {
		goto a
	}
	h = l1 + 44
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == o {
		goto b
	}
	f = c
c:
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != h {
		f = d
		goto c
	}
	if b == 0 {
		goto a
	}
	e = d
	i = f + 12
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	return 0
a:
	return 0
b:
	e = c
	i = g + 280
	goto d
}
func Fn21057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, i, b, j, k, g, l, n, o, c, h, d int32
	var p, q, r, s, t int64
	e = 0
	p = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if int64(1)<<(uint(p)%64)&281474976776193 == 0 {
		d = e
		goto a
	}
	f = Fn20050(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if b&2 == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if j != 1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = k
b:
	if c < 17 {
		d = e
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int64)(unsafe.Add(a, uint32(h)+56))
	s = *(*int64)(unsafe.Add(a, uint32(f+8)))
	t = *(*int64)(unsafe.Add(a, uint32(h - -64)))
	d = base.B2i32(q^r|(s^t) == 0)
a:
	return d
c:
	return 0
d:
	if b&16 != 0 {
		goto e
	}
	if b&1 != 0 {
		d = e
		goto a
	}
	n = Fn20054(m, l1, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	c = n
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b&1024 == 0 {
		c = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = l + g
	goto b
}
func Fn21164(m *base.Module, l0 int32) {
	a := m.M
	var c, t, u, v, w, d, k, b, e, x, y, z, A, f, l, B int32
	var n, C, g, D, h, o, E, p, F, G, q, H, i, I, j, r int32
	var J, s, K, L int32
	c = 0
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < c {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch v - 4 {
	case 0, 5:
		goto d
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if w <= 0 {
		goto b
	}
	d = l0 + 40
	k = c
e:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	e = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < e {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	switch z - 4 {
	case 0, 5:
		goto g
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if A <= 0 {
		goto a
	}
	f = b + 40
	l = e
h:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn21164(m, B)
	a = m.M
	n = l + 1
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n < C {
		f = f + 4
		l = n
		goto h
	}
a:
	G = m.G0
	m.G0 = G + 32
	q = k + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if q < H {
		d = d + 4
		k = q
		goto e
	}
b:
	L = m.G0
	m.G0 = L + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if I <= 0 {
		goto b
	}
	j = i + 12
	r = c
i:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	s = r + 1
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s < K {
		j = j + 4
		r = s
		goto i
	}
	goto b
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if D <= 0 {
		goto a
	}
	h = g + 12
	o = e
j:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	p = o + 1
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if p < F {
		h = h + 4
		o = p
		goto j
	}
	goto a
	goto a
}
func Fn21214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, h, i, e, b, j, f, k, g, l, n, o, p, q, r, s int32
	var t, u, v, w, c, x, y int32
	d = 0
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < d {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 0
	if l1 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if g != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, q, l3, 8, l1, l2, r, s, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
b:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(x)+100)) = 0
	y = m.G0
	m.G0 = y + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = d
	goto b
e:
	f = Fn21089(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	goto f
a:
	return 0
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l, l3, 8, l1, l2, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
	goto b
}
func Fn21443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, n, o, p, d, i, b, e, j, f, q, r, s, t, u, v int32
	var c, k, l, w, x, y, z, g, A int32
	h = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < h {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if p&1 == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+28))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
b:
	A = m.G0
	m.G0 = A + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if i != 0 {
		goto f
	}
g:
	g = 0
	goto b
f:
	b = d + 40
	e = i
	j = h
h:
	f = *(*int32)(unsafe.Add(a, uint32(b-4)))
	if f == 0 {
		c = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != 0 {
		c = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+28))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+88))
	c = v
c:
	k = j + 1
	if uint32(k) < uint32(c) {
		b = b + 28
		e = c
		j = k
		goto h
	}
	goto g
a:
	return 0
i:
	g = 1
	goto b
}
func Fn21474(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var C, aa, d, D, b, E, F, G, k, l, H, n, o, p, I, J int32
	var q, K, r, ab, L, s, g, h, ac, ad, N, ae, af, ag, O, P int32
	var i, Q, t, c, R, S, T, u, v, U, w, x, y, V, W, z int32
	var X int32
	var A, e, ah, ai, B, f, Y, j, Z int64
	C = 0
	aa = m.G0
	d = aa - 16
	m.G0 = d
	D = d + 4
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = l0
	b = d + 4
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G != 0 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if uint32(H) <= uint32(l) {
		goto a
	}
	n = F + l<<2
	o = l
g:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p != 0 {
		goto h
	}
	I = o + 1
	if H != I {
		n = n + 4
		o = I
		goto g
	}
a:
	J = 0
i:
	q = J
j:
	if q != 0 {
		goto k
	}
	X = C
l:
	m.G0 = d + 16
	return X
e:
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if k != 0 {
		J = k
		goto i
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 1
	q = p
	goto j
k:
	K = q
	A = -1
	r = C
m:
	ab = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ab)))
	if L != 0 {
		goto n
	}
	Z = A
	t = r
o:
	c = d + 4
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T != 0 {
		goto p
	}
q:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if uint32(U) <= uint32(v) {
		goto b
	}
	w = S + v<<2
	x = v
r:
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if y != 0 {
		goto s
	}
	V = x + 1
	if U != V {
		w = w + 4
		x = V
		goto r
	}
b:
	W = 0
t:
	z = W
u:
	if z != 0 {
		K = z
		A = Z
		r = t
		goto m
	}
	X = t
	goto l
n:
	s = L
	e = A
	g = r
v:
	h = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+444))
	if ac != 0 {
		j = e
		i = g
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+440)))
	if ad&5 != 0 {
		j = e
		i = g
		goto c
	}
	N = h + 120
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(N)))
	B = ah - ai
	if 9223372036854774 < B {
		goto w
	}
	if B < -9223372036854774 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ag = base.I32_div_s(ae-af, int32(1000))
	f = base.I64_extend_i32_s(ag) + B*1000
d:
	O = base.B2i32(e < f) & base.B2i32(l2 <= f)
	if O != 0 {
		goto y
	}
	Y = e
z:
	if O != 0 {
		goto A
	}
	P = g
B:
	j = Y
	i = P
c:
	Q = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Q != 0 {
		s = Q
		e = j
		g = i
		goto v
	}
	Z = j
	t = i
	goto o
w:
	f = 9223372036854775807
	goto d
x:
	f = int64(-9223372036854775807 - 1)
	goto d
y:
	Y = f
	goto z
A:
	P = h
	goto B
p:
	u = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	if u != 0 {
		W = u
		goto t
	}
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 1
	z = y
	goto u
}
func Fn21522(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, d, h, i, j, e, k, c, l int32
	var n int64
	f = m.G0
	b = f - 16
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if g&8 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if d != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[144]))
	if j <= 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if n < 0 {
		c = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		c = 9139771
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[145])))
	c = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	Fn21518(m, l0, 25520800, c, 0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
a:
	m.G0 = b + 16
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h <= 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[144]))
	if 0 < i {
		goto d
	}
	goto a
e:
	return
}
func Fn21596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, f, h, i, j, b, c, k, l, n, o, p, q, r, s, e int32
	var t, u, v, w, x, y, z, d int32
	var A, B, C int64
	_ = o
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1684)))
	f = 253
	h = g & f
	*(*uint8)(unsafe.Add(a, uint32(l0)+1684)) = uint8(h)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1700)))
	j = i & f
	*(*uint8)(unsafe.Add(a, uint32(l0)+1700)) = uint8(j)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = l0 + 1560
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if l1 != 0 {
		d = l1
		goto a
	}
	if l2 != 0 {
		d = l1
		goto a
	}
	e = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+441)))
	if t&1 != 0 {
		d = e
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if u&1 != 0 {
		d = e
		goto a
	}
	A = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+184)))
	B = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+176)))
	if A < B+C {
		d = e
		goto a
	}
	Fn21514(m, l0, 8596676, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto g
	}
	if b == 0 {
		goto b
	}
	switch int32(2) {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
b:
	d = 52
a:
	return d
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = Fn21597(m, l0, l, n)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto d
	}
g:
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(s)
	goto f
j:
	y = Fn21384(m, b)
	a = m.M
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = z | 4
	goto b
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = x | 4
	goto b
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = w & -5
	goto b
}
func Fn21635(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, c, e, g, f, h int32
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		c = b + 12
		if b != 0 {
			e = c
		} else {
			e = l0
		}
		g = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
		if b != 0 {
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			if f == 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
			} else {
				*(*int32)(unsafe.Add(a, uint32(f)+8)) = l2
			}
			*(*int32)(unsafe.Add(a, uint32(c))) = l2
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
			*(*int32)(unsafe.Add(a, uint32(l0))) = l2
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
	return
}
func Fn21652(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, f, b, g int32
	var c int64
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g & -5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0
	if l2 != 0 {
		goto d
	}
e:
	return 0
a:
	return 43
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.T0[d].(func(*base.Module, int32))(m, e)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto e
}
func Fn21702(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, d, h, i, j, k, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == l1 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if g&8 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if d != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[144]))
	if j <= 0 {
		goto a
	}
e:
	if uint32(l1) <= 15 {
		goto f
	}
	e = 9139771
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21522(m, l0, 9006941, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	if int32(1)<<(uint(l1)%32)&39927 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[146])))
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	m.G0 = b + 16
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h <= 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[144]))
	if 0 < i {
		goto e
	}
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[145])))
	e = k
	goto g
c:
	return
}
func Fn21713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, f, b, e, j, k, l, c, n, d, o, g, p, q, r, s int32
	var t, h int32
	i = m.G0
	f = 16
	b = i - f
	m.G0 = b
	e = l0 + f
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(l1) < uint32(j) {
		goto c
	}
	c = 0
d:
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if d == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1032)))
	if o&8 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+2024))
	if g != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[144]))
	if r <= 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn21522(m, d, 8430585, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	Fn21994(m, e, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	h = 0
i:
	m.G0 = b + 16
	return h
c:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(k+l1<<2)))
	c = l
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == -1059136595 {
		h = c
		goto i
	}
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if p <= 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[144]))
	if 0 < q {
		goto h
	}
	goto a
b:
	return 0
}
func Fn21757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, F, G, o, p, q, r, d, e, s, h, i, t, H, I, J int32
	var u, v, w, x, K, j, L, y, N, f, g, z, k, l, A, O int32
	var P, Q, B, C, D, E, R, n, b int32
	c = 0
	if l0 == l1 {
		goto f
	}
	if l0 == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if F != G {
		b = c
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	p = 1
	q = o & p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	if q != r&p {
		b = c
		goto a
	}
	if (o^r)&6 != 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto g
	}
	L = Fn28015(m, e, d)
	a = m.M
	if L != 0 {
		b = c
		goto a
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y != N {
		b = c
		goto a
	}
	if y != 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if z != 0 {
		goto j
	}
	E = g
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	n = base.B2i32(R == 0)
c:
	b = base.B2i32(n != 0)
a:
	return b
f:
	return 1
g:
	if e == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s != 0 {
		goto l
	}
	x = d
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	j = base.B2i32(K == 0)
e:
	if j != 0 {
		goto h
	}
	b = c
	goto a
d:
	j = base.B2i32(e|d == 0)
	goto e
l:
	h = e + 1
	i = d
	t = s
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[147]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[147]))))
	if H != J {
		goto o
	}
	u = 1
	v = i + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if w != 0 {
		h = h + u
		i = v
		t = w
		goto n
	}
	x = v
	goto m
o:
	j = 0
	goto e
i:
	return 1
b:
	n = base.B2i32(f|g == 0)
	goto c
j:
	k = f + 1
	l = g
	A = z
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[147]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[147]))))
	if O != Q {
		goto q
	}
	B = 1
	C = l + B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if D != 0 {
		k = k + B
		l = C
		A = D
		goto p
	}
	E = C
	goto k
q:
	n = 0
	goto c
}
func Fn21928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, g, h, l, v, w, x, n, o, p, q, y, i, b, r int32
	var s, z, c, A, d, t, B, C, D, e, E, u, j int32
	var F, G, H int64
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	f = 8713214
	if l0 == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k != 0 {
		goto d
	}
	q = f
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	i = base.B2i32(y == 0)
a:
	if i == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = -1
	return 0
c:
	i = base.B2i32(l0|f == 0)
	goto a
d:
	g = l0 + 1
	h = f
	l = k
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[147]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[147]))))
	if v != x {
		goto h
	}
	n = 1
	o = h + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p != 0 {
		g = g + n
		h = o
		l = p
		goto g
	}
	q = o
	goto e
h:
	i = 0
	goto a
f:
	b = l0
i:
	r = 44
	s = Fn28014(m, b, r)
	a = m.M
	z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if z == r {
		goto j
	}
	c = 0
k:
	if c != 0 {
		goto l
	}
	A = Fn28022(m, b)
	a = m.M
	d = A
m:
	if d != 0 {
		goto n
	}
o:
	if c != 0 {
		b = c + 1
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto p
	}
	u = 0
q:
	j = u
b:
	return j
j:
	c = s
	goto k
l:
	d = c - b
	goto m
n:
	t = 1
	if 4294967290 <= uint32(d-8) {
		goto r
	}
	e = 0
s:
	if e == 0 {
		j = t
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E == 0 {
		j = t
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	G = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = F | G
	goto o
r:
	B = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[148])))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		e = C
		goto s
	}
	return 0
p:
	u = 43
	goto q
}
func Fn21941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, d, e, f, k, g, h, l, n, o, p, i, q, r, s int32
	var c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d != 0 {
		goto c
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(p)
	i = 30
	q = Fn21344(m, l0+4, b+11, 1, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		c = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 1 {
		c = i
		goto a
	}
d:
	c = 0
a:
	m.G0 = b + 16
	return c
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = Fn28022(m, e)
	a = m.M
	if 256 <= uint32(f) {
		goto e
	}
	g = 30
	h = f + 1
	l = Fn21344(m, l0+4, e, h, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		c = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == h {
		goto d
	}
	c = g
	goto a
e:
	Fn21514(m, l1, 8823637, 0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = 11
		goto a
	}
b:
	return 0
}
func Fn22015(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[c].(func(*base.Module, int32))(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn22182(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[k].(func(*base.Module, int32))(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[o].(func(*base.Module, int32))(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[x].(func(*base.Module, int32))(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[A].(func(*base.Module, int32))(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[D].(func(*base.Module, int32))(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto c
	}
a:
	return
}
func Fn22110(m *base.Module) int32 {
	a := m.M
	var t, u, b, v, c, j, f, d, k, g, h, l, w, x, y, n int32
	var o, p, q, z, i, r, s, A, B, e, C, D, E, F int32
	t = *(*int32)(unsafe.Add(a, _consts[150]))
	if t != 23810788 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[151]))
	if u == 0 {
		goto b
	}
	b = Fn21744(m, 9120993)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[151]))
	if b == 0 {
		e = c
		goto a
	}
	if c == 0 {
		e = c
		goto a
	}
	j = c
	f = 25521172
g:
	d = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if b == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k != 0 {
		goto h
	}
	q = d
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	i = base.B2i32(z == 0)
e:
	if i == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	e = A
a:
	*(*int32)(unsafe.Add(a, _consts[150])) = e
	C = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
b:
	E = *(*int32)(unsafe.Add(a, _consts[150]))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	return F
c:
	return 0
f:
	B = *(*int32)(unsafe.Add(a, _consts[151]))
	e = B
	goto a
d:
	i = base.B2i32(b|d == 0)
	goto e
h:
	g = b + 1
	h = d
	l = k
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[147]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[147]))))
	if w != y {
		goto l
	}
	n = 1
	o = h + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p != 0 {
		g = g + n
		h = o
		l = p
		goto k
	}
	q = o
	goto i
l:
	i = 0
	goto e
j:
	r = f + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		j = s
		f = r
		goto g
	}
	goto f
	goto f
}
func Fn22129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, f, k, c, l, d, g, n, o, p, q, h, r, s, i int32
	var t, e int32
	_ = p
	j = m.G0
	b = j - 96
	m.G0 = b
	if l3 == 1 {
		goto c
	}
	f = 16
d:
	k = *(*int32)(unsafe.Add(a, uint32(l2+f)))
	c = Fn22130(m, b+12, l0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto e
	}
	if d == 0 {
		e = c
		goto b
	}
	i = c
f:
	Fn21361(m, b+12, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = i
b:
	m.G0 = b + 96
	return e
c:
	f = 24
	goto d
a:
	return 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, b+16, 79)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = Fn22118(m, g+4, l1, k, l2+272, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		i = h
		goto f
	}
	Fn21370(m, l0, l2, l3, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn22160(m *base.Module, l0 int32) {
	a := m.M
	var z, e, k, l, n, o, b, A, B, c, C, f, D, E, g, p int32
	var q, F, G, H, r, s, t, u, h, v, i, j, w, d, x, y int32
	var I, J int32
	_ = C
	z = m.G0
	e = z - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if o == 0 {
		goto a
	}
	b = o
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A != 922961 {
		goto i
	}
	c = b + 20
	C = Fn27844(m, c)
	a = m.M
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	E = D & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(E)
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	p = g & 128
	q = g & 15
	if q == f {
		i = f
		j = f
		goto b
	}
	F = 25711912
	G = *(*int32)(unsafe.Add(a, _consts[152]))
	if G != F {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, _consts[153]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H != r&1073741823 {
		goto c
	}
	if g&3 != 1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s - 1
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if y == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if I&16 == 0 {
		goto a
	}
	Fn21500(m, l0, 4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto m
	}
a:
	m.G0 = e + 16
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)+160))
	if l != 0 {
		b = l
		goto h
	}
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn21514(m, l0, 8931095, e)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto a
	}
m:
	return
c:
	goto l
b:
	w = b + 24
n:
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	if d == d {
		goto o
	}
	x = d
p:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if d != d {
		goto n
	}
	if q == 0 {
		goto e
	}
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = 0
e:
	goto c
j:
	Fn27835(m)
	a = m.M
	goto k
d:
	if p != 0 {
		goto q
	}
r:
	t = r << 1 & (g << 29) >> 31 & 2147483647
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	v = 25711912
	if h == 25711984 {
		i = t
		j = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h-4))) = u
	i = t
	j = v
	goto b
q:
	*(*int32)(unsafe.Add(a, _consts[154])) = b + 36
	goto r
o:
	x = i
	goto p
}
func Fn22229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, g, d, a int32
	var e, h, f, i float64
	c = l1 - 1
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+440)))
	if g == 8 {
		if uint32(c) <= 253 {
			e = float64(255)
			h = Fn27915(m, base.F64_div(base.F64_convert_i32_u(l1), e), base.F64_mul(base.F64_convert_i32_s(l2), float64(1e-05)))
			b = m.M
			d = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(h, e), float64(0.5))))
		} else {
			d = l1
		}
		a = d & 255
	} else {
		if 65533 < uint32(c) {
			a = l1
		} else {
			f = float64(65535)
			i = Fn27915(m, base.F64_div(base.F64_convert_i32_u(l1), f), base.F64_mul(base.F64_convert_i32_s(l2), float64(1e-05)))
			b = m.M
			a = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(i, f), float64(0.5))))
		}
	}
	return a & 65535
}
func Fn22296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, b, k, e, f, l, g, n, o, h, p, q, i, r, s int32
	var t, u, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	if l0 != 0 {
		goto e
	}
f:
	h = 0
	p = Fn22261(m, l0, h, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		c = d
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if 4 <= uint32(i) {
		goto g
	}
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+272)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s | 2048
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+356)))
	if t&128 != 0 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 45455
	c = 3
b:
	m.G0 = b + 16
	return c
e:
	Fn22254(m, l0, b+15, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	f = 768
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if l&32 != 0 {
		goto i
	}
	g = base.B2i32(e&2048 == 0)
j:
	if g == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	o = Fn13342(m, n, b+15, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = o
k:
	goto f
a:
	return 0
i:
	g = base.B2i32(e&f != f)
	goto j
g:
	Fn22242(m, l0, 8892582)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = d
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if u != 0 {
		c = 3
		goto b
	}
	goto d
	goto d
}
func Fn22726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, x, d, b, e, f, k, l, y, c, g, n, o, p, q, r int32
	var s, t, h, i, z, A, u, v, w, B int32
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if j < x {
		d = *(*int32)(unsafe.Add(a, uint32(l3)))
		b = 0
		e = j
		for {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			if f != 0 {
				k = 2
				l = *(*int32)(unsafe.Add(a, uint32(d+b<<(uint(k)%32))))
				y = *(*int32)(unsafe.Add(a, uint32(l2+e<<(uint(k)%32))))
				c = l
				g = y
				for {
					n = 2
					o = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
					*(*uint16)(unsafe.Add(a, uint32(c+n))) = uint16(o)
					*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
					p = c + 4
					if uint32(p) < uint32(l+f<<1) {
						c = p
						g = g + n
						continue
					}
					break
					break
				}
			} else {
			}
			q = 1
			r = f << (uint(q) % 32)
			s = 2
			t = q
			h = d + (b|1)<<(uint(s)%32)
			i = d + b<<(uint(s)%32)
			for {
				if r != 0 {
					z = *(*int32)(unsafe.Add(a, uint32(h)))
					A = *(*int32)(unsafe.Add(a, uint32(i)))
					base.MemoryCopy(m, z, A, r)
				} else {
				}
				u = 4
				v = t - 1
				if v != 0 {
					t = v
					h = h + u
					i = i + u
					continue
				}
				break
				break
			}
			w = b + 2
			B = *(*int32)(unsafe.Add(a, uint32(l0)+312))
			if w < B {
				b = w
				e = e + 1
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, p, q, c, r, b, h, s, d, t, u, i, v, j, k int32
	var e, l, n, o int32
	f = 0
	if l3 <= f {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if g == 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)+460))
			q = *(*int32)(unsafe.Add(a, uint32(p)+28))
			c = f
			for {
				r = *(*int32)(unsafe.Add(a, uint32(l1+c<<2)))
				b = r
				h = g
				for {
					s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					d = 1
					t = *(*int32)(unsafe.Add(a, uint32(q+int32(uint32(s)>>(uint(d)%32))&124)))
					u = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
					i = 2
					v = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
					j = t + u<<4&4032 + int32(uint32(v)>>(uint(i)%32))&62
					k = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
					e = k + d
					if e != e&65535 {
						l = k
					} else {
						l = e
					}
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(l)
					n = h - 1
					if n != 0 {
						b = b + 3
						h = n
						continue
					}
					break
					break
				}
				o = c + 1
				if o != l3 {
					c = o
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, q, r, c, s, b, g, t, h, i, u, v, w, j, k int32
	var l, d, n, o, p int32
	e = 0
	if l3 <= e {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if f == 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+460))
			r = *(*int32)(unsafe.Add(a, uint32(q)+28))
			c = e
			for {
				s = *(*int32)(unsafe.Add(a, uint32(l1+c<<2)))
				b = s
				g = f
				for {
					t = int32(*(*int16)(unsafe.Add(a, uint32(b))))
					h = 7
					i = 2
					u = *(*int32)(unsafe.Add(a, uint32(r+t>>(uint(h)%32)<<(uint(i)%32))))
					v = int32(*(*int16)(unsafe.Add(a, uint32(b+i))))
					w = int32(*(*int16)(unsafe.Add(a, uint32(b+4))))
					j = 1
					k = u + v&-64 + w>>(uint(h)%32)<<(uint(j)%32)
					l = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
					d = l + j
					if d != d&65535 {
						n = l
					} else {
						n = d
					}
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(n)
					o = g - 1
					if o != 0 {
						b = b + 6
						g = o
						continue
					}
					break
					break
				}
				p = c + 1
				if p != l3 {
					c = p
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, c, h, i, j, k, l, n, o, p, q, r, d, s int32
	var b, t int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto e
	}
	if 22 < uint32(l1) {
		goto b
	}
	if int32(1)<<(uint(l1)%32)&7732864 != 0 {
		goto f
	}
	if l1 != 4 {
		goto b
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		d = l2
		goto c
	default:
	}
	if l2 == 2 {
		goto h
	}
	c = 13
i:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+152))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, 5, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	n = base.I32_div_s(c-h+k, int32(7))
	b = n
a:
	t = m.G0
	m.G0 = t + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1<<4+l2<<2)+uint32(_consts[155])))
	b = s
	goto a
c:
	b = d
	goto a
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+152))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	d = q
	goto c
g:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	b = base.B2i32(g == 1)
	goto a
h:
	c = 7
	goto i
d:
	return 0
}
func Fn23192(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, i, c, j, k, l, n, e, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[156])))
	if g != 0 {
		goto a
	}
	b = Fn25472(m, 56)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if b != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(0 < n) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 7
		return
	}
a:
	return
c:
	Fn24939(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto c
	}
	Fn26438(m, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
b:
	return
e:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < i {
		goto c
	}
	c = b + 4
	Fn26436(m, c, 15835, 15836, 0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 15819
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[156]))) = b
	return
}
func Fn23451(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, B, g, ab, k, ac, ad, ae, af, ag, ah, C, l, D, ai, h int32
	var n, E, F, G, H, I, o, aj, c, p, J, i, ak, al, q, j int32
	var K, am, L, b, d, an, ao, ap, aq, r, s, ar, e, as, N, at int32
	var O, t, u, v, P, au, w, x, y, av, Q, R, aw, S, ax, f int32
	var z, ay, T, U, az, aA, A, V, W, aB, X, Y, aC, aD int32
	var aE float64
	var Z, aF, aG int64
	aa = m.G0
	B = 16
	g = aa - B
	m.G0 = g
	ab = m.G0
	k = ab - B
	m.G0 = k
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac <= 0 {
		goto k
	}
l:
	m.G0 = k + 16
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	d = *(*int32)(unsafe.Add(a, _consts[157]))
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+140))
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto m
	}
	r = ap + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ar {
		S = -1
		goto f
	}
	if base.B2i32(4294967264 < uint32(s-32))&base.B2i32(4294967284 <= uint32(r-13)) == 0 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if as < 2 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(N+e<<2-4)))
	if at != -2147483391 {
		goto a
	}
	if e <= 0 {
		goto a
	}
	O = 0
	t = N
	u = O
o:
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if v == 0 {
		goto g
	}
	if base.B2i32(-32769 < b) == 0 {
		goto p
	}
	if 32767 < b {
		goto b
	}
	if v <= r<<8|b<<16|s {
		goto b
	}
g:
	P = u - 1
	if O-e != P {
		t = t + 4
		u = P
		goto o
	}
a:
	if 0 < e {
		goto q
	}
r:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = aw
c:
	z = *(*int32)(unsafe.Add(a, _consts[157]))
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ay <= 0 {
		goto s
	}
t:
	W = 2147483647
u:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aB {
		goto h
	}
	X = 1 - W
	Y = b + X
	*(*int32)(unsafe.Add(a, uint32(g+12))) = Y
	if base.B2i32(X < 0)^base.B2i32(Y < b) != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	aC = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
h:
	m.G0 = g + 16
	return
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if ad <= l1 {
		goto w
	}
	C = l1 - 1721424
	aE = Fn23346(m, base.F64_add(base.F64_mul(base.F64_convert_i32_s(C), float64(4)), float64(1464)), 1461, k+12)
	a = m.M
	l = base.I32_trunc_sat_f64_s(aE)
	D = l - 1
	ai = Fn23343(m, D, 4)
	a = m.M
	h = C - ai + D*-365
	n = l & 3
	if n != 0 {
		goto x
	}
	E = 23898304
y:
	if n != 0 {
		goto z
	}
	F = 1
A:
	if n != 0 {
		goto B
	}
	G = 60
C:
	if G <= h {
		goto D
	}
	H = 0
E:
	I = base.I32_div_s((h+H)*12+6, int32(367))
	o = 1
	aj = int32(*(*int16)(unsafe.Add(a, uint32(E+I<<(uint(o)%32)))))
	c = l
	p = I
	J = h - aj + o
	i = h + o
F:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if c != ak {
		q = i
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if l1 < al {
		q = i
		goto i
	}
	Z = base.I64_extend_i32_s(c) - 1
	aF = Fn23344(m, Z, 400)
	a = m.M
	aG = Fn23344(m, Z, 100)
	a = m.M
	q = i + base.I32_wrap_i64(aF-aG) + 2
i:
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	K = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(K)
	am = base.B2i32(0 < c)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am
	if 0 < c {
		goto G
	}
	L = j - c
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	goto l
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	af = int32(*(*int8)(unsafe.Add(a, uint32(l0)+157)))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l0)+156)))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(l0)+158)))
	c = ae
	p = ag
	J = af
	i = ah
	goto F
x:
	E = 23898336
	goto y
z:
	F = 2
	goto A
B:
	G = 59
	goto C
D:
	H = F
	goto E
G:
	L = c
	goto H
m:
	return
b:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = ax - u
	goto c
f:
	f = S
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	f = -1
	goto c
p:
	if v != -2147483391 {
		goto g
	}
	goto b
q:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	w = au + e<<2 - 4
	x = e + 1
I:
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if y == 0 {
		goto d
	}
	if base.B2i32(-32769 < b) == 0 {
		goto J
	}
	if 32767 < b {
		goto j
	}
	if r<<8|b<<16|s < y {
		goto d
	}
j:
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = av + x - 2
	goto f
d:
	Q = 1
	R = x - Q
	if uint32(Q) < uint32(R) {
		w = w - 4
		x = R
		goto I
	}
	goto r
J:
	if y != -2147483391 {
		goto d
	}
	goto j
s:
	T = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if f < T {
		goto e
	}
	U = f - T
	az = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if az <= U {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(aA+U<<2)))
	if A == 0 {
		goto e
	}
	if A == -2147483391 {
		goto K
	}
	V = A >> 16
L:
	W = V
	goto u
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto t
K:
	V = -1
	goto L
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto h
}
func Fn23635(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, d, c, e, n, o, p, q, r int32
	var f, g int64
	h = m.G0
	b = h - 112
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 1 {
		goto c
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(d)
	c = b + 24
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(c))) = b + 36
	e = b + 84
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn23955(m, c, b+8, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn23615(m, l0, c, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 0 {
		goto e
	}
b:
	m.G0 = b + 112
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25474(m, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(l)
		goto d
	}
a:
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn25474(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, S, T, U, V, W, X, Y, c, w int32
	var x, y, z, e, A, g, h, B, i, Z, aa, C, j, D, k, l int32
	var E, ab, n, o, p, f, q, ac, ad, F, G, r, s, t, u, H int32
	var v, I, ae, J, af, ag, K, d, ah, ai, aj, ak, al, am, an, ao int32
	var ap int32
	_ = S
	L = m.G0
	b = L - 32
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < N {
		goto b
	}
	O = Fn28022(m, l1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = Fn23689(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn25464(m, Q, l1, O, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < U {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+44))
	m.T0[W].(func(*base.Module, int32, int32, int32))(m, b+8, l2, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Y {
		goto b
	}
	c = b + 8
	w = 8469378
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E <= 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = E
	p = x
g:
	f = int32(uint32(o+p) >> 1)
	q = *(*int32)(unsafe.Add(a, uint32(ab+f<<2)))
	if 0 <= q {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	F = ad + q&2147483647
i:
	G = Fn28015(m, w, F)
	a = m.M
	if G < 0 {
		goto j
	}
	if G == 0 {
		t = f
		u = n
		goto d
	}
	r = o
	s = f + 1
k:
	if s < r {
		o = r
		p = s
		goto g
	}
	d = 0
c:
	if d == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+4, l4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = Fn23689(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25471(m, am, aj, ao, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H != 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af+t<<2)))
	K = ag
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = K
	d = 1
	goto c
e:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z <= 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g = z
	h = x
p:
	B = g + h
	i = int32(*(*uint16)(unsafe.Add(a, uint32(y+B&-2))))
	if i < A {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = aa + i + (0 - A)
r:
	j = int32(uint32(B) >> 1)
	D = Fn28015(m, w, C)
	a = m.M
	if D < 0 {
		goto s
	}
	if D == 0 {
		t = j
		u = e
		goto d
	}
	k = g
	l = j + 1
t:
	if l < k {
		g = k
		h = l
		goto p
	}
	d = 0
	goto c
o:
	d = 0
	goto c
q:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = Z + i
	goto r
s:
	k = j
	l = h
	goto t
f:
	d = 0
	goto c
h:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = ac + q
	goto i
j:
	r = f
	s = p
	goto k
m:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(H+t<<1))))
	I = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if I <= v {
		goto u
	}
	J = v
v:
	K = J | 1610612736
	goto n
u:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+28))
	J = ae + (v - I)
	goto v
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	goto b
}
func Fn23739(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, e, c, j, k, l, n, b, f, g, d, o, p, q, r int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23911988
	e = l0 - 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 23911964
	c = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if c != 0 {
		goto d
	}
e:
	Fn23652(m, l0+20)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto f
	}
g:
	r = m.G0
	m.G0 = r + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	return 0
f:
	f = b - 4
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto h
	}
b:
	Fn24939(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
h:
	d = g<<6 + b + -64
i:
	o = Fn26714(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b != o {
		d = d + -64
		goto i
	}
	goto b
	goto b
}
func Fn23740(m *base.Module, l0 int32) {
	a := m.M
	var h, i, e, c, j, k, l, n, b, f, g, d, o, p, q, r int32
	var s int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23911988
	e = l0 - 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 23911964
	c = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if c != 0 {
		goto d
	}
e:
	Fn23652(m, l0+20)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto f
	}
g:
	Fn24939(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = m.G0
	m.G0 = s + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	return
f:
	f = b - 4
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto h
	}
b:
	Fn24939(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
h:
	d = g<<6 + b + -64
i:
	o = Fn26714(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b != o {
		d = d + -64
		goto i
	}
	goto b
	goto b
}
func Fn23743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, c, n, o, p, q, r, s, t, u, f, v, i, w, x, y int32
	var z, A, B, j, b, d, g, C, D, E, F, G, e, h, k, H int32
	var I, J, K, L, N int32
	_, _ = J, L
	l = m.G0
	c = l - 80
	m.G0 = c
	n = Fn28015(m, l1, 8801910)
	a = m.M
	if n == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch o - 100 {
	case 0:
		goto h
	default:
	case 3:
		goto i
	case 12:
		goto j
	}
a:
	u = Fn24732(m, l1, l4)
	a = m.M
	f = u
c:
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < v {
		goto b
	}
	i = f << 6
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+w)+4)))
	if x&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+76, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = A
	j = 8
	b = c + j
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	g = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if g == 0 {
		goto k
	}
	if d < -1 {
		goto e
	}
	if 0&base.B2i32(d == -1) != 0 {
		goto e
	}
	if d == -1 {
		goto l
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<1))))
	if D != 0 {
		goto e
	}
	e = d
	h = 8
f:
	if e <= 1023 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = h | -32
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 1
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = Fn26722(m, I+i, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	L = Fn26714(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
b:
	m.G0 = c + 80
	return
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if r != 101 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if s != 114 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if t != 0 {
		goto a
	}
	f = 9
	goto c
i:
	q = Fn28015(m, l1+1, 8615684)
	a = m.M
	if q != 0 {
		goto a
	}
	f = 10
	goto c
h:
	p = Fn28015(m, l1+1, 8700705)
	a = m.M
	if p != 0 {
		goto a
	}
	f = 8
	goto c
d:
	return
k:
	C = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(C)
	goto g
l:
	if d != -1 {
		e = d
		h = 8
		goto f
	}
	F = Fn26959(m, g)
	a = m.M
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	e = F
	h = G
	goto f
e:
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(E)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto g
m:
	k = h&31 | e<<5
	goto n
}
func Fn23849(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, n, b, o, p, c, e, q, i, r, s, t, f, u, j, v int32
	var w, x, k, y, d, g, z, l, A, B, C, D, E, F int32
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch p {
	case 0, 3:
		goto h
	case 1, 4:
		goto i
	case 2:
		i = h
		goto f
	case 5, 6:
		goto j
	case 7, 8:
		goto k
	default:
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	f = l0 + 264
	Fn23887(m, o, 1, i, r, s, t, 0, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	j = l0 + 8
	v = Fn23562(m, f, j, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch y {
	case 0, 3:
		goto m
	case 1, 4:
		goto n
	case 2:
		l = k
		goto g
	case 5, 6:
		goto o
	case 7, 8:
		goto p
	default:
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto l
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e+c))))
	i = q
	goto f
k:
	if 4 <= uint32(c) {
		goto a
	}
	e = 23914464
	goto d
j:
	if 4 <= uint32(c) {
		goto a
	}
	e = 23914460
	goto d
i:
	if 4 <= uint32(c) {
		goto a
	}
	e = 23914456
	goto d
h:
	if 4 <= uint32(c) {
		goto a
	}
	e = 23914452
	goto d
b:
	return 0
q:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	Fn23887(m, x, k, l, A, B, C, 0, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = Fn23562(m, f, j, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.G0 = b + 16
	return E + v
g:
	goto q
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
	l = z
	goto g
p:
	if 4 <= uint32(d) {
		goto c
	}
	g = 23914464
	goto e
o:
	if 4 <= uint32(d) {
		goto c
	}
	g = 23914460
	goto e
n:
	if 4 <= uint32(d) {
		goto c
	}
	g = 23914456
	goto e
m:
	if 4 <= uint32(d) {
		goto c
	}
	g = 23914452
	goto e
}
func Fn23919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, j, k, l, f, d, n, g, o, p, q, r, e, s, h int32
	var t, u, v, w, b int32
	if l0 == l1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch i - 1 {
	case 0, 1:
		goto e
	default:
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	switch f - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
c:
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto d
	}
b:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	goto c
g:
	e = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s == e {
		b = e
		goto a
	}
	h = Fn25472(m, 84)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if h == 0 {
		b = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = Fn24109(m, h, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = v
	goto a
f:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == d {
		b = d
		goto a
	}
	g = Fn25472(m, 2436)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if g == 0 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = Fn23097(m, g, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = q
	goto a
}
func Fn24023(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, c, l, f, g, d, e, h, i, n, o, p, j, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b < k {
		goto a
	}
	if b <= 0 {
		goto a
	}
	c = Fn25472(m, b<<3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b < g {
		goto d
	}
	d = g
e:
	e = b << 1
	if d < e {
		goto f
	}
	h = e
g:
	i = h << 2
	if i != 0 {
		goto h
	}
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if n != 0 {
		goto j
	}
c:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(q+j<<2))) = l1
	return
b:
	return
d:
	d = b
	goto e
f:
	h = d
	goto g
h:
	base.MemoryCopy(m, c, f, i)
	goto i
j:
	Fn25474(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn24024(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, c, l, f, g, d, e, h, i, n, o, p, j, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < k {
		goto a
	}
	if b <= 0 {
		goto a
	}
	c = Fn25472(m, b<<3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < g {
		goto d
	}
	d = g
e:
	e = b << 1
	if d < e {
		goto f
	}
	h = e
g:
	i = h << 2
	if i != 0 {
		goto h
	}
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if n != 0 {
		goto j
	}
c:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(q+j<<2))) = l1
	return
b:
	return
d:
	d = b
	goto e
f:
	h = d
	goto g
h:
	base.MemoryCopy(m, c, f, i)
	goto i
j:
	Fn25474(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn24053(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, c, l, f, g, d, e, h, i, n, o, p, j, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b < k {
		goto a
	}
	if b <= 0 {
		goto a
	}
	c = Fn25472(m, b<<3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b < g {
		goto d
	}
	d = g
e:
	e = b << 1
	if d < e {
		goto f
	}
	h = e
g:
	i = h << 2
	if i != 0 {
		goto h
	}
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if n != 0 {
		goto j
	}
c:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(q+j<<2))) = l1
	return
b:
	return
d:
	d = b
	goto e
f:
	h = d
	goto g
h:
	base.MemoryCopy(m, c, f, i)
	goto i
j:
	Fn25474(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn24152(m *base.Module) int32 {
	a := m.M
	var g, c, h, i, j, k, b, l, d, n, o, p, f, q, r, s int32
	var t, u, v, w, x, y int32
	var e int64
	_, _ = o, v
	g = m.G0
	c = g - 160
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[158]))
	if h == 2 {
		goto b
	}
	i = Fn26563(m, 25706556)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[159])) = uint8(k)
	b = c + 8
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309032
	d = -156
c:
	n = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[160]))))
	o = Fn26600(m, b, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = d + 2
	if f != 0 {
		d = f
		goto c
	}
	q = Fn26612(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn26648(m, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = s
	Fn24990(m, 13, 16493)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26607(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn26564(m, 25706556)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, _consts[161]))
	m.G0 = c + 160
	return y
a:
	return 0
}
func Fn24164(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, j, d, e, k, c, f, g, h, l, n, i, o int32
	b = Fn25472(m, 52)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return
	}
	if b != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
		*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
		c = l1 + 12
		if c == d {
			f = 12
			g = b + f
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			h = e * f
			if h == 0 {
			} else {
				base.MemoryCopy(m, g, c, h)
			}
		} else {
			l = 0
			*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(l)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 3
			*(*int32)(unsafe.Add(a, uint32(l1))) = c
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		n = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
		return
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o <= i {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	} else {
	}
	return
}
func Fn24193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, i, j, e, k, l, n, o, p, q, r, s, f, t, g int32
	var d, u, v, w, x, y, z, c, A int32
	var B, C int64
	b = 0
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < b {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 4
	k = *(*int32)(unsafe.Add(a, uint32(j-e)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n-e)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if l != p {
		c = b
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q != r {
		c = b
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if base.B2i32(s == f) == base.B2i32(t != f) {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto c
	}
	if g != 0 {
		c = b
		goto a
	}
d:
	B = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if B != C {
		c = b
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = base.B2i32(y == z)
a:
	A = m.G0
	m.G0 = A + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	if w != 0 {
		goto d
	}
	c = b
	goto a
e:
	return 0
}
func Fn24197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, c, d, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_, _, _ = k, r, x
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		goto b
	}
	Fn24185(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if c&1 != 0 {
		goto d
	}
	d = c & 30
e:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(d)
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+52))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(i)
	k = Fn26695(m, l1, b+10, 0, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+52))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(p)
	r = Fn26695(m, l1, b+12, 0, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+52))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(v)
	x = Fn26695(m, l1, b+14, 0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
d:
	d = 2
	goto e
a:
	return
}
func Fn24257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, c, d, n, o, p, e, f, q, g, r, s, t, u, h, b int32
	var v, w, x, i, y, z, A, B, C, D, j, k int32
	_, _ = n, C
	l = m.G0
	c = l + -64
	m.G0 = c
	d = l0 + 12
	n = Fn26720(m, d, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if e < 0 {
		goto c
	}
	f = e >> 5
d:
	Fn26757(m, d, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 192
	if l4&g != g {
		goto e
	}
	switch l4&15 - 10 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	case 3:
		h = -1
		goto h
	}
e:
	h = l4
h:
	b = h
b:
	if b&207 == 201 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn26707(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26725(m, i, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn26633(m, x, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26714(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if j&1 != 0 {
		goto k
	}
	k = j & 30
l:
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(k)
	m.G0 = c - -64
	return
a:
	return
c:
	f = p
	goto d
g:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	b = u
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(l4)>>11)&2097148)))
	b = s
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn24256(m, l0, l3, v+int32(uint32(b)>>12)&1048574+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto j
k:
	k = 2
	goto l
}
func Fn24272(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var v, w float64
	var x, h, i, j, k, l, b, n, c, d, y, z, A, B, e, C int32
	var D, E, F, G, H int32
	var o, f, g, p, q, r, s, t, u, I int64
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = l1
	if 0 < l1 {
		goto a
	}
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(H)
b:
	return
a:
	v = Fn27910(m, base.F64_convert_i64_u(l1))
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = Fn27910(m, base.F64_convert_i32_s(x))
	a = m.M
	h = base.I32_trunc_sat_f64_s(base.F64_div(v, w))
	i = h + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = i & 65535
	if j == 0 {
		goto c
	}
	o = base.I64_extend_i32_u(j)
	if k&1 != 0 {
		goto d
	}
	f = 1
e:
	l = int32(uint32(k) >> 1)
	if l != 0 {
		goto f
	}
	t = f
g:
	u = t
h:
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	if I < u {
		goto i
	}
	c = i
j:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(c)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	m.T0[F].(func(*base.Module, int32, int32, int32, int32))(m, e, C, D, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto m
	}
	return
c:
	u = 0
	goto h
d:
	f = o
	goto e
f:
	b = l
	g = o
	p = f
n:
	q = g * g
	if b&1 != 0 {
		goto o
	}
	r = 1
p:
	s = r * p
	n = int32(uint32(b)>>1) & 32767
	if n != 0 {
		b = n
		g = q
		p = s
		goto n
	}
	t = s
	goto g
o:
	r = q
	goto p
i:
	c = h
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.T0[A].(func(*base.Module, int32, int32, int32, int32))(m, d, y, base.I32_extend16_s(c), l2)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto l
	}
m:
	return
}
func Fn24340(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var b, f, g, c float64
	var d, e, h, i, j int32
	var k, l, n, o int64
	switch l1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	default:
	case 6:
		goto g
	case 7:
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return c
i:
	o = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	g = Fn27915(m, float64(10), base.F64_convert_i32_s(e))
	a = m.M
	c = base.F64_convert_i64_s(base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(g, base.F64_convert_i64_s(o)))))
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	return base.F64_convert_i32_s(j)
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	return base.F64_convert_i32_s(i)
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	return base.F64_convert_i32_s(h)
e:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	return base.F64_convert_i64_s(n)
d:
	l = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	return base.F64_convert_i64_s(l)
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e != 0 {
		goto i
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	return base.F64_convert_i64_s(k)
b:
	b = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d == 0 {
		c = b
		goto a
	}
	f = Fn27915(m, float64(10), base.F64_convert_i32_s(d))
	a = m.M
	return base.F64_mul(f, b)
}
func Fn24430(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, i, j, c, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _, _, _, _ = o, q, s, u, w, y, A
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23934572
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn27039(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	if c != 0 {
		goto f
	}
b:
	o = Fn26607(m, l0+456)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26607(m, l0+304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn26714(m, l0+236)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26607(m, l0+84)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn27067(m, l0+60)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn27098(m, l0+40)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn27089(m, l0+20)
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
a:
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.T0[i].(func(*base.Module, int32))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24515(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, d, o, p, q, e, r int32
	var s, t, u, v, w int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23935464
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if e != 0 {
		goto i
	}
j:
	u = Fn24761(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = m.G0
	m.G0 = w + 32
	return u
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.T0[i].(func(*base.Module, int32))(m, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto d
	}
a:
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto f
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.T0[p].(func(*base.Module, int32))(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto h
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.T0[s].(func(*base.Module, int32))(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	goto j
}
func Fn24560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, h, c, d, i, j, e, f, k, l, n, o, p, q, r, s int32
	var t, u, b, v int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	c = 0
	if base.B2i32(l1 <= l4)&base.B2i32(c < l1) == c {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = j - e
	if l1 <= f {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l5))) = r - s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = t + u
a:
	v = m.G0
	m.G0 = v + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = d
	b = d
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	b = l3
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = k + l
	goto a
f:
	return 0
}
func Fn24579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, d, l, n, e, f, g, o, p, b, q, r, h, c int32
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < i {
		c = -1
		goto b
	}
	switch l1 {
	case 0:
		b = 2048
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		c = 16
		goto b
	case 7:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return -1
b:
	return c
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if r&b != 0 {
		goto i
	}
	h = 16
j:
	c = h
	goto b
e:
	b = 1024
	goto a
h:
	b = 2
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	return p >> 12
f:
	b = 1
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e = n & 768
	if e == 512 {
		goto k
	}
	f = 25
l:
	if e != 0 {
		goto m
	}
	g = 16
n:
	return g
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if k&12 != 0 {
		goto o
	}
	d = 21
p:
	return d
o:
	d = 20
	goto p
k:
	f = 24
	goto l
m:
	g = f
	goto n
i:
	h = 17
	goto j
}
func Fn24624(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, c, n, o, p, d, q, r, s, f, e int32
	var t, u, v, w, x, y, z int32
	var g int64
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23937328
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if d != 0 {
		goto h
	}
i:
	f = l0 + 120
	e = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if e != 0 {
		goto j
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = g
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g
	x = Fn24761(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = m.G0
	m.G0 = z + 32
	return x
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	return 0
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
func Fn24736(m *base.Module, l0 int32) {
	a := m.M
	var c, d, x, g, l, y, n, h, z, A, i, j, B, k, o, b int32
	var p, q, r, e, s, C, f, t, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if g < 0 {
		goto c
	}
	l = g >> 5
d:
	if uint32(l) <= uint32(c) {
		f = 65535
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g&2 != 0 {
		goto e
	}
	n = y
f:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+n))))
	if h&64512 != 55296 {
		f = h
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z <= c+1 {
		f = h
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if i < 0 {
		goto g
	}
	j = i >> 5
h:
	if uint32(j) <= uint32(c) {
		e = 65535
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&2 != 0 {
		goto i
	}
	k = B
j:
	o = k + c<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if b&63488 != 55296 {
		e = b
		goto a
	}
	if b&1024 == 0 {
		goto k
	}
	if c <= 0 {
		e = b
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(o-2))))
	if r&64512 != 55296 {
		e = b
		goto a
	}
	e = b + r<<10 - 56613888
a:
	s = e
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = s
	v = C
m:
	if uint32(u) < 65536 {
		goto n
	}
	w = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w + v
	return
b:
	if f&63488 == 55296 {
		goto p
	}
	t = f
q:
	u = t
	v = c
	goto m
c:
	l = x
	goto d
e:
	n = d + 6
	goto f
g:
	j = A
	goto h
i:
	k = d + 6
	goto j
k:
	p = c + 1
	if p == j {
		e = b
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(k+p<<1))))
	if q&64512 != 56320 {
		e = b
		goto a
	}
	s = b<<10 + q - 56613888
	goto l
p:
	t = -1
	goto q
n:
	w = 1
	goto o
}
func Fn24779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, o, c, p, f, q, r, g, s, t, u, h, v, w, x, i int32
	var j, y, k, l, d, e, n, z, A, B, C int32
	_, _ = t, A
	b = Fn26872(m, 0, 9182195, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn26859(m, b, 8547178, 0, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = Fn24780(m, c, l0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	h = c
e:
	Fn26834(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l1 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	x = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(w)>>28))+uint32(_consts[162]))))
	i = x
g:
	if i == 7 {
		goto h
	}
i:
	return b
b:
	g = Fn26859(m, b, 8545338, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn26846(m, g, f, l1, l2)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		h = g
		goto e
	}
a:
	return 0
f:
	i = -1
	goto g
h:
	j = -1
	if l2 == 0 {
		d = j
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < y {
		d = j
		goto c
	}
	if l1 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if k&-268435456 != 1879048192 {
		goto k
	}
	l = 4
	d = k << (uint(l) % 32) >> (uint(l) % 32)
c:
	e = d
d:
	n = Fn26859(m, b, 8545338, 0, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn26846(m, n, e, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn26834(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = -1
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	e = -1
	goto d
}
func Fn24911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, d, n, e, o, p int32
	f = m.G0
	b = f - 16
	m.G0 = b
	Fn26696(m, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(h) < 32 {
		goto a
	}
	Fn26561(m, 25707564)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = Fn24901(m, l0, l1, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, _consts[163]))
	Fn27846(m, l)
	a = m.M
	if c == 0 {
		goto a
	}
	if 0 < k {
		goto a
	}
	if base.I32_popcnt(l2) != 1 {
		goto a
	}
	d = base.I32_ctz(l2)
	if 6 < uint32(d) {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[164]))))
	e = *(*int32)(unsafe.Add(a, uint32(c+n<<2)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	Fn26706(m, l3, 1, b+8, -1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
a:
	m.G0 = b + 16
	return l3
b:
	return 0
}
func Fn24912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, d, n, e, o, p int32
	f = m.G0
	b = f - 16
	m.G0 = b
	Fn26696(m, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(h) < 32 {
		goto a
	}
	Fn26561(m, 25707564)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = Fn24900(m, l0, l1, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, _consts[163]))
	Fn27846(m, l)
	a = m.M
	if c == 0 {
		goto a
	}
	if 0 < k {
		goto a
	}
	if base.I32_popcnt(l2) != 1 {
		goto a
	}
	d = base.I32_ctz(l2)
	if 6 < uint32(d) {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[164]))))
	e = *(*int32)(unsafe.Add(a, uint32(c+n<<2)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	Fn26706(m, l3, 1, b+8, -1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
a:
	m.G0 = b + 16
	return l3
b:
	return 0
}
func Fn24919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, g, h, i, d, b, f, c, j, k, l, n, o, p int32
	e = 0
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < g {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if h != 0 {
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	d = l0
	b = e
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto d
	}
	if 5 < uint32(b) {
		goto a
	}
e:
	d = d + 4
	b = b + 1
	goto c
a:
	return
d:
	c = Fn25472(m, 12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	Fn24884(m, l3, f, c, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	Fn25474(m, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if 0 < o {
		goto a
	}
	if uint32(b) < 6 {
		goto e
	}
	goto a
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Fn25474(m, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return
}
func Fn24974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, k, l, n, o, p, q, r, s, t, u, b, v, w int32
	var x, c, f, d, g, h int32
	var y, z float64
	if l0 == l1 {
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
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if p != q {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if r != s {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if t != u {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if b != v {
		goto a
	}
	if b <= 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c = x
	f = b
	d = w
d:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(y, z) != 0 {
		goto a
	}
	g = 8
	h = f - 1
	if h != 0 {
		c = c + g
		f = h
		d = d + g
		goto d
	}
	return 1
b:
	return 1
a:
	return 0
c:
	return 1
}
func Fn24977(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, k, h, a, e, i, f int32
	var j, g, d float64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if c <= 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	a = c
	e = k + c<<3 - 8
c:
	j = *(*float64)(unsafe.Add(b, uint32(e)))
	if h == 2 {
		goto d
	}
	g = base.F64_sub(j, base.F64_convert_i32_s(l2))
e:
	if h != 0 {
		goto f
	}
	d = base.F64_sub(g, base.F64_convert_i32_s(l3))
g:
	if base.F64_lt(d, l1) != 0 {
		f = a
		goto a
	}
	if base.B2i32(l4 == 0)&base.F64_eq(l1, d) != 0 {
		f = a
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(l5))) = d
	i = 1
	if uint32(i) < uint32(a) {
		a = a - i
		e = e - 8
		goto c
	}
	f = 0
a:
	return base.B2i32(f != c)
b:
	return 0
d:
	g = j
	goto e
f:
	d = g
	goto g
}
func Fn25125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, k, u, v, w, x, y, e, z, A, B, C, D, E, F int32
	var G, H, f, g, h, l, n, c, o, I, i, j, p, q, J, K int32
	var L, N, O, P, Q, R, d int32
	var r, s int64
	b = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 4
	u = *(*int32)(unsafe.Add(a, uint32(t-k)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w-k)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if v != y {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e != z {
		c = b
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+360))
	if A != B {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if C != D {
		c = b
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+372)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+372)))
	if E != F {
		c = b
		goto a
	}
	if e <= 0 {
		c = 1
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = H
	g = G
	h = e - 1
d:
	r = *(*int64)(unsafe.Add(a, uint32(f)))
	s = *(*int64)(unsafe.Add(a, uint32(g)))
	l = base.B2i32(r == s)
	if r != s {
		c = l
		goto a
	}
	n = 8
	if h != 0 {
		f = f + n
		g = g + n
		h = h - 1
		goto d
	}
	c = l
a:
	if c == 0 {
		d = b
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+472)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+472)))
	if o != I {
		d = b
		goto b
	}
	if o == 0 {
		goto e
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+380))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+388))
	return base.B2i32(J-K == L-N)
b:
	return d
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+388))
	if j-O != q-P {
		d = b
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+380))
	d = base.B2i32(Q-i == R-p)
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+376))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+392))
	if base.B2i32(i == j) == base.B2i32(p != q) {
		d = b
		goto b
	}
	if j != i {
		goto f
	}
	goto c
	goto c
}
func Fn25188(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, l, n, o, f, c, g, h, p, d, q, r, s, t, e int32
	var i, u, v, j, w, x, y, z int32
	_ = x
	b = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < b {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1108)))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if o == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1112))
	if f <= 0 {
		goto a
	}
	c = b
	g = f
	h = b
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	d = *(*int32)(unsafe.Add(a, uint32(p+c)))
	if d != 0 {
		goto f
	}
	e = g
g:
	i = h + 1
	if i < e {
		c = c + 4
		g = e
		h = i
		goto e
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	Fn25474(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	if j != 0 {
		goto h
	}
c:
	x = Fn25181(m, l0+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = m.G0
	m.G0 = z + 32
	return l0
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+1112))
		e = t
		goto g
	}
b:
	return 0
h:
	Fn26438(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn25202(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, w, x, y, l, n, f, d, z, g, h, A, i, o, b, p int32
	var q, r, c, e, B, j, C, D, E, F, G, H, s, t, I, u int32
	var v, J int32
	_ = D
	k = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < k {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if l < 0 {
		goto d
	}
	n = l >> 5
e:
	if 0 < n {
		goto f
	}
g:
	J = m.G0
	m.G0 = J + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = y
	goto e
f:
	f = l0 + 8
	d = k
h:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if g < 0 {
		goto i
	}
	h = g >> 5
j:
	if uint32(h) <= uint32(d) {
		c = 65535
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if g&2 != 0 {
		goto k
	}
	i = A
l:
	o = i + d<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if b&63488 != 55296 {
		c = b
		goto a
	}
	if b&1024 == 0 {
		goto m
	}
	if d <= 0 {
		c = b
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(o-2))))
	if r&64512 != 55296 {
		c = b
		goto a
	}
	c = b + r<<10 - 56613888
a:
	e = c
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = Fn25191(m, B, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if j == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	m.T0[G].(func(*base.Module, int32, int32))(m, j, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
p:
	if uint32(e) < 65536 {
		goto q
	}
	s = 2
r:
	t = s + d
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if u < 0 {
		goto s
	}
	v = u >> 5
t:
	if t < v {
		d = t
		goto h
	}
	goto g
i:
	h = z
	goto j
k:
	i = l0 + 14
	goto l
m:
	p = d + 1
	if p == h {
		c = b
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i+p<<1))))
	if q&64512 != 56320 {
		c = b
		goto a
	}
	e = b<<10 + q - 56613888
	goto n
b:
	return
o:
	D = Fn26600(m, l1, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto p
q:
	s = 1
	goto r
s:
	v = I
	goto t
}
func Fn25203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, w, x, y, l, n, f, d, z, g, h, A, i, o, b, p int32
	var q, r, c, e, B, j, C, D, E, F, G, H, s, t, I, u int32
	var v, J int32
	_ = D
	k = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < k {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if l < 0 {
		goto d
	}
	n = l >> 5
e:
	if 0 < n {
		goto f
	}
g:
	J = m.G0
	m.G0 = J + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = y
	goto e
f:
	f = l0 + 4
	d = k
h:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if g < 0 {
		goto i
	}
	h = g >> 5
j:
	if uint32(h) <= uint32(d) {
		c = 65535
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if g&2 != 0 {
		goto k
	}
	i = A
l:
	o = i + d<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if b&63488 != 55296 {
		c = b
		goto a
	}
	if b&1024 == 0 {
		goto m
	}
	if d <= 0 {
		c = b
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(o-2))))
	if r&64512 != 55296 {
		c = b
		goto a
	}
	c = b + r<<10 - 56613888
a:
	e = c
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	j = Fn25191(m, B, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if j == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	m.T0[G].(func(*base.Module, int32, int32))(m, j, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
p:
	if uint32(e) < 65536 {
		goto q
	}
	s = 2
r:
	t = s + d
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if u < 0 {
		goto s
	}
	v = u >> 5
t:
	if t < v {
		d = t
		goto h
	}
	goto g
i:
	h = z
	goto j
k:
	i = l0 + 10
	goto l
m:
	p = d + 1
	if p == h {
		c = b
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i+p<<1))))
	if q&64512 != 56320 {
		c = b
		goto a
	}
	e = b<<10 + q - 56613888
	goto n
b:
	return
o:
	D = Fn26600(m, l1, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto p
q:
	s = 1
	goto r
s:
	v = I
	goto t
}
func Fn25204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, A, o, p, f, d, B, g, h, C, i, q, b, r, s int32
	var t, c, j, k, l, D, n, E, F, G, e, H, I, J, K, u int32
	var v, L, w, x, N int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if o < 0 {
		goto d
	}
	p = o >> 5
e:
	if 0 < p {
		goto f
	}
g:
	N = m.G0
	m.G0 = N + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = A
	goto e
f:
	f = l0 + 8
	d = 0
h:
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if g < 0 {
		goto i
	}
	h = g >> 5
j:
	if uint32(h) <= uint32(d) {
		c = 65535
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if g&2 != 0 {
		goto k
	}
	i = C
l:
	q = i + d<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if b&63488 != 55296 {
		c = b
		goto a
	}
	if b&1024 == 0 {
		goto m
	}
	if d <= 0 {
		c = b
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(q-2))))
	if t&64512 != 55296 {
		c = b
		goto a
	}
	c = b + t<<10 - 56613888
a:
	j = c
n:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	l = 0
	D = int32(*(*uint16)(unsafe.Add(a, uint32(k)+1110)))
	n = j - D
	if n < l {
		e = l
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+1112))
	if E <= n {
		e = l
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+1104))
	G = *(*int32)(unsafe.Add(a, uint32(F+n<<2)))
	e = G
b:
	if e != 0 {
		goto o
	}
p:
	if uint32(j) < 65536 {
		goto q
	}
	u = 2
r:
	v = u + d
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if w < 0 {
		goto s
	}
	x = w >> 5
t:
	if v < x {
		d = v
		goto h
	}
	goto g
i:
	h = B
	goto j
k:
	i = l0 + 14
	goto l
m:
	r = d + 1
	if r == h {
		c = b
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(i+r<<1))))
	if s&64512 != 56320 {
		c = b
		goto a
	}
	j = b<<10 + s - 56613888
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+24))
	m.T0[J].(func(*base.Module, int32, int32))(m, e, H)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto p
	}
	return
q:
	u = 1
	goto r
s:
	x = L
	goto t
}
func Fn25220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, w, x, y, l, n, f, d, z, g, h, A, i, o, b, p int32
	var q, r, c, e, B, j, C, D, E, F, G, H, s, t, I, u int32
	var v, J int32
	_ = D
	k = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < k {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if l < 0 {
		goto d
	}
	n = l >> 5
e:
	if 0 < n {
		goto f
	}
g:
	J = m.G0
	m.G0 = J + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = y
	goto e
f:
	f = l0 + 12
	d = k
h:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if g < 0 {
		goto i
	}
	h = g >> 5
j:
	if uint32(h) <= uint32(d) {
		c = 65535
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if g&2 != 0 {
		goto k
	}
	i = A
l:
	o = i + d<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if b&63488 != 55296 {
		c = b
		goto a
	}
	if b&1024 == 0 {
		goto m
	}
	if d <= 0 {
		c = b
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(o-2))))
	if r&64512 != 55296 {
		c = b
		goto a
	}
	c = b + r<<10 - 56613888
a:
	e = c
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	j = Fn25190(m, B, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if j == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.T0[G].(func(*base.Module, int32, int32))(m, j, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
p:
	if uint32(e) < 65536 {
		goto q
	}
	s = 2
r:
	t = s + d
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if u < 0 {
		goto s
	}
	v = u >> 5
t:
	if t < v {
		d = t
		goto h
	}
	goto g
i:
	h = z
	goto j
k:
	i = l0 + 18
	goto l
m:
	p = d + 1
	if p == h {
		c = b
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i+p<<1))))
	if q&64512 != 56320 {
		c = b
		goto a
	}
	e = b<<10 + q - 56613888
	goto n
b:
	return
o:
	D = Fn26600(m, l1, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto p
q:
	s = 1
	goto r
s:
	v = I
	goto t
}
func Fn25221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, w, x, y, l, n, f, d, z, g, h, A, i, o, b, p int32
	var q, r, c, e, B, j, C, D, E, F, G, H, s, t, I, u int32
	var v, J int32
	_ = D
	k = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < k {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if l < 0 {
		goto d
	}
	n = l >> 5
e:
	if 0 < n {
		goto f
	}
g:
	J = m.G0
	m.G0 = J + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = y
	goto e
f:
	f = l0 + 8
	d = k
h:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if g < 0 {
		goto i
	}
	h = g >> 5
j:
	if uint32(h) <= uint32(d) {
		c = 65535
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if g&2 != 0 {
		goto k
	}
	i = A
l:
	o = i + d<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if b&63488 != 55296 {
		c = b
		goto a
	}
	if b&1024 == 0 {
		goto m
	}
	if d <= 0 {
		c = b
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(o-2))))
	if r&64512 != 55296 {
		c = b
		goto a
	}
	c = b + r<<10 - 56613888
a:
	e = c
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = Fn25190(m, B, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if j == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.T0[G].(func(*base.Module, int32, int32))(m, j, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
p:
	if uint32(e) < 65536 {
		goto q
	}
	s = 2
r:
	t = s + d
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if u < 0 {
		goto s
	}
	v = u >> 5
t:
	if t < v {
		d = t
		goto h
	}
	goto g
i:
	h = z
	goto j
k:
	i = l0 + 14
	goto l
m:
	p = d + 1
	if p == h {
		c = b
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i+p<<1))))
	if q&64512 != 56320 {
		c = b
		goto a
	}
	e = b<<10 + q - 56613888
	goto n
b:
	return
o:
	D = Fn26600(m, l1, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto p
q:
	s = 1
	goto r
s:
	v = I
	goto t
}
func Fn25226(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, A, o, p, f, d, B, g, h, C, i, q, b, r, s int32
	var t, c, j, k, l, D, n, E, F, G, e, H, I, J, K, u int32
	var v, L, w, x, N int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if o < 0 {
		goto d
	}
	p = o >> 5
e:
	if 0 < p {
		goto f
	}
g:
	N = m.G0
	m.G0 = N + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = A
	goto e
f:
	f = l0 + 12
	d = 0
h:
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if g < 0 {
		goto i
	}
	h = g >> 5
j:
	if uint32(h) <= uint32(d) {
		c = 65535
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if g&2 != 0 {
		goto k
	}
	i = C
l:
	q = i + d<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if b&63488 != 55296 {
		c = b
		goto a
	}
	if b&1024 == 0 {
		goto m
	}
	if d <= 0 {
		c = b
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(q-2))))
	if t&64512 != 55296 {
		c = b
		goto a
	}
	c = b + t<<10 - 56613888
a:
	j = c
n:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = 0
	D = int32(*(*uint16)(unsafe.Add(a, uint32(k)+1110)))
	n = j - D
	if n < l {
		e = l
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+1112))
	if E <= n {
		e = l
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+1104))
	G = *(*int32)(unsafe.Add(a, uint32(F+n<<2)))
	e = G
b:
	if e != 0 {
		goto o
	}
p:
	if uint32(j) < 65536 {
		goto q
	}
	u = 2
r:
	v = u + d
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if w < 0 {
		goto s
	}
	x = w >> 5
t:
	if v < x {
		d = v
		goto h
	}
	goto g
i:
	h = B
	goto j
k:
	i = l0 + 18
	goto l
m:
	r = d + 1
	if r == h {
		c = b
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(i+r<<1))))
	if s&64512 != 56320 {
		c = b
		goto a
	}
	j = b<<10 + s - 56613888
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+24))
	m.T0[J].(func(*base.Module, int32, int32))(m, e, H)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto p
	}
	return
q:
	u = 1
	goto r
s:
	x = L
	goto t
}
func Fn25266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, Q, c, q, b, d, e, R, r, s, S, t, f, u, v, k int32
	var w, x, y, z, l, A, B, C, T, D, n, E, g, h, U, F int32
	var G, V, H, i, I, J, o, K, L, N, O, p, P, W int32
	j = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l3
	q = l3 - 15
	if j < q {
		b = q
	} else {
		b = j
	}
	d = l3 - b
	e = l0 + 72
	R = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if r&2 != 0 {
		s = l2 + 6
	} else {
		s = R
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = base.I32_extend16_s(r)
	if t < 0 {
		f = S
	} else {
		f = t >> 5
	}
	if b < f {
		u = b
	} else {
		u = f
	}
	v = 0
	if v <= b {
		k = u
	} else {
		k = v
	}
	w = s + k<<1
	if e == w {
	} else {
		x = f - k
		if d < x {
			y = d
		} else {
			y = x
		}
		z = 0
		if z <= d {
			l = y
		} else {
			l = z
		}
		if l <= 0 {
		} else {
			A = l << 1
			if A == 0 {
			} else {
				base.MemoryCopy(m, e, w, A)
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	B = 0
	*(*uint16)(unsafe.Add(a, uint32(e+d<<1))) = uint16(B)
	C = l3 + 15
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if D < B {
		n = T
	} else {
		n = D >> 5
	}
	if C < n {
		E = C
	} else {
		E = n
	}
	g = E - l3
	h = l0 + 104
	U = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if F&2 != 0 {
		G = l2 + 6
	} else {
		G = U
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = base.I32_extend16_s(F)
	if H < 0 {
		i = V
	} else {
		i = H >> 5
	}
	if l3 < i {
		I = l3
	} else {
		I = i
	}
	J = 0
	if J <= l3 {
		o = I
	} else {
		o = J
	}
	K = G + o<<1
	if h == K {
	} else {
		L = i - o
		if g < L {
			N = g
		} else {
			N = L
		}
		O = 0
		if O <= g {
			p = N
		} else {
			p = O
		}
		if p <= 0 {
		} else {
			P = p << 1
			if P == 0 {
			} else {
				base.MemoryCopy(m, h, K, P)
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(h+g<<1))) = uint16(W)
	m.G0 = c + 16
	return l3
}
func Fn25288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, c, h, i, d, e, j, k, l, n, o, p, q, r int32
	_, _ = o, q
	f = m.G0
	b = f - 144
	m.G0 = b
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24309316
	c = Fn26707(m, b+16, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if d < 0 {
		goto b
	}
	e = d >> 5
c:
	if e == 0 {
		goto d
	}
e:
	Fn25164(m, l1, l2, l3, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn25286(m, l0, b+80, c, l2, l3, l4, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26714(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26714(m, b+80)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 144
		return
	}
a:
	return
b:
	e = i
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23946836
	Fn26706(m, c, 1, b+12, 3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	goto e
}
func Fn25443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, p, q, r, s, g, h, d, t, i, c, j, k, u, e, l int32
	var v, n, o, f int32
	b = Fn25472(m, 32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		return 0
	}
	if b != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		g = *(*int32)(unsafe.Add(a, uint32(s+l1<<3)))
		h = g >> 31
		d = r + (g ^ h - h) + l2 + 1
		if l4 != 0 {
			t = *(*int32)(unsafe.Add(a, uint32(l4)+4))
			i = t
		} else {
			i = 0
		}
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
		*(*int32)(unsafe.Add(a, uint32(b))) = 23950864
		j = l3*37 + i + 298634171
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
		if d == c {
			f = c
		} else {
			if l3 <= 0 {
				f = c
			} else {
				k = 32
				u = base.I32_div_s(l3-k, k)
				e = d
				l = c
				for {
					v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
					n = v + l*37
					o = e + u + 1
					if uint32(o) < uint32(d+l3) {
						e = o
						l = n
						continue
					}
					break
					break
				}
				f = n
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + j*37
	} else {
	}
	return b
}
func Fn25470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, l, D, c, E, F, b, e, d, r, G, s, f, H, n, I int32
	var J, K, L, N, o, g, O, t, u, v, w, x, h, i, y, j int32
	var P, z, k, Q, A, p, B, R, C, S, T int32
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	l = base.I32_extend16_s(q)
	if q&17 != 0 {
		c = 0
		goto a
	}
	if l&2 != 0 {
		c = l1 + 6
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = D
a:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < E {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l < 0 {
		goto f
	}
	b = l >> 5
g:
	e = c
	d = b
h:
	if d < 0 {
		goto i
	}
	if d == 0 {
		goto j
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	s = d - 1
	f = G
k:
	if uint32(f) <= 127 {
		goto l
	}
m:
	n = 0
c:
	if n == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	J = Fn25463(m, l0, b+I+1, 0, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto o
	}
	if J == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = L + N
	if b <= 0 {
		goto d
	}
	if b&1 != 0 {
		goto p
	}
	v = c
	w = o
	x = b
q:
	if b == 1 {
		goto d
	}
	h = v
	i = w
	y = x + 2
r:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(j) <= 127 {
		goto s
	}
t:
	z = 0
u:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(z)
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if uint32(k) <= 127 {
		goto v
	}
e:
	A = 0
w:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(A)
	p = 2
	B = y - p
	if p < B {
		h = h + 4
		i = i + p
		y = B
		goto r
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = R + b
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = C
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(S+C))) = uint8(T)
b:
	return l0
f:
	b = F
	goto g
i:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if r != 0 {
		s = d
		f = r
		goto k
	}
	n = 1
	goto c
j:
	n = 1
	goto c
l:
	H = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[166])))
	if int32(uint32(H)>>(uint(f)%32))&1 != 0 {
		e = e + 2
		d = s
		goto h
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 26
	return l0
o:
	return 0
p:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(g) <= 127 {
		goto x
	}
y:
	t = 0
z:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(t)
	u = 1
	v = c + 2
	w = o + u
	x = b - u
	goto q
x:
	O = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[166])))
	if int32(uint32(O)>>(uint(g)%32))&1 != 0 {
		t = g
		goto z
	}
	goto y
s:
	P = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[166])))
	if int32(uint32(P)>>(uint(j)%32))&1 != 0 {
		z = j
		goto u
	}
	goto t
v:
	Q = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[166])))
	if int32(uint32(Q)>>(uint(k)%32))&1 != 0 {
		A = k
		goto w
	}
	goto e
	goto e
}
func Fn25548(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, i, j, c, k, l, n, o, p, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[167]))
	if g == 2 {
		goto c
	}
	h = Fn26563(m, 25708212)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	Fn26192(m, 12, 17519)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn26872(m, 0, 8418470, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23951776
	Fn26857(m, c, 9357320, b+12, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[168])) = o
	Fn26564(m, 25708212)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	d = *(*int32)(unsafe.Add(a, _consts[168]))
	if d <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto b
a:
	return
e:
	Fn26834(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25563(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _, _, _, _, _, _, _ = h, j, l, o, q, s, u, w, y, A
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23952064
	b = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if b != 0 {
		goto c
	}
d:
	h = Fn26714(m, l0+528)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26714(m, l0+464)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26714(m, l0+400)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26714(m, l0+336)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26020(m, l0+260)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn26020(m, l0+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26020(m, l0+124)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn25590(m, l0+88)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn25590(m, l0+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn25590(m, l0+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = m.G0
	m.G0 = C + 32
	return l0
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	return 0
}
func Fn25596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, c, f, g, h, i, j, k, l, n int32
	var o, p, q, r, s int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23952332
	d = 4
	b = l0 + d
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	c = l1 + d
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch f {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	p = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	goto a
c:
	g = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(c)+9))
	*(*int32)(unsafe.Add(a, uint32(b)+9)) = j
	o = *(*int64)(unsafe.Add(a, uint32(c)+1))
	*(*int64)(unsafe.Add(a, uint32(b)+1)) = o
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+17)))
	*(*uint16)(unsafe.Add(a, uint32(b)+17)) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(c)+13))
	*(*int32)(unsafe.Add(a, uint32(b)+13)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+19))
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = n
	goto a
}
func Fn25687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, i, c, j, k, l, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < d {
		goto c
	}
	b = Fn25472(m, 44)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32))(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return 0
c:
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(i)
	c = 23970324
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23970184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23970464
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	return b
}
func Fn25714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, t, u, v, w, x, c, y, h, z, i, j, f, k, l int32
	var A, g, n, o, B, p, C, q, D, d, E, r, s, F, G int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1&-1024 != 55296 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+32))
		t = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(l1) <= 65535 {
			u = *(*int32)(unsafe.Add(a, uint32(b)))
			v = int32(*(*uint16)(unsafe.Add(a, uint32(u+int32(uint32(l1)>>5)&134217726))))
			d = v + l1&63
		} else {
			if uint32(l1) <= 1114111 {
				w = *(*int32)(unsafe.Add(a, uint32(b)+16))
				if w <= l1 {
					x = *(*int32)(unsafe.Add(a, uint32(b)+12))
					d = x - 2
				} else {
					c = *(*int32)(unsafe.Add(a, uint32(b)))
					y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
					if y != 0 {
						h = 128
					} else {
						h = 2040
					}
					z = int32(*(*uint16)(unsafe.Add(a, uint32(c+l1>>14<<1+h))))
					i = int32(*(*int16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>8)&62+z<<1))))
					j = i & 65535
					f = int32(uint32(l1) >> 4)
					k = f & 31
					if 0 <= i {
						l = 1
						A = int32(*(*uint16)(unsafe.Add(a, uint32(c+k<<(uint(l)%32)+j<<(uint(l)%32)))))
						q = A
					} else {
						g = 1
						n = 2
						o = c + j&32767<<(uint(g)%32) + f&24<<(uint(g)%32) + int32(uint32(k)>>(uint(n)%32))&6
						B = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
						p = f & 7 << (uint(g) % 32)
						C = int32(*(*uint16)(unsafe.Add(a, uint32(o+p)+2)))
						q = B<<(uint(p+n)%32)&196608 | C
					}
					d = q + l1&15
				}
			} else {
				D = *(*int32)(unsafe.Add(a, uint32(b)+12))
				d = D - 1
			}
		}
		E = int32(*(*uint16)(unsafe.Add(a, uint32(t+d<<1))))
		r = E
	} else {
		r = 1
	}
	s = r & 65535
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e)+30)))
	return base.B2i32(uint32(s) < uint32(F)) | base.B2i32(uint32(G) <= uint32(s))
}
func Fn25746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b, n, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c)
	d = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(d)
	e = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*uint16)(unsafe.Add(a, uint32(l0)+10)) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*uint16)(unsafe.Add(a, uint32(l0)+22)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l4
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+80)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+26)) = uint16(b)
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*uint16)(unsafe.Add(a, uint32(l0)+30)) = uint16(o)
	p = int32(uint32(b)>>3) - 65
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(p)
	return
}
func Fn25791(m *base.Module) int32 {
	a := m.M
	var c, h, i, e, b, j, k, l, n, d, f, o, p, g int32
	c = *(*int32)(unsafe.Add(a, _consts[169]))
	if c == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h == 0 {
		goto b
	}
	Fn25474(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	e = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = e
	*(*int32)(unsafe.Add(a, _consts[169])) = e
	b = *(*int32)(unsafe.Add(a, _consts[171]))
	if b != 0 {
		goto e
	}
f:
	d = 0
	*(*int32)(unsafe.Add(a, _consts[172])) = d
	*(*int32)(unsafe.Add(a, _consts[171])) = d
	f = *(*int32)(unsafe.Add(a, _consts[173]))
	if f == d {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if o&1 == 0 {
		goto c
	}
	Fn25474(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*uint8)(unsafe.Add(a, _consts[174])) = uint8(g)
	*(*int32)(unsafe.Add(a, _consts[173])) = g
c:
	return 1
a:
	return 0
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 0 {
		goto g
	}
d:
	Fn24939(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25792(m *base.Module) int32 {
	a := m.M
	var aa, ab, ac, ad, g, h, B, o, ae, p, C, q, r, af, D, ag int32
	var E, f, i, ah, b, ai, c, aj, ak, F, G, H, s, I, J, K int32
	var t, L, u, N, v, O, P, d, e, j, Q, R, S, w, T, U int32
	var x, k, V, y, l, n, z, W, X, Y, Z, A, al, am, an, ao int32
	var ap int32
	aa = *(*int32)(unsafe.Add(a, _consts[170]))
	if aa == 2 {
		goto e
	}
	ab = Fn26563(m, 25708524)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[169]))
	if ad != 0 {
		goto f
	}
	g = 9133663
	h = 0
	Fn27800(m)
	a = m.M
	B = Fn28014(m, g, 61)
	a = m.M
	if g == B {
		goto i
	}
	o = B - g
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[175]))))
	if ae != 0 {
		f = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[176]))
	if p == 0 {
		f = h
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C == 0 {
		f = h
		goto c
	}
	q = C
	r = p + 4
j:
	af = Fn28025(m, g, q, o)
	a = m.M
	if af == 0 {
		goto k
	}
l:
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E != 0 {
		q = E
		r = r + 4
		goto j
	}
	f = h
c:
	i = f
m:
	if i != 0 {
		goto n
	}
o:
	b = 8429944
p:
	ai = Fn28022(m, b)
	a = m.M
	c = Fn25472(m, ai+2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	if (b^c)&3 != 0 {
		goto q
	}
	if b&3 == 0 {
		d = b
		e = c
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	if F == 0 {
		goto b
	}
	G = 1
	H = c + G
	s = b + G
	if s&3 == 0 {
		goto r
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(I)
	if I == 0 {
		goto b
	}
	J = 2
	K = c + J
	t = b + J
	if t&3 == 0 {
		goto s
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(L)
	if L == 0 {
		goto b
	}
	u = 3
	N = c + u
	v = b + u
	if v&u == 0 {
		goto t
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(O)
	if O == 0 {
		goto b
	}
	P = 4
	d = b + P
	e = c + P
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = -2139062144
	if (16843008-j|j)&Q != Q {
		y = d
		l = j
		n = e
		goto g
	}
	R = d
	S = j
	w = e
u:
	*(*int32)(unsafe.Add(a, uint32(w))) = S
	T = 4
	U = w + T
	x = R + T
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	V = -2139062144
	if (16843008-k|k)&V == V {
		R = x
		S = k
		w = U
		goto u
	}
	y = x
	l = k
	n = U
g:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(l)
	if l&255 == 0 {
		goto b
	}
	z = y + 1
	W = n
v:
	X = 1
	Y = W + X
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	if Z != 0 {
		z = z + X
		W = Y
		goto v
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[169]))
	if A == 0 {
		goto h
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if al == 0 {
		goto h
	}
	Fn25474(m, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, _consts[169])) = c
	Fn26192(m, 24, 17633)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	Fn26564(m, 25708524)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = *(*int32)(unsafe.Add(a, _consts[169]))
	return ap
a:
	return 0
i:
	i = 0
	goto m
w:
	f = D + 1
	goto c
k:
	D = q + o
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ag == 61 {
		goto w
	}
	goto l
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ah != 0 {
		b = i
		goto p
	}
	goto o
q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	y = b
	l = ak
	n = c
	goto g
r:
	d = s
	e = H
	goto d
s:
	d = t
	e = K
	goto d
t:
	d = v
	e = N
	goto d
}
func Fn25798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f int64
	var j, b, k, g, l, n, c, o, p, d, h, q, r, s, e, i int32
	f = Fn26985(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = base.I32_wrap_i64(f)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != k {
		goto c
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d <= 0 {
		e = d
		goto d
	}
	h = d
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0+h<<2+16)))
	Fn26986(m, l1, base.I64_extend_i32_s(q+b))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = s
d:
	i = e - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	return e
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	g = 20
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l2, l1, l3-b, g, l0+g, l0+100, 0, l0+4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if 0 < c {
		h = c
		goto e
	}
	Fn26986(m, l1, base.I64_extend32_s(f))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25859(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, e, i, j, k, c, d, f, l, n, o, p, q, r, s int32
	var t, u int32
	var g int64
	_, _, _ = n, p, t
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if e == l0+264 {
		goto b
	}
	if e == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[j].(func(*base.Module, int32))(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = l1
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*uint16)(unsafe.Add(a, uint32(d)+536)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = g
	Fn21858(m, f+4)
	a = m.M
	if l1 != 0 {
		goto d
	}
c:
	n = Fn26997(m, l0+112, 0, 0, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+40))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
f:
	p = Fn26998(m, l0+112, l1, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l == 0 {
		goto f
	}
	goto c
	goto c
}
func Fn25908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j int64
	var k, l, n, f, o, p, q, r, g, s, b, c, t, d, u, v int32
	var w, e, x, h, i, y int32
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < n {
		goto a
	}
	f = Fn25472(m, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if f == 0 {
		goto d
	}
	p = Fn27063(m, f, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < r {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s <= 0 {
		goto a
	}
	b = 0
	c = g
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 0
	if b < d {
		e = d
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u <= b {
		e = d
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v+b<<2)))
	e = w
c:
	Fn27071(m, t, e, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	h = b + 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if h < y {
		b = h
		c = i
		goto e
	}
a:
	return l0
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return l0
}
func Fn26041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, f, g, h, c, i, j, e, b, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_, _ = f, p
	if l1 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < h {
		goto b
	}
	c = Fn26435(m, 17807, 17808, 0, l2<<1, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < j {
		goto b
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 15819
b:
	e = 0
	b = Fn26043(m, l0, e, l2, e, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l <= 0 {
		goto f
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26438(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	return
d:
	d = 0
	f = Fn26042(m, l0, d, l2, d)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, b, -1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.T0[s].(func(*base.Module, int32, int32))(m, b, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26075(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[177]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[177]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 3796
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[178]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[177]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[177]))))
	return h & 31
}
func Fn26076(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l0) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[177]))))
		b = l0&31 + e<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[177]))))
			b = l0&31 + f<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 3796
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[178]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[177]))))
				b = l0&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[177]))))
	return int32(uint32(i)>>12) & d
}
func Fn26078(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[177]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[177]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 3796
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[178]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[177]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[177]))))
	return int32(uint32(h)>>5) & 7
}
func Fn26079(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[177]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[177]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 3796
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[178]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[177]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[179]))))
	return h & 3
}
func Fn26086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, i, b, j, f, g, k, d, l, n, o, p, h, q, r, s int32
	var t, u, e int32
	_, _ = n, q
	c = 0
	i = m.G0
	b = i - 112
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c < j {
		e = c
		goto b
	}
	f = 0
	g = Fn25594(m, b, l0, f, f, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn25405(m, g, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn25590(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < p {
		e = c
		goto b
	}
	if d == 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
c:
	e = d
b:
	m.G0 = b + 112
	return e
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	e = c
	goto b
e:
	h = 112
	base.MemoryFill(m, b, int32(0), h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 878368812
	q = Fn26997(m, b, l1, base.I64_extend_i32_s(l2), l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+32))
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, d, b, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26108(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[180]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[180]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4756
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[181]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[180]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[180]))))
	return h & 31
}
func Fn26111(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[180]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[180]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4756
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[181]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[180]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[180]))))
	return base.B2i32(h&31 == 2)
}
func Fn26112(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[180]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[180]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4756
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[181]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[180]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[180]))))
	return base.B2i32(h&31 == 9)
}
func Fn26116(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l0) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[180]))))
		b = l0&31 + e<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[180]))))
			b = l0&31 + f<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4756
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[181]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[180]))))
				b = l0&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[180]))))
	return int32(base.Ui32(int32(28672))>>(uint(i)%32)) & d
}
func Fn26243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, b, c, h, i, d, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = 4
c:
	c = *(*int32)(unsafe.Add(a, uint32(b+g)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	Fn26351(m, c, l1, l2, base.B2i32(h == 219), l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = b + 4
	if d != 80 {
		b = d
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[k].(func(*base.Module, int32, int32))(m, j, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[o].(func(*base.Module, int32, int32))(m, n, 9)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[r].(func(*base.Module, int32, int32))(m, q, 10)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, t, 32, 127)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[x].(func(*base.Module, int32, int32, int32))(m, w, 160, 255)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = m.G0
	m.G0 = z + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn26378(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, _consts[182]))
	if uint32(l0-c) < 128 {
		return 0
	}
	d = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(l0-d) < 128 {
		return 1
	}
	e = *(*int32)(unsafe.Add(a, _consts[184]))
	if uint32(l0-e) < 128 {
		return 2
	}
	f = *(*int32)(unsafe.Add(a, _consts[185]))
	if uint32(l0-f) < 128 {
		return 3
	}
	g = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(l0-g) < 128 {
		return 4
	}
	h = *(*int32)(unsafe.Add(a, _consts[187]))
	if uint32(l0-h) < 128 {
		return 5
	}
	i = *(*int32)(unsafe.Add(a, _consts[188]))
	if uint32(l0-i) < 128 {
		return 6
	}
	j = *(*int32)(unsafe.Add(a, _consts[189]))
	if uint32(l0-j) < 128 {
		b = 7
	} else {
		b = -1
	}
	return b
}
func Fn26395(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, l, n, o, g, p, h, i, c, j, q, r, s int32
	var k, t, u int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if 0 < e {
		goto c
	}
d:
	Fn25474(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if 0 < i {
		goto e
	}
f:
	Fn25474(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn25474(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
c:
	b = d + 12
	f = e
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l&1 != 0 {
		goto h
	}
i:
	g = f - 1
	if g != 0 {
		b = b + 16
		f = g
		goto g
	}
	goto d
h:
	n = *(*int32)(unsafe.Add(a, uint32(b-8)))
	Fn25474(m, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto i
	}
a:
	return
e:
	c = h + 12
	j = i
j:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if q&1 != 0 {
		goto k
	}
b:
	k = j - 1
	if k != 0 {
		c = c + 16
		j = k
		goto j
	}
	goto f
k:
	r = *(*int32)(unsafe.Add(a, uint32(c-8)))
	Fn25474(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26412(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, i, b, j, c, k, l, d, n, o, e, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[191]))
	if g == 2 {
		goto c
	}
	h = Fn26563(m, 25709772)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	b = Fn26433(m, 15831, 15832, 0, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[190])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c <= 0 {
		goto d
	}
	d = c
e:
	*(*int32)(unsafe.Add(a, _consts[192])) = d
	Fn26564(m, 25709772)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[190]))
	return o
b:
	p = *(*int32)(unsafe.Add(a, _consts[190]))
	return p
c:
	e = *(*int32)(unsafe.Add(a, _consts[192]))
	if e <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto b
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18040
	Fn26192(m, 23, 18039)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = l
	goto e
}
func Fn26482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, g, h, b, i, j, d, e, f int32
	c = l2
	if l1 == 0 {
		goto b
	}
	if l0 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g <= 0 {
		goto d
	}
b:
	if c == 0 {
		goto c
	}
	Fn25474(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
c:
	return
d:
	b = Fn25472(m, 16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == d {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	goto c
a:
	return
e:
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
h:
	Fn25474(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto g
}
func Fn26492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, n, b, o, p, c, f, i, q, r, s, d, t, u, j, v int32
	var k, l, g, h int32
	var w int64
	e = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < o {
		h = e
		goto b
	}
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	h = e
b:
	m.G0 = b + 48
	return h
f:
	c = b + 16
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23950668
	if f < l3 {
		goto g
	}
	i = f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	q = Fn28022(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	w = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn26493(m, l0, b+8, c, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < s {
		g = e
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if t != 0 {
		goto j
	}
	if l4 == 0 {
		goto a
	}
	if d < 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < u {
		goto a
	}
	if d < l3 {
		goto k
	}
	if l3 == d {
		goto l
	}
	k = 15
m:
	l = k
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
a:
	g = d
c:
	h = g
	goto b
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p != 0 {
		goto f
	}
	goto e
g:
	i = l3
	goto h
i:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	g = d
	goto c
k:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+d))) = uint8(j)
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if v == -124 {
		l = j
		goto n
	}
	goto a
l:
	k = -124
	goto m
}
func Fn26633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, s, t, d, i, j, u, e, f, v, g, b, k, c, h int32
	var l, w, x, y, n, z, A, o, B, p, C, D int32
	_ = C
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q|r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if s&1 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if d < 0 {
		goto e
	}
	i = d >> 5
f:
	switch i - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l != 0 {
		goto j
	}
k:
	Fn26628(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n == 0 {
		goto a
	}
	Fn25474(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	return
a:
	return
d:
	C = Fn26600(m, l0, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d&2 != 0 {
		goto l
	}
	o = A
m:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	p = B
	goto d
h:
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if e < j {
		goto n
	}
	f = e >> 5
o:
	if uint32(f) <= uint32(j) {
		c = 65535
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&2 != 0 {
		goto p
	}
	g = v
q:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(g+0))))
	if b&63488 != 55296 {
		c = b
		goto c
	}
	if b&1024 == 0 {
		goto r
	}
	c = b
c:
	h = c
s:
	if 65535 < h {
		p = h
		goto d
	}
	goto i
e:
	i = t
	goto f
n:
	f = u
	goto o
p:
	g = l1 + 6
	goto q
r:
	if 1 == f {
		c = b
		goto c
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if k&64512 != 56320 {
		c = b
		goto c
	}
	h = b<<10 + k - 56613888
	goto s
j:
	w = Fn27080(m, l, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if 0 <= w {
		goto a
	}
	goto k
b:
	return
l:
	o = l1 + 6
	goto m
}
func Fn26737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, L, c, r, N, l, d, s, t, n, u, v, w, b, O, x int32
	var o, e, P, y, z, A, B, C, f, g, D, h, Q, E, i, R int32
	var F, p, G, H, j, S, I, T, J, K, q int32
	k = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	if l4 < k {
		q = k
		goto b
	}
	if l4 != 0 {
		goto d
	}
	r = 1
e:
	if r == 0 {
		q = k
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l < 0 {
		goto f
	}
	d = l >> 5
g:
	if l1 < d {
		goto h
	}
	s = d
i:
	t = 0
	if t <= l1 {
		goto j
	}
	n = t
k:
	u = d - n
	if l2 < u {
		goto l
	}
	v = u
m:
	w = 0
	if w <= l2 {
		goto n
	}
	b = w
o:
	if b <= l4 {
		goto p
	}
q:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	j = c + 12
	if j == H {
		goto a
	}
	if b < 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < S {
		goto a
	}
	if b < l4 {
		goto r
	}
	if l4 == b {
		goto s
	}
	J = 15
t:
	K = J
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = K
a:
	q = b
b:
	m.G0 = c + 16
	return q
d:
	r = l3
	goto e
f:
	d = N
	goto g
h:
	s = l1
	goto i
j:
	n = s
	goto k
l:
	v = l2
	goto m
n:
	b = v
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l&2 != 0 {
		goto v
	}
	x = O
w:
	o = n<<1 + x
	if b <= 0 {
		goto c
	}
	if b&1 != 0 {
		goto x
	}
	A = o
	B = l3
	C = b
y:
	if b == 1 {
		goto c
	}
	f = A
	g = B
	D = C + 2
z:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(h) <= 127 {
		goto A
	}
B:
	E = 0
C:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(E)
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
	if uint32(i) <= 127 {
		goto D
	}
E:
	F = 0
F:
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(F)
	p = 2
	G = D - p
	if p < G {
		f = f + 4
		g = g + p
		D = G
		goto z
	}
c:
	goto q
v:
	x = l0 + 6
	goto w
x:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(e) <= 127 {
		goto G
	}
H:
	y = 0
I:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(y)
	z = 1
	A = o + 2
	B = l3 + z
	C = b - z
	goto y
G:
	P = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[166])))
	if int32(uint32(P)>>(uint(e)%32))&1 != 0 {
		y = e
		goto I
	}
	goto H
A:
	Q = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[166])))
	if int32(uint32(Q)>>(uint(h)%32))&1 != 0 {
		E = h
		goto C
	}
	goto B
D:
	R = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[166])))
	if int32(uint32(R)>>(uint(i)%32))&1 != 0 {
		F = i
		goto F
	}
	goto E
r:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+b))) = uint8(I)
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T == -124 {
		K = I
		goto u
	}
	goto a
s:
	J = -124
	goto t
}
func Fn26763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, d, l, g, b, h, i, n, o, c, p, q, j, r, s int32
	var k int32
	e = 0
	if base.B2i32(l1 <= l4)&base.B2i32(e < l1) == e {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if g < 0 {
		goto c
	}
	b = g >> 5
d:
	h = 2147483637 - b
	if h < l1 {
		goto a
	}
	if h < l2 {
		goto a
	}
	i = 0
	n = Fn26702(m, d, l1+b, l2+b, 1, i, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	if n == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if q&2 != 0 {
		goto f
	}
	j = p
g:
	*(*int32)(unsafe.Add(a, uint32(l5))) = j - b
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&2 != 0 {
		goto h
	}
	k = r
i:
	return b<<1 + k
b:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = f
	return f
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	return l3
c:
	b = l
	goto d
e:
	return 0
f:
	j = 29
	goto g
h:
	k = c + 6
	goto i
}
func Fn26788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l1) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[177]))))
		b = l1&31 + e<<2
	} else {
		if uint32(l1) <= 65535 {
			if uint32(l1) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[177]))))
			b = l1&31 + f<<2
		} else {
			if 1114111 < uint32(l1) {
				b = 3796
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[178]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+g<<1)+uint32(_consts[177]))))
				b = l1&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[177]))))
	return int32(uint32(i)>>11) & d
}
func Fn26791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l1) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[177]))))
		b = l1&31 + e<<2
	} else {
		if uint32(l1) <= 65535 {
			if uint32(l1) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[177]))))
			b = l1&31 + f<<2
		} else {
			if 1114111 < uint32(l1) {
				b = 3796
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[178]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+g<<1)+uint32(_consts[177]))))
				b = l1&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[177]))))
	return int32(uint32(i)>>10) & d
}
func Fn26797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i int32
	if uint32(l1) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[180]))))
		b = l1&31 + e<<2
	} else {
		if uint32(l1) <= 65535 {
			if uint32(l1) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[180]))))
			b = l1&31 + f<<2
		} else {
			if 1114111 < uint32(l1) {
				b = 4756
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[181]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+g<<1)+uint32(_consts[180]))))
				b = l1&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[180]))))
	return int32(base.Ui32(int32(-323586))>>(uint(i)%32)) & d
}
func Fn26836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, L, N, O, i, P, s, Q, d, b, aD, aE, R, S, t, T int32
	var U, u, V, W, X, v, Y, e, g, j, Z, aa, ab, w, ac, ad int32
	var x, k, ae, y, l, n, z, af, ag, ah, ai, A, aF, B, c, aG int32
	var aj, ak, al, C, am, an, ao, D, ap, E, aq, F, ar, as, f, h int32
	var o, at, au, av, G, aw, ax, H, p, ay, I, q, r, J, az, aA int32
	var aB, aC int32
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L != 0 {
		goto i
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(N)
	O = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	i = O
	P = N
j:
	s = P + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = s
	if s < 63 {
		B = i
		goto e
	}
	Q = s + 1
	d = l0 + 20
	if d == i {
		goto k
	}
	A = Fn25473(m, i, Q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto f
	}
	if A == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = A
e:
	c = B + K
	if (l1^c)&3 != 0 {
		goto m
	}
	if l1&3 == 0 {
		f = l1
		h = c
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aj)
	if aj == 0 {
		goto a
	}
	ak = 1
	al = c + ak
	C = l1 + ak
	if C&3 == 0 {
		goto n
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(am)
	if am == 0 {
		goto a
	}
	an = 2
	ao = c + an
	D = l1 + an
	if D&3 == 0 {
		goto o
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	if ap == 0 {
		goto a
	}
	E = 3
	aq = c + E
	F = l1 + E
	if F&E == 0 {
		goto p
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(ar)
	if ar == 0 {
		goto a
	}
	as = 4
	f = l1 + as
	h = c + as
c:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	at = -2139062144
	if (16843008-o|o)&at != at {
		I = f
		q = o
		r = h
		goto g
	}
	au = f
	av = o
	G = h
q:
	*(*int32)(unsafe.Add(a, uint32(G))) = av
	aw = 4
	ax = G + aw
	H = au + aw
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	ay = -2139062144
	if (16843008-p|p)&ay == ay {
		au = H
		av = p
		G = ax
		goto q
	}
	I = H
	q = p
	r = ax
g:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(q)
	if q&255 == 0 {
		goto a
	}
	J = I + 1
	az = r
r:
	aA = 1
	aB = az + aA
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aC)
	if aC != 0 {
		J = J + aA
		az = aB
		goto r
	}
a:
	return
i:
	i = L
	P = K
	goto j
k:
	b = Fn25472(m, Q)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	if b == 0 {
		goto s
	}
	if (d^b)&3 != 0 {
		goto t
	}
	if d&3 == 0 {
		e = d
		g = b
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	if R == 0 {
		goto b
	}
	S = b + 1
	t = l0 + 21
	if t&3 == 0 {
		goto u
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
	if T == 0 {
		goto b
	}
	U = b + 2
	u = l0 + 22
	if u&3 == 0 {
		goto v
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(V)
	if V == 0 {
		goto b
	}
	W = 3
	X = b + W
	v = l0 + 23
	if v&W == 0 {
		goto w
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(Y)
	if Y == 0 {
		goto b
	}
	e = l0 + 24
	g = b + 4
d:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = -2139062144
	if (16843008-j|j)&Z != Z {
		y = e
		l = j
		n = g
		goto h
	}
	aa = e
	ab = j
	w = g
x:
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	ac = 4
	ad = w + ac
	x = aa + ac
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	ae = -2139062144
	if (16843008-k|k)&ae == ae {
		aa = x
		ab = k
		w = ad
		goto x
	}
	y = x
	l = k
	n = ad
h:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(l)
	if l&255 == 0 {
		goto b
	}
	z = y + 1
	af = n
y:
	ag = 1
	ah = af + ag
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	if ai != 0 {
		z = z + ag
		af = ah
		goto y
	}
b:
	B = b
	goto e
f:
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
t:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	y = d
	l = aE
	n = b
	goto h
u:
	e = t
	g = S
	goto d
v:
	e = u
	g = U
	goto d
w:
	e = v
	g = X
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
m:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	I = l1
	q = aG
	r = c
	goto g
n:
	f = C
	h = al
	goto c
o:
	f = D
	h = ao
	goto c
p:
	f = F
	h = aq
	goto c
}
func Fn26855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, e, f, g, h, i, c, j, k int32
	d = m.G0
	a = d - 144
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 24311192
	e = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < e {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	base.MemoryFill(m, a+32, int32(0), int32(112))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if f != 0 {
		goto d
	}
	c = l0
e:
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = -1
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 24327704
	Fn26856(m, c, a+12, a+4, l3)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
f:
	Fn26834(m, a+32)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = a + 144
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1
	goto b
d:
	g = Fn26853(m, l0, l1, a+32, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < i {
		goto f
	}
	c = g
	goto e
a:
	return
}
func Fn27105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, g, b, l, n, h, c, o, p, q, i, e, r, j, f int32
	k = m.G0
	d = k - 16
	m.G0 = d
	g = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(124)))
	b = Fn28044(m, g)
	a = m.M
	if b == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if l&3 == 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), g)
a:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 137438953475
	n = Fn28022(m, l2)
	a = m.M
	h = n + 1
	c = Fn28044(m, h)
	a = m.M
	if c == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, c, l2, h)
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c == 0 {
		goto g
	}
	if l1 == 0 {
		f = b
		goto b
	}
	o = Fn27301(m, l1, d+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	switch o + 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	q = Fn28022(m, l1)
	a = m.M
	i = q + 1
	e = Fn28044(m, i)
	a = m.M
	if e == 0 {
		goto d
	}
	if i == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l1, i)
d:
	if e != 0 {
		j = e
		goto e
	}
i:
	Fn28045(m, c)
	a = m.M
g:
	Fn28045(m, b)
	a = m.M
	f = 0
b:
	m.G0 = d + 16
	return f
f:
	f = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	f = b
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = r
	goto e
h:
	return 0
}
func Fn27113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, b, i, j, k, f, l, d, e, n, g int32
	_ = i
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	i = 25711524
	*(*int32)(unsafe.Add(a, _consts[23])) = c
	j = Fn28007(m, l0, b+12, 10)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l0 == f {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	if l != 0 {
		goto a
	}
	d = f
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(e-9) < 5 {
		goto c
	}
	if e == 32 {
		goto c
	}
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	g = 1
e:
	m.G0 = b + 16
	return g
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn27228(m, l2, 9279808, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = c
	goto e
c:
	d = d + 1
	goto d
}
func Fn27114(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, h, i, B, C, D, E, F, G, H, I, J, j int32
	var d, K, L, N, c, k, l, n, e, O, o, P, p, q, f, r int32
	var s, g, t, u, b, Q, R, S, v int32
	var w int64
	_, _ = E, G
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if y == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if z != 0 {
		goto b
	}
	A = 88
	h = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	i = h + 5
	B = Fn27214(m, i, l0)
	a = m.M
	if B != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(C+D))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = h + 1
e:
	E = Fn27224(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn27229(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+275)) = uint8(I)
	Fn27109(m, l0, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+256)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if d != 0 {
		goto f
	}
g:
	Fn27147(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = l0 + 724
	if c != 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if P != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if p == 0 {
		goto d
	}
	Fn28045(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if q != 0 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+296)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if s != 0 {
		goto k
	}
l:
	u = l0 + 580
	w = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+592)) = w
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = 4096
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	Fn28045(m, Q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+500)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+478)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = b
	R = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	Fn28045(m, R)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = b
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if S == b {
		goto m
	}
n:
	return
a:
	return
f:
	K = Fn28022(m, d)
	a = m.M
	Fn22827(m, d, K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	Fn28045(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 0
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 24332176 {
		goto o
	}
	n = 256
	e = Fn28044(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto p
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(O)
	o = n
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	goto c
o:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(l)
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = 24332176
	o = 0
	goto q
i:
	f = q
r:
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn28045(m, f)
	a = m.M
	if r != 0 {
		f = r
		goto r
	}
	goto j
k:
	g = s
s:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn28045(m, g)
	a = m.M
	if t != 0 {
		g = t
		goto s
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+568)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if v != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = 0
	goto n
t:
	Fn28045(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = 0
	goto u
}
func Fn27206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, e, i, j, k, l, n, c, o, p, f, q, r, g, d int32
	h = m.G0
	b = h - 48
	m.G0 = b
	e = -1
	i = Fn27203(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		d = e
		goto b
	}
	if l3 < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967300
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	l = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	n = *(*int32)(unsafe.Add(a, uint32(l)+48))
	c = Fn27176(m, l0, n, b+8, b+12, b+16, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = p
e:
	Fn27143(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 1 {
		goto f
	}
	g = r
g:
	d = g
b:
	m.G0 = b + 48
	return d
a:
	return 0
c:
	Fn27228(m, l0, 8845510, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = e
	goto b
d:
	f = 7
	goto e
f:
	g = -1
	goto g
}
func Fn27280(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, n, c, o, p, q, r, d, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn27259(m, l0+4, 8758159, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = n + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if 9 <= c {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto g
	}
	e = 23
h:
	m.G0 = b + 16
	return e
b:
	Fn27259(m, l0+4, 8491565, 0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto d
	}
a:
	return 0
e:
	Fn27259(m, l0+4, 8899681, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto i
	}
	d = 0
j:
	e = d
	goto h
i:
	d = 23
	goto j
}
func Fn27509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, c, l, n, o, p, q, r, s, t int32
	var u, v, w, x, f, y, g int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(e)
	i = *(*int32)(unsafe.Add(a, _consts[193]))
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if j == 0 {
		d = e
		for {
			c = l0 + d
			l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
			o = l | n
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
			r = p | q
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(r)
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
			u = s | t
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(u)
			v = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
			w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
			x = v | w
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(x)
			f = d + 4
			if f != 32 {
				d = f
				continue
			}
			break
			break
		}
		y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
		g = (y<<23 - 8388608) >> 31
	} else {
		g = -1
	}
	m.G0 = b + 16
	return g
}
func Fn27525(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, e, bC, bD, bE, bF, f, P, Q, bG, bH, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, u, v, p, q, ad, r, bI, ae, d int32
	var b, w, x, y, z, A, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, g, at, au, h, av, aw, i, ax, ay, j, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, B, C, D, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var E, F, G, a4, a5, a6, a7, a8, a9, ba, H, I, J, bb, bc, bd int32
	var be, bf, bg, K, L, N, bh, bi, bj, bJ, bk, bK, bl, bL, bm, bM int32
	var bn, bN, bo, bO, bp, bP, bq, bQ, br, bR, bs, bS, bt, bT, bu, bU int32
	var bv, bV, bw, bW, bx, bX, bY, O, by, s, bZ, bz, bA, b0, o, n int32
	var b1, t, b2, b3, b4, bB int32
	var b5, b6, b7, b8, l, k int64
	c = m.G0
	e = c + -64
	m.G0 = e
	if l2 != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 7719281312240119090
		*(*int64)(unsafe.Add(a, uint32(e))) = 3684054920433006693
		*(*int32)(unsafe.Add(a, uint32(e)+48)) = l4
		bC = *(*int32)(unsafe.Add(a, uint32(l5)))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = bC
		b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(e)+52)) = b5
		b6 = *(*int64)(unsafe.Add(a, uint32(l5+4)))
		*(*int64)(unsafe.Add(a, uint32(e)+20)) = b6
		b7 = *(*int64)(unsafe.Add(a, uint32(l5+12)))
		*(*int64)(unsafe.Add(a, uint32(e)+28)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(l5+20)))
		*(*int64)(unsafe.Add(a, uint32(e)+36)) = b8
		bD = *(*int32)(unsafe.Add(a, uint32(l5+28)))
		*(*int32)(unsafe.Add(a, uint32(e)+44)) = bD
		bE = *(*int32)(unsafe.Add(a, uint32(l3+8)))
		*(*int32)(unsafe.Add(a, uint32(e)+60)) = bE
		bF = m.G0
		f = bF + -64
		P = *(*int32)(unsafe.Add(a, uint32(c+-4)))
		Q = *(*int32)(unsafe.Add(a, uint32(c+-8)))
		bG = *(*int32)(unsafe.Add(a, uint32(c+-12)))
		bH = *(*int32)(unsafe.Add(a, uint32(c+-16)))
		R = *(*int32)(unsafe.Add(a, uint32(c+-20)))
		S = *(*int32)(unsafe.Add(a, uint32(c+-24)))
		T = *(*int32)(unsafe.Add(a, uint32(c+-28)))
		U = *(*int32)(unsafe.Add(a, uint32(c+-32)))
		V = *(*int32)(unsafe.Add(a, uint32(c+-36)))
		W = *(*int32)(unsafe.Add(a, uint32(c+-40)))
		X = *(*int32)(unsafe.Add(a, uint32(c+-44)))
		Y = *(*int32)(unsafe.Add(a, uint32(c+-48)))
		Z = *(*int32)(unsafe.Add(a, uint32(c+-52)))
		aa = *(*int32)(unsafe.Add(a, uint32(c+-56)))
		ab = *(*int32)(unsafe.Add(a, uint32(c+-60)))
		ac = *(*int32)(unsafe.Add(a, uint32(e)))
		u = l1
		v = l0
		l = l2
		p = bG
		q = bH
		ad = 0
		for {
			if 63 < uint64(l) {
				d = u
				b = v
				w = ad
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
					bI = int32(*(*uint8)(unsafe.Add(a, uint32(u+r))))
					*(*uint8)(unsafe.Add(a, uint32(r+f))) = uint8(bI)
					ae = r + 1
					if uint64(base.I64_extend_i32_u(ae)) < uint64(l) {
						r = ae
						continue
					}
					break
					break
				}
				d = f
				b = f
				w = v
			}
			x = X
			y = Y
			z = W
			A = V
			af = ac
			ag = ab
			ah = aa
			ai = U
			aj = S
			ak = P
			al = p
			am = q
			an = R
			ao = Z
			ap = T
			aq = Q
			ar = -20
			for {
				as = y + af
				g = 16
				at = base.I32_rotl(as^am, g)
				au = at + ai
				h = 12
				av = base.I32_rotl(au^y, h)
				aw = av + as
				i = 8
				ax = base.I32_rotl(aw^at, i)
				ay = ax + au
				j = 7
				az = base.I32_rotl(ay^av, j)
				aA = A + ao
				aB = base.I32_rotl(aA^ak, g)
				aC = aB + an
				aD = base.I32_rotl(aC^A, h)
				aE = aD + aA
				aF = az + aE
				aG = z + ah
				aH = base.I32_rotl(aG^aq, g)
				aI = aH + aj
				aJ = base.I32_rotl(aI^z, h)
				aK = aJ + aG
				aL = base.I32_rotl(aK^aH, i)
				aM = base.I32_rotl(aF^aL, g)
				aN = x + ag
				aO = base.I32_rotl(aN^al, g)
				aP = aO + ap
				aQ = base.I32_rotl(aP^x, h)
				aR = aQ + aN
				aS = base.I32_rotl(aR^aO, i)
				aT = aS + aP
				aU = aM + aT
				aV = base.I32_rotl(aU^az, h)
				B = aV + aF
				C = base.I32_rotl(B^aM, i)
				D = C + aU
				aW = base.I32_rotl(D^aV, j)
				aX = base.I32_rotl(aB^aE, i)
				aY = aX + aC
				aZ = base.I32_rotl(aY^aD, j)
				a0 = aZ + aK
				a1 = base.I32_rotl(a0^aS, g)
				a2 = a1 + ay
				a3 = base.I32_rotl(a2^aZ, h)
				E = a3 + a0
				F = base.I32_rotl(E^a1, i)
				G = F + a2
				a4 = base.I32_rotl(G^a3, j)
				a5 = aI + aL
				a6 = base.I32_rotl(a5^aJ, j)
				a7 = a6 + aR
				a8 = base.I32_rotl(a7^ax, g)
				a9 = a8 + aY
				ba = base.I32_rotl(a9^a6, h)
				H = ba + a7
				I = base.I32_rotl(H^a8, i)
				J = I + a9
				bb = base.I32_rotl(J^ba, j)
				bc = base.I32_rotl(aQ^aT, j)
				bd = bc + aw
				be = base.I32_rotl(bd^aX, g)
				bf = be + a5
				bg = base.I32_rotl(bf^bc, h)
				K = bg + bd
				L = base.I32_rotl(K^be, i)
				N = L + bf
				bh = base.I32_rotl(N^bg, j)
				bi = ar + 2
				if bi != 0 {
					x = bh
					y = aW
					z = bb
					A = a4
					af = K
					ag = H
					ah = E
					ai = G
					aj = N
					ak = L
					al = F
					am = I
					an = J
					ao = B
					ap = D
					aq = C
					ar = bi
					continue
				}
				break
				break
			}
			bj = 4
			bJ = *(*int32)(unsafe.Add(a, uint32(d+bj)))
			bk = 8
			bK = *(*int32)(unsafe.Add(a, uint32(d+bk)))
			bl = 12
			bL = *(*int32)(unsafe.Add(a, uint32(d+bl)))
			bm = 16
			bM = *(*int32)(unsafe.Add(a, uint32(d+bm)))
			bn = 20
			bN = *(*int32)(unsafe.Add(a, uint32(d+bn)))
			bo = 24
			bO = *(*int32)(unsafe.Add(a, uint32(d+bo)))
			bp = 28
			bP = *(*int32)(unsafe.Add(a, uint32(d+bp)))
			bq = 32
			bQ = *(*int32)(unsafe.Add(a, uint32(d+bq)))
			br = 36
			bR = *(*int32)(unsafe.Add(a, uint32(d+br)))
			bs = 40
			bS = *(*int32)(unsafe.Add(a, uint32(d+bs)))
			bt = 44
			bT = *(*int32)(unsafe.Add(a, uint32(d+bt)))
			bu = 48
			bU = *(*int32)(unsafe.Add(a, uint32(d+bu)))
			bv = 52
			bV = *(*int32)(unsafe.Add(a, uint32(d+bv)))
			bw = 56
			bW = *(*int32)(unsafe.Add(a, uint32(d+bw)))
			bx = 60
			bX = *(*int32)(unsafe.Add(a, uint32(d+bx)))
			bY = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(b))) = bY ^ (K + ac)
			*(*int32)(unsafe.Add(a, uint32(b+bx))) = bX ^ (L + P)
			*(*int32)(unsafe.Add(a, uint32(b+bw))) = bW ^ (C + Q)
			*(*int32)(unsafe.Add(a, uint32(b+bv))) = bV ^ (F + p)
			*(*int32)(unsafe.Add(a, uint32(b+bu))) = bU ^ (I + q)
			*(*int32)(unsafe.Add(a, uint32(b+bt))) = bT ^ (J + R)
			*(*int32)(unsafe.Add(a, uint32(b+bs))) = bS ^ (N + S)
			*(*int32)(unsafe.Add(a, uint32(b+br))) = bR ^ (D + T)
			*(*int32)(unsafe.Add(a, uint32(b+bq))) = bQ ^ (G + U)
			*(*int32)(unsafe.Add(a, uint32(b+bp))) = bP ^ (a4 + V)
			*(*int32)(unsafe.Add(a, uint32(b+bo))) = bO ^ (bb + W)
			*(*int32)(unsafe.Add(a, uint32(b+bn))) = bN ^ (bh + X)
			*(*int32)(unsafe.Add(a, uint32(b+bm))) = bM ^ (aW + Y)
			*(*int32)(unsafe.Add(a, uint32(b+bl))) = bL ^ (B + Z)
			*(*int32)(unsafe.Add(a, uint32(b+bk))) = bK ^ (E + aa)
			*(*int32)(unsafe.Add(a, uint32(b+bj))) = bJ ^ (H + ab)
			O = q + 1
			by = p + base.B2i32(O == 0)
			if uint64(l) <= 64 {
				break
			}
			bA = -64
			u = d - bA
			v = b - bA
			l = l + -64
			p = by
			q = O
			ad = w
			continue
			break
		}
		if uint64(l) <= 63 {
			s = 0
			for {
				bZ = int32(*(*uint8)(unsafe.Add(a, uint32(s+b))))
				*(*uint8)(unsafe.Add(a, uint32(s+w))) = uint8(bZ)
				bz = s + 1
				if uint32(bz) < uint32(base.I32_wrap_i64(l)) {
					s = bz
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(c+-12))) = by
		*(*int32)(unsafe.Add(a, uint32(c+-16))) = O
		b0 = m.G0
		o = b0 - 16
		*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
		n = 0
		for {
			b1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			t = 0
			*(*uint8)(unsafe.Add(a, uint32(b1+n))) = uint8(t)
			b2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			*(*uint8)(unsafe.Add(a, uint32(b2+n+1))) = uint8(t)
			b3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			*(*uint8)(unsafe.Add(a, uint32(b3+n+2))) = uint8(t)
			b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			*(*uint8)(unsafe.Add(a, uint32(b4+n+3))) = uint8(t)
			bB = n + 4
			if 64 != bB {
				n = bB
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
func Fn27535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var o, p, Z, b, aa, q, e, y, f, z, A, B, c, r, C, g int32
	var d, ab, h, ac, ad, D, E, ae, af, ag, F, G, ah, ai, aj, H int32
	var I, ak, al, am, s, t, i, u, J, an, ao, ap, v, K, aq, L int32
	var N, ar, j, as, O, P, at, Q, R, S, T, k, au, w, l, U int32
	var x, V, W, n, av, X, Y int32
	o = 0
	p = base.I32_wrap_i64(l3)
	Z = m.G0
	b = Z - 240
	m.G0 = b
	base.MemoryFill(m, b, o, int32(200))
	aa = 7936
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	if p != 0 {
		goto b
	}
c:
	ar = m.G0
	j = ar - 16
	m.G0 = j
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+228))))
	if as == 0 {
		goto d
	}
e:
	if l1 != 0 {
		goto f
	}
g:
	m.G0 = j + 16
	m.G0 = b + 240
	return 0
b:
	q = o
	e = o
h:
	if q == 136 {
		goto i
	}
	f = q
j:
	z = l2 + e
	A = 136 - f
	B = p - e
	if uint32(A) < uint32(B) {
		goto k
	}
	c = B
l:
	r = 0
	if c == r {
		goto a
	}
	C = c & 3
	if 4 <= uint32(c) {
		goto m
	}
	t = r
n:
	i = b + (f + t)
	u = z + t
	J = C
o:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ap = an ^ ao
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ap)
	v = 1
	K = J - v
	if K != 0 {
		i = i + v
		u = u + v
		J = K
		goto o
	}
a:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+224))
	L = aq + c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = L
	N = c + e
	if uint32(N) < uint32(p) {
		q = L
		e = N
		goto h
	}
	goto c
i:
	Fn27435(m, b)
	a = m.M
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
	f = y
	goto j
k:
	c = A
	goto l
m:
	g = r
p:
	d = g + (b + f)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h = z + g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ad = ab ^ ac
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	D = 1
	E = d + D
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h+D))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ag)
	F = 2
	G = d + F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+F))))
	aj = ah ^ ai
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aj)
	H = 3
	I = d + H
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h+H))))
	am = ak ^ al
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(am)
	s = g + 4
	if c&-4 != s {
		g = s
		goto p
	}
	if C == 0 {
		goto a
	}
	t = s
	goto n
d:
	O = b + 224
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	switch P - 135 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		R = P
	}
s:
	Fn27436(m, b, b+229, R, 1)
	a = m.M
	S = 128
t:
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(S)
	T = 1
	Fn27436(m, b, j+15, 135, T)
	a = m.M
	Fn27435(m, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+228))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b+224))) = 0
	goto e
r:
	Fn27435(m, b)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = Q
	R = Q
	goto s
q:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+229))))
	S = at ^ -128
	goto t
f:
	k = b + 224
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	w = au
	l = 0
u:
	if w == 136 {
		goto v
	}
	x = w
w:
	V = 136 - x
	W = l1 - l
	if uint32(V) < uint32(W) {
		goto x
	}
	n = W
y:
	Fn27437(m, b, l0+l, x, n)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	X = av + n
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	Y = l + n
	if uint32(Y) < uint32(l1) {
		w = X
		l = Y
		goto u
	}
	goto g
v:
	Fn27435(m, b)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	x = U
	goto w
x:
	n = V
	goto y
}
func Fn27542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, f, d, g, h, e, i, n, j, o, k, l, p, q int32
	if 2147483646 < uint32(l3) {
		goto a
	}
	if uint32(l1) <= uint32(l3<<1) {
		goto a
	}
	if l3 != 0 {
		goto b
	}
	l = 0
c:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l+l0))) = uint8(p)
	return
a:
	Fn27549(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = l0
	c = l2
	f = l3
e:
	d = 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = g & 15
	e = 8
	i = 65526
	n = int32(uint32(h<<(uint(e)%32)+(h+i)&55552+22272) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(n)
	j = int32(uint32(g) >> 4)
	o = j + int32(uint32(j+i)>>(uint(e)%32))&217 + 87
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o)
	k = f - d
	if k != 0 {
		b = b + 2
		c = c + d
		f = k
		goto e
	}
	l = l3 << 1
	goto c
d:
	return
}
func Fn27550(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, g, h, c, o, d, p, q, r, e, i, f, j, s, t int32
	var k, l int32
	n = m.G0
	b = n - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	if l1 == 0 {
		goto a
	}
	g = l1 & 3
	h = 0
	if 4 <= uint32(l1) {
		goto b
	}
	i = h
c:
	f = i
	j = g
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(s+f))) = uint8(t)
	k = 1
	l = j - k
	if l != 0 {
		f = f + k
		j = l
		goto d
	}
a:
	return
b:
	c = h
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(o+c))) = uint8(d)
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(p+c+1))) = uint8(d)
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(q+c+2))) = uint8(d)
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(r+c+3))) = uint8(d)
	e = c + 4
	if l1&-4 != e {
		c = e
		goto e
	}
	if g == 0 {
		goto a
	}
	i = e
	goto c
}
func Fn27584(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, f, b, d, h, i, j, k, l, g int32
	if 4294967295 < uint64(l1) {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	f = Fn28044(m, 24)
	a = m.M
	if f == 0 {
		goto a
	}
	b = f
	d = l2
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(base.B2i32(l2 == 0))
	i = Fn27655(m, l0, d, l1, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if i < 0 {
		goto e
	}
	g = b
f:
	return g
a:
	if l3 != 0 {
		goto g
	}
h:
	return 0
b:
	c = Fn28044(m, base.I32_wrap_i64(l1))
	a = m.M
	if c == 0 {
		goto a
	}
	e = Fn28044(m, 24)
	a = m.M
	if e != 0 {
		b = e
		d = c
		goto c
	}
	Fn28045(m, c)
	a = m.M
	goto a
d:
	return 0
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if k == 1 {
		goto i
	}
j:
	Fn28045(m, b)
	a = m.M
	g = 0
	goto f
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, l)
	a = m.M
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 14
	goto h
}
func Fn27602(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, e, f int32
	var d int64
	a = Fn28044(m, 104)
	b = m.M
	if a != 0 {
		if l0 != 0 {
			base.MemoryCopy(m, a, l0, int32(104))
		} else {
			d = 0
			*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
			*(*int64)(unsafe.Add(b, uint32(a)+20)) = d
			*(*int32)(unsafe.Add(b, uint32(a)+16)) = -1
			c = 0
			*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(c)
			*(*int32)(unsafe.Add(b, uint32(a)+8)) = 656191
			e = 1
			*(*uint16)(unsafe.Add(b, uint32(a)+6)) = uint16(e)
			*(*uint8)(unsafe.Add(b, uint32(a)+4)) = uint8(c)
			*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
			*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
			*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
			*(*uint16)(unsafe.Add(b, uint32(a)+64)) = uint16(c)
			*(*int32)(unsafe.Add(b, uint32(a)+88)) = c
			*(*uint16)(unsafe.Add(b, uint32(a)+84)) = uint16(c)
			*(*int32)(unsafe.Add(b, uint32(a)+80)) = c
			*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
			*(*int32)(unsafe.Add(b, uint32(a)+68)) = -2118778880
		}
		f = 1
		*(*uint8)(unsafe.Add(b, uint32(a)+5)) = uint8(f)
		*(*int32)(unsafe.Add(b, uint32(a))) = 0
	} else {
	}
	return a
}
func Fn27801(m *base.Module) {
	a := m.M
	var o, c, p, g, e, q, f, h, i, j, k, d, b, r, s, l int32
	var n int64
	o = m.G0
	c = o - 16
	m.G0 = c
	p = m.Wasi_snapshot_preview1.Environ_sizes_get(m, c+12, c+8)
	a = m.M
	if p&65535 == 0 {
		goto e
	}
f:
	Fn27787(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[176])) = l
	m.G0 = c + 16
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto g
	}
	e = g + 1
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = Fn28044(m, q)
	a = m.M
	if f == 0 {
		goto c
	}
	h = 4
	i = 0
	if e == i {
		d = i
		goto d
	}
	n = base.I64_extend_i32_u(e) * base.I64_extend_i32_u(h)
	j = base.I32_wrap_i64(n)
	if uint32(e|h) < 65536 {
		d = j
		goto d
	}
	if base.I32_wrap_i64(int64(uint64(n)>>32)) != 0 {
		goto h
	}
	k = j
i:
	d = k
d:
	b = Fn28044(m, d)
	a = m.M
	if b == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if r&3 == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), d)
a:
	if b != 0 {
		goto j
	}
	Fn28045(m, f)
	a = m.M
c:
	Fn27787(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = 25711548
	goto b
j:
	s = m.Wasi_snapshot_preview1.Environ_get(m, b, f)
	a = m.M
	if s&65535 == 0 {
		l = b
		goto b
	}
	Fn28045(m, f)
	a = m.M
	Fn28045(m, b)
	a = m.M
	goto f
h:
	k = -1
	goto i
}
func Fn27808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, d, e, f, k, b, l, n, g, o, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = Fn27799(m, l0, c+12, 25711556, 25711560, 1)
	a = m.M
	e = -1
	if d == e {
		*(*int32)(unsafe.Add(a, _consts[23])) = 44
		i = e
	} else {
		f = *(*int32)(unsafe.Add(a, _consts[194]))
		k = m.G0
		b = k - 16
		m.G0 = b
		l = Fn28022(m, f)
		a = m.M
		n = m.Wasi_snapshot_preview1.Path_readlink(m, d, f, l, l1, l2, b+12)
		a = m.M
		g = n & 65535
		if g != 0 {
			*(*int32)(unsafe.Add(a, _consts[23])) = g
			h = -1
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(b)+12))
			h = o
		}
		m.G0 = b + 16
		i = h
	}
	m.G0 = c + 16
	return i
}
func Fn27890(m *base.Module, l0 float64) float64 {
	var b, B, o, C, p, q, a, j, g, r, s, t, c, u, v, k float64
	var w, l, d, x, h, e, y float64
	var z, f, A int64
	var n, i int32
	b = base.F64_abs(l0)
	z = base.I64_reinterpret_f64(l0)
	n = base.I32_wrap_i64(int64(uint64(z)>>52)) & 2047
	if 1049 <= uint32(n) {
		goto f
	}
	if 1024 <= uint32(n) {
		goto g
	}
	if uint32(n) < 997 {
		e = b
		goto a
	}
	p = base.F64_mul(l0, l0)
	q = float64(1)
	a = base.F64_add(b, base.F64_div(p, base.F64_add(base.F64_sqrt(base.F64_add(p, q)), q)))
	j = float64(0)
	f = base.I64_reinterpret_f64(a)
	if f <= 4601133429810003967 {
		goto h
	}
	if uint64(f) <= 9218868437227405311 {
		goto c
	}
	h = a
b:
	e = h
a:
	if z < 0 {
		goto i
	}
	y = e
j:
	return y
f:
	B = Fn27910(m, b)
	e = base.F64_add(B, float64(0.6931471805599453))
	goto a
g:
	o = float64(1)
	C = Fn27910(m, base.F64_add(base.F64_add(b, b), base.F64_div(o, base.F64_add(b, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), o))))))
	e = C
	goto a
d:
	h = x
	goto b
e:
	k = base.F64_div(c, base.F64_add(c, float64(2)))
	w = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	l = base.F64_mul(k, k)
	d = base.F64_mul(l, l)
	x = base.F64_add(base.F64_mul(u, float64(0.6931471803691238)), base.F64_add(c, base.F64_sub(base.F64_add(base.F64_mul(k, base.F64_add(w, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(l, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), v), w)))
	goto d
c:
	g = base.F64_add(a, float64(1))
	A = base.I64_reinterpret_f64(g)
	i = base.I32_wrap_i64(int64(uint64(A)>>32)) + 614242
	if uint32(i) <= 1129316351 {
		goto k
	}
	s = j
l:
	t = base.F64_convert_i32_s(int32(uint32(i)>>20) - 1023)
	c = base.F64_add(base.F64_reinterpret_i64(A&4294967295|base.I64_extend_i32_u(i&1048575+1072079006)<<32), float64(-1))
	u = t
	v = base.F64_add(base.F64_mul(t, float64(1.9082149292705877e-10)), s)
	goto e
h:
	if 13830554455654793216 <= uint64(f) {
		goto m
	}
	if uint32(base.I32_wrap_i64(int64(uint64(f)>>31))) < 2034237440 {
		goto n
	}
	if 13822319959671308288 <= uint64(f) {
		goto c
	}
	c = a
	u = j
	v = j
	goto e
m:
	if base.F64_eq(a, float64(-1)) != 0 {
		x = math.Float64frombits(uint64(0xfff0000000000000))
		goto d
	}
	h = base.F64_div(base.F64_sub(a, a), float64(0))
	goto b
n:
	h = a
	goto b
k:
	if 1074790399 < uint32(i) {
		goto o
	}
	r = base.F64_sub(a, base.F64_add(g, float64(-1)))
p:
	s = base.F64_div(r, g)
	goto l
o:
	r = base.F64_add(base.F64_sub(a, g), float64(1))
	goto p
i:
	y = base.F64_neg(e)
	goto j
}
func Fn27918(m *base.Module, l0 float64, l1 int32) float64 {
	var c, d, a float64
	var e, f, g, h, b int32
	if 1024 <= l1 {
		c = base.F64_mul(l0, float64(8.98846567431158e+307))
		if uint32(l1) < 2047 {
			a = c
			b = l1 - 1023
		} else {
			e = 3069
			if uint32(e) <= uint32(l1) {
				f = e
			} else {
				f = l1
			}
			a = base.F64_mul(c, float64(8.98846567431158e+307))
			b = f - 2046
		}
	} else {
		if -1023 < l1 {
			a = l0
			b = l1
		} else {
			d = base.F64_mul(l0, float64(2.004168360008973e-292))
			if 4294965304 < uint32(l1) {
				a = d
				b = l1 + 969
			} else {
				g = -2960
				if uint32(l1) <= uint32(g) {
					h = g
				} else {
					h = l1
				}
				a = base.F64_mul(d, float64(2.004168360008973e-292))
				b = h + 1938
			}
		}
	}
	return base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52))
}
func Fn27925(m *base.Module, l0 float32) float32 {
	var i, d, U, y, z, V, a, F, W, v, X, Y, Z, o, aa, ab float32
	var G, ac, ad, ae, H, j, e, af, A, B, ag, b, I, ah, w, ai float32
	var aj, ak, p, al, am, J, an, ao, ap, K, g, f, aq, C, D, ar float32
	var c, L, as, x, at, au, av, q, aw, ax, M, ay, az, aA, N, h float32
	var r, aB float32
	var E, O, s, aC, P, k, aD, Q, t, aE, R, l, aF, S, u, aG int32
	var T, n, aH int32
	i = base.F32_abs(l0)
	E = base.I32_reinterpret_f32(i)
	if 1057791829 <= uint32(E) {
		goto n
	}
	if 1048757625 <= uint32(E) {
		goto o
	}
	if uint32(E) < 8388608 {
		r = i
		goto d
	}
	f = base.F32_mul(i, float32(-2))
	S = base.I32_reinterpret_f32(f)
	u = S & 2147483647
	if 1100331076 <= uint32(u) {
		goto p
	}
	if uint32(u) < 1051816473 {
		goto q
	}
	if 1065686417 < uint32(u) {
		goto e
	}
	if 0 <= S {
		goto r
	}
	T = -1
	C = float32(-9.058001e-06)
	D = base.F32_add(f, float32(0.6931381))
f:
	ar = base.F32_sub(D, C)
	c = ar
	n = T
	L = base.F32_sub(base.F32_sub(D, ar), C)
s:
	as = base.F32_mul(c, float32(0.5))
	x = base.F32_mul(c, as)
	at = base.F32_add(base.F32_mul(x, base.F32_add(base.F32_mul(x, float32(0.001580717)), float32(-0.033333212))), float32(1))
	au = base.F32_sub(float32(3), base.F32_mul(at, as))
	av = base.F32_mul(x, base.F32_div(base.F32_sub(at, au), base.F32_sub(float32(6), base.F32_mul(c, au))))
	if n == 0 {
		goto t
	}
	q = base.F32_sub(base.F32_sub(base.F32_mul(c, base.F32_sub(av, L)), L), x)
	switch n + 1 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	aH = n << 23
	ax = base.F32_reinterpret_i32(aH + 1065353216)
	if 57 <= uint32(n) {
		goto w
	}
	az = base.F32_reinterpret_i32(1065353216 - aH)
	if uint32(n) <= 22 {
		goto x
	}
	aA = base.F32_add(base.F32_sub(c, base.F32_add(q, az)), float32(1))
y:
	N = base.F32_mul(aA, ax)
g:
	h = N
a:
	r = base.F32_div(base.F32_neg(h), base.F32_add(h, float32(2)))
d:
	if base.I32_reinterpret_f32(l0) < 0 {
		goto z
	}
	aB = r
A:
	return aB
n:
	if 1092616193 <= uint32(E) {
		goto B
	}
	d = base.F32_add(i, i)
	O = base.I32_reinterpret_f32(d)
	s = O & 2147483647
	if 1100331076 <= uint32(s) {
		goto C
	}
	if uint32(s) < 1051816473 {
		goto D
	}
	if 1065686417 < uint32(s) {
		goto h
	}
	if 0 <= O {
		goto E
	}
	P = -1
	y = float32(-9.058001e-06)
	z = base.F32_add(d, float32(0.6931381))
i:
	V = base.F32_sub(z, y)
	a = V
	k = P
	F = base.F32_sub(base.F32_sub(z, V), y)
F:
	W = base.F32_mul(a, float32(0.5))
	v = base.F32_mul(a, W)
	X = base.F32_add(base.F32_mul(v, base.F32_add(base.F32_mul(v, float32(0.001580717)), float32(-0.033333212))), float32(1))
	Y = base.F32_sub(float32(3), base.F32_mul(X, W))
	Z = base.F32_mul(v, base.F32_div(base.F32_sub(X, Y), base.F32_sub(float32(6), base.F32_mul(a, Y))))
	if k == 0 {
		goto G
	}
	o = base.F32_sub(base.F32_sub(base.F32_mul(a, base.F32_sub(Z, F)), F), v)
	switch k + 1 {
	case 0:
		goto H
	default:
	case 2:
		goto I
	}
	aD = k << 23
	ab = base.F32_reinterpret_i32(aD + 1065353216)
	if 57 <= uint32(k) {
		goto J
	}
	ad = base.F32_reinterpret_i32(1065353216 - aD)
	if uint32(k) <= 22 {
		goto K
	}
	ae = base.F32_add(base.F32_sub(a, base.F32_add(o, ad)), float32(1))
L:
	H = base.F32_mul(ae, ab)
j:
	j = H
b:
	r = base.F32_sub(float32(1), base.F32_div(float32(2), base.F32_add(j, float32(2))))
	goto d
B:
	r = base.F32_add(base.F32_div(float32(0), i), float32(1))
	goto d
D:
	if uint32(s) < 855638016 {
		H = d
		goto j
	}
	a = d
	k = 0
	F = float32(0)
	goto F
h:
	aC = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(d, float32(1.442695)), base.F32_copysign(float32(0.5), d)))
	U = base.F32_convert_i32_s(aC)
	P = aC
	y = base.F32_mul(U, float32(9.058001e-06))
	z = base.F32_add(d, base.F32_mul(U, float32(-0.6931381)))
	goto i
C:
	if 2139095040 < uint32(s) {
		H = d
		goto j
	}
	if O < 0 {
		goto M
	}
	if uint32(s) < 1118925336 {
		goto h
	}
	j = base.F32_mul(d, float32(1.7014118e+38))
	goto b
M:
	j = float32(-1)
	goto b
E:
	P = 1
	y = float32(9.058001e-06)
	z = base.F32_add(d, float32(-0.6931381))
	goto i
G:
	j = base.F32_sub(a, base.F32_sub(base.F32_mul(a, Z), v))
	goto b
I:
	if base.F32_lt(a, float32(-0.25)) != 0 {
		goto N
	}
	aa = base.F32_sub(a, o)
	j = base.F32_add(base.F32_add(aa, aa), float32(1))
	goto b
H:
	j = base.F32_add(base.F32_mul(base.F32_sub(a, o), float32(0.5)), float32(-0.5))
	goto b
N:
	j = base.F32_mul(base.F32_sub(o, base.F32_add(a, float32(0.5))), float32(-2))
	goto b
J:
	G = base.F32_add(base.F32_sub(a, o), float32(1))
	if k == 128 {
		goto O
	}
	ac = base.F32_mul(G, ab)
P:
	j = base.F32_add(ac, float32(-1))
	goto b
O:
	ac = base.F32_mul(base.F32_add(G, G), float32(1.7014118e+38))
	goto P
K:
	ae = base.F32_add(base.F32_sub(float32(1), ad), base.F32_sub(a, o))
	goto L
o:
	e = base.F32_add(i, i)
	Q = base.I32_reinterpret_f32(e)
	t = Q & 2147483647
	if 1100331076 <= uint32(t) {
		goto Q
	}
	if uint32(t) < 1051816473 {
		goto R
	}
	if 1065686417 < uint32(t) {
		goto k
	}
	if 0 <= Q {
		goto S
	}
	R = -1
	A = float32(-9.058001e-06)
	B = base.F32_add(e, float32(0.6931381))
l:
	ag = base.F32_sub(B, A)
	b = ag
	l = R
	I = base.F32_sub(base.F32_sub(B, ag), A)
T:
	ah = base.F32_mul(b, float32(0.5))
	w = base.F32_mul(b, ah)
	ai = base.F32_add(base.F32_mul(w, base.F32_add(base.F32_mul(w, float32(0.001580717)), float32(-0.033333212))), float32(1))
	aj = base.F32_sub(float32(3), base.F32_mul(ai, ah))
	ak = base.F32_mul(w, base.F32_div(base.F32_sub(ai, aj), base.F32_sub(float32(6), base.F32_mul(b, aj))))
	if l == 0 {
		goto U
	}
	p = base.F32_sub(base.F32_sub(base.F32_mul(b, base.F32_sub(ak, I)), I), w)
	switch l + 1 {
	case 0:
		goto V
	default:
	case 2:
		goto W
	}
	aF = l << 23
	am = base.F32_reinterpret_i32(aF + 1065353216)
	if 57 <= uint32(l) {
		goto X
	}
	ao = base.F32_reinterpret_i32(1065353216 - aF)
	if uint32(l) <= 22 {
		goto Y
	}
	ap = base.F32_add(base.F32_sub(b, base.F32_add(p, ao)), float32(1))
Z:
	K = base.F32_mul(ap, am)
m:
	g = K
c:
	r = base.F32_div(g, base.F32_add(g, float32(2)))
	goto d
R:
	if uint32(t) < 855638016 {
		K = e
		goto m
	}
	b = e
	l = 0
	I = float32(0)
	goto T
k:
	aE = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(e, float32(1.442695)), base.F32_copysign(float32(0.5), e)))
	af = base.F32_convert_i32_s(aE)
	R = aE
	A = base.F32_mul(af, float32(9.058001e-06))
	B = base.F32_add(e, base.F32_mul(af, float32(-0.6931381)))
	goto l
Q:
	if 2139095040 < uint32(t) {
		K = e
		goto m
	}
	if Q < 0 {
		goto aa
	}
	if uint32(t) < 1118925336 {
		goto k
	}
	g = base.F32_mul(e, float32(1.7014118e+38))
	goto c
aa:
	g = float32(-1)
	goto c
S:
	R = 1
	A = float32(9.058001e-06)
	B = base.F32_add(e, float32(-0.6931381))
	goto l
U:
	g = base.F32_sub(b, base.F32_sub(base.F32_mul(b, ak), w))
	goto c
W:
	if base.F32_lt(b, float32(-0.25)) != 0 {
		goto ab
	}
	al = base.F32_sub(b, p)
	g = base.F32_add(base.F32_add(al, al), float32(1))
	goto c
V:
	g = base.F32_add(base.F32_mul(base.F32_sub(b, p), float32(0.5)), float32(-0.5))
	goto c
ab:
	g = base.F32_mul(base.F32_sub(p, base.F32_add(b, float32(0.5))), float32(-2))
	goto c
X:
	J = base.F32_add(base.F32_sub(b, p), float32(1))
	if l == 128 {
		goto ac
	}
	an = base.F32_mul(J, am)
ad:
	g = base.F32_add(an, float32(-1))
	goto c
ac:
	an = base.F32_mul(base.F32_add(J, J), float32(1.7014118e+38))
	goto ad
Y:
	ap = base.F32_add(base.F32_sub(float32(1), ao), base.F32_sub(b, p))
	goto Z
q:
	if uint32(u) < 855638016 {
		N = f
		goto g
	}
	c = f
	n = 0
	L = float32(0)
	goto s
e:
	aG = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(f, float32(1.442695)), base.F32_copysign(float32(0.5), f)))
	aq = base.F32_convert_i32_s(aG)
	T = aG
	C = base.F32_mul(aq, float32(9.058001e-06))
	D = base.F32_add(f, base.F32_mul(aq, float32(-0.6931381)))
	goto f
p:
	if 2139095040 < uint32(u) {
		N = f
		goto g
	}
	if S < 0 {
		goto ae
	}
	if uint32(u) < 1118925336 {
		goto e
	}
	h = base.F32_mul(f, float32(1.7014118e+38))
	goto a
ae:
	h = float32(-1)
	goto a
r:
	T = 1
	C = float32(9.058001e-06)
	D = base.F32_add(f, float32(-0.6931381))
	goto f
t:
	h = base.F32_sub(c, base.F32_sub(base.F32_mul(c, av), x))
	goto a
v:
	if base.F32_lt(c, float32(-0.25)) != 0 {
		goto af
	}
	aw = base.F32_sub(c, q)
	h = base.F32_add(base.F32_add(aw, aw), float32(1))
	goto a
u:
	h = base.F32_add(base.F32_mul(base.F32_sub(c, q), float32(0.5)), float32(-0.5))
	goto a
af:
	h = base.F32_mul(base.F32_sub(q, base.F32_add(c, float32(0.5))), float32(-2))
	goto a
w:
	M = base.F32_add(base.F32_sub(c, q), float32(1))
	if n == 128 {
		goto ag
	}
	ay = base.F32_mul(M, ax)
ah:
	h = base.F32_add(ay, float32(-1))
	goto a
ag:
	ay = base.F32_mul(base.F32_add(M, M), float32(1.7014118e+38))
	goto ah
x:
	aA = base.F32_add(base.F32_sub(float32(1), az), base.F32_sub(c, q))
	goto y
z:
	aB = base.F32_neg(r)
	goto A
}
func Fn27964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, c, e, f, b, g, o, p, q, h, r, i, s, j, t int32
	var d, k, u int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != b {
		goto e
	}
	h = e
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, r, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 0 <= i {
		d = i
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t | 32
	d = j
b:
	k = d
g:
	u = m.G0
	m.G0 = u + 32
	return k
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = l2
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	g = f - b
	o = Fn27964(m, l0, b, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if uint32(o) < uint32(g) {
		d = 0
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = q
	goto f
a:
	return 0
}
func Fn27995(m *base.Module, l0 int32) int64 {
	f := m.M
	var g, h, i, c, j int64
	var b, a, d, k, l, n, u, o, p, q, r, e, s, v, t int32
	g = 0
	b = l0
a:
	a = b + 1
	d = int32(*(*int8)(unsafe.Add(f, uint32(b))))
	k = d & 255
	if k == 32 {
		b = a
		goto a
	}
	if 4294967290 < uint32(d-14) {
		b = a
		goto a
	}
	l = 1
	switch k - 43 {
	case 0:
		n = l
		goto b
	default:
	case 2:
		goto c
	}
	o = a - 1
	p = d
	q = l
d:
	r = p - 48
	if uint32(r) <= 9 {
		goto e
	}
	c = g
f:
	if q != 0 {
		goto g
	}
	j = c
h:
	return j
b:
	u = int32(*(*int8)(unsafe.Add(f, uint32(a))))
	o = a
	p = u
	q = n
	goto d
c:
	n = 0
	goto b
e:
	e = o + 1
	s = r
	h = g
i:
	i = h*10 - base.I64_extend_i32_u(s)
	v = int32(*(*int8)(unsafe.Add(f, uint32(e))))
	t = v - 48
	if uint32(t) < 10 {
		e = e + 1
		s = t
		h = i
		goto i
	}
	c = i
	goto f
g:
	j = 0 - c
	goto h
}
