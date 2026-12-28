//go:build !arm64 && !amd64

package p182

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p181"
	"math"
	"unsafe"
)

func Fn152(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, i, j, 0, g, h)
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
	t = Fn9569(m, l1, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v - 8
	w = Fn153(m, b+12, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	k = 0
	Fn11869(m, k, 8491618, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
c:
	d = 1
	Fn9524(m, d, d)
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
func Fn154(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, i, j, 0, g, h)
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
	t = Fn9569(m, l1, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v - 8
	w = Fn153(m, b+12, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	k = 0
	Fn11869(m, k, 8491706, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
c:
	d = 1
	Fn9524(m, d, d)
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
func Fn157(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, h, j, 0, i, g)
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
	u = Fn153(m, b+12, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	Fn158(m, k, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
c:
	d = 1
	Fn9524(m, d, d)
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
	Fn11869(m, n, 8491618, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn160(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, h, j, 0, i, g)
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
	u = Fn153(m, b+12, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	Fn158(m, k, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
c:
	d = 1
	Fn9524(m, d, d)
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
	Fn11869(m, n, 8491706, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn171(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9542(m, b, h)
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
	Fn9525(m, j, l, 0, n, k)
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
	x = Fn170(m, p, c+o, w, 1)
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
	Fn9524(m, g, g)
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
func Fn175(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9561(m, f, d, 9066408, b)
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
	Fn176(m, l, n, 0)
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
func Fn177(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9561(m, f, d, 9066408, b)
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
	Fn176(m, l, n, 1)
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
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if g == 8 {
		goto b
	}
	d = 0
c:
	j = Fn9561(m, f, d, 9066408, b)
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
	Fn181(m, l, n)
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
func Fn285(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn364(m *base.Module) int32 {
	a := m.M
	var f, c, b, g, h, d, i, e, j, k, l, n int32
	f = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if f == 0 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = c
	*(*int32)(unsafe.Add(a, _consts[10])) = c
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	b = *(*int32)(unsafe.Add(a, _consts[12]))
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	if e != 0 {
		goto g
	}
h:
	Fn12203(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = 8775
	*(*int32)(unsafe.Add(a, _consts[7])) = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = 0
	goto d
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	d = h - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	goto f
a:
	return 0
g:
	Fn11516(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn9438(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 0
	goto h
}
func Fn409(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	e = Fn11641(m, l0)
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
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	d = base.B2i32(k == l)
	goto e
f:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o-8)))
	return p
b:
	f = Fn515(m, b, l2, l3, l4)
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
	Fn9438(m, b)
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
	Fn27978(m, b)
	a = m.M
	return f
}
func Fn761(m *base.Module) int32 {
	a := m.M
	var f, g, h, i, j, k, l, n, b, o, p, q, c, r, s, d int32
	var t, e int32
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if g != 1 {
		e = 0
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if h != 7 {
		goto d
	}
e:
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	b = Fn11250(m, n, 9096932, 20)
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
	r = Fn27963(m, c, 8628017)
	a = m.M
	if r != 0 {
		goto h
	}
	s = Fn27963(m, c, 8790863)
	a = m.M
	if s == 0 {
		goto a
	}
	d = 15
i:
	*(*int32)(unsafe.Add(a, _consts[16])) = d
a:
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	e = t
c:
	return e
d:
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+292))
	k = Fn9854(m, j)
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
	Fn11638(m, b)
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
func Fn807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn13309(m, o, e, c)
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
	Fn806(m, l0, c, 8948362)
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
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, d, c, r, j, e, f, g, k, l, n, h, o, i int32
	var s, t, u, v, w, x int32
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn11869(m, 0, 9031126, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
g:
	m.G0 = b + 16
	return
b:
	Fn11565(m, l0, l1, l2)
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
func Fn970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
		i = 8710061
	}
s:
	b = i
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn8924(m, 0, 8192, 8801808, d)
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
	i = 8704188
	goto s
m:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b = 8493834
	goto a
q:
	b = 8894789
	goto a
p:
	b = 8890053
	goto a
j:
	b = 8414624
	goto a
o:
	b = 8837936
	goto a
n:
	b = 8838188
	goto a
l:
	b = 8868385
	goto a
i:
	b = 8757634
	goto a
h:
	b = 8493975
	goto a
g:
	b = 8459706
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
func Fn971(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, d, k, b, l, n, e, f, g, c, o, h, i, p int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 1 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if n == 6 {
		goto d
	}
	i = 0
	Fn970(m, l0+48, l1, 604, i, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
c:
	d = 1
	Fn9524(m, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn9525(m, 1, b, b, b, b)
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
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((o|32-97)&255) < 26 {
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
	h = c + 1
	if uint32(h) < uint32(g+f) {
		c = h
		goto g
	}
	goto b
	goto b
}
func Fn1164(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, e, k, l, n, o, p, f, q int32
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	i = Fn9560(m, h, 8701689, b+16)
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
	f = Fn1165(m, o, d, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 32
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn11869(m, 0, 9034556, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
}
func Fn1166(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, e, k, l, n, o, p, f, q, r int32
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	i = Fn9560(m, h, 8701689, b+16)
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
	f = Fn1165(m, o, d, p)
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
	Fn11869(m, 0, 9034556, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	Fn1201(m, 13, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, i, d, j, e, k, l, b, c, n, h, o, p, q int32
	f = 0
	if l0 == f {
		d = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		d = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	d = i
b:
	if d == 0 {
		goto c
	}
	e = Fn12485(m, d, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	b = Fn27955(m, e)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	m.T0[p].(func(*base.Module, int32))(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
c:
	Fn1201(m, 11, 1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return -1
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	l = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	return 0
e:
	base.MemoryCopy(m, h, e, b)
	goto f
}
func Fn1223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, c, d, e, l, n, o, f, p, q, g, r int32
	var s, t, u int32
	_ = t
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	j = Fn9560(m, i, 8580241, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = c - 16
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = Fn1218(m, d, f, p, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c-12)))
	t = Fn1222(m, f, g, s)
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
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn11869(m, 0, 9034556, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1262(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, c, i, j, y, z, e, k, A, B, f, l int32
	var C, D, n, o, p, E, d, g, h, F, G, H, I, q, r, s int32
	var t, J, K, L, N, O int32
	u = m.G0
	b = u - 48
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	w = Fn9560(m, v, 9039558, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 11 {
		goto f
	}
	e = i
g:
	if e == 10 {
		goto h
	}
	f = e
i:
	if f == 9 {
		goto j
	}
	n = f
k:
	o = -1
	if n != 8 {
		g = o
		goto d
	}
	p = 8
	E = Fn11669(m, c+16, p, 8883341, p)
	a = m.M
	if E != 0 {
		g = o
		goto d
	}
	d = 4
c:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = d
	g = 0
d:
	if g != 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1263(m, l0, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
f:
	j = 11
	y = Fn11669(m, c+16, j, 8674161, j)
	a = m.M
	if y == 0 {
		d = 1
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = z
	goto g
h:
	k = 10
	A = Fn11669(m, c+16, k, 8674150, k)
	a = m.M
	if A == 0 {
		d = 2
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = B
	goto i
j:
	l = 9
	C = Fn11669(m, c+16, l, 8883684, l)
	a = m.M
	if C == 0 {
		d = 3
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = D
	goto k
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if F == 0 {
		goto m
	}
	q = 12
	r = *(*int32)(unsafe.Add(a, uint32(h-q)))
	if r != 0 {
		goto n
	}
e:
	t = 9908232
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	Fn1201(m, q, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
m:
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	Fn11869(m, 0, 9034556, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
n:
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s != 0 {
		t = s
		goto o
	}
	goto e
	goto e
}
func Fn1293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, h, i, d, j, k, l, b, n, e, o, p, q, r int32
	var s, t, u, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto c
	}
	u = Fn11538(m, l0, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
c:
	g = 25637248
	h = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[24])) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, _consts[24]))
	j = *(*int32)(unsafe.Add(a, _consts[25]))
	if d == j {
		goto d
	}
	b = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 16
	n = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = n + 16
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	o = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (o - e) >> 4
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if r != 0 {
		goto b
	}
	return 0
d:
	Fn11217(m, g)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, _consts[24]))
		b = l
		goto e
	}
a:
	return 0
b:
	s = Fn11536(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
}
func Fn1316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, z, R, c, S, A, j, T, B, d, p, k, e, q, C, U int32
	var V, D, W, f, E, r, F, s, t, G, X, H, l, I, b, Y int32
	var u, n, g, v, J, Z, aa, K, ab, h, L, w, N, x, y, O int32
	var ac, P, o, ad, Q, ae int32
	i = 0
	if l0 == i {
		c = i
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
		c = i
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	c = R
g:
	if c == 0 {
		goto j
	}
	if c == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == 0 {
		goto h
	}
	j = A
k:
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if T == 1 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if B != 0 {
		j = B
		goto k
	}
h:
	d = 0
m:
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[26]))
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if e == k {
		f = k
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if p == q {
		goto n
	}
	if q&1 != 0 {
		goto o
	}
	C = q
p:
	if C != 0 {
		f = k
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = Fn12625(m, U, p)
	a = m.M
	if V == 0 {
		f = k
		goto b
	}
	D = 1
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if W != 0 {
		f = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	f = D
b:
	E = f
q:
	if E == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = 8708661
	if r == F {
		goto r
	}
	if r == 0 {
		goto s
	}
	s = r
	t = F
t:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if G != X {
		goto u
	}
	H = 1
	if G != 0 {
		s = s + H
		t = t + H
		goto t
	}
	l = 1
d:
	if l == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I == 0 {
		goto a
	}
	b = I
v:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Y != 1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[26]))
	n = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g == n {
		h = n
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if u == v {
		goto w
	}
	if v&1 != 0 {
		goto x
	}
	J = v
y:
	if J != 0 {
		h = n
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = Fn12625(m, Z, u)
	a = m.M
	if aa == 0 {
		h = n
		goto c
	}
	K = 1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ab != 0 {
		h = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	h = K
c:
	L = h
z:
	if L == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = 8948223
	if w == N {
		goto A
	}
	if w == 0 {
		goto B
	}
	x = w
	y = N
C:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if O != ac {
		goto D
	}
	P = 1
	if O != 0 {
		x = x + P
		y = y + P
		goto C
	}
	o = 1
f:
	if o == 0 {
		goto e
	}
	Fn1539(m, b, l1, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto i
	}
	return 0
j:
	Fn1201(m, 11, 1)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return -1
	}
i:
	return 0
a:
	Fn1539(m, i, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto i
	}
	return 0
l:
	d = j
	goto m
n:
	E = 1
	goto q
o:
	C = 0
	goto p
r:
	l = 1
	goto d
s:
	l = 0
	goto d
u:
	l = 0
	goto d
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q != 0 {
		b = Q
		goto v
	}
	goto a
w:
	L = 1
	goto z
x:
	J = 0
	goto y
A:
	o = 1
	goto f
B:
	o = 0
	goto f
D:
	o = 0
	goto f
}
func Fn1340(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn9560(m, g, 9051821, b)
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
	Fn1446(m, c, n, o, l1)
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
func Fn1377(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1201(m, 11, 1)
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
func Fn1387(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1555(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s = Fn12435(m, r, e, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn12447(m, b, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
e:
	Fn1201(m, 11, 1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return -1
	}
a:
	return 0
f:
	e = 9355702
	i = 0
	goto g
d:
	Fn12473(m, b, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
}
func Fn1528(m *base.Module, l0 int32) int32 {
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
	e = Fn9485(m, (ai-int32(uint32(aj^-1)>>30)&1)<<4+72)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	al = *(*int32)(unsafe.Add(a, _consts[27]))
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
	ap = 25533532
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A == 0 {
		goto k
	}
	q = A
l:
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	as = *(*int32)(unsafe.Add(a, _consts[29]))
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
	av = Fn27942(m, j+16, d+16, D)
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
	Fn11593(m, v, l0)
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
	az = *(*int32)(unsafe.Add(a, _consts[30]))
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
	aq = Fn11765(m, d)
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
func Fn1535(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, aj, e, ak, al, h, am, an, ao, x, ap, d, y, aq, ar, q int32
	var r, as, z, s, A, i, j, at, B, au, av, C, t, D, u, k int32
	var aw, E, F, ax, G, l, v, ay, H, az, aA, I, n, J, aB, f int32
	var g, K, aC, w, L, N, aD, O, aE, P, Q, R, o, S, p, T int32
	var U, V, W, X, Y, b, c, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	_, _ = ap, aq
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = Fn9485(m, (ai-int32(uint32(aj^-1)>>30)&1)<<4 - -64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	al = *(*int32)(unsafe.Add(a, _consts[27]))
	h = l0
g:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if am == 1 {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if x != 0 {
		h = x
		goto g
	}
j:
	ap = 25533532
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == 0 {
		goto k
	}
	q = y
l:
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	as = *(*int32)(unsafe.Add(a, _consts[29]))
	z = *(*int32)(unsafe.Add(a, uint32(r+(as|q)<<2)))
	if z == -1 {
		goto m
	}
	s = z + r
	A = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if A == d {
		u = s
		goto d
	}
	i = s
	j = A
n:
	at = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if at != q {
		goto a
	}
	if j == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B != au {
		goto a
	}
	av = Fn27942(m, j+16, d+16, B)
	a = m.M
	if av == 0 {
		u = i
		goto d
	}
a:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if C == -1 {
		goto o
	}
	t = C + r
	D = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if D != d {
		i = t
		j = D
		goto n
	}
	u = t
d:
	k = u
e:
	if k != 0 {
		goto p
	}
	E = 0
q:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	F = e + 16
	Fn11593(m, F, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = G
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == G {
		goto b
	}
	v = e + 48
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ay&2 == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if H == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, _consts[30]))
	aA = *(*int32)(unsafe.Add(a, uint32(az+H)))
	I = aA
r:
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	J = n + l<<4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aB != 1 {
		goto s
	}
	R = l & 3
	if R != 0 {
		goto t
	}
	X = v
	Y = n
u:
	if uint32((l-1)&268435455) < 3 {
		goto b
	}
	b = X
	c = Y
v:
	aH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	Z = 24
	aJ = *(*int64)(unsafe.Add(a, uint32(c+Z)))
	*(*int64)(unsafe.Add(a, uint32(b+Z))) = aJ
	aa = 16
	aK = *(*int64)(unsafe.Add(a, uint32(c+aa)))
	*(*int64)(unsafe.Add(a, uint32(b+aa))) = aK
	ab = 40
	aL = *(*int64)(unsafe.Add(a, uint32(c+ab)))
	*(*int64)(unsafe.Add(a, uint32(b+ab))) = aL
	ac = 32
	aM = *(*int64)(unsafe.Add(a, uint32(c+ac)))
	*(*int64)(unsafe.Add(a, uint32(b+ac))) = aM
	ad = 48
	aN = *(*int64)(unsafe.Add(a, uint32(c+ad)))
	*(*int64)(unsafe.Add(a, uint32(b+ad))) = aN
	ae = 56
	aO = *(*int64)(unsafe.Add(a, uint32(c+ae)))
	*(*int64)(unsafe.Add(a, uint32(b+ae))) = aO
	af = -64
	ag = c - af
	if ag != J {
		b = b - af
		c = ag
		goto v
	}
b:
	return e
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
	aq = Fn11765(m, d)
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
	E = aw
	goto q
f:
	I = l0 + 32
	goto r
s:
	f = v
	g = n
w:
	K = 4
	aC = *(*int32)(unsafe.Add(a, uint32(g+K)))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	L = 8
	N = *(*int32)(unsafe.Add(a, uint32(g+L)))
	*(*int32)(unsafe.Add(a, uint32(f+L))) = N
	*(*int32)(unsafe.Add(a, uint32(f+K))) = aC
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if N&65280 != 0 {
		goto x
	}
y:
	O = 12
	aE = *(*int32)(unsafe.Add(a, uint32(g+O)))
	*(*int32)(unsafe.Add(a, uint32(f+O))) = aE
	P = 16
	Q = g + P
	if Q != J {
		f = f + P
		g = Q
		goto w
	}
	goto b
x:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aD + 1
	goto y
t:
	o = v
	S = R
	p = n
z:
	aF = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aG
	T = 16
	U = o + T
	V = p + T
	W = S - 1
	if W != 0 {
		o = U
		S = W
		p = V
		goto z
	}
	X = U
	Y = V
	goto u
}
func Fn1591(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn1592(m, i, c)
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
	Fn1584(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	Fn1593(m, e)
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
	Fn9525(m, 10, c, d, d, d)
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
	v = Fn11283(m, e, g, b)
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
func Fn1712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, b, i, n, o, c, p, q, r, s, j, t, u, v, e int32
	var w, x, f, k, y, g, z, A, h int32
	_ = z
	d = 0
	l = m.G0
	b = l - 160
	m.G0 = b
	i = l1 + 16
	n = Fn9259(m, i, b+156, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		h = d
		goto b
	}
	c = Fn9264(m, i, 8990680, 8, 0, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		h = d
		goto b
	}
	q = Fn9242(m, c, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
g:
	j = Fn1763(m, l0, c)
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
	Fn8924(m, k, 2, 8561717, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = k
c:
	z = Fn9230(m, c, 3)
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
		g = 8396814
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
	f = 8684992
	goto e
k:
	f = 0
	goto e
}
func Fn1752(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn9486(m, f, d)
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
	s = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn1744(m, l0, s, 8539958, b)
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
	o = Fn9485(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = o
		goto e
	}
a:
	return 0
}
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, f, d, g, h, i int32
	var c int64
	_ = h
	e = m.G0
	a = e - 256
	m.G0 = a
	base.MemoryFill(m, a+32, int32(0), int32(224))
	Fn1817(m, l0, l1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+62)) = uint8(d)
	g = 257
	*(*uint16)(unsafe.Add(b, uint32(a)+38)) = uint16(g)
	*(*uint8)(unsafe.Add(b, uint32(a)+60)) = uint8(d)
	*(*uint8)(unsafe.Add(b, uint32(a)+34)) = uint8(d)
	c = 72340172838076673
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	if l1&32 != 0 {
		goto b
	}
c:
	h = Fn1818(m, l0, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = a + 256
		return 0
	}
a:
	return 0
b:
	base.MemoryFill(m, a+127, int32(1), int32(129))
	goto c
}
func Fn2367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			Fn26912(m, d, d, a+12, l0, c, -1, a+8)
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
func Fn2416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, o, p, e, c int32
	var f float64
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[32]))
	if h != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[33]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 0 < j {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[34]))
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		c = d
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o == 5 {
		goto d
	}
	Fn11632(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e < 0 {
		goto e
	}
	c = base.B2i32(e != 0)
a:
	m.G0 = b + 16
	return c
c:
	c = d
	goto a
b:
	return 0
d:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(f, float64(0)) == 0 {
		c = base.F64_gt(f, float64(0))
		goto a
	}
	c = -1
	goto a
e:
	c = -1
	goto a
}
func Fn2489(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, b, j, k, l, n, d, o, p, q, e, r, f, g, s int32
	var t, u, h int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2371(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if l == 8 {
		goto c
	}
	d = 0
d:
	o = Fn9561(m, k, d, 9067766, b)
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
	Fn2371(m, e-32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e-24)))
	if f == 0 {
		goto e
	}
	t = Fn24945(m, f)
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
	Fn11869(m, g, 8597651, g)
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
func Fn2543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, b, f, d, g, p, h, c, q, r, s, i, t, u, j int32
	var k, v, w, l, x, n int32
	e = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, _consts[36]))
	if f == e {
		goto b
	}
	h = f
c:
	c = Fn24971(m, h, b+12)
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
	g = Fn26019(m, d, d, d, b+12)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, _consts[36])) = g
		h = g
		goto c
	}
a:
	return 0
d:
	Fn26020(m, c, l0, l1, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	t = Fn26023(m, c)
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
	Fn23931(m, c)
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
	v = Fn26023(m, c)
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
func Fn2632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, b, j, k, l, n, d, o, p, q, e, r, f, g, s int32
	var t, h int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2371(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if l == 8 {
		goto c
	}
	d = 0
d:
	o = Fn9561(m, k, d, 9067766, b)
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
	Fn2371(m, e-16)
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
	Fn11869(m, g, 8621991, g)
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
func Fn2704(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, f, p, c, g, q, d, h, i, j, r, e, k, s int32
	var b, t int32
	var u int64
	Fn2371(m, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2371(m, f-16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if c == 0 {
		goto d
	}
	d = c + 48
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if h&65280 == 0 {
		b = d
		goto b
	}
	if h&255 == 10 {
		goto e
	}
	e = d
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	b = e
b:
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	return
a:
	return
c:
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
d:
	g = 0
	Fn11869(m, g, 8585756, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if r == 0 {
		b = j
		goto b
	}
	e = j
	goto f
}
func Fn2810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, g, b, h, c, q, i, r, s, d, e, t, u, D, j int32
	var v, k, E, l, F, G, w, H, f, x, y, I, z, n, J, K int32
	var L, A, N, B, C, O, P int32
	_, _ = F, K
	o = 8788201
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
	F = Fn11736(m, l0, l, 0)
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
	K = Fn11736(m, l0, n, 0)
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
func Fn2856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn9469(m)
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
	Fn10032(m, f, p, q, g, 3, b, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, _consts[32]))
		m.G0 = b + 48
		return base.B2i32(s == 0)
	}
b:
	return 0
}
func Fn2975(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn3531(m, 1, 20)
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
	i = Fn3529(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto j
	}
	f = Fn3532(m, b)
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
func Fn3361(m *base.Module, l0 int32) int32 {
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
	g = Fn2963(m, u)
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
	e = Fn2969(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	b = Fn2970(m, e, 256)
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
	f = Fn2969(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	c = Fn2970(m, f, 256)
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
func Fn3446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, f, c, d, g, b, i, e, j, k, l int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h == 45 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(f) < uint32(c+1) {
		goto c
	}
	e = c
d:
	j = 45
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, k, l1, 18)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2577
	return l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2595
	return l1 + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = f - d + 4097
	b = Fn3530(m, d, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b + g
	e = b + (c - d)
	goto d
a:
	return 0
}
func Fn3478(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn3487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, c, l, d, b, f, y, z, g, n, h, o, p, q, i int32
	var j, k, r, s, t, e, A, u, B, C, D, E, v, F, G int32
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+96))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != 37 {
		goto d
	}
	l = 0
e:
	if 36 < uint32(c) {
		goto f
	}
	d = c*40 + 20860576
g:
	b = -696
h:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if f != y {
		goto c
	}
	if 17 <= uint32(f) {
		goto i
	}
	g = d
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = base.B2i32(h == o)
	if h == 0 {
		e = p
		goto a
	}
	if h != o {
		e = p
		goto a
	}
	q = 1
	i = n + q
	j = g + q
k:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = base.B2i32(k == r)
	if k == 0 {
		e = s
		goto a
	}
	t = 1
	if k == r {
		i = i + t
		j = j + t
		goto k
	}
	e = s
a:
	if e == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	u = Fn3121(m, x, A, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if u == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = C
	D = Fn3473(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return D
d:
	l = c
	goto e
f:
	d = l
	goto g
m:
	F = Fn3473(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	return F
c:
	v = b + 12
	if v != 0 {
		b = v
		goto h
	}
	goto m
i:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	g = z
	goto j
b:
	return 0
l:
	return 1
}
func Fn3558(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, b, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = 1
	if uint32(f-b) <= uint32(b) {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l != 0 {
		goto j
	}
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if p != 0 {
		goto l
	}
m:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if s != 0 {
		goto n
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if v == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2992(m, l0+76, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2992(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto e
	}
a:
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2992(m, l0+16, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2992(m, l0+32, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto i
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2992(m, l0+40, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto k
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2992(m, l0+52, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto m
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2992(m, l0+68, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3600(m *base.Module, l0 int32) {
	a := m.M
	var b, d int64
	var e, c int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	e = 22736532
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
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 21953568
	*(*uint8)(unsafe.Add(a, uint32(l0)+104)) = uint8(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+96)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+123)) = c
	return
}
func Fn3676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k = Fn3610(m, l1+16, j, b+12, b+8, 1, 0)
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
	h = *(*int32)(unsafe.Add(a, _consts[41]))
	if h != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[42])) = f
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[41])) = n
	if l5 != 16 {
		c = g
		goto a
	}
	Fn3597(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[41]))
	if d != 0 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, _consts[41])) = 0
	c = 0
	goto a
f:
	Fn27978(m, d)
	a = m.M
	goto g
b:
	return 0
d:
	Fn27978(m, h)
	a = m.M
	goto e
}
func Fn3821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, g, h, i, l, n, o, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + j
	if j == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 160 <= uint32(i) {
		goto e
	}
	o = i
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = g + 4
	e = h + 1
	if uint32(k) <= uint32(e) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - b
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
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[43]))))
	if l != 0 {
		goto g
	}
	n = -1
h:
	o = n
	goto f
g:
	n = l
	goto h
}
func Fn3823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, g, h, i, l, n, o, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + j
	if j == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 160 <= uint32(i) {
		goto e
	}
	o = i
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = g + 4
	e = h + 1
	if uint32(k) <= uint32(e) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - b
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
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[44]))))
	if l != 0 {
		goto g
	}
	n = -1
h:
	o = n
	goto f
g:
	n = l
	goto h
}
func Fn3825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, g, h, i, l, n, o, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + j
	if j == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 160 <= uint32(i) {
		goto e
	}
	o = i
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = g + 4
	e = h + 1
	if uint32(k) <= uint32(e) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - b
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
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[45]))))
	if l != 0 {
		goto g
	}
	n = -1
h:
	o = n
	goto f
g:
	n = l
	goto h
}
func Fn3827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, g, h, i, l, n, o, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + j
	if j == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 160 <= uint32(i) {
		goto e
	}
	o = i
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = g + 4
	e = h + 1
	if uint32(k) <= uint32(e) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - b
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
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[46]))))
	if l != 0 {
		goto g
	}
	n = -1
h:
	o = n
	goto f
g:
	n = l
	goto h
}
func Fn3829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, g, h, i, l, n, o, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + j
	if j == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 160 <= uint32(i) {
		goto e
	}
	o = i
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = g + 4
	e = h + 1
	if uint32(k) <= uint32(e) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - b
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
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[47]))))
	if l != 0 {
		goto g
	}
	n = -1
h:
	o = n
	goto f
g:
	n = l
	goto h
}
func Fn3831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, g, h, i, l, n, o, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + j
	if j == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 160 <= uint32(i) {
		goto e
	}
	o = i
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = g + 4
	e = h + 1
	if uint32(k) <= uint32(e) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - b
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
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[48]))))
	if l != 0 {
		goto g
	}
	n = -1
h:
	o = n
	goto f
g:
	n = l
	goto h
}
func Fn3833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, g, h, i, l, n, o, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + j
	if j == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 160 <= uint32(i) {
		goto e
	}
	o = i
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = g + 4
	e = h + 1
	if uint32(k) <= uint32(e) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - b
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
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[49]))))
	if l != 0 {
		goto g
	}
	n = -1
h:
	o = n
	goto f
g:
	n = l
	goto h
}
func Fn3835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, g, h, i, l, n, o, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + j
	if j == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 160 <= uint32(i) {
		goto e
	}
	o = i
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = g + 4
	e = h + 1
	if uint32(k) <= uint32(e) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - b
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
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[50]))))
	if l != 0 {
		goto g
	}
	n = -1
h:
	o = n
	goto f
g:
	n = l
	goto h
}
func Fn3837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, g, h, i, l, n, o, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + j
	if j == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 160 <= uint32(i) {
		goto e
	}
	o = i
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = g + 4
	e = h + 1
	if uint32(k) <= uint32(e) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - b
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
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[51]))))
	if l != 0 {
		goto g
	}
	n = -1
h:
	o = n
	goto f
g:
	n = l
	goto h
}
func Fn3839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, g, h, i, l, n, o, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + j
	if j == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 160 <= uint32(i) {
		goto e
	}
	o = i
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = g + 4
	e = h + 1
	if uint32(k) <= uint32(e) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - b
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
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[52]))))
	if l != 0 {
		goto g
	}
	n = -1
h:
	o = n
	goto f
g:
	n = l
	goto h
}
func Fn3841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, g, h, i, l, n, o, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + j
	if j == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 160 <= uint32(i) {
		goto e
	}
	o = i
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = g + 4
	e = h + 1
	if uint32(k) <= uint32(e) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - b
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
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[53]))))
	if l != 0 {
		goto g
	}
	n = -1
h:
	o = n
	goto f
g:
	n = l
	goto h
}
func Fn3843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, g, h, i, l, n, o, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + j
	if j == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 160 <= uint32(i) {
		goto e
	}
	o = i
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = g + 4
	e = h + 1
	if uint32(k) <= uint32(e) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - b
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
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[54]))))
	if l != 0 {
		goto g
	}
	n = -1
h:
	o = n
	goto f
g:
	n = l
	goto h
}
func Fn3845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, g, h, i, l, n, o, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + j
	if j == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 160 <= uint32(i) {
		goto e
	}
	o = i
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = g + 4
	e = h + 1
	if uint32(k) <= uint32(e) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - b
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
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[55]))))
	if l != 0 {
		goto g
	}
	n = -1
h:
	o = n
	goto f
g:
	n = l
	goto h
}
func Fn3861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, g, h, i, l, n, o, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = c + j
	if j == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	h = c
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 160 <= uint32(i) {
		goto e
	}
	o = i
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = g + 4
	e = h + 1
	if uint32(k) <= uint32(e) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - b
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
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[56]))))
	if l != 0 {
		goto g
	}
	n = -1
h:
	o = n
	goto f
g:
	n = l
	goto h
}
func Fn3889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, h, g, i, b int32
	c = l0
	d = c & 64512
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if e == 0 {
		goto a
	}
	f = l1 + 4
	if d == 56320 {
		goto b
	}
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	b = f
c:
	if d != 56320 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	return b + 4
a:
	b = l1
	goto c
b:
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(h)
	g = 1023
	*(*int32)(unsafe.Add(a, uint32(l1))) = c&g | e&g<<10 + 65536
	return f
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	return b + 4
d:
	if d != 55296 {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(c)
	return b
}
func Fn3957(m *base.Module, l0 int32, l1 int32) {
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
	Fn4111(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	Fn11516(m, u+524)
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
func Fn4101(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, d, g, h, i, j, k, l, n, o, e, p, q, r int32
	var s int64
	f = m.G0
	b = f - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(j) <= 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = l0 + 80
	Fn11796(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	Fn4132(m, e, o, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r != 7 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = s + 1
a:
	m.G0 = b + 32
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn11869(m, 0, 8914978, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto a
	}
b:
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, c, j, e, k, f, l, n, o, p, q, d, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[57]))
	c = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = Fn11283(m, l0, c, b)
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
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	Fn27978(m, c)
	a = m.M
b:
	m.G0 = b + 16
	return
a:
	return
c:
	if l3 != 0 {
		goto e
	}
	f = 3004
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if l&128 != 0 {
		goto g
	}
	p = Fn9457(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	goto d
e:
	f = l3
	goto f
g:
	n = Fn9436(m, 8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto h
}
func Fn4161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, e, f, g, n, o, c, h, p, q, i, j, r, s, b, t int32
	var u, v, w, x, y, d, k int32
	if 8 < uint32(l5) {
		goto d
	}
	if int32(1)<<(uint(l5)%32)&262 != 0 {
		l = Fn11416(m, l1)
		a = m.M
		*(*uint8)(unsafe.Add(a, uint32(l2+l3))) = uint8(l)
		return 0
	}
d:
	e = l2 + l3
	if l1 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f == 4 {
		goto f
	}
	c = f
g:
	if c == 3 {
		goto h
	}
	i = c
i:
	if i != 2 {
		goto b
	}
	j = 2
	r = Fn11669(m, l1+16, j, 8673057, j)
	a = m.M
	if r != 0 {
		goto b
	}
	b = 1
a:
	if b != 0 {
		goto j
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(d)
	k = d
k:
	return k
e:
	b = 0
	goto a
f:
	g = 4
	n = Fn11669(m, l1+16, g, 8779819, g)
	a = m.M
	if n != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		c = o
		goto g
	}
	b = 1
	goto a
b:
	s = Fn27927(m, l1+16)
	a = m.M
	b = base.B2i32(s != 0)
	goto a
h:
	h = 3
	p = Fn11669(m, l1+16, h, 8537793, h)
	a = m.M
	if p != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		i = q
		goto i
	}
	b = 1
	goto a
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t != 0 {
		k = 0
		goto k
	}
	if l5 == 4 {
		goto l
	}
	Fn11863(m, 2, 9229055, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	return -1
l:
	u = *(*int32)(unsafe.Add(a, _consts[59]))
	v = Fn27948(m, u, 8729580)
	a = m.M
	if v == 0 {
		goto m
	}
	Fn4139(m, 2, 9229055, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	return -1
m:
	Fn4139(m, 2, 9136733, 0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return -1
	}
c:
	return 0
}
func Fn4299(m *base.Module, l0 int32, l1 int32) {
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
		goto d
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 4 {
		goto e
	}
	g = 1
	h = b + 12
	s = Fn9548(m, c, h, g)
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
f:
	l = 0
	Fn9525(m, j, k, l, l, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if 2130771968 <= v*16777472 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
d:
	f = 1
	Fn9524(m, f, f)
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
e:
	n = c
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn4349(m *base.Module, l0 int32) {
	a := m.M
	var c, d, h, i, e, f, b, j, k, g, l, n, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if h&64 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	e = i - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	Fn27978(m, d)
	a = m.M
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if f != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	g = k - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	Fn11312(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&128 != 0 {
		goto f
	}
	Fn9438(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
a:
	Fn11613(m, c, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	Fn27978(m, c)
	a = m.M
	return
d:
	Fn27978(m, f)
	a = m.M
	goto e
c:
	return
f:
	Fn27978(m, b)
	a = m.M
	goto a
}
func Fn4530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn4338(m, b+12, l2)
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
	x = Fn4338(m, b+12, l2)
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
	t = Fn4338(m, b+12, l2)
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
	k = 14046
	goto k
l:
	l = -1
	goto m
}
func Fn4541(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn19926(m, n, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = Fn27955(m, g)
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
	Fn4512(m, k, l0, 8975606, 245)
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
func Fn4724(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, d, e, f, h, c, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_, _, _, _, _ = j, l, o, q, s
	g = m.G0
	b = g - 16
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if d == 0 {
		goto b
	}
	e = l2 + 16
	f = Fn4883(m, l0, e, d, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	j = Fn4725(m, l0, f, 8708630, c, e, i, l1, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1735166787606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8882848
	l = Fn9096(m, 0, b+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn9097(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn8985(m, 9292729, 81)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn8985(m, 9139258, 31)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
}
func Fn4728(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn9560(m, f, 9289588, b+16)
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
	k = Fn4839(m, i, j, b+36)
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
	n = *(*int32)(unsafe.Add(a, _consts[60]))
	o = Fn10001(m, n, 0, 8580213, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9438(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4730(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn9560(m, g, 9289557, b+16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	Fn4829(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = Fn4810(m, c+16, k, l, 8, 0, b+36)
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
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	q = Fn10001(m, p, 0, 8580213, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9438(m, s)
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
func Fn4751(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[61]))
	f = 0
	o = Fn10001(m, n, f, 8490495, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = Fn9485(m, b&-8+24)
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
func Fn4754(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, d, k, l, e, n, f, o, p, g, b, c, q, h, r int32
	_ = o
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(d-l)))
	if e == 0 {
		goto c
	}
	g = e + 20
	b = Fn27955(m, g)
	a = m.M
	c = Fn9485(m, b&-8+24)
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
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(r)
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
	n = *(*int32)(unsafe.Add(a, _consts[61]))
	f = 0
	o = Fn10001(m, n, f, 8490495, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
d:
	base.MemoryCopy(m, h, g, b)
	goto e
}
func Fn4789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, e, j, k, d, b, f, c, l, n, g, o, p, q, r int32
	var s int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	d = e - k
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto b
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	if f&32 != 0 {
		goto e
	}
	if f&256 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4813(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	return
d:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c != 0 {
		goto f
	}
g:
	Fn9438(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	return
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if l&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto g
}
func Fn4860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn9248(m, p, q+r, 0)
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
	x = Fn9235(m, u, l1, f)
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
	j = Fn4869(m, d)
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
func Fn4863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = Fn9248(m, q, c, 0)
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
	k = Fn4869(m, e)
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
func Fn4922(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn9542(m, b, f)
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
	Fn9525(m, i, j, 0, k, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
b:
	n = Fn12059(m, l+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	w = Fn11253(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	Fn4923(m, n, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9524(m, e, e)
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
	v = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[62])) = v
	return
}
func Fn4925(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn9542(m, b, f)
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
	Fn9525(m, i, j, 0, k, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
b:
	n = Fn12058(m, l+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	w = Fn11253(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	Fn4926(m, n, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9524(m, e, e)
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
	v = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[62])) = v
	return
}
func Fn4932(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, g, r, h, s, e, t, i, j, u, v, k, l, n, o int32
	var w, x, f, d, p, b int32
	q = m.G0
	c = q - 16
	m.G0 = c
	g = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != g {
		goto d
	}
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 4 {
		goto e
	}
	j = 1
	u = Fn9548(m, e, c+12, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto f
	}
	k = j
	l = e
	n = 9
g:
	o = 0
	Fn9525(m, n, k, o, o, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
h:
	m.G0 = c + 16
	return
c:
	if uint32(f) <= 250 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[31])) = 28
	b = -1
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	goto h
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = x
	goto c
d:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		k = 0
		l = 0
		n = g
		goto g
	}
b:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	f = i
	goto c
k:
	if -2 < d {
		goto l
	}
	switch d&255 - 1 {
	case 0:
		p = 200809
		goto m
	case 1:
		goto n
	default:
	case 3:
		goto o
	case 5, 6:
		goto p
	case 9:
		goto q
	case 10:
		goto r
	}
l:
	p = d
m:
	b = p
	goto a
i:
	d = int32(*(*int16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[63]))))
	if d != 0 {
		goto k
	}
	goto j
q:
	b = 0
	goto a
p:
	b = 1
	goto a
r:
	b = 2147483647
	goto a
o:
	b = 65536
	goto a
n:
	b = 131072
	goto a
}
func Fn4946(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, c, d, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, x, y int32
	_, _, _ = j, p, x
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn11253(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(b))) = 23159960
	j = Fn11300(m, d, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn11253(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = Fn11300(m, o, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c-4)))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(c-8)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	e = 0
	x = Fn9980(m, e, 8925667, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	return
}
func Fn4999(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, c, l, d, n, e, f, o, g, h, i, j, p, q, r int32
	var s, t, u int32
	var v int64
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
	if o == 7 {
		goto c
	}
	g = 6
	h = f
	i = 9
	j = 1
d:
	Fn9525(m, i, j, 0, g, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = Fn11278(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	v = *(*int64)(unsafe.Add(a, uint32(q-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn7190(m, b+8, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto e
b:
	d = 1
	Fn9524(m, d, d)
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
func Fn5247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, b, i, j, k, e, l, n, f, o, p, c, q, r, s int32
	var t, g int32
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9561(m, i, e, 9067766, b)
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
	q = Fn5545(m, c)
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
func Fn5250(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, b, i, j, k, e, l, n, f, o, p, c, q, r, s int32
	var t, g int32
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9561(m, i, e, 9067766, b)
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
	q = Fn5545(m, c)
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
func Fn5253(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9561(m, i, e, 9067766, b)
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
	q = Fn5545(m, c)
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
func Fn5254(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9561(m, i, e, 9067766, b)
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
	q = Fn5545(m, c)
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
func Fn5312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	f = Fn9560(m, e, 8514385, a+16)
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
	l = Fn5471(m, l1, l5, l3, l2, 8534134, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = l
	c = 0
	goto c
}
func Fn5317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, n, c int32
	d = m.G0
	a = d - 48
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = a + 32
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = a + 36
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 40
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a + 44
	f = Fn9560(m, e, 8710251, a+16)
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
	l = Fn5471(m, l1, l5, l3, l2, 8710554, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = l
	c = 0
	goto c
}
func Fn5358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = Fn9560(m, e, 8514385, a+16)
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
	l = Fn5471(m, l1, l4, l2, 9073897, 8534134, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = l
	c = 0
	goto c
}
func Fn5467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, e, f, c, n, o, p, q, r, s, t int32
	var u, g, d int32
	_ = s
	h = m.G0
	b = h - 32
	m.G0 = b
	i = Fn5456(m, l0, b+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		goto d
	}
	k = Fn11253(m)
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
	c = Fn5458(m, l0, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5459(m, l0, c, p, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = Fn11301(m, r, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9438(m, c)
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
	Fn9588(m, l1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5478(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, j, k, l, n, e, o, p, c, q, r, s int32
	var t, u, f, v int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l2 != 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n == 6 {
		goto d
	}
	c = Fn11646(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn5441(m, l0, c+16, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	f = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	h = Fn5472(m, l2, l1, b+8, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5441(m, l0, d, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn5441(m, l0, e+16, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = Fn5456(m, l2, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = Fn5524(m, l2, h, base.B2i32(l4 == -559038242), b+16)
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
	o = Fn11301(m, n, b+16)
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
	Fn9588(m, l3, 0)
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
func Fn5553(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn9485(m, d&-8+24)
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
func Fn5562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, h, c, i, f, j, d, e, k, g, l int32
	b = Fn11250(m, l0, l1, l2)
	a = m.M
	if b == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	if g&65280 != 0 {
		goto c
	}
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	if f&65280 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
	goto a
}
func Fn5568(m *base.Module, l0 int32) int32 {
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
	q = Fn5545(m, p)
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
	Fn5567(m, b)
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
	Fn5569(m, l, b+12)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto a
	}
c:
	return 0
}
func Fn6036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, c, i, j, k, e, f, l, n, o, d, p, q int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9560(m, h, 9067766, b)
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
	q = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto d
e:
	Fn11796(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6095(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l, e, n, o, f, p, q int32
	var r int64
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if c == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if o&32 != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = b + 16
	return
d:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto a
	}
c:
	return
e:
	d = *(*int32)(unsafe.Add(a, _consts[32]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	Fn11869(m, e, 8491073, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, _consts[66]))
	if k == l {
		goto a
	}
	goto h
i:
	r = *(*int64)(unsafe.Add(a, uint32(f-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn6054(m, b+8, l1, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f-9))))
	if p&32 == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn6097(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l, e, n, o, f, p, q int32
	var r int64
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if c == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if o&32 != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = b + 16
	return
d:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto a
	}
c:
	return
e:
	d = *(*int32)(unsafe.Add(a, _consts[32]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	Fn11869(m, e, 8491073, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, _consts[66]))
	if k == l {
		goto a
	}
	goto h
i:
	r = *(*int64)(unsafe.Add(a, uint32(f-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn6054(m, b+8, l1, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f-9))))
	if p&32 != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn6161(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, t, u, v, w, b, i, x, y, j, z, A, B, d, C int32
	var k, D, g, h, l, n, o, e, p, f, q, r int32
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	u = Fn9560(m, t, 8640280, c)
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
	i = *(*int32)(unsafe.Add(a, _consts[32]))
	if i != 0 {
		goto h
	}
i:
	j = 0
	Fn11869(m, j, 8491073, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	y = *(*int32)(unsafe.Add(a, _consts[66]))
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
func Fn6182(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn9523(m)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return
	}
k:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[32]))
	if i != 0 {
		goto l
	}
m:
	j = 0
	Fn11869(m, j, 8491073, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto k
	}
	return
l:
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	x = *(*int32)(unsafe.Add(a, _consts[66]))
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
func Fn6275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, b, l, d, n, o, p, e, f, c, g, q, h, r int32
	var s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(k-32)))
	if b == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch l {
	case 0, 3:
		goto a
	default:
	}
	o = *(*int32)(unsafe.Add(a, _consts[68]))
	if b != o {
		goto d
	}
	e = l0
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if f != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
c:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
h:
	return
a:
	d = 0
	Fn11869(m, d, 8907573, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	return
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+180))
	e = p
	goto e
f:
	c = f
j:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto k
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if h != 0 {
		c = h
		goto j
	}
	goto g
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q != 1 {
		goto i
	}
	goto b
	goto b
}
func Fn6338(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, i, c, j, b, k, e, l, n, o, p, d, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[69]))
	if h != 2 {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if i != 10 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[71]))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if j != 7 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(k) < 2 {
		goto f
	}
	e = Fn11278(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 != 0 {
		d = e
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o - 1
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = p
c:
	Fn11315(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
d:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	d = b
	goto c
}
func Fn6420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, g, b, h, c, d, s, i, t, u, j, e, k, v, l int32
	var n, o, w, p, x, f int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = g - 72
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto d
	}
e:
	d = 0
	Fn11869(m, d, 8893834, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = d
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return
c:
	Fn9523(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(g-44)))
	if uint32(i) <= 3 {
		goto g
	}
	j = c
h:
	e = 0
	k = Fn6401(m, b, j, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if k == 0 {
		f = e
		goto b
	}
	l = e
	n = k
i:
	o = l + 1
	w = *(*int32)(unsafe.Add(a, uint32(n)+24))
	p = Fn6401(m, b, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if p != 0 {
		l = o
		n = p
		goto i
	}
	f = o
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c != 0 {
		goto f
	}
	goto e
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[72]))))
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	j = u
	goto h
}
func Fn6437(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn11582(m, l0, l1)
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
func Fn6560(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, q, d, c, r, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8580241, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != 32 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = m.G0
	d = 160
	c = q - d
	m.G0 = c
	r = Fn27435(m, c, p)
	a = m.M
	m.G0 = c + d
	if r != 0 {
		goto e
	}
	e = 3
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
b:
	m.G0 = b + 16
	return
a:
	return
c:
	j = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn6476(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	n = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9536(m, n, 1, 8746430, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	e = 2
	goto f
}
func Fn6675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, X, Y, z, Z, A, j, b, f, aa, B, ab, k, l, ac, C int32
	var ad, n, o, ae, D, c, E, af, ag, p, q, ah, F, r, s, ai int32
	var G, g, H, I, J, K, L, N, O, aj, ak, al, P, d, e, am int32
	var Q, an, t, u, ao, R, S, ap, v, w, aq, T, h, ar, x, as int32
	var at, U, i, V, W int32
	_ = ar
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y == -1 {
		goto f
	}
	z = y
g:
	Z = *(*int32)(unsafe.Add(a, _consts[74]))
	A = 4
	j = Z + z*12 + A
	b = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = aa & A
	if B != 0 {
		goto h
	}
	if uint32(b) <= uint32(f) {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = f
	o = ad + f*24 + 8
i:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ae != 0 {
		c = n
		goto e
	}
	D = n + 1
	if b != D {
		n = D
		o = o + 24
		goto i
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H&33554432 != 0 {
		goto j
	}
	N = l0
	O = H
k:
	if O&16777216 == 0 {
		goto l
	}
m:
	ak = Fn6647(m, l0, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto n
	}
	return ak
f:
	Fn6646(m, l1, l0)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		z = Y
		goto g
	}
n:
	return 0
e:
	if uint32(b) <= uint32(c) {
		goto a
	}
	E = b - 1
	if B != 0 {
		goto o
	}
	if c == E {
		g = b
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = ag + c*24 + 32
	s = c + 1
p:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ai == 0 {
		goto q
	}
	g = s
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	goto a
h:
	if uint32(b) <= uint32(f) {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = f
	l = ab + f<<4 + 8
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ac != 0 {
		c = k
		goto e
	}
	C = k + 1
	if b != C {
		k = C
		l = l + 16
		goto r
	}
	goto a
s:
	p = af + c<<4 + 24
	q = c + 1
t:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ah == 0 {
		goto u
	}
	g = q
	goto b
o:
	if c == E {
		g = b
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	goto s
u:
	F = q + 1
	if F != b {
		p = p + 16
		q = F
		goto t
	}
	g = b
	goto b
q:
	G = s + 1
	if G != b {
		r = r + 24
		s = G
		goto p
	}
	g = b
	goto b
j:
	I = l0
v:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = J - 56
	L = *(*int32)(unsafe.Add(a, uint32(J-32)))
	if L&33554432 != 0 {
		I = K
		goto v
	}
	N = K
	O = L
	goto k
w:
	P = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = am & 4
	if Q == P {
		goto x
	}
	S = 3
	if uint32(d) <= uint32(e) {
		i = S
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = e
	w = ap + e<<4 + 8
y:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aq != 0 {
		h = v
		goto d
	}
	T = v + 1
	if d != T {
		v = T
		w = w + 16
		goto y
	}
	i = S
c:
	V = i
z:
	if V == 3 {
		goto A
	}
	W = P
B:
	return W
l:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if aj != 8 {
		goto w
	}
	goto m
d:
	ar = base.B2i32(uint32(d) <= uint32(h))
	if uint32(d) <= uint32(h) {
		goto C
	}
	x = 2
D:
	if Q != 0 {
		i = x
		goto c
	}
	if uint32(d) <= uint32(h) {
		i = x
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as+h*24)+20))
	if at != 0 {
		goto E
	}
	U = 2
F:
	i = U
	goto c
x:
	if uint32(d) <= uint32(e) {
		h = e
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = e
	u = an + e*24 + 8
G:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ao != 0 {
		h = t
		goto d
	}
	R = t + 1
	if d != R {
		t = R
		u = u + 24
		goto G
	}
	V = 3
	goto z
C:
	x = 3
	goto D
E:
	U = 1
	goto F
A:
	W = -1
	goto B
}
func Fn6799(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
c:
	e = 0
	Fn11869(m, e, 8894106, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	return
d:
	l = Fn6768(m, d, c-4168)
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
func Fn6819(m *base.Module, l0 int32, l1 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[75]))
	q = Fn9980(m, p, 8801882, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	return
b:
	Fn9523(m)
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
func Fn6820(m *base.Module, l0 int32, l1 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[75]))
	q = Fn9980(m, p, 8801882, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	return
b:
	Fn9523(m)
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
func Fn6835(m *base.Module, l0 int32, l1 int32) {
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
	Fn9438(m, o)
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
	Fn9523(m)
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
func Fn6862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, f, c, l, n, o, p, q, d, r, s, t int32
	var g, e int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9560(m, i, 8389964, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto d
	}
e:
	m.G0 = b + 16
	return
a:
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 4 {
		goto f
	}
	o = Fn6863(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[32]))
	if q == 0 {
		d = o
		goto b
	}
	e = 2
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto e
b:
	r = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if uint32(r) <= uint32(d) {
		e = 2
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f-12)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+d<<4)+8)))
	if t == 1 {
		goto g
	}
	g = 3
h:
	e = g
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	d = n
	goto b
g:
	g = 2
	goto h
}
func Fn6889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, j, b, k, l, d, e, f, n, o, p, g, q, h, r int32
	var s int32
	_ = o
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l-16)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if e&1 != 0 {
		goto c
	}
	if e&2 == 0 {
		goto d
	}
	f = 9223333
e:
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	o = Fn9980(m, n, f, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
b:
	c = 1
	Fn9524(m, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn9525(m, 1, b, b, b, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
d:
	g = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if q != 0 {
		goto f
	}
g:
	Fn6890(m, d, g, l0+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
c:
	f = 9222753
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	goto g
}
func Fn6952(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
f:
	return
c:
	g = 0
	Fn11869(m, g, 8922423, g)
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
func Fn6983(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, c, j, e, k, l, n, d, o, p, q, f, r int32
	var s, t, u, v, w, x int32
	_, _ = o, u
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if j == -1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c-120)))
	n = *(*int32)(unsafe.Add(a, uint32(c-104)))
	d = 0
	o = Fn11432(m, l, n, d, 8684339, 11, b, d, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q == 0 {
		goto b
	}
	f = b + 16
	Fn9628(m, c-40, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	u = Fn9570(m, l1, t, 2, b, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11796(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	return
d:
	e = 0
	Fn11869(m, e, 8922423, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7021(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
e:
	return
c:
	f = 0
	Fn11869(m, f, 8922423, f)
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
func Fn7038(m *base.Module, l0 int32, l1 int32) {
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
	Fn6971(m, e)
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
	Fn7035(m, e)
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
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
f:
	d = 0
	Fn11869(m, d, 8922423, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, j, c, k, e, l, n, f, o, p, q, r, s, t int32
	var u, g, v, w, x, y, d int32
	_, _ = r, x
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 2
	l = *(*int32)(unsafe.Add(a, _consts[32]))
	if l != 0 {
		d = e
		goto b
	}
	if c == 0 {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if f != 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if u != 0 {
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Fn11300(m, w, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	d = 0
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	m.T0[f].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[32]))
	if p != 0 {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn9594(m, q, b, c)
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
	goto f
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	goto e
}
func Fn7331(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn9545(m, g, 2)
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
	i = Fn11846(m, e)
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
	Fn9525(m, k, b, 0, b, l)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
d:
	d = 1
	Fn9524(m, d, 2)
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
	Fn11849(m, e)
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
func Fn7611(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn9548(m, c, b+12, g)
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
	Fn9525(m, i, h, k, k, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	t = Fn8995(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn7602(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn8989(m)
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
	Fn9524(m, f, e)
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
func Fn7618(m *base.Module, l0 int32) {
	a := m.M
	var b, e, j, k, c, f, l, d, n, g, h, o, i, p, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e != 0 {
		goto c
	}
d:
	Fn11312(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if q&1 != 0 {
		goto e
	}
	Fn9438(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = k
	f = e
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+33)) = uint8(n)
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g
	h = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if h == g {
		goto b
	}
	Fn7619(m, h, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	i = f - 1
	if i != 0 {
		c = c + (j<<1&8 ^ 24)
		f = i
		goto f
	}
	goto d
a:
	return
e:
	Fn27978(m, b)
	a = m.M
	return
}
func Fn7739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, d, k, e, l, f, c int32
	var n, o int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	b = Fn9102(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	if j != -1 {
		goto d
	}
e:
	if b != 0 {
		goto f
	}
	l = Fn12051(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[76])) = l
	f = Fn12052(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[77])) = f
	c = f
a:
	if c < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return
b:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
c:
	return
d:
	d = *(*int32)(unsafe.Add(a, _consts[77]))
	if d != -1 {
		c = d
		goto a
	}
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[76])) = k
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, _consts[77])) = e
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*uint32)(unsafe.Add(a, _consts[78])) = uint32(n)
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, _consts[79])) = o
	c = e
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, i, d, j, k, l, c int32
	var n, o int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	b = Fn9102(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[76]))
	if h != -1 {
		goto c
	}
d:
	if b != 0 {
		goto e
	}
	j = Fn12051(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[76])) = j
	k = Fn12052(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[77])) = k
f:
	l = *(*int32)(unsafe.Add(a, _consts[78]))
	c = l
g:
	if c < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return
a:
	Fn9523(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
b:
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[77]))
	if i != -1 {
		goto f
	}
	goto d
e:
	n = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, _consts[76])) = n
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[78])) = d
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, _consts[79])) = o
	c = d
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7746(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, g, h, i, j, k, d, l, e, n, f, o, a int32
	b = -1
	g = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	if g != 60 {
		a = b
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+16)))
	if h != 36 {
		a = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+17)))
	if i != 50 {
		a = b
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+18)))
	if j != 121 {
		a = b
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+19)))
	if k != 36 {
		a = b
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+20)))
	if 9 < uint32((d-48)&255) {
		a = b
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+21)))
	e = l - 48
	if 9 < uint32(e&255) {
		a = b
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+22)))
	if n != 36 {
		a = b
		goto a
	}
	f = e&255 + (d*10+32)&254
	if 27 < uint32(f-4) {
		a = b
		goto a
	}
	Fn9572(m, l0, 8439227, 4, f)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	a = 0
a:
	return a
b:
	return 0
}
func Fn7797(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, e, c, 0, f, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	k = Fn7794(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	u = Fn7796(m, k, r)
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
	Fn9524(m, g, g)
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
	Fn9532(m, 1, 8433560, 0)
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
func Fn7798(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, e, c, 0, f, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	k = Fn7794(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	u = Fn7799(m, k, r)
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
	Fn9524(m, g, g)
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
	Fn9532(m, 1, 8433560, 0)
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
func Fn7801(m *base.Module, l0 int32) {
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
	Fn11207(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	Fn9622(m, b)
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
	Fn11207(m, d)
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
	Fn9438(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	return
d:
	Fn11591(m, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
e:
	Fn11591(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, e, o, f, b, g, p, h, i, j, k, q, r, s, c int32
	var t, u, v, l, w, x, y, z int32
	d = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != d {
		goto b
	}
	b = l0 + 48
	g = 9
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == g {
		goto c
	}
	h = 1
	i = b
	j = g
	k = 14
d:
	Fn9525(m, j, h, 0, k, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, _consts[80]))
	c = Fn11502(m, r, 8599336, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	return
b:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		f = 0
		h = f
		i = 0
		j = d
		k = f
		goto d
	}
a:
	return
e:
	u = Fn9156(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11499(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn9157(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto f
g:
	l = 0
	Fn8924(m, l, 2, 8751228, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7884(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn9542(m, b, g)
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
	Fn9525(m, j, k, 0, l, i)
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
	Fn9524(m, f, f)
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
	o = 8911275
i:
	Fn8924(m, 0, 8192, o, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	o = 8942822
	goto i
}
func Fn7903(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn9542(m, b, g)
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
	Fn9525(m, j, k, 0, l, i)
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
	n = Fn7904(m, c)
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
	Fn9524(m, f, f)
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
	w = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	return
g:
	o = 6
	goto h
}
func Fn8018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, d, e, p, f, g, h, c, i, j, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn8019(m, l0, l1, l2, l3)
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
	n = Fn8019(m, l0, l1, l2, l3)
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
func Fn8161(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, p, b, f, q, g, r, c, s, t, h, i, u, j, k, l int32
	var n, v, d, w, o, x int32
	e = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	f = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != f {
		goto c
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	h = 1
	i = Fn9542(m, c, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	j = 9
	k = c
	l = h
	n = 4
e:
	Fn9525(m, j, l, 0, n, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&64 != 0 {
		goto g
	}
	o = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	Fn8162(m, l0, l1, l2, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
c:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = f
		k = e
		l = e
		n = 0
		goto e
	}
a:
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	d = t
	goto b
g:
	o = 6
	goto h
}
func Fn8162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn11796(m, b)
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
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[81]))))
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	Fn10061(m, n+f, q+f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8165(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn8295(m, l0, e, e+j)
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
	t = *(*int32)(unsafe.Add(a, _consts[83]))
	if t != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	w = Fn9980(m, v, 8635329, 0)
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
	q = *(*int32)(unsafe.Add(a, _consts[82]))
	r = Fn9980(m, q, 8921852, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	n = *(*int32)(unsafe.Add(a, _consts[82]))
	o = Fn9980(m, n, 8439008, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	c = 0
	h = Fn8295(m, l0, c, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto d
	}
a:
	return 0
h:
	Fn9513(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn8272(m, l0, a, l2, l3)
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
func Fn8477(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, f, d, g, h, i, j, k int32
	c = m.G0
	b = c + -64
	m.G0 = b
	Fn7596(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8629231
	Fn7598(m, 2, c+-16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 9182906
	g = Fn27948(m, d, d)
	a = m.M
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9182906
	*(*int32)(unsafe.Add(a, uint32(b))) = 8669001
	Fn7598(m, 2, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	Fn7599(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b - -64
		return
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9182906
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8668893
	Fn7598(m, 2, c+-32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9182906
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8668775
	Fn7598(m, 2, c+-48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8528(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, c, d, n, o, e, p, f, q, r, g int32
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-32)))
	if c != 0 {
		goto c
	}
d:
	Fn11873(m, 8490889, 0)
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
	q = Fn27530(m, d, base.I64_extend_i32_u(f))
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
	Fn11869(m, e, 8915667, e)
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
func Fn8532(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, d, l, c, e, n, o, f, p, q, r, g int32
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
	Fn11873(m, 8490889, 0)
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
	q = Fn27675(m, e, base.I64_extend_i32_u(d))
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
	Fn11869(m, f, 8915667, f)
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
func Fn8549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = Fn27579(m, g, l1, base.I64_extend_i32_u(l2))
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
	n = Fn27556(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	Fn8924(m, 0, 2, 8571380, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn27978(m, q)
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
func Fn8562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, l, n, o, p, b, h, i, j, q, d, e, r, k int32
	var s int64
	c = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if c != 0 {
		goto b
	}
	f = 1
c:
	g = f + l1
	if l2 != 0 {
		goto d
	}
	o = Fn9485(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	b = o
f:
	if b != 0 {
		goto g
	}
	h = 0
h:
	if c != 0 {
		goto i
	}
	i = 0
j:
	j = i + b
	if l1 != 0 {
		goto k
	}
l:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	q = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if q != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[87]))
	if d == 0 {
		goto a
	}
	if l2 != 0 {
		goto m
	}
	e = 85
n:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == r {
		goto a
	}
	k = d + e<<3
	s = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = s + 1
a:
	return j
b:
	f = 9
	goto c
d:
	l = Fn9436(m, g)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto f
	}
e:
	return 0
g:
	h = 8
	goto h
i:
	i = h
	goto j
k:
	base.MemoryCopy(m, j, l0, l1)
	goto l
m:
	e = 86
	goto n
}
func Fn8581(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	c = 9355702
c:
	q = Fn27955(m, c)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	w = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	if l1 != 0 {
		goto d
	}
	f = 9355702
e:
	if l2 != 0 {
		goto f
	}
	g = 9355702
g:
	if l2 != 0 {
		goto h
	}
	h = 0
i:
	u = Fn8565(m, l0, f, g, h, c, q, b+8, t, 0, r, l4, 1)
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
func Fn8628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, h, i, j, k, c, e, l, n, o, p, q, f, r int32
	var s int64
	_ = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = Fn11256(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		goto c
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	c = 0
	e = 0
d:
	s = *(*int64)(unsafe.Add(a, uint32(c+d+8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	l = Fn9111(m, b+16, 25, 8429339, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	Fn9577(m, l1, o, p, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = e + 1
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(f) < uint32(r) {
		c = c + 8
		e = f
		goto d
	}
	goto b
	goto b
}
func Fn8759(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if j != 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[87]))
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
	q = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[q].(func(*base.Module, int32))(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = o
c:
	s = *(*int32)(unsafe.Add(a, _consts[90]))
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
func Fn8763(m *base.Module, l0 int32) int32 {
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
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, g, 2030, 9209277, 8918484)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		j = 1
		goto e
	}
b:
	return 0
}
func Fn8784(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, e, b, i, d, j, k, l, n, o, f, p, q, r, s int32
	var t, u, v, w, x, y, c, z int32
	_ = n
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto d
	}
	e = 1
	if l0 == 0 {
		c = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		c = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		c = e
		goto a
	}
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j == d {
		c = d
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 3 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f != 0 {
		goto h
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+28))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto e
	}
	c = d
a:
	z = m.G0
	m.G0 = z + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+648))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5
		goto g
	}
b:
	return 0
h:
	p = *(*int32)(unsafe.Add(a, uint32(f)+64))
	m.T0[p].(func(*base.Module, int32))(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8886(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn8872(m, l1, b, i, j, k, l0+692, c, l, 10)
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
	q = *(*int32)(unsafe.Add(a, _consts[91]))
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
func Fn8932(m *base.Module) {
	a := m.M
	var b, d, h, e, i, c, f, j, g, k int32
	b = *(*int32)(unsafe.Add(a, _consts[92]))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, _consts[93]))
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
	Fn9438(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, _consts[92])) = 0
	goto e
h:
	Fn27978(m, b)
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
	Fn9438(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, _consts[93])) = 0
	goto g
i:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn9086(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9104(m *base.Module) float64 {
	a := m.M
	var l, b, e, n, o, p, c, q, r int32
	var f, s, g, d float64
	var h, i, j, k, t, u int64
	_ = q
	l = m.G0
	b = l - 16
	m.G0 = b
	f = *(*float64)(unsafe.Add(a, _consts[94]))
	if base.F64_ne(f, float64(0)) != 0 {
		d = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[95]))
	if e == 0 {
		goto b
	}
	n = m.T0[e].(func(*base.Module, int32) int32)(m, 25634608)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n == -1 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, _consts[94]))
	d = s
a:
	m.G0 = b + 16
	return d
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	p = m.G0
	c = p - 16
	m.G0 = c
	if b != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	g = base.F64_add(base.F64_div(base.F64_convert_i64_s(t), float64(1e+06)), base.F64_convert_i64_s(u))
	*(*float64)(unsafe.Add(a, _consts[94])) = g
	d = g
	goto a
c:
	return float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	q = Fn27713(m, 0, 1000, c+8)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(c)+8))
	j = 1000000000
	k = base.I64_div_u_s(i, j)
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	r = base.I32_div_u_s(base.I32_wrap_i64(i-k*j), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(r)
	goto e
}
func Fn9180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, g, h, f, d, l, n, e, o, i, p, b, q, r, j int32
	var s, t int32
	c = Fn9493(m, 1, 40)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	if l0 == 4 {
		goto b
	}
	h = 8993324
c:
	if l0 == 1 {
		goto d
	}
	f = h
e:
	d = Fn9228(m, 23125904, c, g, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = n | 2
	e = Fn9458(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	p = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	b = Fn9228(m, 23125868, e, i, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = b
		r = *(*int32)(unsafe.Add(a, uint32(b)+84))
		j = r | 2
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
		s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
		t = s | 16
		*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(t)
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = j | 128
		return d
	}
a:
	return 0
b:
	h = 8993332
	goto c
d:
	f = 8990680
	goto e
}
func Fn9182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, c, e, f, g, h, q, i, d, j, k, r, l, n, o int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch p - 97 {
	case 0:
		goto c
	default:
		o = -1
	case 2:
		goto d
	case 17:
		c = 0
		e = 1
		goto b
	case 22:
		goto e
	case 23:
		goto f
	}
g:
	return o
b:
	if e != 0 {
		goto h
	}
	f = c | 268435456
i:
	g = 43
	h = Fn27947(m, l0, g)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if q == g {
		goto j
	}
	i = 0
k:
	if i != 0 {
		goto l
	}
	d = f
m:
	j = 110
	k = Fn27947(m, l0, j)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r == j {
		goto n
	}
	l = 0
o:
	if l != 0 {
		goto p
	}
	n = d
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	o = 0
	goto g
a:
	c = b
	e = 0
	goto b
d:
	b = 4096
	goto a
f:
	b = 20480
	goto a
c:
	b = 4097
	goto a
e:
	b = 36864
	goto a
h:
	f = 67108864
	goto i
j:
	i = h
	goto k
l:
	d = c | 335544320
	goto m
n:
	l = k
	goto o
p:
	n = d | 4
	goto q
}
func Fn9418(m *base.Module, l0 int32, l1 int32) {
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
	K = Fn27942(m, e+16, b+16, u)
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
	F = Fn11765(m, b)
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
func Fn9464(m *base.Module) int32 {
	a := m.M
	var b, j, k, l, n, o, d, g, h, c, e, p, q, f, i, r int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, _consts[96]))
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
	r = Fn9447(m, b, 7)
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
	Fn9435(m, 8903246)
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
func Fn9595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, c, b, i, d, e, f, j, k, l, n, o, p, g, q int32
	_ = l
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	b = Fn9485(m, l2&-8+24)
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
	Fn9438(m, b)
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
func Fn9596(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, b, i, d, e, f, j, k, l, n, o, p, g, q int32
	_ = l
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	b = Fn9485(m, l2&-8+24)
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
	Fn9438(m, b)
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
func Fn9611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	j = Fn9850(m, b+32)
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
	Fn11863(m, l3, 8918544, b)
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
func Fn9638(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, c, d, l, g, h, n, i, j, o, e, p, q int32
	_ = p
	f = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	c = Fn27955(m, l1)
	a = m.M
	d = Fn9485(m, c&-8+24)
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
	n = *(*int32)(unsafe.Add(a, _consts[97]))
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
	p = Fn9630(m, l0, b, e)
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
func Fn9661(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, e, h, i, f, b, j, c, k int32
	var l, n, o int64
	d = *(*int32)(unsafe.Add(a, _consts[98]))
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
	b = Fn9485(m, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[98])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	c = b + 16
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 67
	k = *(*int32)(unsafe.Add(a, _consts[99]))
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
func Fn9697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn9701(m, l0, u, 0, l2)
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
	b = Fn27955(m, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto g
	}
	g = b
h:
	q = Fn11736(m, l0, g, 0)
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
func Fn9729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h int32
	var i, j, k, l, n, o int64
	d = *(*int32)(unsafe.Add(a, _consts[100]))
	if d != 0 {
		b = Fn9465(m)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 210453397504
		*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(f)
		i = *(*int64)(unsafe.Add(a, _consts[101]))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		j = *(*int64)(unsafe.Add(a, _consts[102]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
		k = *(*int64)(unsafe.Add(a, _consts[103]))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
		l = *(*int64)(unsafe.Add(a, _consts[104]))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
		n = *(*int64)(unsafe.Add(a, _consts[105]))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
		o = *(*int64)(unsafe.Add(a, _consts[106]))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
		g = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
		*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(g)
		return b
	}
	c = *(*int32)(unsafe.Add(a, _consts[108]))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h | 536870912
	return 0
}
func Fn9777(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn9542(m, c, g)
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
	Fn9525(m, j, k, 0, l, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
b:
	n = *(*int32)(unsafe.Add(a, _consts[109]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if w == 92 {
		goto f
	}
	A = Fn11251(m, n, b)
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
	Fn9524(m, f, f)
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
	y = Fn11249(m, n, b+17, x-1)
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
func Fn9915(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, F, G, s, g, h, i, t, c, d, H, I, e, J, K, u int32
	var j, k, l, v, f, w, L, N, x, O, y, z, n, o, A, p int32
	var P, Q, B, C, q, r, D, E, R int32
	b = 0
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < b {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		goto b
	}
	g = b
	h = l0 + 12
	i = s
	t = b
c:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c != 0 {
		goto d
	}
	q = g
	r = i
e:
	D = t + 1
	if uint32(D) < uint32(r) {
		g = q
		h = h + 4
		i = r
		t = D
		goto c
	}
	E = q
f:
	R = m.G0
	m.G0 = R + 32
	return E
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = b
	goto f
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if H != 129 {
		goto g
	}
	e = 0
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < e {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u == 0 {
		goto i
	}
	j = e
	k = d + 12
	l = u
	v = e
j:
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	if f != 0 {
		goto k
	}
	n = j
	o = l
l:
	A = v + 1
	if uint32(A) < uint32(o) {
		j = n
		k = k + 4
		l = o
		v = A
		goto j
	}
	p = n
m:
	P = m.G0
	m.G0 = P + 32
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(p)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = p
	C = Q
n:
	q = base.B2i32((g|B)&65535 != 0)
	r = C
	goto e
g:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	B = I
	C = i
	goto n
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	p = e
	goto m
k:
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if L != 129 {
		goto o
	}
	x = Fn9915(m, w)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(x)
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = x
	z = O
p:
	n = base.B2i32((j|y)&65535 != 0)
	o = z
	goto l
o:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	y = N
	z = l
	goto p
}
func Fn9988(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[110]))
	if c != b {
		goto d
	}
	s = j
	t = b
e:
	C = *(*int32)(unsafe.Add(a, _consts[20]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = Fn9653(m, t, s, D, 0, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if F == 4 {
		goto f
	}
	H = Fn11633(m, i, 0)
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
	Fn9523(m)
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
	r = 25637984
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
	r = 25637860
	goto m
f:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	u = G
	goto g
}
func Fn10025(m *base.Module) int32 {
	a := m.M
	var h, e, i, b, f, l, j, c, n, o, p, q, k, g, r, d int32
	h = *(*int32)(unsafe.Add(a, _consts[111]))
	if h != -1 {
		d = h
		goto a
	}
	e = 0
	i = *(*int32)(unsafe.Add(a, _consts[97]))
	if i == e {
		d = e
		goto a
	}
	b = i
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		b = j
		goto d
	}
	d = e
a:
	return d
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, _consts[32]))
	if o == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if p != 149 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[112]))
	if k != 0 {
		g = k
		goto c
	}
b:
	g = c
c:
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d = r
	goto a
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != 1 {
		goto g
	}
	goto f
h:
	n = *(*int32)(unsafe.Add(a, uint32(f)+68))
	g = n
	goto c
}
func Fn10377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, i, e, j, k, l, c, n, o, p, q, r, f, s, d int32
	var t, b, u int32
	var v int64
	Fn11863(m, 8, 8870639, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[32]))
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
	return 25636024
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
	q = Fn10099(m, l0, l1, 2, int32(uint32(p)>>31), l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn10384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, l, b, n, o, p, f, g, h, q, e, i, r, c, s int32
	var j int32
	var t int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f&65280 == 0 {
		c = b
		goto a
	}
	if f&255 == 10 {
		goto c
	}
	e = b
d:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = e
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
	Fn10091(m, l0)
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
	e = h
	goto d
}
func Fn10392(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10389(m, e, h, c, l1, l0)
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
	Fn11795(m, w)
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
	Fn10097(m, f, l0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		h = 25636024
		goto f
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto h
}
func Fn10396(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10397(m, l0+16, l0+j, e, l1, l0)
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
	Fn11795(m, s)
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
	Fn11795(m, x)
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
func Fn10564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, j, b, c, d, k, l, e, f, n, o, p, q, r int32
	var s, t, u int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if c == 8 {
		e = b
		goto b
	}
	if c != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	switch k {
	case 0:
		goto d
	default:
	case 8:
		e = d + 8
		goto b
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = m.G0
	m.G0 = u + 32
	return t + 28
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, f, n, o+p)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	goto a
d:
	Fn10091(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto a
	}
e:
	return 0
}
func Fn10672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, j, k, b, l, e, n, f, o, p, q, r, c, s, g int32
	var t, h, u, v, w, x int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn11869(m, d, 8434708, d)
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
	Fn11795(m, o)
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
	Fn11795(m, u)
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
func Fn10675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, j, k, b, l, e, n, f, o, p, q, r, c, s, g int32
	var t, h, u, v, w, x int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn11869(m, d, 8764294, d)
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
	Fn11795(m, o)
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
	Fn11795(m, u)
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
func Fn10747(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11869(m, d, 8756948, d)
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
	Fn11795(m, v)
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
	o = Fn10044(m, l, n)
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
func Fn10749(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11869(m, c, 8756948, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t + 28
d:
	Fn10093(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[32]))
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
	k = Fn10044(m, i, j)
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
func Fn10757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, b, i, e, j, f, k, l, c, n, o, p, q, r int32
	var s int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11863(m, 8, 8870582, 0)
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
	c = Fn9460(m)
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
	Fn10755(m, l0, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn10483(m, l0, l1)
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
	Fn11795(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10810(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10091(m, l0)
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
func Fn10871(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn11646(m, c)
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
	Fn9438(m, b)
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
	k = *(*int32)(unsafe.Add(a, _consts[113]))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, d+16, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return 0
f:
	p = *(*int32)(unsafe.Add(a, _consts[113]))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, b+16, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn10948(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[97])) = r
	Fn11220(m, d, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	return 1
b:
	Fn10097(m, f, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = 25636024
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
func Fn11003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, c, p, q, f, r, s, e, t, u, i, j, v, k, l int32
	var w, x, y, n, b, z, A, g, h, B int32
	o = m.G0
	d = o - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 8 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i == 10 {
		goto d
	}
	k = c
	l = i
e:
	switch l&255 - 2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8, 9, 13, 15:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 14:
		goto r
	case 16:
		goto s
	case 17:
		goto t
	default:
		n = 8710061
	}
u:
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11871(m, 8679011, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + A
	h = 0
b:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	return B + 28
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + q
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	e = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if t&64 != 0 {
		g = f
		h = 6
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	g = f
	h = 262
	goto b
s:
	n = 8704188
	goto u
g:
	b = 8779819
	goto a
f:
	b = 8799752
	goto a
n:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b = 8493834
	goto a
r:
	b = 8894789
	goto a
q:
	b = 8890053
	goto a
k:
	b = 8414624
	goto a
p:
	b = 8837936
	goto a
o:
	b = 8838188
	goto a
m:
	b = 8868385
	goto a
j:
	b = 8757634
	goto a
i:
	b = 8493975
	goto a
h:
	b = 8459706
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = y + 16
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = v
	goto e
v:
	return 0
}
func Fn11209(m *base.Module, l0 int32) {
	a := m.M
	var f, b, n, g, c, o, d, h, p, e, q, r, i, s, t, j int32
	var u, v, w, x, k, y, l int32
	_, _, _, _ = q, s, u, w
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f & 1023
	b = int32(uint32(f)>>10) & 1048575
	n = *(*int32)(unsafe.Add(a, _consts[114]))
	if 524288 <= uint32(n) {
		g = *(*int32)(unsafe.Add(a, _consts[115]))
		c = g + b<<2
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if o&-4 != l0 {
			d = c
			for {
				h = d + 2097152
				p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
				if l0 != p&-4 {
					d = h
					continue
				}
				break
				break
			}
			e = h
		} else {
			e = c
		}
		q = 25639944
		r = *(*int32)(unsafe.Add(a, _consts[117]))
		i = 2
		*(*int32)(unsafe.Add(a, _consts[117])) = (e - g) >> (uint(i) % 32)
		s = 25639960
		t = *(*int32)(unsafe.Add(a, _consts[118]))
		j = 1
		*(*int32)(unsafe.Add(a, _consts[118])) = t - j
		*(*int32)(unsafe.Add(a, uint32(e))) = r<<(uint(i)%32) | j
		return
	}
	u = 25639944
	v = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = b
	w = 25639960
	x = *(*int32)(unsafe.Add(a, _consts[118]))
	k = 1
	*(*int32)(unsafe.Add(a, _consts[118])) = x - k
	y = *(*int32)(unsafe.Add(a, _consts[115]))
	l = 2
	*(*int32)(unsafe.Add(a, uint32(y+b<<(uint(l)%32)))) = v<<(uint(l)%32) | k
	return
}
func Fn11235(m *base.Module, l0 int32, l1 int32) {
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
	Fn11227(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	n = l | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(n)
a:
	o = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
b:
	return
e:
	d = 0
	q = Fn9980(m, d, 8919668, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	return
}
func Fn11244(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, q, d, e, c, f, g, h, i, r, s int32
	var t, u, j int32
	_ = s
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
	Fn11227(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	q = p | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(q)
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if e == 0 {
		goto d
	}
	i = e
e:
	r = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if r != 0 {
		goto c
	}
	s = Fn11226(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u != 0 {
		goto f
	}
	j = -1
g:
	return j
b:
	return 0
d:
	c = d
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if f != 0 {
		c = f
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if g != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	i = c
	goto e
i:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h
	goto j
f:
	j = 0
	goto g
}
func Fn11245(m *base.Module, l0 int32) int32 {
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
	Fn11227(m, b)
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
	s = Fn11226(m, b)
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
func Fn11324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, x, p, e, q, b, c, y, f, z, g, h, i, r, s int32
	var t, j, u, k, v, l, w, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(d+(o|x)<<2)))
	if p == -1 {
		goto d
	}
	e = p + d
	q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if q == l1 {
		n = e
		goto b
	}
	b = e
	c = q
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y != o {
		goto a
	}
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != z {
		goto a
	}
	g = 0
	if f == g {
		k = g
		goto c
	}
	h = c + 16
	i = l1 + 16
	r = f
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if s == t {
		goto g
	}
	k = s - t
c:
	if k == 0 {
		n = b
		goto b
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == -1 {
		goto h
	}
	l = v + d
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w != l1 {
		b = l
		c = w
		goto e
	}
	n = l
b:
	return n
d:
	return 0
g:
	j = 1
	u = r - j
	if u != 0 {
		h = h + j
		i = i + j
		r = u
		goto f
	}
	k = g
	goto c
h:
	return 0
}
func Fn11370(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, c, h, i, u, j, v, w, b, k, x, y, z, l, A, n int32
	var B, o, p, d, C, D, q, f, e, E, g, F, r, G, H, I int32
	var J, K, s int32
	_ = I
	t = m.G0
	c = t - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[119]))
	if h != 0 {
		goto e
	}
	i = Fn9462(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = i
	j = 0
	Fn11252(m, i, j, 8491, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[119]))
	b = w
f:
	k = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if x&4 != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n+(B|l0)<<2)))
	if o == -1 {
		f = k
		goto b
	}
	p = o
h:
	d = p + n
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C != l0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if D != 0 {
		goto c
	}
	e = d
d:
	if e != 0 {
		goto i
	}
	g = Fn9462(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 0
	Fn11252(m, g, r, 8492, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	I = Fn11299(m, H, l0, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K | 524288
	s = g
j:
	m.G0 = c + 16
	return s
e:
	b = h
	goto f
a:
	return 0
b:
	e = f
	goto d
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(l0) < uint32(y) {
		goto k
	}
l:
	e = 0
	goto d
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = z + l0<<4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if A != 0 {
		f = l
		goto b
	}
	goto l
m:
	f = k
	goto b
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != -1 {
		p = q
		goto h
	}
	goto m
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	s = E
	goto j
}
func Fn11426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, b, i, d, j, c, k, e, l, f, n, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn11418(m, l1, 0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	Fn11863(m, 2, 9036566, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	if d < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = d
	g = 0
e:
	m.G0 = b + 16
	return g
b:
	return 0
c:
	Fn27978(m, c)
	a = m.M
	goto a
d:
	g = -1
	goto e
}
func Fn11661(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = Fn11659(m, d)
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
func Fn11800(m *base.Module, l0 int32) {
	a := m.M
	var i, j, k, l, g, d, n, b, c, o, h, p, e, f int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i == 7 {
		goto b
	}
	g = 262
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if n&64 != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = Fn9485(m, b&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(p)
	e = c
	f = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn11278(m, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		e = k
		f = 775
		goto a
	}
d:
	return
c:
	e = d
	f = g
	goto a
e:
	base.MemoryCopy(m, h, d+16, b)
	goto f
}
func Fn11843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[120]))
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
	o = Fn9495(m, 9355702, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	d = c
	goto a
}
func Fn12037(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var i, j, c, d, e, k, b, l, f, g, h int32
	i = base.B2i32(l0 < 0)
	if l0 < 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[121]))
	if j <= l0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[122]))
	if c == 0 {
		goto d
	}
	d = c + l0*20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= e {
		b = e
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k != 1 {
		b = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = 8
	return -1
a:
	if l1 < 0 {
		goto e
	}
	l = m.Wasi_snapshot_preview1.Fd_filestat_set_size(m, b, l1)
	a = m.M
	f = l & 65535
	if f != 0 {
		g = f
		goto c
	}
	h = 0
f:
	return h
b:
	if i == 0 {
		b = l0
		goto a
	}
	return -1
d:
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[31])) = g
	h = -1
	goto f
e:
	g = 28
	goto c
}
func Fn12041(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, C, c, D, E, j, F, o, d, p, G, f, q, r, s, g int32
	var k, t, l, H, u, e, v, I, h, w, x, y, i, n, z, J int32
	var K, A, L, N, B int32
	_, _, _, _, _ = E, J, K, L, N
	b = Fn12033(m, 8484008, 67108864, 0)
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
	c = Fn12033(m, 8484008, 67108864, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[123]))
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
	G = *(*int32)(unsafe.Add(a, _consts[124]))
	f = Fn27980(m, G, d*12)
	a = m.M
	if f == p {
		t = p
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[123]))
	r = (d - q) * 12
	if r != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[123])) = d
	*(*int32)(unsafe.Add(a, _consts[124])) = f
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
	J = Fn12021(m, b)
	a = m.M
	K = Fn12021(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = 48
	return -1
d:
	E = Fn27712(m, b)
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
	F = *(*int32)(unsafe.Add(a, _consts[124]))
	s = F
	goto l
f:
	o = j
	goto g
j:
	base.MemoryFill(m, f+q*12, int32(0), r)
	goto k
m:
	l = *(*int32)(unsafe.Add(a, _consts[123]))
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
	I = *(*int32)(unsafe.Add(a, _consts[124]))
	h = Fn27980(m, I, e*12)
	a = m.M
	if h == v {
		z = v
		goto u
	}
	w = *(*int32)(unsafe.Add(a, _consts[123]))
	x = (e - w) * 12
	if x != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, _consts[123])) = e
	*(*int32)(unsafe.Add(a, _consts[124])) = h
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
	H = *(*int32)(unsafe.Add(a, _consts[124]))
	y = H
	goto x
r:
	u = l
	goto s
v:
	base.MemoryFill(m, h+w*12, int32(0), x)
	goto w
p:
	L = Fn12021(m, b)
	a = m.M
	N = Fn12021(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = A
	return -1
}
func Fn12127(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, i, j, k, d, l, n, o, e, p, q, r int32
	var s, t, u, v, w int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != l0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+3148))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+3152))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+3156))
	if e != 0 {
		goto i
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[u].(func(*base.Module, int32, int32))(m, s, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
a:
	w = m.G0
	m.G0 = w + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[j].(func(*base.Module, int32, int32))(m, i, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto f
	}
b:
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[n].(func(*base.Module, int32, int32))(m, l, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[q].(func(*base.Module, int32, int32))(m, p, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12163(m *base.Module) {
	a := m.M
	var j, b, f, g, d, k, h, l, e, n, c, o int32
	var i, p, q int64
	_ = o
	j = m.G0
	b = j - 16
	m.G0 = b
	f = Fn27721(m, 25695060, 8)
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
	d = *(*int32)(unsafe.Add(a, _consts[31]))
	if d != 27 {
		goto e
	}
	e = Fn27721(m, 25695060, 8)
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
	*(*int32)(unsafe.Add(a, _consts[31])) = f
	g = -1
	goto c
h:
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	i = 1000000000
	o = Fn27713(m, 0, i, c+8)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = base.I64_div_u_s(p, i)
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, _consts[125])) = base.I32_rotl(b+12, int32(24)) ^ 324010376
	*(*int32)(unsafe.Add(a, _consts[126])) = base.I32_wrap_i64(q) ^ 2241792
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
	Fn12216(m, 9325356, b)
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
	*(*int32)(unsafe.Add(a, _consts[31])) = e
	goto g
}
func Fn12339(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var i, d, j, b, k, l, g, f, h, a, e, n int32
	i = m.G0
	d = i - 16
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	b = Fn12338(m, j, l1)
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
		h = 8782231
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
	h = 8847984
n:
	a = h
a:
	e = 0
	*(*int32)(unsafe.Add(c, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(c, uint32(d))) = a
	Fn12326(m, l0, 8, b, f, e, e, e, e, 9313814, d)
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
	a = 8704451
	goto a
bo:
	a = 8403380
	goto a
bn:
	a = 8796871
	goto a
bm:
	a = 8796945
	goto a
bl:
	a = 8719826
	goto a
bk:
	a = 8913087
	goto a
bj:
	a = 8907313
	goto a
bi:
	a = 8484498
	goto a
bh:
	a = 8590991
	goto a
bg:
	a = 8710124
	goto a
bf:
	a = 8436728
	goto a
be:
	a = 8591069
	goto a
bd:
	a = 8590796
	goto a
bc:
	a = 8589328
	goto a
bb:
	a = 8392755
	goto a
ba:
	a = 8721439
	goto a
a9:
	a = 8437914
	goto a
a8:
	a = 8511675
	goto a
a7:
	a = 8722333
	goto a
a6:
	a = 8698073
	goto a
a5:
	a = 8843456
	goto a
a4:
	a = 8816206
	goto a
a3:
	a = 8897885
	goto a
a2:
	a = 8510638
	goto a
a1:
	a = 8659806
	goto a
a0:
	a = 8902004
	goto a
aZ:
	a = 8391051
	goto a
aY:
	a = 8396211
	goto a
aX:
	a = 8903988
	goto a
aW:
	a = 8872648
	goto a
aV:
	a = 8874390
	goto a
aU:
	a = 8838796
	goto a
aT:
	a = 8588863
	goto a
aS:
	a = 8395825
	goto a
aR:
	a = 8872672
	goto a
aQ:
	a = 8698000
	goto a
aP:
	a = 8750773
	goto a
aO:
	a = 8736022
	goto a
aN:
	a = 8533634
	goto a
aM:
	a = 8547728
	goto a
aL:
	a = 8396337
	goto a
aK:
	a = 8588482
	goto a
aJ:
	a = 8711800
	goto a
aI:
	a = 8510551
	goto a
aH:
	a = 8843851
	goto a
aG:
	a = 8510759
	goto a
aF:
	a = 8501018
	goto a
aE:
	a = 8590169
	goto a
aD:
	a = 8934476
	goto a
aC:
	a = 8543642
	goto a
aB:
	a = 8927668
	goto a
aA:
	a = 8394596
	goto a
az:
	a = 8848283
	goto a
ay:
	a = 8582861
	goto a
ax:
	a = 8838233
	goto a
aw:
	a = 8929579
	goto a
av:
	a = 8592251
	goto a
q:
	a = 8601802
	goto a
y:
	a = 8762507
	goto a
at:
	a = 8392786
	goto a
as:
	a = 8551947
	goto a
f:
	a = 8464191
	goto a
ar:
	a = 8934763
	goto a
af:
	a = 8762168
	goto a
aq:
	a = 8750872
	goto a
ap:
	a = 8669475
	goto a
ak:
	a = 8720911
	goto a
aj:
	a = 8935852
	goto a
m:
	a = 8464673
	goto a
l:
	a = 8391071
	goto a
ac:
	a = 9265304
	goto a
ad:
	a = 8826196
	goto a
z:
	a = 9286225
	goto a
A:
	a = 9271275
	goto a
ab:
	a = 9268582
	goto a
aa:
	a = 8880471
	goto a
S:
	a = 8907543
	goto a
v:
	a = 9268599
	goto a
ag:
	a = 8817123
	goto a
P:
	a = 8907029
	goto a
O:
	a = 8917191
	goto a
Q:
	a = 8915280
	goto a
ao:
	a = 8906663
	goto a
R:
	a = 8481132
	goto a
au:
	a = 8481272
	goto a
ah:
	a = 8906954
	goto a
Z:
	a = 9268569
	goto a
u:
	a = 8481211
	goto a
N:
	a = 8907108
	goto a
M:
	a = 8907146
	goto a
W:
	a = 8906991
	goto a
L:
	a = 8907068
	goto a
K:
	a = 8660290
	goto a
V:
	a = 8660250
	goto a
J:
	a = 8660208
	goto a
an:
	a = 8895295
	goto a
ai:
	a = 8917005
	goto a
I:
	a = 8660751
	goto a
H:
	a = 8806536
	goto a
U:
	a = 8826742
	goto a
G:
	a = 8825374
	goto a
ae:
	a = 9235406
	goto a
Y:
	a = 8753033
	goto a
X:
	a = 8753184
	goto a
T:
	a = 8460261
	goto a
F:
	a = 8907211
	goto a
E:
	a = 8907181
	goto a
C:
	a = 8538880
	goto a
D:
	a = 8907287
	goto a
al:
	a = 8481169
	goto a
B:
	a = 8907258
	goto a
am:
	a = 8626288
	goto a
x:
	a = 9268624
	goto a
w:
	a = 8825789
	goto a
t:
	a = 8745530
	goto a
s:
	a = 8745492
	goto a
r:
	a = 8464618
	goto a
j:
	a = 8590594
	goto a
p:
	a = 8783238
	goto a
o:
	a = 8782266
	goto a
}
func Fn12398(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn12621(m, l0, d-1)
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
	l = Fn12622(m, j)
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
	s = *(*int32)(unsafe.Add(a, _consts[21]))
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
func Fn12401(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = Fn12259(m, v, w)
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
	z = Fn12639(m, e, b+12)
	a = m.M
	if z < 0 {
		c = e
		goto a
	}
	A = z
l:
	F = Fn12258(m, A, w)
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
	t = Fn12639(m, d, b+12)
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
func Fn12403(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = Fn12259(m, v, w)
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
	z = Fn12639(m, e, b+12)
	a = m.M
	if z < 0 {
		c = e
		goto a
	}
	A = z
l:
	F = Fn12258(m, A, w)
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
	t = Fn12639(m, d, b+12)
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
func Fn12461(m *base.Module) int32 {
	a := m.M
	var i, b, j, d, k, e, l, f, n, o, g, p, q, r, s, h int32
	var c int64
	i = *(*int32)(unsafe.Add(a, _consts[127]))
	b = m.T0[i].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	h = 0
d:
	return h
a:
	return 0
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	d = Fn12622(m, 8873668)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	m.T0[p].(func(*base.Module, int32))(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	m.T0[r].(func(*base.Module, int32))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	goto d
e:
	e = Fn12622(m, 8708488)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[21]))
	m.T0[n].(func(*base.Module, int32))(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	return b
}
func Fn12551(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, h, t, e, i, u, v, b, j, c, k, d, w, l, n int32
	var f, o, x, p, y, z, g, q, A, B, C int32
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto d
	}
	if l0 != 0 {
		goto e
	}
f:
	C = m.G0
	m.G0 = C + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto g
	}
	e = 0
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		goto i
	}
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto a
	}
	if e != 0 {
		goto k
	}
	p = b
l:
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	m.T0[y].(func(*base.Module, int32))(m, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto m
	}
n:
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	m.T0[A].(func(*base.Module, int32))(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(h)+80))
	e = t
	goto h
i:
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	m.T0[u].(func(*base.Module, int32))(m, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto j
	}
b:
	return
k:
	j = -1
	if b == 0 {
		f = j
		goto c
	}
	c = e
o:
	if c == 0 {
		f = j
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k != 0 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if n != 0 {
		c = n
		goto o
	}
	f = 0
c:
	o = f
r:
	if o != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = x
	goto l
p:
	d = k
s:
	if uint32(b) < uint32(d+20) {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(uint32(w) < uint32(b)) {
		o = 1
		goto r
	}
t:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != 0 {
		d = l
		goto s
	}
	goto q
m:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = q
	goto n
}
func Fn12646(m *base.Module, l0 int32) {
	a := m.M
	var b, d, h, e, i, j, k, f, l, g, n, o, p, q, r, s int32
	var t int32
	var c int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b != 0 {
		goto b
	}
c:
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f != 0 {
		goto f
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = h << 2
	if e != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	m.T0[j].(func(*base.Module, int32))(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto e
h:
	base.MemoryFill(m, d, int32(0), e)
	goto i
a:
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = l << 2
	if g != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	m.T0[o].(func(*base.Module, int32))(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
j:
	base.MemoryFill(m, f, int32(0), g)
	goto k
}
func Fn12724(m *base.Module, l0 int32) int32 {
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
func Fn12758(m *base.Module, l0 int32) int32 {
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
	q = Fn12759(m, l0)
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
	i = Fn12158(m, l, 8527451, -1)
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
	Fn12202(m, d, d, d, 1, d)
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
	Fn12324(m, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, y, z, A, b, B, k, l, f, g, n, C, o, p, D, q int32
	var E, F, G, c, H, r, s, h, i, t, I, u, v, J, K, d int32
	var w, L, N, e, x, O int32
	j = 0
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < j {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b = *(*int32)(unsafe.Add(a, uint32(A+l1<<2)))
	if b == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(B) < 2 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l <= k {
		goto a
	}
	f = 4
	g = l
	n = j
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = C + f
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p < 0 {
		e = g
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(o-4)))
	if D != 0 {
		e = g
		goto c
	}
	q = 0
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < q {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, uint32(G+p<<2)))
	if c == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(H) < 2 {
		goto b
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if s <= r {
		goto b
	}
	h = 4
	i = s
	t = q
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = I + h
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 0 {
		d = i
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(u-4)))
	if J != 0 {
		d = i
		goto d
	}
	Fn12790(m, l0, v)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = K
d:
	w = t + 1
	if w < d {
		h = h + 20
		i = d
		t = w
		goto h
	}
b:
	L = m.G0
	m.G0 = L + 32
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = N
c:
	x = n + 1
	if x < e {
		f = f + 20
		g = e
		n = x
		goto f
	}
a:
	O = m.G0
	m.G0 = O + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12889(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn12845(m, l1, ah, 1101, 9314956, l2, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
b:
	return
g:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12845(m, l1, T, 1, 9311547, l2, 0)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return
	}
c:
	return
h:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12845(m, l1, W, 1, 9311487, l2, 0)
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
	ab = Fn27948(m, O, l2)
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
	Fn12845(m, l1, af, 1101, 9314956, l2, 0)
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
func Fn12988(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, i, f, j, k, l, d, n, e, o, p int32
	g = *(*int32)(unsafe.Add(a, _consts[127]))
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
	f = Fn12151(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[127]))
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
	Fn12202(m, c, c, c, 17, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
c:
	Fn12922(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
d:
	e = 0
	Fn12202(m, e, e, e, 16, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	Fn12922(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
}
func Fn13243(m *base.Module, l0 int32) int32 {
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
	C = Fn12259(m, t, u)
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
	x = Fn12639(m, e, b+12)
	a = m.M
	if x < 0 {
		c = e
		goto a
	}
	y = x
j:
	D = Fn12258(m, y, u)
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
	z = Fn12621(m, n, c-n)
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
	Fn12202(m, G, 0, H, 12, i+136)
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
	r = Fn12639(m, d, b+12)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8666655
	Fn13163(m, l0, 7, 9313814, h)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		g = f
		goto b
	}
d:
	return 0
}
func Fn13244(m *base.Module, l0 int32) int32 {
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
	C = Fn12259(m, t, u)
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
	x = Fn12639(m, e, b+12)
	a = m.M
	if x < 0 {
		c = e
		goto a
	}
	y = x
j:
	D = Fn12258(m, y, u)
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
	z = Fn12621(m, o, c-o)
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
	Fn12202(m, G, 0, H, 12, i+136)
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
	r = Fn12639(m, d, b+12)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8666655
	Fn13163(m, l0, 7, 9313814, h)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		g = f
		goto b
	}
d:
	return 0
}
func Fn13298(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, i, j, e, k, l, f, g, n, o, p, q, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	if b == 16 {
		goto a
	}
	if b < 8 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(g+n))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[130]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	h = q - 8
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128]))) = h
b:
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[130]))))
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(l)
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))) = uint16(f)
	h = f
	goto c
}
func Fn13323(m *base.Module, l0 int32) {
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
	Fn13365(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	Fn15841(m, w, 8987491, 161)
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
	Fn13324(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	i = *(*int32)(unsafe.Add(a, uint32(h)+272))
	Fn13349(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	l = *(*int32)(unsafe.Add(a, uint32(k)+276))
	Fn13349(m, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto e
	}
a:
	return
f:
	Fn13691(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn13349(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn15841(m, t, 8988833, 47)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto g
}
func Fn13324(m *base.Module, l0 int32) {
	a := m.M
	var p, i, b, q, g, r, s, t, u, j, c, v, w, k, d, x int32
	var h, e, y, l, n, z, A, B, C, D, E, F, o, f, G int32
	_ = B
	p = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	i = *(*int32)(unsafe.Add(a, uint32(p)+272))
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if b != 0 {
		goto c
	}
d:
	if b != 0 {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	k = *(*int32)(unsafe.Add(a, uint32(w)+276))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d != 0 {
		goto g
	}
h:
	if d != 0 {
		goto i
	}
j:
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	goto d
e:
	g = b
k:
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn13960(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn13347(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	j = *(*int32)(unsafe.Add(a, uint32(u)+272))
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if c != 0 {
		goto l
	}
m:
	if c != 0 {
		g = c
		goto k
	}
	goto f
a:
	return
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	goto m
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	goto h
i:
	h = d
n:
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if y == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+28))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	if n == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+4))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	Fn13960(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn13347(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	o = *(*int32)(unsafe.Add(a, uint32(F)+276))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if f != 0 {
		goto o
	}
p:
	if f != 0 {
		h = f
		goto n
	}
	goto j
o:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	goto p
}
func Fn13376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[31])) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if l == f {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto a
	}
	g = l0 + 2708
	o = Fn13701(m, g)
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
	Fn13929(m, l0)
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
func Fn13383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, e, j, b, k, c, f, l, n, o, p, q, r, s, t, d int32
	var g, u, v, h int64
	_ = k
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2016))
	if l1 != 0 {
		goto b
	}
	e = 32
c:
	if i&e != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = Fn16293(m, r, l2, 32, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	d = s
f:
	if 0 < d {
		goto g
	}
h:
	return d
b:
	e = 64
	goto c
d:
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	g = 1000000000
	k = Fn27713(m, 0, g, b+8)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = base.I64_div_u_s(u, g)
	m.G0 = b + 16
	c = base.I32_wrap_i64(v)
	f = 8
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(f)%32)) ^ base.I32_rotr(c, f)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = Fn16293(m, n, l2+4, 28, 0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		d = o
		goto f
	}
e:
	return 0
g:
	switch l3 - 1 {
	case 0:
		h = 91288358664752964
		goto a
	case 1:
		goto i
	default:
	}
j:
	goto h
a:
	*(*int64)(unsafe.Add(a, uint32(l2+24))) = h
	goto j
i:
	h = 19230764626825028
	goto a
}
func Fn13501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, t, u, v, g, h, c, i, d, w, x int32
	var y, e, z, j, k, A, l, B, C, f, D, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	b = Fn13436(m, l0, o, l0+8, l0+12, l1, p)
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
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8987124, 3563, 8441853)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 20, 185, f, f)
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
func Fn13502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, n, j, e, k, f, l, o, g, h, i, p, q, a int32
	c = 0
	d = 1
	if l0 == c {
		a = d
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n != 0 {
		a = d
		goto a
	}
	j = 3939
	if l1 == 0 {
		goto d
	}
	if l2 == 0 {
		g = c
		h = j
		i = c
		goto b
	}
	if uint32(l2) < 2 {
		a = d
		goto a
	}
	e = c
e:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1+e))))
	if k == 0 {
		a = d
		goto a
	}
	f = e + k + 1
	if uint32(f) < uint32(l2) {
		e = f
		goto e
	}
	if l2 != f {
		a = d
		goto a
	}
	l = Fn15855(m, l1, l2, 8987124, 3948)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if l == 0 {
		a = d
		goto a
	}
	g = l
	h = 3951
	i = l2
b:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+2208))
	Fn15841(m, p, 8987124, h)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+2212)) = i
	*(*int32)(unsafe.Add(b, uint32(l0)+2208)) = g
	a = 0
a:
	return a
d:
	g = c
	h = j
	i = c
	goto b
c:
	return 0
}
func Fn13642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, i, e, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	switch f&3 - 1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if g != 1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	return h
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23321670
	return 1
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23321668
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23321668
	return 2
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if d == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		j = *(*int32)(unsafe.Add(a, uint32(e)+972))
		*(*int32)(unsafe.Add(a, uint32(l1))) = j
		k = *(*int32)(unsafe.Add(a, uint32(e)+964))
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	return i
}
func Fn13753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, g, h, i, j, k, l, n, e, o, p, f, b, q, r, s int32
	var t, u, c int32
	var v int64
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
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	j = Fn15882(m, l1, v, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = Fn15871(m, l1, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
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
	q = Fn15868(m, l1, b, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = f
		goto c
	}
b:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1578, 8472104)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
c:
	return c
a:
	return 0
d:
	o = Fn15867(m, l1, e, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	goto e
f:
	b = d + 1024
	goto g
}
func Fn13793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, n, o, g, h, i, p, q, d, e, r, j, k, s, t int32
	var f, u, b int32
	c = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l != 0 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2144))
	if n == 0 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2140))
	if o == 0 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2152))
	if g == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2148))
	if h == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	p = *(*int32)(unsafe.Add(a, uint32(i)+16))
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if p&4|q&8 == 0 {
		b = c
		goto a
	}
	d = g
	e = h
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if r != 0 {
		goto d
	}
	if e != 0 {
		b = c
		goto a
	}
e:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn14960(m, 8977024, 1385, 8509182)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = 0
	Fn13931(m, l0, 47, 157, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = f
a:
	return b
d:
	j = 1
	k = e - j
	if k != 0 {
		d = d + j
		e = k
		goto c
	}
	goto e
b:
	return 0
}
func Fn14214(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, c, d, j, k, e, f, l, n, o, p, g, h int32
	b = Fn15839(m, 32, 8983873, 47)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	h = 0
c:
	return h
a:
	return 0
b:
	c = 4096
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	d = Fn15838(m, c, 8983873, 52)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d == 0 {
		goto d
	}
	e = 4096
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	f = Fn15838(m, e, 8983873, 58)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	h = g
	goto c
d:
	Fn15841(m, b, 8983873, 54)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15841(m, n, 8983873, 60)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15841(m, b, 8983873, 61)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
}
func Fn14289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, e, j, k, d, b, l, f, c, g, n int32
	var o, p int64
	if l0 == 0 {
		goto b
	}
	if l1 < 0 {
		goto c
	}
	d = l1
d:
	b = Fn14229(m, 23329356)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n | 512
	return b
b:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8979957, 90, 8767812)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 32, 786690, e, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	k = Fn27955(m, l0)
	a = m.M
	d = k
	goto d
e:
	return 0
}
func Fn14302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, g, e, h, i, b, j, f, k, l int32
	c = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(g)+116))
	if e == c {
		h = Fn12018(m, d, l1, l2)
		a = m.M
		b = h
	} else {
		i = Fn12016(m, d, l1, l2, e)
		a = m.M
		b = i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j & -16
	f = 1
	if uint32(f) < uint32(b+f) {
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[31]))
		switch k - 6 {
		case 0, 1, 20, 21, 47, 59:
			l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l | 10
		default:
		}
	}
	return b
}
func Fn14481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, p, e, b, q, c, r, s, t, i, u, j, f, k, l, g int32
	var n, v, o, w, h int32
	_ = s
	d = 0
	p = m.G0
	e = p - 16
	m.G0 = e
	b = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l2, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b <= 0 {
		h = d
		goto b
	}
	c = Fn15838(m, b, 8978744, 44)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	s = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l2, e+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = Fn14242(m, l1, c, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b != i {
		goto d
	}
c:
	o = 1
e:
	Fn15841(m, c, 8978744, 62)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = o
b:
	m.G0 = e + 16
	return h
a:
	return 0
d:
	j = 0
	f = i
	k = b
f:
	if f <= 0 {
		o = d
		goto e
	}
	l = j + f
	g = k - f
	n = Fn14242(m, l1, c+l, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n != g {
		j = l
		f = n
		k = g
		goto f
	}
	goto c
	goto c
}
func Fn14490(m *base.Module, l0 int32) int32 {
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
	Fn15841(m, o, 8988670, 146)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15841(m, a, 8988670, 147)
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
func Fn14595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, j, e, c, k, f, l, d, n, g, o, h, p, q, r int32
	var s int32
	b = 0
	i = Fn14237(m, l0, 128, b, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if 0 <= i {
		goto c
	}
d:
	return -1
a:
	return 0
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	c = b
e:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = k + 10240
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = Fn15840(m, l, f, 8985513, 965)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	g = Fn14239(m, l0, d+c, 10240)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g <= 0 {
		goto b
	}
	h = g + c
	p = Fn14248(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 1 {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	return 1
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn15841(m, r, 8985513, 980)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto d
}
func Fn14712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, D, E, F, d, g, G, b, s, H, t, I, h, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, u, c, v, W, w, i, X int32
	var e, x, f, j, k, y, z, Y, Z, l, n, o, A, aa, ab, p int32
	var ac, ad, B, C, ae, q int32
	r = 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if D != 0 {
		q = r
		goto c
	}
	E = Fn14808(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		q = r
		goto c
	}
	d = 0
	if l2 != 0 {
		b = l2
		s = 0
		goto d
	}
	g = Fn14313(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g != 0 {
		b = g
		s = g
		goto d
	}
	return 0
c:
	return q
a:
	return 0
d:
	Fn14317(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = Fn14319(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = Fn14319(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if h == 0 {
		c = d
		goto b
	}
	K = Fn14807(m, l0, l1, t, h, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		c = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = Fn14344(m, N, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		c = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = Fn14344(m, Q, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		c = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = Fn14348(m, T, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		c = d
		goto b
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = u
	c = u
b:
	if b != 0 {
		goto h
	}
e:
	Fn14316(m, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = c
	goto c
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v != 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = W - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(X+w<<2)))
	if uint32(i) <= uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = i - e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x - f
	j = 1
	k = (x - j) & 15
	if f&j == 0 {
		l = f
		n = k
		goto g
	}
	y = 1
	z = f - y
	if k != 0 {
		l = z
		n = k - y
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	l = z
	n = 15
g:
	if i == e+j {
		goto f
	}
	o = n
	A = l
j:
	if o == 0 {
		goto k
	}
	p = o - 1
l:
	if p != 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	B = 15
n:
	C = A - 2
	if C != 0 {
		o = B
		A = C
		goto j
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v - 1
	goto e
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	p = 15
	goto l
m:
	B = p - 1
	goto n
}
func Fn14733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, d, k, l, b, n, o, p, e, q, f, r, s, t, c int32
	var u, g, v, h int32
	if l0 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn14728(m, l, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	f = Fn14121(m, b, l1, 23369256)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	g = f
e:
	Fn14126(m, b, 23369256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = g
f:
	return h
b:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8988728, 1094, 8517460)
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
		return 0
	}
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8988728, 915, 8517409)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 16, 120, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	goto f
d:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8988728, 919, 8517409)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 16, 121, c, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = c
	goto e
}
func Fn14854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8975045, 160, 8582322)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 16, 134, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14316(m, 0)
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
	c = Fn14312(m, p)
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
	Fn14316(m, 0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = 0
		goto c
	}
a:
	return 0
d:
	s = Fn14423(m, l1, l2, d)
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
	Fn14316(m, g)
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
func Fn14942(m *base.Module) int32 {
	a := m.M
	var f, i, j, k, l, n, c, o, p, q, g, r, d, s, t, e int32
	var u, v, w, h, x, b int32
	_, _ = p, v
	f = 0
	i = Fn16044(m, 25696060, 9750)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		b = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[131]))
	if k == 0 {
		b = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[132]))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 1 {
		goto d
	}
c:
	d = 1
	s = *(*int32)(unsafe.Add(a, _consts[132]))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t == d) == 0 {
		b = d
		goto b
	}
	e = 23371136
e:
	u = *(*int32)(unsafe.Add(a, _consts[133]))
	v = Fn15736(m, u, e)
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
	c = 23370784
f:
	o = *(*int32)(unsafe.Add(a, _consts[133]))
	p = Fn15736(m, o, c)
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
func Fn15033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, j, c, b, k, g, e, l, n, h, i, o, p, q, r, s int32
	var d, t int32
	f = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	b = Fn15080(m, l0, 1, 9193169, f, 9787, 9788, 9789)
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
	e = Fn15032(m, l1, l2, l3, c+12, b)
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
func Fn15210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn27948(m, 8426733, j)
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
	u = Fn27948(m, 8990353, o)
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
	v = Fn15921(m, e, b+12)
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
	B = Fn15185(m, l0, r, A)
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
	Fn14337(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14339(m, F)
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
	x = Fn15921(m, g, b+8)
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
func Fn15486(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, e, l, f, c, n, o, p, q, r, s, g int32
	var t, u, d, v int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	b = Fn15839(m, 8, 8987335, 24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+108))
	f = l
f:
	c = m.T0[k].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o + 1
	d = b
b:
	v = m.G0
	m.G0 = v + 32
	return d
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	d = 0
	goto b
e:
	f = 0
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.T0[p].(func(*base.Module, int32))(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8987335, 31, 8425246)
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
	Fn15841(m, b, 8987335, 32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn15593(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, b, k, l, c, n, d, e, f, o, g, p, q, r int32
	var s, t int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	Fn15450(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto d
	}
	d = b
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if f != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	t = m.G0
	m.G0 = t + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn15412(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = c
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	goto g
h:
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn15467(m, g, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn15461(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto k
}
func Fn15642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13226
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)+148))
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+8, 10054, e, e)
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
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8979688, 386, 8446493)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 6, 786690, c, c)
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
	t = Fn15473(m, r, s, l1, 13226, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
	goto f
}
func Fn15724(m *base.Module, l0 int32) int32 {
	var d, e, a, f, g, h, b, i, c int32
	switch l0 {
	case 0:
		goto c
	default:
	case 16:
		c = 23445792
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
	Fn14959(m)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn14960(m, 8981337, 188, 8892792)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 176, b, b)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
b:
	return c
g:
	c = 23445936
	goto b
f:
	return 23445900
e:
	return 23445864
d:
	return 23445828
c:
	Fn14959(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn14960(m, 8981337, 181, 8892792)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = 0
	Fn14961(m, 57, 176, a, a)
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn15802(m *base.Module, l0 int32) int32 {
	d := m.M
	var e, f, a, b, c int32
	_ = e
	switch l0 {
	case 0:
		c = 9172365
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6, 7:
		goto g
	case 8:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	default:
	}
	c = 8838694
a:
	return c
f:
	return 9136146
j:
	return 8920516
i:
	e = Fn16044(m, 25696528, 10089)
	d = m.M
	f = m.ExcPending
	if f != 0 {
		goto k
	}
	a = int32(*(*uint8)(unsafe.Add(d, _consts[134])))
	if a == 0 {
	}
	if a != 0 {
		goto l
	}
	b = 9136162
m:
	return b
h:
	return 9273086
e:
	return 9282103
d:
	return 9191651
b:
	return 23446688
c:
	return 9125721
g:
	return 9187829
k:
	return 0
l:
	b = 25696272
	goto m
}
func Fn15835(m *base.Module) {
	a := m.M
	var d, j, e, b, k, l, f, n, g, h, o, p, q, r, s, t int32
	var i, c int32
	d = Fn15839(m, 8, 8986144, 61)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[135])) = d
	e = 0
	if d == e {
		c = e
		goto b
	}
	b = Fn16444(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	f = Fn16041(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto f
	}
c:
	Fn16448(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[135]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn16043(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[135]))
	Fn15841(m, s, 8986144, 70)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, _consts[135])) = i
	c = i
b:
	*(*int32)(unsafe.Add(a, _consts[136])) = c
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10106
	goto e
f:
	if f != 0 {
		c = 1
		goto b
	}
	goto c
	goto c
}
func Fn15928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, b, h, c, i, j, k, d, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l3 != e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(i) < uint32(l2) {
		goto d
	}
	if l2 != 0 {
		goto e
	}
f:
	if l3 != 4 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(n) <= uint32(l2) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(o+l2))) = uint8(p)
b:
	return 1
c:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1422, 8716617)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 15, 129, b, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1429, 8716617)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 15, 116, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
e:
	base.MemoryCopy(m, c, l1, l2)
	goto f
}
func Fn15938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn15925(m, l0, b+8, b+12, b+4, 5)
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
	Fn15843(m, p, q, 8977195, 1580)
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
func Fn15942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, i, j, k, l, n, e, o, p, q int32
	if l1 != 0 {
		goto b
	}
	b = 0
c:
	if b == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l3 == d {
		goto e
	}
	if l4 != d {
		goto f
	}
	if l2 != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	return 1
b:
	b = l0
	goto c
d:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1676, 8716415)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 15, 786690, c, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
e:
	if l2 != 0 {
		goto i
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	return 1
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	goto j
f:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1684, 8716415)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 15, 129, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	goto h
}
func Fn16009(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, k, b, l, n, o, d, e, p, q, r, s, c, f, t int32
	var u, v, g, h, w, x, y, z int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = Fn16297(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if base.B2i32(o != 0) == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if e != 0 {
		goto e
	}
	c = d
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if f != 0 {
		goto g
	}
	g = c
h:
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if h == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[h].(func(*base.Module, int32))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
c:
	Fn15848(m, l1, l2, 8985961, 71)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto b
	}
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = m.T0[e].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	c = s
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, t, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	g = v
	goto h
}
func Fn16015(m *base.Module, l0 int32) {
	a := m.M
	var s, d, t, u, v, j, w, x, y, k, z, h, b, i, f, A int32
	var B, C, e, D, c, g, E, l, n, o, p, q, F, G, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = Fn15762(m, s, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 1 {
		goto f
	}
g:
	return
a:
	return
e:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8984816, 335, 8805532)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 15, 786691, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	h = z
i:
	if h <= 0 {
		goto d
	}
	b = 0
j:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = 0
	if i == f {
		e = f
		goto b
	}
	if b < 0 {
		e = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A <= b {
		e = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+b<<2)))
	e = C
b:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if l0 == D {
		goto k
	}
	r = b + 1
	if h != r {
		b = r
		goto j
	}
d:
	goto g
h:
	h = -1
	goto i
k:
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c == 0 {
		goto c
	}
	if b < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g <= b {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = E + b<<2
	if g-1 != b {
		goto l
	}
	p = g
	q = b
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(F != 0) | base.B2i32(p < 3)
c:
	Fn15841(m, e, 8984816, 2230)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
l:
	n = (g + (b ^ -1)) << 2
	if n != 0 {
		goto n
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = o
	q = o - 1
	goto m
n:
	base.MemoryCopy(m, l, l+4, n)
	goto o
}
func Fn16243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	k = Fn15738(m, A, e+8)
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
func Fn16279(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, l, n, o, p, g, q, r, s, t, u, h int32
	var v, w, x, i, j int32
	var k int64
	c = m.G0
	b = c + -64
	m.G0 = b
	d = c + -48
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + -52
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8789145
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if f != 0 {
		goto b
	}
	g = e
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(g)+80))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, q, c+-48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if h != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 0 {
		goto f
	}
	i = 2
g:
	j = i
h:
	m.G0 = b - -64
	return j
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = m.T0[f].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		j = 2
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = p
	goto c
a:
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[h].(func(*base.Module, int32))(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	i = x
	goto g
}
func Fn16303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, h, c, e, f, d, j, k, l, n, g, o int32
	b = Fn15839(m, 36, 8981192, 24)
	a = m.M
	i = m.ExcPending
	if i != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	h = 12288
	if uint32(h) <= uint32(l3) {
		goto d
	}
	c = l3
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	if l1 != 0 {
		goto f
	}
	e = 48
g:
	if uint32(e) < uint32(l2) {
		goto h
	}
	f = e
i:
	if uint32(f) < uint32(c) {
		goto j
	}
	d = c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 != 0 {
		goto l
	}
	l = Fn15839(m, d, 8981192, 39)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto n
	}
	Fn15841(m, b, 8981192, 49)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
d:
	c = h
	goto e
f:
	e = 16
	goto g
h:
	f = l2
	goto i
j:
	d = f
	goto k
l:
	j = Fn15839(m, d, 8981192, 37)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = j
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	return b
}
func Fn16318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, f, g, k, l, n, o, c, p, q, r, s, t, u int32
	var h, i, v, w, x, y, z, A, d int32
	j = m.G0
	b = j - 16
	m.G0 = b
	e = b + 12
	f = b + 4
	if e != 0 {
		goto c
	}
d:
	if f != 0 {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = Fn16350(m, 0, b+12, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		d = 0
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = Fn16363(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
h:
	Fn16378(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = b + 16
	return d
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	goto f
a:
	return 0
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = t & -61441
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	if h == 6 {
		goto i
	}
	if h != 912 {
		goto j
	}
	i = 4096
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = v | i
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = Fn15603(m, l0, x, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		d = 1
		goto b
	}
	goto h
i:
	i = 0
	goto k
}
func Fn16393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	j = Fn16457(m, l1, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = Fn16457(m, l1, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = Fn16457(m, l2, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = Fn16457(m, l2, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = Fn16457(m, l3, v)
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
	D = Fn16457(m, l1, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = Fn16457(m, l2, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = Fn16457(m, l3, I)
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
func Fn16453(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn16720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, l, n, i, j, b, o, h, d, p, q, r, e, f, s int32
	var t, u, g int32
	k = m.G0
	c = k - 32
	m.G0 = c
	l = Fn16721(m, l0)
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
	f = i*28 + 25509248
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
	h = *(*int32)(unsafe.Add(a, _consts[137]))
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
	j = *(*int32)(unsafe.Add(a, _consts[137]))
	if j != 0 {
		goto h
	}
e:
	g = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	b = Fn16455(m, j, c+4)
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
func Fn16780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, f, c, e, n, o, p, d, q, r, s, g, t, u int32
	var v, h, w, i, x, j int32
	_ = u
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	if l1 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = l
e:
	if 0 < f {
		goto f
	}
	j = l2
g:
	m.G0 = b + 16
	return j
d:
	f = -1
	goto e
f:
	c = 0
h:
	e = 0
	if l1 == e {
		d = e
		goto a
	}
	if c < 0 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n <= c {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o+c<<2)))
	d = p
a:
	q = Fn14033(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	switch q - 5 {
	case 0:
		g = 23561776
		goto c
	default:
	case 12:
		goto i
	}
	Fn16793(m, 0, d, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
j:
	h = c + 1
	if l1 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = w
l:
	if h < i {
		c = h
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = x
	goto g
c:
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = Fn16786(m, 0, t, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto j
i:
	g = 23561784
	goto c
b:
	return 0
k:
	i = -1
	goto l
}
func Fn16900(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, i, j, k, b, d, l, n, o, p, q, r, e, s int32
	var c, t, u, v, w int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn16448(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn16460(m, h, 10704)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < j {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto f
	}
g:
	Fn16460(m, c, 10701)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15841(m, u, 8985267, 646)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15841(m, l0, 8985267, 647)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto c
	}
a:
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = k
	d = 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn17028(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn16460(m, o, 10705)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn16894(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = d + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e < s {
		b = b + 16
		d = e
		goto h
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10706
	goto g
}
func Fn16941(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn16460(m, f, 10492)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b != 0 {
		goto d
	}
e:
	Fn16460(m, b, 10720)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c != 0 {
		goto f
	}
g:
	Fn16460(m, c, 10720)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if d != 0 {
		goto h
	}
i:
	Fn16460(m, d, 10720)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e != 0 {
		goto j
	}
k:
	Fn16460(m, e, 10720)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn15841(m, l, 8979890, 375)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15841(m, l0, 8979890, 376)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10719
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10719
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10719
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 10719
	goto k
}
func Fn16957(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn15838(m, e+1, 8982011, 38)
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
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[138]))))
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
	aC = Fn14112(m, 0, l+12, p, 23329032)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15841(m, b, 8982011, 48)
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
	ag = Fn27955(m, l0)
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
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[138]))))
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
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[138]))))
	v = ak
	goto F
G:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[138]))))
	w = al
	goto H
I:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[138]))))
	x = am
	goto J
K:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[138]))))
	y = an
	goto L
q:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[138]))))
	B = ar
	goto r
s:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[138]))))
	C = as
	goto t
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[138]))))
	D = at
	goto v
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[138]))))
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
	Fn14959(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn14960(m, 8982011, 42, 8865146)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ae = 0
	Fn14961(m, 11, 118, ae, ae)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15841(m, b, 8982011, 43)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = q
	goto d
}
func Fn16990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, c, j, d, k, e, f, l, n, g, o, p, q, r, h int32
	b = Fn15839(m, 20, 8985033, 92)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = Fn16444(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c == 0 {
		goto e
	}
	d = Fn14432(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d != 0 {
		goto f
	}
	e = 524295
	f = 101
g:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8985033, f, 8424837)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 13, e, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16448(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15841(m, b, 8985033, 111)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10736
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	return h
e:
	e = 524303
	f = 97
	goto g
}
func Fn17213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aG = Fn17159(m, l1, l2<<3, b)
	a = m.M
	az = 10956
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
	az = 10896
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
	Q = 23601072
q:
	c = t + b
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 1020
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&R)+uint32(_consts[139]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&R)+uint32(_consts[140]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&R)+uint32(_consts[141]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[142]))))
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
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[139]))))
	a0 = *(*int32)(unsafe.Add(a, uint32(c+208)))
	V = 1020
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&V)+uint32(_consts[140]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&V)+uint32(_consts[141]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&V)+uint32(_consts[142]))))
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
	C = 23601072
r:
	f = b + B
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	k = *(*int32)(unsafe.Add(a, uint32(f+172)))
	D = 1020
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&D)+uint32(_consts[140]))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&D)+uint32(_consts[141]))))
	Z = 16
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[142]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&D)+uint32(_consts[139]))))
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
	H = 23601072
s:
	g = r + b
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 1020
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>22)&I)+uint32(_consts[139]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>14)&I)+uint32(_consts[140]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&I)+uint32(_consts[141]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h&255<<2)+uint32(_consts[142]))))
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
	aB = 10957
	goto i
j:
	Fn14959(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto f
	}
	Fn14960(m, 8973505, 121, 8405444)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto f
	}
	aC = 0
	Fn14961(m, 57, 101, aC, aC)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		aD = 0
		goto k
	}
f:
	return 0
}
func Fn17483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, j, f, k, r, l, n, g, e, o, s, b, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, c int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var d, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, h, au, i int32
	p = Fn17549(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	if l1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto c
	}
	f = l1
	k = j
f:
	r = Fn27948(m, 8406207, k)
	a = m.M
	if r == 0 {
		goto g
	}
	l = f + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		f = l
		k = n
		goto f
	}
c:
	g = 0
h:
	if g == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e == 0 {
		goto d
	}
	o = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	b = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = Fn16289(m, s, b, e, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(K)
	if uint32(e) < 16 {
		i = o
		goto b
	}
	c = b + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ab)
	if uint32(e) < 24 {
		i = o
		goto b
	}
	d = b + 16
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(ar)
	return 1
a:
	return 0
e:
	return 0
g:
	g = f
	goto h
i:
	return 1
b:
	return i
d:
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8979257, 161, 8530247)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 121, h, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	i = h
	goto b
}
func Fn17661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, c, e, g, d, f, o, p, q, h, i, r, s int32
	var t, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = Fn15867(m, l1, 128, b+12)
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
func Fn18029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, b, n, d, o, p, q, r, s, t, h, u, e, v, i int32
	var j, k, f, w, x, g int32
	c = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	d = Fn17007(m, b+12, l1, c, c, 1)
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
	q = Fn15421(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1087 {
		goto d
	}
	e = Fn15604(m, d)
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
	Fn15598(m, d)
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
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8986999, 876, 9009434)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 219, h, h)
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
func Fn18045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, j, b, k, c, l, n, o, p, q, d, r, g, s, h, t int32
	var i, u, v, w, e int32
	_ = p
	f = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn17066(m, k, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	n = Fn14478(m, c, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn14230(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if n < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn15841(m, d, 8982034, 111)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = t
e:
	u = Fn18042(m, g, r, l3, l4, l5, l6, i, l0+4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15841(m, g, 8982034, 116)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = u
b:
	m.G0 = b + 16
	return e
a:
	return 0
c:
	e = 1
	goto b
d:
	i = 0
	goto e
}
func Fn18092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn14959(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1502, 8855422)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1502, 8855422)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn14961(m, 57, 524550, a, a)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	f = Fn18097(m, l0, l1, l2, 6, 9010644, 11808, 11809, l5, l6, 11810, 11811)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
d:
	h = Fn18097(m, l0, l1, l2, 6, 9011309, 11808, 11809, l5, l6, 11810, 11812)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
}
func Fn18150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, h, i, j, d, k, e, l, n, o, p, c, q, r, f, s int32
	var t, g int32
	b = Fn14083(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	e = b + 8
	if l1 == 920 {
		goto c
	}
	o = Fn15204(m, l0, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c <= 0 {
		goto e
	}
	g = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	return 1
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8972491, 467, 8531202)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 524301, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
c:
	l = Fn15206(m, l0, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
	goto d
e:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 477, 8531202)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 524301, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14084(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
}
func Fn18344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn14959(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1726, 8859614)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1726, 8859614)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn14961(m, 57, 524550, a, a)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	f = Fn18097(m, l0, l1, l2, 6, 9010644, 11808, 11809, l5, l6, 11810, 11811)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
d:
	h = Fn18097(m, l0, l1, l2, 6, 9011309, 11808, 11809, l5, l6, 11810, 11812)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
}
func Fn18354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn14959(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1748, 8859755)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1748, 8859755)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn14961(m, 57, 524550, a, a)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	f = Fn18097(m, l0, l1, l2, 6, 9010644, 11808, 11809, l5, l6, 11810, 11811)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
d:
	h = Fn18097(m, l0, l1, l2, 6, 9011309, 11808, 11809, l5, l6, 11810, 11812)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
}
func Fn18356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn14959(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1750, 8859728)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1750, 8859728)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn14961(m, 57, 524550, a, a)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	f = Fn18097(m, l0, l1, l2, 912, 9010566, 11808, 11809, l5, l6, 11810, 11811)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
d:
	h = Fn18097(m, l0, l1, l2, 912, 9011256, 11808, 11809, l5, l6, 11810, 11812)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h
}
func Fn18759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, c, d, y, z, q, i, X, g, A, B, C, Y, Z, r, s int32
	var D, E, F, G, H, j, k, l, e, f, I, J, t, n, aa, h int32
	var K, L, N, ab, ac, u, v, O, P, Q, R, S, o, p, b, T int32
	var U, V, ad, ae, af, ag, ah, ai, w, W int32
	x = 0
	if l2&3 == x {
		goto j
	}
	if l2&2 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	if c != 0 {
		goto k
	}
	y = 0
l:
	if y == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != 0 {
		goto n
	}
	i = 1
o:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != X {
		j = i
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A < g {
		j = i
		goto b
	}
	if q != 0 {
		goto p
	}
	B = -1
q:
	if g < A {
		goto g
	}
	if g <= 0 {
		goto r
	}
	C = g<<2 - 4
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	r = C + Y
	s = Z + C
	D = g + 1
s:
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(F) < uint32(E) {
		j = i
		goto b
	}
	if uint32(E) < uint32(F) {
		goto g
	}
	G = 4
	H = D - 1
	if 2 <= H {
		r = r - G
		s = s - G
		D = H
		goto s
	}
	k = 0
e:
	b = base.B2i32(k == 0)
a:
	if l2&4 == 0 {
		goto t
	}
	T = l0 + 8
	U = l1 + 8
	if b != 0 {
		goto u
	}
	W = x
v:
	return W
j:
	b = 1
	goto a
d:
	l = 0
	if l2&1 == l {
		b = l
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if f == 0 {
		b = l
		goto a
	}
	if e == 0 {
		b = l
		goto a
	}
	if e != 0 {
		goto w
	}
	I = 0
x:
	if I == 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t != 0 {
		goto z
	}
	n = 1
A:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != aa {
		o = n
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K < h {
		o = n
		goto c
	}
	if t != 0 {
		goto B
	}
	L = -1
C:
	if h < K {
		goto h
	}
	if h <= 0 {
		goto D
	}
	N = h<<2 - 4
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	u = N + ab
	v = ac + N
	O = h + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(Q) < uint32(P) {
		o = n
		goto c
	}
	if uint32(P) < uint32(Q) {
		goto h
	}
	R = 4
	S = O - 1
	if 2 <= S {
		u = u - R
		v = v - R
		O = S
		goto E
	}
	p = 0
f:
	b = base.B2i32(p == 0)
	goto a
k:
	y = d
	goto l
m:
	if d != 0 {
		goto F
	}
	z = base.B2i32(c != 0)
G:
	k = z
	goto e
F:
	z = -1
	goto G
n:
	i = -1
	goto o
b:
	k = j
	goto e
p:
	B = 1
	goto q
g:
	j = B
	goto b
r:
	k = 0
	goto e
w:
	I = f
	goto x
y:
	if f != 0 {
		goto H
	}
	J = base.B2i32(e != 0)
I:
	p = J
	goto f
H:
	J = -1
	goto I
z:
	n = -1
	goto A
c:
	p = o
	goto f
B:
	L = 1
	goto C
h:
	o = L
	goto c
D:
	p = 0
	goto f
t:
	return b
u:
	V = 0
	ad = *(*int32)(unsafe.Add(a, uint32(T)))
	ae = *(*int32)(unsafe.Add(a, uint32(U)))
	af = Fn14358(m, ad, ae)
	a = m.M
	if af != 0 {
		w = V
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ai = Fn14358(m, ag, ah)
	a = m.M
	if ai != 0 {
		w = V
		goto i
	}
	w = 1
i:
	W = base.B2i32(w != 0)
	goto v
}
func Fn18785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, c, d, y, z, q, i, X, g, A, B, C, Y, Z, r, s int32
	var D, E, F, G, H, j, k, l, e, f, I, J, t, n, aa, h int32
	var K, L, N, ab, ac, u, v, O, P, Q, R, S, o, p, b, T int32
	var U, V, ad, ae, af, ag, ah, ai, w, W int32
	x = 0
	if l2&3 == x {
		goto j
	}
	if l2&2 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if d == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	if c != 0 {
		goto k
	}
	y = 0
l:
	if y == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != 0 {
		goto n
	}
	i = 1
o:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != X {
		j = i
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A < g {
		j = i
		goto b
	}
	if q != 0 {
		goto p
	}
	B = -1
q:
	if g < A {
		goto g
	}
	if g <= 0 {
		goto r
	}
	C = g<<2 - 4
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	r = C + Y
	s = Z + C
	D = g + 1
s:
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(F) < uint32(E) {
		j = i
		goto b
	}
	if uint32(E) < uint32(F) {
		goto g
	}
	G = 4
	H = D - 1
	if 2 <= H {
		r = r - G
		s = s - G
		D = H
		goto s
	}
	k = 0
e:
	b = base.B2i32(k == 0)
a:
	if l2&4 == 0 {
		goto t
	}
	T = l0 + 8
	U = l1 + 8
	if b != 0 {
		goto u
	}
	W = x
v:
	return W
j:
	b = 1
	goto a
d:
	l = 0
	if l2&1 == l {
		b = l
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if f == 0 {
		b = l
		goto a
	}
	if e == 0 {
		b = l
		goto a
	}
	if e != 0 {
		goto w
	}
	I = 0
x:
	if I == 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t != 0 {
		goto z
	}
	n = 1
A:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != aa {
		o = n
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K < h {
		o = n
		goto c
	}
	if t != 0 {
		goto B
	}
	L = -1
C:
	if h < K {
		goto h
	}
	if h <= 0 {
		goto D
	}
	N = h<<2 - 4
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	u = N + ab
	v = ac + N
	O = h + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(Q) < uint32(P) {
		o = n
		goto c
	}
	if uint32(P) < uint32(Q) {
		goto h
	}
	R = 4
	S = O - 1
	if 2 <= S {
		u = u - R
		v = v - R
		O = S
		goto E
	}
	p = 0
f:
	b = base.B2i32(p == 0)
	goto a
k:
	y = d
	goto l
m:
	if d != 0 {
		goto F
	}
	z = base.B2i32(c != 0)
G:
	k = z
	goto e
F:
	z = -1
	goto G
n:
	i = -1
	goto o
b:
	k = j
	goto e
p:
	B = 1
	goto q
g:
	j = B
	goto b
r:
	k = 0
	goto e
w:
	I = f
	goto x
y:
	if f != 0 {
		goto H
	}
	J = base.B2i32(e != 0)
I:
	p = J
	goto f
H:
	J = -1
	goto I
z:
	n = -1
	goto A
c:
	p = o
	goto f
B:
	L = 1
	goto C
h:
	o = L
	goto c
D:
	p = 0
	goto f
t:
	return b
u:
	V = 0
	ad = *(*int32)(unsafe.Add(a, uint32(T)))
	ae = *(*int32)(unsafe.Add(a, uint32(U)))
	af = Fn14358(m, ad, ae)
	a = m.M
	if af != 0 {
		w = V
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ai = Fn14358(m, ag, ah)
	a = m.M
	if ai != 0 {
		w = V
		goto i
	}
	w = 1
i:
	W = base.B2i32(w != 0)
	goto v
}
func Fn18899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, H, t, u, v, g, h, i, w, x, y, j, z, k, l int32
	var n, c, b, d, A, B, I, C, J, D, K, L, o, p, q, E int32
	var N, O, F, G, r, s int32
	e = 0
	if l0 == e {
		s = e
		goto c
	}
	if l1 == 0 {
		s = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f != H {
		goto a
	}
	if l2&3 == 0 {
		r = 1
		goto d
	}
	if l2&2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+52))
	g = 0
	if v == g {
		k = g
		goto e
	}
	h = t
	i = u
	w = v
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == y {
		goto g
	}
	k = x - y
e:
	if k != 0 {
		goto a
	}
h:
	r = 1
d:
	s = r
c:
	return s
a:
	r = 0
	goto d
b:
	if l2&1 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if n == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+48))
	b = 0
	if c == b {
		goto i
	}
	if c != 1 {
		goto j
	}
	q = b
	E = b
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l+q))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n+q))))
	F = E | (N ^ O)
l:
	G = F
m:
	if G == 0 {
		goto h
	}
	goto a
g:
	j = 1
	z = w - j
	if z != 0 {
		h = h + j
		i = i + j
		w = z
		goto f
	}
	k = g
	goto e
i:
	G = 0
	goto m
j:
	d = b
	A = b
n:
	B = l + d
	I = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = n + d
	J = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	D = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(B+D))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(C+D))))
	o = A | (I ^ J) | (K ^ L)
	p = d + 2
	if c&-2 != p {
		d = p
		A = o
		goto n
	}
	if c&1 == 0 {
		F = o
		goto l
	}
	q = p
	E = o
	goto k
}
func Fn18990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, g, h, G, H, v, l, am, i, I, J, K, an, ao, w, x int32
	var L, N, O, P, Q, n, b, c, y, d, R, S, T, z, o, ap int32
	var j, U, V, W, aq, ar, A, B, X, Y, Z, aa, ab, p, q, e int32
	var f, ac, ad, C, r, as, k, ae, af, ag, at, au, D, E, ah, ai int32
	var aj, ak, al, s, t, F int32
	u = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h != 0 {
		goto m
	}
	G = u
n:
	if G == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if v != 0 {
		goto p
	}
	l = 1
q:
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v != am {
		n = l
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if I < i {
		n = l
		goto a
	}
	if v != 0 {
		goto r
	}
	J = -1
s:
	if i < I {
		goto h
	}
	if i <= 0 {
		goto t
	}
	K = i<<2 - 4
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	w = K + an
	x = ao + K
	L = i + 1
u:
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(O) < uint32(N) {
		n = l
		goto a
	}
	if uint32(N) < uint32(O) {
		goto h
	}
	P = 4
	Q = L - 1
	if 2 <= Q {
		w = w - P
		x = x - P
		L = Q
		goto u
	}
	b = 0
d:
	if l2&3 == 0 {
		goto v
	}
	if l2&2 != 0 {
		goto w
	}
	if l2&1 != 0 {
		goto i
	}
	return 0
m:
	G = g
	goto n
o:
	if g != 0 {
		goto x
	}
	H = base.B2i32(h != 0)
y:
	b = H
	goto d
x:
	H = -1
	goto y
p:
	l = -1
	goto q
a:
	b = n
	goto d
r:
	J = 1
	goto s
h:
	n = J
	goto a
t:
	b = 0
	goto d
v:
	return base.B2i32(b == 0)
e:
	return F
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto z
	}
	if e == 0 {
		goto A
	}
	if b != 0 {
		F = u
		goto e
	}
	if e != 0 {
		goto B
	}
	ac = 0
C:
	if ac == 0 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C != 0 {
		goto E
	}
	r = 1
F:
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C != as {
		s = r
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ae < k {
		s = r
		goto b
	}
	if C != 0 {
		goto G
	}
	af = -1
H:
	if k < ae {
		goto j
	}
	if k <= 0 {
		goto I
	}
	ag = k<<2 - 4
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	D = ag + at
	E = au + ag
	ah = k + 1
J:
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(aj) < uint32(ai) {
		s = r
		goto b
	}
	if uint32(ai) < uint32(aj) {
		goto j
	}
	ak = 4
	al = ah - 1
	if 2 <= al {
		D = D - ak
		E = E - ak
		ah = al
		goto J
	}
	t = 0
f:
	F = base.B2i32(t == 0)
	goto e
k:
	if R|base.B2i32(l2&1 == 0) != 0 {
		F = u
		goto e
	}
	goto i
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = base.B2i32(c != y) & base.B2i32(d != y)
	if R == y {
		goto k
	}
	if b != 0 {
		goto k
	}
	if d != 0 {
		goto K
	}
	S = 0
L:
	if S == 0 {
		goto M
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto N
	}
	o = 1
O:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != ap {
		p = o
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if U < j {
		p = o
		goto c
	}
	if z != 0 {
		goto P
	}
	V = -1
Q:
	if j < U {
		goto l
	}
	if j <= 0 {
		goto R
	}
	W = j<<2 - 4
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	A = W + aq
	B = ar + W
	X = j + 1
S:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(Z) < uint32(Y) {
		p = o
		goto c
	}
	if uint32(Y) < uint32(Z) {
		goto l
	}
	aa = 4
	ab = X - 1
	if 2 <= ab {
		A = A - aa
		B = B - aa
		X = ab
		goto S
	}
	q = 0
g:
	return base.B2i32(q == 0)
K:
	S = c
	goto L
M:
	if c != 0 {
		goto T
	}
	T = base.B2i32(d != 0)
U:
	q = T
	goto g
T:
	T = -1
	goto U
N:
	o = -1
	goto O
c:
	q = p
	goto g
P:
	V = 1
	goto Q
l:
	p = V
	goto c
R:
	q = 0
	goto g
z:
	return 0
A:
	return 0
B:
	ac = f
	goto C
D:
	if f != 0 {
		goto V
	}
	ad = base.B2i32(e != 0)
W:
	t = ad
	goto f
V:
	ad = -1
	goto W
E:
	r = -1
	goto F
b:
	t = s
	goto f
G:
	af = 1
	goto H
j:
	s = af
	goto b
I:
	t = 0
	goto f
}
func Fn19240(m *base.Module, l0 int32) int32 {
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
	o = Fn15025(m, f, b+16, b+12)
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
	u = Fn15246(m, b+16, g, r, q, t)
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
	i = Fn15111(m, h)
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
func Fn19441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, b, e, i, j, k, f, l, n, o, p, q, r, g, s int32
	var t, d int32
	c = 0
	h = m.G0
	b = h - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		d = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if i&16 == 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	g = 0
e:
	s = Fn19442(m, l0, l1, l2, l3, b+16, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = s
a:
	m.G0 = b + 80
	return d
c:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	Fn14960(m, 8983269, 867, 8717324)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = 0
	Fn14961(m, 57, 237, f, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = c
		goto a
	}
b:
	return 0
d:
	n = Fn15025(m, e, b+16, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		d = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	q = p & 199
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = r
	goto e
}
func Fn19456(m *base.Module, l0 int32) {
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
	Fn15016(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15012(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn15012(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	Fn15841(m, n, 8983269, 1355)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, p, 8983269, 1356)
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
	Fn15841(m, d, 8983269, 639)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn16378(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15843(m, l0, 168, 8983269, 1360)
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
	t = Fn14336(m, s)
	a = m.M
	u = base.I32_div_s(t+7, int32(8))
	Fn15844(m, c, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	d = w
	goto f
}
func Fn19770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn19763(m, g, e, a, l0+128, l0+32, c+12, int32(uint32(t)>>(uint(p)%32))&p, 13976)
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
func Fn19808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, g, b, d, h, i, j, k, l, n, o, e int32
	var f int64
	c = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	if l3 == c {
		e = c
		goto b
	}
	if l4 == 0 {
		e = c
		goto b
	}
	d = Fn15839(m, l4, 8988793, 306)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	i = Fn19802(m, l0, d, l4, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = 8539679
	l = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l2, 2, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15841(m, d, 8988793, 318)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = l
b:
	m.G0 = b + 48
	return e
a:
	return 0
c:
	Fn15841(m, d, 8988793, 310)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = c
	goto b
}
func Fn19810(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, d, e, c, f, t int32
	var u, g, v, h, w, x, y, z, A, B, C, D int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19809(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = Fn17078(m, k, l, b+12, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = Fn17078(m, p, q, b+4, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	d = 20
	e = b + d
	c = l0 + d
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		goto e
	}
	g = 0
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	h = 1
g:
	if h != 0 {
		return b
	}
b:
	Fn17071(m, b+20)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, x, 8984087, 62)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15843(m, z, A, 8984087, 63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15844(m, b, 28)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15841(m, b, 8984087, 73)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
e:
	t = Fn15020(m, f)
	a = m.M
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(c)+4))
		g = u
		goto f
	}
	h = 0
	goto g
}
func Fn19848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, c, n, o, u, e, f, g, h, i, j, b, k, p, l, v int32
	var w, q, x, y, r, d, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	if l3 != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return 1
a:
	n = 1073741824
	if uint32(n) <= uint32(l3) {
		goto c
	}
	o = l3
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = l1
	h = l2
	j = l3
	k = o
	l = u
	e = f
	g = h
	i = j
	b = k
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	v = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	q = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn19763(m, g, e, i, v, l0+32, c+12, int32(uint32(w)>>(uint(q)%32))&q, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = r
	d = i - b
	if uint32(d) < uint32(b) {
		goto g
	}
	s = b
h:
	if d != 0 {
		f = e + b
		h = g + b
		j = d
		k = s
		l = r
		e = f
		g = h
		i = j
		b = k
		p = l
		goto e
	}
	goto b
c:
	o = n
	goto d
f:
	return 0
g:
	s = d
	goto h
}
func Fn19968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn20213(m, a)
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
	d = Fn20212(m, a)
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
	Fn20213(m, a)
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
func Fn20107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, g, h, i, q, j, c, k, r, s, l, n, o, f int32
	var p int32
	if l2 != 0 {
		goto b
	}
	if l4 != 0 {
		goto c
	}
	o = 0
d:
	f = o
e:
	if f != 0 {
		goto f
	}
	p = l1 - l3
g:
	return p
b:
	if l4 == 0 {
		goto h
	}
	if l1 < l3 {
		goto i
	}
	d = l3
j:
	if 0 < d {
		goto k
	}
l:
	return l1 - l3
h:
	return 1
a:
	f = l - n
	goto e
m:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[144]))))
	l = 0
	n = s
	goto a
i:
	d = l1
	goto j
k:
	e = l2
	b = l4
	g = d + 1
n:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h == 0 {
		goto m
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[144]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[144]))))
	if i != j {
		l = i
		n = j
		goto a
	}
	c = 1
	k = g - c
	if uint32(c) < uint32(k) {
		e = e + c
		b = b + c
		g = k
		goto n
	}
	goto l
c:
	o = -1
	goto d
f:
	p = f
	goto g
}
func Fn20136(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(l + f)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	o = *(*int32)(unsafe.Add(a, _consts[146]))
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
	r = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	g = 0
	h = 3594
	goto d
}
func Fn20158(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn20281(m *base.Module, l0 int32) {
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
					q = Fn20042(m, n, e+8, o, p)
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
func Fn20674(m *base.Module, l0 int32) int32 {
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
	G = Fn27955(m, l)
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
	L = Fn27955(m, t)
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
	N = Fn20674(m, v)
	a = m.M
	w = N + u
	goto p
}
func Fn20703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, l, c, e, f, n, o, g, h, p, q, i, j, r, k int32
	var s, t, u, v, w int32
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if d < l {
		goto d
	}
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if t&16 != 0 {
		goto f
	}
	v = Fn20460(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return v
d:
	c = b + 8
	e = d
g:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	n = Fn20651(m, 0, l1, f, -1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 1 < uint32(n) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn20086(m, g, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h != 0 {
		j = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if i != 0 {
		j = i
		goto c
	}
	return 1
b:
	k = e + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if k < s {
		c = c + 16
		e = k
		goto g
	}
	goto e
a:
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if r != 14047 {
		goto b
	}
	return 1
f:
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(u)
	return 2
}
func Fn20748(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn20748(m, n, l1, l2)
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
	u = Fn20651(m, 0, t, g, l1)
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
func Fn20833(m *base.Module, l0 int32) {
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
	j = Fn20016(m, l0, 0)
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
	Fn19922(m, c)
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
func Fn20839(m *base.Module, l0 int32) {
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
	Fn20790(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[147]))
	if l != 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, _consts[148]))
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
	h = Fn20016(m, l0, 0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto e
	}
a:
	return
f:
	n = *(*int32)(unsafe.Add(a, _consts[149]))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 25702016
	r = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, _consts[150])) = r - o
	s = 25702052
	t = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = t - 1
	goto g
}
func Fn20846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, i, c, e, j, k, l, b, n, o, p, q int32
	var r, s, d, f float64
	var t int64
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = Fn20040(m, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if uint32(h-3) < 4294967294 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if e&8 != 0 {
		goto e
	}
	if e&36 != 0 {
		goto f
	}
	if e&18 == 0 {
		d = float64(0)
		goto b
	}
	s = Fn19869(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = s
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = m.T0[l].(func(*base.Module, float64) float64)(m, d)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if n&144 != 0 {
		goto g
	}
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(p)
d:
	if base.F64_ne(f, f) != 0 {
		goto c
	}
	q = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(q)
	*(*float64)(unsafe.Add(a, uint32(b))) = f
c:
	return
a:
	return
e:
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	d = r
	goto b
f:
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	d = base.F64_convert_i64_s(t)
	goto b
g:
	Fn19922(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20851(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, j, c, e, k, d, l, n, o int32
	var p, q, b, g float64
	var r, f int64
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = Fn20040(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if 4294967294 <= uint32(i-3) {
		goto c
	}
d:
	return
a:
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if e&8 != 0 {
		goto e
	}
	if e&36 != 0 {
		goto f
	}
	if e&18 == 0 {
		b = float64(0)
		goto b
	}
	q = Fn19869(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = q
b:
	g = float64(0)
	if base.F64_lt(b, g) != 0 {
		goto g
	}
	f = base.I64_extend_i32_u(base.F64_gt(b, g))
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if l&144 != 0 {
		goto i
	}
	o = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	goto d
e:
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	b = p
	goto b
f:
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	b = base.F64_convert_i64_s(r)
	goto b
g:
	f = -1
	goto h
i:
	Fn19920(m, d, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
}
func Fn20863(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn20924(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, c, j, d, k, l, n, o, e, p, q, r, f int32
	var s, t, u, v, w int32
	_, _ = q, t
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = Fn20914(m, l0, g, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	return
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = Fn20914(m, l0, i, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	Fn20410(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
e:
	d = 0
	k = Fn20925(m, b, d, c, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	switch k {
	case 0:
		goto g
	default:
	case 3:
		goto h
	case 4:
		goto i
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = Fn19921(m, s, 9068794, -1, f, -1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	Fn20410(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
i:
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Fn19921(m, p, 8629764, -1, e, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
h:
	Fn19997(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	Fn20915(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20953(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, h, i, c, j, k, l, n, d, e, f, o, p, q, g, r int32
	if l2 == 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(a, uint32(c)+56))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+52))
	n = base.I32_rem_u_s(k, l)
	d = j + n<<2
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + 16
	if e != l1 {
		d = f
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p - 1
	Fn20954(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b + 20
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	return
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(h) <= uint32(i) {
		goto e
	}
	goto b
d:
	return
}
func Fn20985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, h, l, n, i, o, p, g, b, q, c, r, d, e int32
	var s, j int64
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = Fn20986(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 0 {
		d = f
		e = h
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)+16))
	i = 7
	o = Fn19861(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		d = f
		e = i
		goto b
	}
	g = n<<2 + 120
	b = Fn19863(m, base.I64_extend_i32_u(g))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		d = f
		e = i
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 120
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+32))
	j = s + 1
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	d = b
	e = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return e
a:
	return 0
c:
	base.MemoryFill(m, b, int32(0), g)
	goto d
}
func Fn21038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, n, i, b, d, e, f, g, j, o, p, k, l, h int32
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if i == c {
		h = c
		goto a
	}
	b = i
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l2 == 0 {
		goto e
	}
	if d == 0 {
		goto b
	}
	e = d
	f = l2
f:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g == j {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[144]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[144]))))
	if o != p {
		goto b
	}
h:
	k = 1
	e = e + k
	f = f + k
	goto f
a:
	return h
i:
	h = c
	goto a
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l != 0 {
		b = l
		goto d
	}
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 14162
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	h = 1
	goto a
e:
	if d == 0 {
		goto c
	}
	goto b
g:
	if g != 0 {
		goto h
	}
	goto c
	goto c
}
func Fn21097(m *base.Module, l0 int32) {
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
	Fn21097(m, B)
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
func Fn21147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = Fn21022(m, b)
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
func Fn21232(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, e, b, c, i, f, j, d, k, l, n, o, p, q, r, s int32
	var t, g int64
	_ = o
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if h == 0 {
		goto b
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(e)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b == e {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < t {
		goto d
	}
e:
	f = Fn19915(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(k)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	l = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	if f == d {
		goto f
	}
c:
	o = Fn19916(m, c, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	Fn21233(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn21230(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
d:
	Fn19914(m, c, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto e
	}
a:
	return 0
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if n == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn21376(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn21426(m *base.Module) int32 {
	a := m.M
	var g, j, k, l, b, n, o, e, p, f, d, q, r, s, h, i int32
	var t int32
	var c int64
	g = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < g {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[152]))
	b = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 1, 168)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	h = g
d:
	i = h
e:
	t = m.G0
	m.G0 = t + 32
	return i
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2115074590
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o | 2
	e = b + 12
	p = m.G0
	f = p - 32
	c = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(e))) = c
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Fn21480(m, b+128, 23, 14600, 14601, 14791)
	a = m.M
	d = Fn21469(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)+2076))
		*(*int32)(unsafe.Add(a, uint32(d)+2076)) = s | 131072
		h = b
		goto d
	}
	Fn21427(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	goto e
}
func Fn21455(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[153]))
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
		c = 9138219
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[154])))
	c = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	Fn21451(m, l0, 25518768, c, 0, l1, l2)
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
	i = *(*int32)(unsafe.Add(a, _consts[153]))
	if 0 < i {
		goto d
	}
	goto a
e:
	return
}
func Fn21468(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, e, f, u, A, B, C, b, n, c, d, D, v, g, o, p int32
	var q, w, E, F, G, x, r, s, h, y, i, j, k, H, I, J int32
	var z, l, K, L, N int32
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t != 0 {
		goto f
	}
g:
	return
f:
	e = t
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l2 != A {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if B != C {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = Fn27955(m, b)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	d = Fn27955(m, c)
	a = m.M
	if n != 0 {
		goto i
	}
	v = 0
j:
	if v != d {
		goto a
	}
	if b == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d == 0 {
		goto k
	}
	if g == 0 {
		goto l
	}
	o = b + 1
	p = c
	q = d
	w = g
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[155]))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[155]))))
	if E != G {
		goto n
	}
	x = 1
	r = p + x
	s = q - x
	h = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if h == 0 {
		i = r
		j = h
		k = s
		goto b
	}
	y = 1
	if q != y {
		o = o + y
		p = r
		q = s
		w = h
		goto m
	}
	i = r
	j = h
	k = s
b:
	if k == 0 {
		goto o
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[155]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[155]))))
	l = base.B2i32(H == J)
c:
	if l == 0 {
		goto a
	}
	Fn21569(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[L].(func(*base.Module, int32))(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
a:
	if u != 0 {
		e = u
		goto h
	}
	goto g
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n+b-1))))
	v = n - base.B2i32(D == 46)
	goto j
d:
	z = 0
	l = base.B2i32(b|c == z) & base.B2i32(d != z)
	goto c
k:
	i = c
	j = g
	k = d
	goto b
l:
	i = c
	j = g
	k = d
	goto b
n:
	l = 0
	goto c
o:
	l = 1
	goto c
e:
	return
}
func Fn21493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var k, f, c, l, b, n, o, p, q, g, r, s, t, u, h, d int32
	var e, i, v, j, w int32
	if l2 == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	if k == 46 {
		goto e
	}
	c = l2
f:
	l = *(*int32)(unsafe.Add(a, _consts[152]))
	b = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 1, c+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	if c != 0 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l4
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	p = o&254 | l3
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 10000 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = d + 12
	if d != 0 {
		goto m
	}
	i = l0
n:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if d != 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
b:
	return 0
e:
	f = l2 - 1
	if f == 0 {
		goto b
	}
	c = f
	goto f
a:
	return 0
g:
	return 27
h:
	base.MemoryCopy(m, b+25, l1, c)
	goto i
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn21569(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[t].(func(*base.Module, int32))(m, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	goto c
m:
	i = e
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	goto d
o:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	goto d
}
func Fn21529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn21447(m, l0, 8596089, 0)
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
	o = Fn21530(m, l0, l, n)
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
	y = Fn21317(m, b)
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
func Fn21568(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn21585(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn21635(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[153]))
	if j <= 0 {
		goto a
	}
e:
	if uint32(l1) <= 15 {
		goto f
	}
	e = 9138219
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21455(m, l0, 9005389, b)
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
	n = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[157])))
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
	i = *(*int32)(unsafe.Add(a, _consts[153]))
	if 0 < i {
		goto e
	}
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[154])))
	e = k
	goto g
c:
	return
}
func Fn21745(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, b, d, h, e, i, j, k, f, l, n, o int32
	c = l2
	g = m.G0
	b = g - 16
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if d == c {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if h&8 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if e != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[158]))
	if k <= 0 {
		goto a
	}
c:
	f = 2
	l = *(*int32)(unsafe.Add(a, uint32(c<<(uint(f)%32))+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(d<<(uint(f)%32))+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn21459(m, l0, 9005384, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(c)
	m.G0 = b + 16
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i <= 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[158]))
	if 0 < j {
		goto c
	}
	goto a
d:
	return
}
func Fn22016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, c, l, n, h, f, o, g, p, q, b, e, r, s, i int32
	var d, t, u int32
	j = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	l = Fn15802(m, 6)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 9078291
	h = l2 - 2
	f = Fn21616(m, l1, l2, 8561871, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if uint32(f) < uint32(h) {
		goto c
	}
	b = l1
	e = l2
d:
	Fn14955(m, l0, b, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s == 0 {
		goto e
	}
f:
	m.G0 = c + 16
	return b
a:
	return 0
c:
	g = l1 + f
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(p)
	q = 8250
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(q)
	b = g + 2
	e = h - f
	goto d
e:
	if l0 != 0 {
		goto g
	}
	i = 8589463
h:
	if l0 != 0 {
		goto i
	}
	d = 8
j:
	if uint32(d) < uint32(e) {
		goto k
	}
	if e != 0 {
		goto l
	}
b:
	goto f
g:
	i = 8589576
	goto h
i:
	d = 13
	goto j
k:
	if d != 0 {
		goto m
	}
n:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(t)
	goto b
m:
	base.MemoryCopy(m, b, i, d)
	goto n
l:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	goto b
}
func Fn22043(m *base.Module) int32 {
	a := m.M
	var t, u, b, v, c, j, f, d, k, g, h, l, w, x, y, n int32
	var o, p, q, z, i, r, s, A, B, e, C, D, E, F int32
	t = *(*int32)(unsafe.Add(a, _consts[160]))
	if t != 23808756 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[161]))
	if u == 0 {
		goto b
	}
	b = Fn21677(m, 9119441)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[161]))
	if b == 0 {
		e = c
		goto a
	}
	if c == 0 {
		e = c
		goto a
	}
	j = c
	f = 25519140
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
	*(*int32)(unsafe.Add(a, _consts[160])) = e
	C = *(*int32)(unsafe.Add(a, _consts[156]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
b:
	E = *(*int32)(unsafe.Add(a, _consts[160]))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	return F
c:
	return 0
f:
	B = *(*int32)(unsafe.Add(a, _consts[161]))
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[155]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[155]))))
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
func Fn22062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn22063(m, b+12, l0, l2)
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
	Fn21294(m, b+12, l0)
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
	h = Fn22051(m, g+4, l1, k, l2+272, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		i = h
		goto f
	}
	Fn21303(m, l0, l2, l3, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn22229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn22194(m, l0, h, h)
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
	Fn22187(m, l0, b+15, 1)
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
	o = Fn13275(m, n, b+15, 1)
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
	Fn22175(m, l0, 8891348)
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
func Fn22319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, b, l, e, c, f, g, n, h, o, i, p, q, r, s int32
	var t, j, u, v, w int32
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if d < l {
		goto b
	}
c:
	v = Fn22317(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = b + 16
	return v
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	c = l0 + 248
	f = d
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = n << 2
	o = *(*int32)(unsafe.Add(a, uint32(e+152+h)))
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+28))
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, o, i*p, i, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+h))) = s
	j = f + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if j < u {
		c = c + 4
		f = j
		goto d
	}
	goto c
a:
	return 0
}
func Fn22659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, i, c, d, e, j, k, l, f, b, n, g, o, p int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto a
	}
	c = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != c {
		goto b
	}
	f = c
c:
	b = Fn22722(m, l0, f, 128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	o = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	p = m.G0
	m.G0 = p + 32
	return b
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 14
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	m.T0[k].(func(*base.Module, int32))(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		f = l1
		goto c
	}
d:
	return 0
}
func Fn22718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, i, c, d, e, j, k, l, f, b, n, g, o, p int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto a
	}
	c = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != c {
		goto b
	}
	f = c
c:
	b = Fn22722(m, l0, f, 128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	o = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	p = m.G0
	m.G0 = p + 32
	return b
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 14
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	m.T0[k].(func(*base.Module, int32))(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		f = l1
		goto c
	}
d:
	return 0
}
func Fn22753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, d, i, j, k, l, e, n, o, c, f, p, q, r, g int32
	var s int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if h != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if 0 < n {
		goto e
	}
a:
	return 1
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn22769(m, l0, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = (k + 1) & 7
	l = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	e = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e - 1
	goto d
f:
	e = d
	goto g
b:
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	c = l1
	f = 0
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = int32(*(*int16)(unsafe.Add(a, uint32(p))))
	Fn22770(m, l0, b+212, int32(uint32(q)>>(uint(o)%32))&1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = f + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if g < s {
		c = c + 4
		f = g
		goto h
	}
	goto a
	goto a
}
func Fn22853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, uint32(l1<<4+l2<<2)+uint32(_consts[162])))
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
func Fn22893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, j, d, k, b, l, n, o, p, q, r, s, e, f, t int32
	var u, v, g, w, h int32
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i <= c {
		goto d
	}
	h = c
e:
	return h
d:
	Fn26494(m, 25702932)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		f = d
		goto b
	}
	Fn24923(m, 11, 15597)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn25405(m, 8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	g = e
g:
	w = *(*int32)(unsafe.Add(a, _consts[163]))
	Fn27779(m, w)
	a = m.M
	h = g
	goto e
a:
	return 0
b:
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = Fn26376(m, t, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23886848
	n = Fn26368(m, 15598, 15599, 0, 32, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p <= 0 {
		f = b
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, c, g, b, h, i, j, k, l, n, o, d, p, q, r int32
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e <= 0 {
		goto d
	}
e:
	return
d:
	Fn26494(m, 25702932)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		d = c
		goto b
	}
	Fn24923(m, 11, 15597)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = Fn25405(m, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
g:
	r = *(*int32)(unsafe.Add(a, _consts[163]))
	Fn27779(m, r)
	a = m.M
	goto e
a:
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn26383(m, p, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23886848
	i = Fn26368(m, 15598, 15599, 0, 32, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k <= 0 {
		d = b
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23429(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, k, l, f, g, c, h, n, i, o, p, d, j, q, r int32
	var s, t, u, v, w int32
	e = 0
	if l0 != l1 {
		goto c
	}
d:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(v)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	goto d
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24872(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < f {
		goto g
	}
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if q != 0 {
		goto i
	}
b:
	Fn24872(m, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto f
	}
a:
	return
g:
	g = f
	c = e
	h = e
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(n+c)))
	if i != 0 {
		goto k
	}
	d = g
l:
	j = h + 1
	if j < d {
		g = d
		c = c + 4
		h = j
		goto j
	}
	goto h
k:
	Fn24872(m, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = p
	goto l
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23568(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn23888(m, c, b+8, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn23548(m, l0, c, l2)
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
	Fn25407(m, j)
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
	Fn25407(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23671(m *base.Module, l0 int32) {
	a := m.M
	var g, h, c, i, j, k, l, b, e, f, d, n, o, p, q, r int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23909956
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23909932
	c = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if c != 0 {
		goto d
	}
e:
	Fn23585(m, l0+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto f
	}
g:
	Fn24872(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = m.G0
	m.G0 = r + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto e
	}
a:
	return
f:
	e = b - 4
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto h
	}
b:
	Fn24872(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	d = f<<6 + b + -64
i:
	n = Fn26647(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b != n {
		d = d + -64
		goto i
	}
	goto b
	goto b
}
func Fn23672(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, e, c, j, k, l, n, b, f, g, d, o, p, q, r int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23909956
	e = l0 - 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 23909932
	c = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if c != 0 {
		goto d
	}
e:
	Fn23585(m, l0+20)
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
	Fn24872(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
h:
	d = g<<6 + b + -64
i:
	o = Fn26647(m, d)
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
func Fn23673(m *base.Module, l0 int32) {
	a := m.M
	var h, i, e, c, j, k, l, n, b, f, g, d, o, p, q, r int32
	var s int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23909956
	e = l0 - 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 23909932
	c = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if c != 0 {
		goto d
	}
e:
	Fn23585(m, l0+20)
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
	Fn24872(m, e)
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
	Fn24872(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
h:
	d = g<<6 + b + -64
i:
	o = Fn26647(m, d)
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
func Fn23676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, c, n, o, p, q, r, s, t, u, f, v, i, w, x, y int32
	var z, A, B, j, b, d, g, C, D, E, F, G, e, h, k, H int32
	var I, J, K, L, N int32
	_, _ = J, L
	l = m.G0
	c = l - 80
	m.G0 = c
	n = Fn27948(m, l1, 8800989)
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
	u = Fn24665(m, l1, l4)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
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
	J = Fn26655(m, I+i, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	L = Fn26647(m, b)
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
	q = Fn27948(m, l1+1, 8615097)
	a = m.M
	if q != 0 {
		goto a
	}
	f = 10
	goto c
h:
	p = Fn27948(m, l1+1, 8699847)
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
	F = Fn26892(m, g)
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
func Fn23830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, c, d, f, g, h int32
	var i, j, k, l int64
	b = l2
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 9 {
		i = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i
		j = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
		k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		l = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		return
	}
	if uint32(b-1) <= 998 {
		c = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
		d = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
		*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(b)
		*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4
		f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+21)) = uint16(f)
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(g)
		h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 65810
	return
}
func Fn23930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, p, f, h, i, q, r, j, k, l, n, g, o, s, c, t int32
	var u, v, w, b, x, y, z, A, B, d int32
	_ = u
	e = 0
	p = m.G0
	f = p - 48
	m.G0 = f
	h = 12
	i = l0 + h
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	switch q {
	case 0:
		l = 9355702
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
d:
	g = 0
	o = Fn25527(m, f+h, n, g, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = Fn23917(m, o, 1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn25523(m, o)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < w {
		d = e
		goto b
	}
	b = Fn25405(m, 20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 23915452
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B + 1
	d = b
b:
	m.G0 = f + 48
	return d
c:
	n = l
	goto d
e:
	l = l0 + 31
	goto c
f:
	r = *(*int32)(unsafe.Add(a, uint32(i)+28))
	j = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if j != 0 {
		goto h
	}
	k = 9355702
i:
	n = k
	goto d
h:
	k = j
	goto i
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	if c == 0 {
		d = e
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = e
	goto b
}
func Fn23956(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn25405(m, b<<3)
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
	Fn25407(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn23957(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn25405(m, b<<3)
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
	Fn25407(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn23982(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _, _, _, _, _, _, _, _, _ = e, g, i, k, n, p, r, t, v, x, z, B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23916104
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+792)))
	if b != 0 {
		goto b
	}
c:
	e = Fn26647(m, l0+720)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn26647(m, l0+656)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn26647(m, l0+592)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn26647(m, l0+528)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26647(m, l0+464)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26647(m, l0+400)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn26647(m, l0+336)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn26647(m, l0+272)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26647(m, l0+208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26647(m, l0+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26647(m, l0+76)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn26647(m, l0+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return l0
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	Fn25407(m, c)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto c
	}
a:
	return 0
}
func Fn23986(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn25405(m, b<<3)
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
	Fn25407(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn24085(m *base.Module) int32 {
	a := m.M
	var g, c, h, i, j, k, b, l, d, n, o, p, f, q, r, s int32
	var t, u, v, w, x, y int32
	var e int64
	_, _ = o, v
	g = m.G0
	c = g - 160
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[164]))
	if h == 2 {
		goto b
	}
	i = Fn26496(m, 25704156)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[165])) = uint8(k)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307000
	d = -156
c:
	n = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[166]))))
	o = Fn26533(m, b, n)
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
	q = Fn26545(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn26581(m, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = s
	Fn24923(m, 13, 16470)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26540(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn26497(m, 25704156)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, _consts[167]))
	m.G0 = c + 160
	return y
a:
	return 0
}
func Fn24097(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, j, d, e, k, c, f, g, h, l, n, i, o int32
	b = Fn25405(m, 52)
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
func Fn24126(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn24130(m *base.Module, l0 int32, l1 int32) {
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
	Fn24118(m, l0, l1)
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
	k = Fn26628(m, l1, b+10, 0, 1)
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
	r = Fn26628(m, l1, b+12, 0, 1)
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
	x = Fn26628(m, l1, b+14, 0, 1)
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
func Fn24190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, c, d, n, o, p, e, f, q, g, r, s, t, u, h, b int32
	var v, w, x, i, y, z, A, B, C, D, j, k int32
	_, _ = n, C
	l = m.G0
	c = l + -64
	m.G0 = c
	d = l0 + 12
	n = Fn26653(m, d, l2)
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
	Fn26690(m, d, f)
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
	i = Fn26640(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26658(m, i, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn26566(m, x, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26647(m, i)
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
	Fn24189(m, l0, l3, v+int32(uint32(b)>>12)&1048574+4)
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
func Fn24205(m *base.Module, l0 int32, l1 int64, l2 int32) {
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
	v = Fn27843(m, base.F64_convert_i64_u(l1))
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = Fn27843(m, base.F64_convert_i32_s(x))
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
func Fn24281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, g, h, i, j, e int32
	var d, k int64
	b = 0
	d = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	k = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23928460
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	Fn24282(m, l0, l1, c+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 <= j {
		e = 56
		base.MemoryCopy(m, l0+e, l1+e, int32(768))
	} else {
	}
	m.G0 = c + 16
	return l0
}
func Fn24309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, c, p, q, r, s, t, d, u, e, v int32
	var f, w, x, y, g, z, h, A, B, i int32
	_, _ = s, A
	j = m.G0
	b = j - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	c = Fn25525(m, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = Fn24935(m, c, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v <= e {
		goto c
	}
d:
	if d == 0 {
		h = e
		goto e
	}
	g = e
f:
	Fn25951(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = g
e:
	A = Fn25523(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = h
g:
	m.G0 = b + 48
	return i
a:
	return 0
b:
	i = 0
	goto g
h:
	x = Fn24501(m, f, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
	goto f
c:
	f = Fn25405(m, 64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
}
func Fn24448(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, d, o, p, q, e, r int32
	var s, t, u, v, w int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23933432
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
	u = Fn24694(m, l0)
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
func Fn24493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn24669(m *base.Module, l0 int32) {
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
func Fn24712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, o, c, p, f, q, r, g, s, t, u, h, v, w, x, i int32
	var j, y, k, l, d, e, n, z, A, B, C int32
	_, _ = t, A
	b = Fn26805(m, 0, 9180643, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn26792(m, b, 8546982, 0, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = Fn24713(m, c, l0, l2)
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
	Fn26767(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l1 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	x = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(w)>>28))+uint32(_consts[168]))))
	i = x
g:
	if i == 7 {
		goto h
	}
i:
	return b
b:
	g = Fn26792(m, b, 8545142, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn26779(m, g, f, l1, l2)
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
	n = Fn26792(m, b, 8545142, 0, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn26779(m, n, e, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn26767(m, n)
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
func Fn24866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, i, d, j, k, c, e, f, l, n int32
	g = m.G0
	b = g - 16
	m.G0 = b
	Fn26629(m, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(i) < 32 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = Fn24867(m, l1, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < k {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c == 0 {
		goto a
	}
	switch l2 - 16 {
	case 0:
		e = c
		goto c
	default:
	case 16:
		goto d
	}
a:
	m.G0 = b + 16
	return l3
b:
	return 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	Fn26639(m, l3, 1, b+8, -1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	goto a
d:
	e = c + 4
	goto c
}
func Fn24910(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn25058(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25121(m *base.Module, l0 int32) int32 {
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
	Fn25407(m, u)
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
	x = Fn25114(m, l0+4)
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
	Fn26371(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn25135(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn25124(m, B, e)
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
	D = Fn26533(m, l1, e)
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
func Fn25136(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn25124(m, B, e)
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
	D = Fn26533(m, l1, e)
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
func Fn25137(m *base.Module, l0 int32, l1 int32) {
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
func Fn25153(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn25123(m, B, e)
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
	D = Fn26533(m, l1, e)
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
func Fn25154(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn25123(m, B, e)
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
	D = Fn26533(m, l1, e)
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
func Fn25159(m *base.Module, l0 int32, l1 int32) {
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
func Fn25212(m *base.Module, l0 int32) {
	a := m.M
	var b, e, k, f, l, g, c, n, d, h, o, i, p, q, j, r int32
	var s, t, u, v int32
	_ = s
	b = l0 + 68
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	if e&1 != 0 {
		goto d
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if f&1 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = base.I32_extend16_s(e)
	if g < 0 {
		goto e
	}
	c = g >> 5
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = base.I32_extend16_s(f)
	if d < 0 {
		goto g
	}
	h = d >> 5
h:
	if c != h {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d&2 != 0 {
		goto i
	}
	i = o
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if q&2 != 0 {
		goto k
	}
	j = p
l:
	r = Fn27942(m, j, i, c<<1)
	a = m.M
	if r == 0 {
		goto b
	}
a:
	s = Fn26653(m, b, l0+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(base.B2i32(u != 0))
	Fn25213(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
b:
	return
d:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if k&1 == 0 {
		goto a
	}
	goto b
e:
	c = l
	goto f
g:
	h = n
	goto h
i:
	i = l0 + 10
	goto j
k:
	j = l0 + 74
	goto l
c:
	return
}
func Fn25372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, p, q, i, b, c, d, j, r, e, k, f, l, g, n, s int32
	var o int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h+l1<<3)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	b = l1
	c = l3
	d = p
	for {
		j = d >> 31
		r = int32(*(*uint8)(unsafe.Add(a, uint32(i+(d^j-j)+l2+1))))
		e = h + 8 + b<<3
		k = b
		for {
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			l = 1
			g = k + l
			n = f >> 31
			s = int32(*(*uint8)(unsafe.Add(a, uint32(i+(f^n-n)+l2+l))))
			if r == s {
				e = e + 8
				k = g
				continue
			}
			break
			break
		}
		o = 1
		if o < c {
			b = g
			c = c - o
			d = f
			continue
		}
		break
		break
	}
	return g
}
func Fn25376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, p, q, r, s, g, h, d, t, i, c, j, k, u, e, l int32
	var v, n, o, f int32
	b = Fn25405(m, 32)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = 23948832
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
func Fn25415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	o := m.M
	var f, c, d, g, a, b, h, i, j, k, e, l, n int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
d:
	n = 0
e:
	return n
a:
	if l1 != 0 {
		goto f
	}
	f = 0
g:
	return f
f:
	f = -1
	goto g
b:
	return 1
c:
	c = l0
	d = l1
	g = l2
h:
	a = int32(*(*uint8)(unsafe.Add(o, uint32(d))))
	b = int32(*(*uint8)(unsafe.Add(o, uint32(c))))
	if b == 0 {
		goto i
	}
	if a&255 == 0 {
		goto j
	}
	if uint32((b-65)&255) < 26 {
		goto k
	}
	i = b
l:
	if uint32((a-65)&255) < 26 {
		goto m
	}
	j = a
n:
	k = i - j&255
	if k != 0 {
		n = k
		goto e
	}
	e = 1
	l = g - e
	if l != 0 {
		c = c + e
		d = d + e
		g = l
		goto h
	}
	goto d
i:
	if a&255 != 0 {
		goto o
	}
	h = 0
p:
	return h
o:
	h = -1
	goto p
j:
	return 1
k:
	i = b | 32
	goto l
m:
	j = a | 32
	goto n
}
func Fn25529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, c, f, g, h, i, j, k, l, n int32
	var o, p, q, r, s int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23950300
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
func Fn25620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, i, c, j, k, l, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < d {
		goto c
	}
	b = Fn25405(m, 44)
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
	c = 23968292
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23968152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23968432
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	return b
}
func Fn25647(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, f, k, g, c, h, d, l, n, i, o, p, q, e int32
	_ = p
	j = m.G0
	b = j - 16
	m.G0 = b
	f = 2
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < k {
		e = f
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if g&17 == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = f
a:
	m.G0 = b + 16
	return e
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c < 0 {
		goto e
	}
	i = c >> 5
f:
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	p = Fn25697(m, n, d, d+i<<1, o, b+12)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = q
	goto a
c:
	c = base.I32_extend16_s(g)
	if c&2 != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		d = h
		goto b
	}
	goto d
g:
	d = l1 + 6
	goto b
e:
	i = l
	goto f
}
func Fn25679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn25687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, b, l, n, o, p, q, x, y, z, A, r, c, B, f, g int32
	var C, s, d, D, e, h, E, j, k, t, i, u, F int32
	var v int64
	_ = z
	w = m.G0
	b = w - 48
	m.G0 = b
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if l&1 != 0 {
		goto d
	}
	n = l & 30
e:
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(n)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = v
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	if l4 < o {
		goto f
	}
	p = l4
g:
	if l2 != 0 {
		goto h
	}
	q = l4
i:
	x = Fn25670(m, b+12, q, l5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r != 0 {
		goto l
	}
m:
	m.G0 = b + 48
	return
d:
	n = 2
	goto e
f:
	p = (l2 - l1) >> 1
	goto g
h:
	q = p
	goto i
a:
	return
j:
	z = Fn25686(m, l0, l1, l2, b+12, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto k
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = (B - r) >> 1
	if f < -1 {
		goto b
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if g&16 == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = g & 2
	if s != 0 {
		goto n
	}
	d = C
o:
	if f == -1 {
		goto p
	}
	if f < d {
		goto q
	}
	t = d
r:
	i = t
s:
	if i <= 1023 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	u = g | -32
u:
	F = u & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(F)
b:
	goto m
n:
	d = 29
	goto o
p:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s != 0 {
		goto v
	}
	e = D
w:
	if d <= 0 {
		k = e
		goto c
	}
	h = e
x:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if E == 0 {
		k = h
		goto c
	}
	j = h + 2
	if uint32(j) < uint32(e+d<<1) {
		h = j
		goto x
	}
	k = j
c:
	i = (k - e) >> 1
	goto s
v:
	e = c + 6
	goto w
q:
	t = f
	goto r
t:
	u = g&31 | i<<5
	goto u
}
func Fn25708(m *base.Module, l0 int32) int32 {
	d := m.M
	var f, l, g, a, j, n, k, h, b, e, o, i, c int32
	f = 0
	l = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(d, uint32(l0)+4)))
	if g < f {
		goto b
	}
	a = g >> 5
c:
	j = 0
	if base.B2i32(a <= j)|base.B2i32(a == j) != 0 {
		c = f
		goto a
	}
	n = *(*int32)(unsafe.Add(d, uint32(l0)+16))
	if g&2 != 0 {
		goto d
	}
	k = n
e:
	h = k
	b = f
f:
	e = int32(*(*uint16)(unsafe.Add(d, uint32(h))))
	if 256 <= uint32(e) {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(d, uint32(e)+uint32(_consts[169]))))
	if o&4 == 0 {
		c = b
		goto a
	}
h:
	i = b + 1
	if base.B2i32(i < a)&base.B2i32(uint32(i) < uint32(a)) != 0 {
		h = h + 2
		b = i
		goto f
	}
	c = a
a:
	return c
b:
	a = l
	goto c
d:
	k = l0 + 6
	goto e
g:
	if uint32((e-8234)&65535) < 65508 {
		c = b
		goto a
	}
	if 24 <= uint32((e-8208)&65535) {
		goto h
	}
	c = b
	goto a
}
func Fn25724(m *base.Module) int32 {
	a := m.M
	var c, h, i, e, b, j, k, l, n, d, f, o, p, g int32
	c = *(*int32)(unsafe.Add(a, _consts[170]))
	if c == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h == 0 {
		goto b
	}
	Fn25407(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	e = 0
	*(*int32)(unsafe.Add(a, _consts[171])) = e
	*(*int32)(unsafe.Add(a, _consts[170])) = e
	b = *(*int32)(unsafe.Add(a, _consts[172]))
	if b != 0 {
		goto e
	}
f:
	d = 0
	*(*int32)(unsafe.Add(a, _consts[173])) = d
	*(*int32)(unsafe.Add(a, _consts[172])) = d
	f = *(*int32)(unsafe.Add(a, _consts[174]))
	if f == d {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if o&1 == 0 {
		goto c
	}
	Fn25407(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*uint8)(unsafe.Add(a, _consts[175])) = uint8(g)
	*(*int32)(unsafe.Add(a, _consts[174])) = g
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
	Fn24872(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25407(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f int64
	var j, b, k, g, l, n, c, o, p, d, h, q, r, s, e, i int32
	f = Fn26918(m, l1)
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
	Fn26919(m, l1, base.I64_extend_i32_s(q+b))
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
	Fn26919(m, l1, base.I64_extend32_s(f))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, d, e, f, n, o, c, i, h, p, g, q, r, s int32
	var t, u, v, w int32
	var j int64
	_, _ = n, v
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l <= 0 {
		goto c
	}
d:
	m.G0 = b + 16
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+536)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = j
	Fn21791(m, f+4)
	a = m.M
	n = Fn26925(m, l0+112, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24039020
	c = l0 + 264
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	if i != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if g == c {
		goto b
	}
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+40))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto d
	}
a:
	return
e:
	h = 0
	goto f
}
func Fn25927(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, c, b, g, h, i, j, k, l, n, o, p, q, r, e int32
	d = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	b = Fn25405(m, 144)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328000
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 24041400
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	j = Fn26999(m, b+116, 15796, 0, c+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn25885(m, l, j, c+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o <= 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = d
b:
	m.G0 = c + 16
	return e
a:
	return 0
c:
	e = b
	goto b
}
func Fn25970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, d, v, w, e, f, g, j, k, l, n, o, p, q, h int32
	var c, r, s, t, u int32
	b = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b < d {
		goto a
	}
	s = b
b:
	if s < i {
		goto c
	}
	t = b
d:
	u = t
e:
	return u
a:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = i
	f = v
	g = w
	j = b
	k = d
f:
	if e == 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = base.I32_extend8_s(l)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	p = base.I32_extend8_s(o)
	if p < n {
		goto h
	}
	q = j
i:
	if n < p {
		goto j
	}
	h = q
k:
	if l != o {
		u = h
		goto e
	}
	c = 1
	r = k - c
	if r != 0 {
		e = e - c
		f = f + c
		g = g + c
		j = h
		k = r
		goto f
	}
	s = d
	goto b
g:
	return 1
h:
	q = 1
	goto i
j:
	h = -1
	goto k
c:
	t = -1
	goto d
}
func Fn25992(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, d, e, h, i, j, k, l, n, b, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_ = v
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 <= e {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h <= e {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.T0[k].(func(*base.Module, int32, int32))(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = n
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	m.T0[p].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+76))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+60))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l1, x)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	C = m.G0
	m.G0 = C + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e <= i {
		b = c
		goto b
	}
	goto e
a:
	return
}
func Fn25993(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	_ = x
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.T0[f].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+48))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h <= k {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+60))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l1, u-1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(l0)+12)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, z, A, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
d:
	F = m.G0
	m.G0 = F + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+12)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+72))
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, n, o, p-1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	goto d
}
func Fn26008(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[176]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[176]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 3796
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[177]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[176]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[176]))))
	return h & 31
}
func Fn26012(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[176]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[176]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 3796
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[177]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[176]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[178]))))
	return h & 3
}
func Fn26019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn25527(m, b, l0, f, f, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn25338(m, g, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn25523(m, g)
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
	q = Fn26930(m, b, l1, base.I64_extend_i32_s(l2), l3)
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
func Fn26041(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[179]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[179]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4756
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[180]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[179]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[179]))))
	return h & 31
}
func Fn26273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, f, b, g, d int32
	var h, i, j, k, l, n int64
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e <= c {
		goto a
	}
	d = c
b:
	return d
a:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		h = *(*int64)(unsafe.Add(a, uint32(b)))
		i = *(*int64)(unsafe.Add(a, uint32(b)+8))
		j = *(*int64)(unsafe.Add(a, uint32(b)+16))
		k = *(*int64)(unsafe.Add(a, uint32(b)+24))
		l = *(*int64)(unsafe.Add(a, uint32(b)+32))
		n = *(*int64)(unsafe.Add(a, uint32(b)+40))
		g = 1
		*(*uint8)(unsafe.Add(a, uint32(l1)+34)) = uint8(g)
		*(*int64)(unsafe.Add(a, uint32(l1)+300)) = n
		*(*int64)(unsafe.Add(a, uint32(l1)+292)) = l
		*(*int64)(unsafe.Add(a, uint32(l1)+284)) = k
		*(*int64)(unsafe.Add(a, uint32(l1)+276)) = j
		*(*int64)(unsafe.Add(a, uint32(l1)+268)) = i
		*(*int64)(unsafe.Add(a, uint32(l1)+260)) = h
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l1 + 260
		d = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 308
	return 0
}
func Fn26311(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, _consts[181]))
	if uint32(l0-c) < 128 {
		return 0
	}
	d = *(*int32)(unsafe.Add(a, _consts[182]))
	if uint32(l0-d) < 128 {
		return 1
	}
	e = *(*int32)(unsafe.Add(a, _consts[183]))
	if uint32(l0-e) < 128 {
		return 2
	}
	f = *(*int32)(unsafe.Add(a, _consts[184]))
	if uint32(l0-f) < 128 {
		return 3
	}
	g = *(*int32)(unsafe.Add(a, _consts[185]))
	if uint32(l0-g) < 128 {
		return 4
	}
	h = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(l0-h) < 128 {
		return 5
	}
	i = *(*int32)(unsafe.Add(a, _consts[187]))
	if uint32(l0-i) < 128 {
		return 6
	}
	j = *(*int32)(unsafe.Add(a, _consts[188]))
	if uint32(l0-j) < 128 {
		b = 7
	} else {
		b = -1
	}
	return b
}
func Fn26328(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, l, n, o, g, p, h, i, c, j, q, r, s int32
	var k, t, u int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if 0 < e {
		goto c
	}
d:
	Fn25407(m, d)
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
	Fn25407(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn25407(m, l0)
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
	Fn25407(m, n)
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
	Fn25407(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, p, b, q, r, g, s, c, h, j, t, e, u, v, d, w int32
	var x, k, y, l, n, i, o int32
	var z int64
	f = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	if l0 == f {
		goto c
	}
	g = l0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s <= 0 {
		goto e
	}
	o = f
f:
	m.G0 = b + 48
	return o
c:
	q = Fn25518(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		g = q
		goto d
	}
g:
	return 0
e:
	c = b + 16
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23948636
	if h < l2 {
		goto h
	}
	j = h
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	t = Fn27955(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	e = 0
	Fn26430(m, b+8, e, e, c, e, e, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < v {
		i = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if w != 0 {
		goto j
	}
	if l3 == 0 {
		goto a
	}
	if d < 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < x {
		goto a
	}
	if d < l2 {
		goto k
	}
	if l2 == d {
		goto l
	}
	l = 15
m:
	n = l
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
a:
	i = d
b:
	o = i
	goto f
h:
	j = l2
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	i = d
	goto b
k:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+d))) = uint8(k)
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if y == -124 {
		n = k
		goto n
	}
	goto a
l:
	l = -124
	goto m
}
func Fn26488(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, c, g, h, d, i, j, e, q, f, k, r, s, l int32
	var t, u, v, n int32
	_ = u
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 0 {
		goto b
	}
	b = l0 + 12
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == c {
		goto e
	}
	g = c
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if c != c {
		goto d
	}
	h = l0 + 8
g:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == d {
		goto h
	}
	i = d
i:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if d != d {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j&2147483647 == 0 {
		goto b
	}
	e = j
j:
	q = m.G0
	f = q - 16
	m.G0 = f
	k = -100
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r != e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	l = k + 2
	if l != 0 {
		k = l
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == t {
		goto c
	}
a:
	m.G0 = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n&2147483647 != 0 {
		e = n
		goto j
	}
b:
	return
e:
	g = c | -2147483648
	goto f
h:
	i = d + 1
	goto i
c:
	u = Fn27966(m, b, e, 0)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v == e {
		goto c
	}
	goto a
	goto a
}
func Fn26788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, e, f, g, h, i, c, j, k int32
	d = m.G0
	a = d - 144
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 24309160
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
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 24325672
	Fn26789(m, c, a+12, a+4, l3)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
f:
	Fn26767(m, a+32)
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
	g = Fn26786(m, l0, l1, a+32, l3)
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
func Fn26924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, j, d, k, l, n, e, o, p, q, f, r, s, t, u int32
	var c int32
	var v, w, g, x, y, h int64
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 878368812 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 878368812 {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if d != k {
		c = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if l != n {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e <= o {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+40))
	w = m.T0[p].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = w
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f <= r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	t = *(*int32)(unsafe.Add(a, uint32(s)+40))
	y = m.T0[t].(func(*base.Module, int32) int64)(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	h = y
f:
	c = base.B2i32(g == h)
a:
	return c
c:
	v = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	g = v + base.I64_extend_i32_s(e)
	goto d
b:
	return 0
e:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	h = x + base.I64_extend_i32_s(f)
	goto f
}
func Fn26931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, h, b, i, j, c, d int32
	var f, k int64
	e = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < g {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 0 < h {
		goto b
	}
	b = Fn26926(m, l0, 64, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24328536
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	f = -1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	k = int64(*(*int32)(unsafe.Add(a, uint32(l1)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c + 32
	d = b
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	return 0
c:
	return 0
}
func Fn27038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, g, b, l, n, h, c, o, p, q, i, e, r, j, f int32
	k = m.G0
	d = k - 16
	m.G0 = d
	g = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(124)))
	b = Fn27977(m, g)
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
	n = Fn27955(m, l2)
	a = m.M
	h = n + 1
	c = Fn27977(m, h)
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
	o = Fn27234(m, l1, d+12)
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
	q = Fn27955(m, l1)
	a = m.M
	i = q + 1
	e = Fn27977(m, i)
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
	Fn27978(m, c)
	a = m.M
g:
	Fn27978(m, b)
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
func Fn27138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, e, j, k, l, n, o, c, p, q, f, r, s, g, d int32
	var h int64
	i = m.G0
	b = i - 48
	m.G0 = b
	e = -1
	j = Fn27136(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 0 {
		d = e
		goto b
	}
	if l3 < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = 4294967300
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	o = *(*int32)(unsafe.Add(a, uint32(n)+44))
	c = Fn27110(m, l0, o, l2, l3, b+12, 0, b+16, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = q
e:
	Fn27076(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 1 {
		goto f
	}
	g = s
g:
	d = g
b:
	m.G0 = b + 48
	return d
a:
	return 0
c:
	Fn27161(m, l0, 8844433, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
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
func Fn27139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, e, i, j, k, l, n, c, o, p, f, q, r, g, d int32
	h = m.G0
	b = h - 48
	m.G0 = b
	e = -1
	i = Fn27136(m, l0)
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
	c = Fn27109(m, l0, n, b+8, b+12, b+16, 2)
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
	Fn27076(m, c)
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
	Fn27161(m, l0, 8844344, 0)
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
func Fn27457(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32) int32 {
	a := m.M
	var c, e, bC, bD, bE, f, P, Q, bF, bG, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, u, v, p, q, ad, r, bH, ae, d, b int32
	var w, x, y, z, A, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, g, at, au, h, av, aw, i, ax, ay, j, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, B, C, D, aW, aX, aY, aZ, a0, a1, a2, a3, E int32
	var F, G, a4, a5, a6, a7, a8, a9, ba, H, I, J, bb, bc, bd, be int32
	var bf, bg, K, L, N, bh, bi, bj, bI, bk, bJ, bl, bK, bm, bL, bn int32
	var bM, bo, bN, bp, bO, bq, bP, br, bQ, bs, bR, bt, bS, bu, bT, bv int32
	var bU, bw, bV, bx, bW, bX, O, by, s, bY, bz, bA, bZ, o, n, b0 int32
	var t, b1, b2, b3, bB int32
	var b4, b5, b6, b7, l, k int64
	c = m.G0
	e = c + -64
	m.G0 = e
	if l2 != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 7719281312240119090
		*(*int64)(unsafe.Add(a, uint32(e))) = 3684054920433006693
		*(*int64)(unsafe.Add(a, uint32(e)+48)) = l4
		bC = *(*int32)(unsafe.Add(a, uint32(l5)))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = bC
		b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(e)+56)) = b4
		b5 = *(*int64)(unsafe.Add(a, uint32(l5+4)))
		*(*int64)(unsafe.Add(a, uint32(e)+20)) = b5
		b6 = *(*int64)(unsafe.Add(a, uint32(l5+12)))
		*(*int64)(unsafe.Add(a, uint32(e)+28)) = b6
		b7 = *(*int64)(unsafe.Add(a, uint32(l5+20)))
		*(*int64)(unsafe.Add(a, uint32(e)+36)) = b7
		bD = *(*int32)(unsafe.Add(a, uint32(l5+28)))
		*(*int32)(unsafe.Add(a, uint32(e)+44)) = bD
		bE = m.G0
		f = bE + -64
		P = *(*int32)(unsafe.Add(a, uint32(c+-4)))
		Q = *(*int32)(unsafe.Add(a, uint32(c+-8)))
		bF = *(*int32)(unsafe.Add(a, uint32(c+-12)))
		bG = *(*int32)(unsafe.Add(a, uint32(c+-16)))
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
		p = bF
		q = bG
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
					bH = int32(*(*uint8)(unsafe.Add(a, uint32(u+r))))
					*(*uint8)(unsafe.Add(a, uint32(r+f))) = uint8(bH)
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
			bI = *(*int32)(unsafe.Add(a, uint32(d+bj)))
			bk = 8
			bJ = *(*int32)(unsafe.Add(a, uint32(d+bk)))
			bl = 12
			bK = *(*int32)(unsafe.Add(a, uint32(d+bl)))
			bm = 16
			bL = *(*int32)(unsafe.Add(a, uint32(d+bm)))
			bn = 20
			bM = *(*int32)(unsafe.Add(a, uint32(d+bn)))
			bo = 24
			bN = *(*int32)(unsafe.Add(a, uint32(d+bo)))
			bp = 28
			bO = *(*int32)(unsafe.Add(a, uint32(d+bp)))
			bq = 32
			bP = *(*int32)(unsafe.Add(a, uint32(d+bq)))
			br = 36
			bQ = *(*int32)(unsafe.Add(a, uint32(d+br)))
			bs = 40
			bR = *(*int32)(unsafe.Add(a, uint32(d+bs)))
			bt = 44
			bS = *(*int32)(unsafe.Add(a, uint32(d+bt)))
			bu = 48
			bT = *(*int32)(unsafe.Add(a, uint32(d+bu)))
			bv = 52
			bU = *(*int32)(unsafe.Add(a, uint32(d+bv)))
			bw = 56
			bV = *(*int32)(unsafe.Add(a, uint32(d+bw)))
			bx = 60
			bW = *(*int32)(unsafe.Add(a, uint32(d+bx)))
			bX = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(b))) = bX ^ (K + ac)
			*(*int32)(unsafe.Add(a, uint32(b+bx))) = bW ^ (L + P)
			*(*int32)(unsafe.Add(a, uint32(b+bw))) = bV ^ (C + Q)
			*(*int32)(unsafe.Add(a, uint32(b+bv))) = bU ^ (F + p)
			*(*int32)(unsafe.Add(a, uint32(b+bu))) = bT ^ (I + q)
			*(*int32)(unsafe.Add(a, uint32(b+bt))) = bS ^ (J + R)
			*(*int32)(unsafe.Add(a, uint32(b+bs))) = bR ^ (N + S)
			*(*int32)(unsafe.Add(a, uint32(b+br))) = bQ ^ (D + T)
			*(*int32)(unsafe.Add(a, uint32(b+bq))) = bP ^ (G + U)
			*(*int32)(unsafe.Add(a, uint32(b+bp))) = bO ^ (a4 + V)
			*(*int32)(unsafe.Add(a, uint32(b+bo))) = bN ^ (bb + W)
			*(*int32)(unsafe.Add(a, uint32(b+bn))) = bM ^ (bh + X)
			*(*int32)(unsafe.Add(a, uint32(b+bm))) = bL ^ (aW + Y)
			*(*int32)(unsafe.Add(a, uint32(b+bl))) = bK ^ (B + Z)
			*(*int32)(unsafe.Add(a, uint32(b+bk))) = bJ ^ (E + aa)
			*(*int32)(unsafe.Add(a, uint32(b+bj))) = bI ^ (H + ab)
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
				bY = int32(*(*uint8)(unsafe.Add(a, uint32(s+b))))
				*(*uint8)(unsafe.Add(a, uint32(s+w))) = uint8(bY)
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
		bZ = m.G0
		o = bZ - 16
		*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
		n = 0
		for {
			b0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			t = 0
			*(*uint8)(unsafe.Add(a, uint32(b0+n))) = uint8(t)
			b1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			*(*uint8)(unsafe.Add(a, uint32(b1+n+1))) = uint8(t)
			b2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			*(*uint8)(unsafe.Add(a, uint32(b2+n+2))) = uint8(t)
			b3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			*(*uint8)(unsafe.Add(a, uint32(b3+n+3))) = uint8(t)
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
func Fn27475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn27482(m)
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
func Fn27483(m *base.Module, l0 int32, l1 int32) {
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
func Fn27562(m *base.Module, l0 int32) int32 {
	b := m.M
	var j, a, c, f, g, d, k, i, e, h int32
	j = 0
	if l0 == j {
		goto c
	}
	a = l0
	c = l0
	f = j
d:
	g = *(*int32)(unsafe.Add(b, uint32(a)))
	d = int32(*(*uint16)(unsafe.Add(b, uint32(a)+8)))
	if uint32(d) <= 28788 {
		goto e
	}
	if d == 39169 {
		goto a
	}
	if d == 28789 {
		goto a
	}
	e = c
	h = a
b:
	if g != 0 {
		a = g
		c = e
		f = h
		goto d
	}
	return e
c:
	return 0
a:
	*(*int32)(unsafe.Add(b, uint32(a))) = 0
	k = *(*int32)(unsafe.Add(b, uint32(a)+12))
	Fn27978(m, k)
	b = m.M
	Fn27978(m, a)
	b = m.M
	if a == c {
		goto f
	}
	i = c
g:
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = g
	e = i
	h = f
	goto b
e:
	if d == 1 {
		goto a
	}
	if d == 25461 {
		goto a
	}
	e = c
	h = a
	goto b
f:
	i = g
	goto g
h:
	e = i
	h = 0
	goto b
}
func Fn27608(m *base.Module, l0 int32) {
	a := m.M
	var e, j, c, k, l, n, o int32
	var p, f, g, d, b, q, h, i, r int64
	if l0 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		if e == 0 {
			p = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			b = p
		} else {
			*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
			j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			*(*int64)(unsafe.Add(a, uint32(j)+32)) = 0
			f = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			g = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			if uint64(g) < uint64(f) {
				d = f
			} else {
				d = g
			}
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
			b = d
		}
		q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		if uint64(b) < uint64(q) {
			h = b
			c = base.I32_wrap_i64(b) << 4
			for {
				k = *(*int32)(unsafe.Add(a, uint32(l0)))
				l = *(*int32)(unsafe.Add(a, uint32(k+c)))
				Fn27978(m, l)
				a = m.M
				i = h + 1
				r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				if uint64(i) < uint64(r) {
					h = i
					c = c + 16
					continue
				}
				break
				break
			}
		} else {
		}
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		Fn27978(m, n)
		a = m.M
		o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn27978(m, o)
		a = m.M
		Fn27978(m, l0)
		a = m.M
	} else {
	}
	return
}
func Fn27741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, d, e, f, k, b, l, n, g, o, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = Fn27732(m, l0, c+12, 25709156, 25709160, 1)
	a = m.M
	e = -1
	if d == e {
		*(*int32)(unsafe.Add(a, _consts[31])) = 44
		i = e
	} else {
		f = *(*int32)(unsafe.Add(a, _consts[189]))
		k = m.G0
		b = k - 16
		m.G0 = b
		l = Fn27955(m, f)
		a = m.M
		n = m.Wasi_snapshot_preview1.Path_readlink(m, d, f, l, l1, l2, b+12)
		a = m.M
		g = n & 65535
		if g != 0 {
			*(*int32)(unsafe.Add(a, _consts[31])) = g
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
func Fn27762(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, o, g, h, i, j, c, b, p, q, r, k, d, l, n, e int32
	_ = q
	f = -1
	o = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	if o != 0 {
		e = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[191]))
	if g == 0 {
		goto c
	}
	i = g
d:
	j = *(*int32)(unsafe.Add(a, _consts[192]))
	if j == 32 {
		goto e
	}
	k = i
	d = j
f:
	*(*int32)(unsafe.Add(a, _consts[192])) = d + 1
	l = k + d<<2
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l+132))) = n
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l0
	e = n
b:
	return e
c:
	h = 25709212
	*(*int32)(unsafe.Add(a, _consts[191])) = h
	i = h
	goto d
e:
	c = base.I32_wrap_i64(base.I64_extend_i32_u(int32(260)) * base.I64_extend_i32_u(int32(1)))
	b = Fn27977(m, c)
	a = m.M
	if b == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if p&3 == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), c)
a:
	if b == 0 {
		e = f
		goto b
	}
	q = 25709200
	r = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, _consts[191])) = b
	k = b
	d = 0
	goto f
}
func Fn27781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, Q, p, R, x, i, y, e, z, A, g, k, q, B, S int32
	var C, D, E, r, l, T, U, V, c, s, W, t, X, F, j, G int32
	var f, H, I, h, n, u, J, Y, K, L, N, v, o, Z, aa, ab int32
	var d, w, ac, ad, ae int32
	var af, ag, O int64
	P = m.G0
	b = P - 32
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = Q + 131072
	if p == 14 {
		goto k
	}
	i = p >> 16
	y = 65535
	e = p & y
	if e != y {
		goto e
	}
	if 5 < i {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[193])))
	if z != 0 {
		goto l
	}
	A = 9128942
m:
	s = A
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = W + 131086
	if t == 14 {
		goto n
	}
	j = t >> 16
	G = 65535
	f = t & G
	if f != G {
		goto g
	}
	if 5 < j {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[193])))
	if H != 0 {
		goto o
	}
	I = 9128942
p:
	w = I
h:
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ac + 1900
	O = 32
	*(*int64)(unsafe.Add(a, uint32(b+16))) = base.I64_rotl(ag, O)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(af, O)
	ad = Fn27917(m, l1, 26, 9325613, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto q
	}
	if 26 <= ad {
		goto r
	}
	m.G0 = b + 32
	return l1
k:
	R = *(*int32)(unsafe.Add(a, _consts[193]))
	if R != 0 {
		goto s
	}
	x = 9088660
t:
	s = x
	goto f
s:
	x = 9164328
	goto t
e:
	g = 9355702
	switch i - 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		c = g
	case 3:
		goto w
	case 4:
		goto x
	}
a:
	s = c
	goto f
l:
	A = z + 8
	goto m
i:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if T == 0 {
		c = l
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[193])))
	V = Fn27816(m, l, U)
	a = m.M
	c = V
	goto a
c:
	if e != 0 {
		goto y
	}
	r = k
z:
	if i == 1 {
		c = r
		goto a
	}
	l = r
	goto i
x:
	if 3 < uint32(e) {
		c = g
		goto a
	}
	k = 24599504
	goto c
w:
	if e == 0 {
		l = g
		goto i
	}
	c = g
	goto a
v:
	if 49 < uint32(e) {
		c = g
		goto a
	}
	k = 24599184
	goto c
u:
	if 1 < uint32(e) {
		c = g
		goto a
	}
	k = 24599172
	goto c
y:
	q = k
	B = e
A:
	S = Fn27955(m, q)
	a = m.M
	C = 1
	D = S + q + C
	E = B - C
	if E != 0 {
		q = D
		B = E
		goto A
	}
	r = D
	goto z
n:
	X = *(*int32)(unsafe.Add(a, _consts[193]))
	if X != 0 {
		goto B
	}
	F = 9088660
C:
	w = F
	goto h
B:
	F = 9164328
	goto C
g:
	h = 9355702
	switch j - 1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		d = h
	case 3:
		goto F
	case 4:
		goto G
	}
b:
	w = d
	goto h
o:
	I = H + 8
	goto p
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Z == 0 {
		d = o
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[193])))
	ab = Fn27816(m, o, aa)
	a = m.M
	d = ab
	goto b
d:
	if f != 0 {
		goto H
	}
	v = n
I:
	if j == 1 {
		d = v
		goto b
	}
	o = v
	goto j
G:
	if 3 < uint32(f) {
		d = h
		goto b
	}
	n = 24599504
	goto d
F:
	if f == 0 {
		o = h
		goto j
	}
	d = h
	goto b
E:
	if 49 < uint32(f) {
		d = h
		goto b
	}
	n = 24599184
	goto d
D:
	if 1 < uint32(f) {
		d = h
		goto b
	}
	n = 24599172
	goto d
H:
	u = n
	J = f
J:
	Y = Fn27955(m, u)
	a = m.M
	K = 1
	L = Y + u + K
	N = J - K
	if N != 0 {
		u = L
		J = N
		goto J
	}
	v = L
	goto I
q:
	return 0
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn27823(m *base.Module, l0 float64) float64 {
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
	B = Fn27843(m, b)
	e = base.F64_add(B, float64(0.6931471805599453))
	goto a
g:
	o = float64(1)
	C = Fn27843(m, base.F64_add(base.F64_add(b, b), base.F64_div(o, base.F64_add(b, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), o))))))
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
func Fn27850(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var a, b, f, c, g, h float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>52)) & 2047
	if uint32(e) <= 1074 {
		goto b
	}
	h = l0
c:
	return h
b:
	if uint32(e) <= 1021 {
		goto d
	}
	a = base.F64_abs(l0)
	b = base.F64_sub(base.F64_add(base.F64_add(a, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), a)
	if base.F64_gt(b, float64(0.5)) != 0 {
		goto e
	}
	f = base.F64_add(a, b)
	if base.F64_le(b, float64(-0.5)) == 0 {
		c = f
		goto a
	}
	c = base.F64_add(f, float64(1))
a:
	if d < 0 {
		goto f
	}
	g = c
g:
	h = g
	goto c
d:
	return base.F64_mul(l0, float64(0))
e:
	c = base.F64_add(base.F64_add(a, b), float64(-1))
	goto a
f:
	g = base.F64_neg(c)
	goto g
}
func Fn27851(m *base.Module, l0 float64, l1 int32) float64 {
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
func Fn27897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn27897(m, l0, b, g)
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
