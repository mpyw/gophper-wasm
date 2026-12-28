//go:build !arm64 && !amd64

package p178

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p177"
	"math"
	"unsafe"
)

func Fn87(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, c, j, k, l, n, o, p, q, r, e, s, f int32
	var t, u, v, w, x, y, z, d int32
	_, _ = v, y
	g = m.G0
	b = g - 16
	m.G0 = b
	if uint32(l1-1) < 4 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	o = Fn11587(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
b:
	m.G0 = b + 16
	return d
c:
	q = Fn11536(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = Fn11278(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = l0 - 24
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if t != 1 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	u = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = Fn11292(m, e, 8808426, 13, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn203(m, f, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn11292(m, e, 8816709, 8, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = e
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+228))
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	c = Fn11539(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		d = c
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if l&64 != 0 {
		d = c
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	d = c
	goto b
a:
	return 0
}
func Fn168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, e, c, p, q, r, s, t int32
	var f, u, v, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	if j == 8 {
		goto c
	}
	d = 0
d:
	l = Fn9561(m, i, d, 8556645, b)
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
	f = Fn120(m, r, s, c, base.B2i32(t != 0))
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
	Fn146(m, p)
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
func Fn172(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9542(m, c, h)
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
	Fn9525(m, j, l, 0, n, k)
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
	o = Fn83(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	z = Fn170(m, b, d+16, w, 1)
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
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	d = t
	goto c
g:
	Fn11796(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn194(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, e, b, p, q, r, f, s, t, u, g, h, c, v, w, x int32
	var y, z, i, d, j, k, l, A, B, C int32
	var n int64
	o = m.G0
	e = 16
	b = o - e
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if q == 8 {
		goto c
	}
	f = 0
d:
	s = Fn9561(m, p, f, 9067766, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	h = g - 8
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if x != 0 {
		goto f
	}
	Fn338(m, c, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	i = z
g:
	d = b + 8
	n = *(*int64)(unsafe.Add(a, uint32(i)+176))
	if uint64(n-2147483648) <= 18446744069414584319 {
		goto h
	}
	if d != 0 {
		goto i
	}
j:
	k = base.I32_wrap_i64(n)
k:
	l = k
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
b:
	m.G0 = b + 16
	return
c:
	f = l0 + e
	goto d
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn146(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	i = c
	goto g
h:
	j = 0
	if d == j {
		k = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	l = 0
	goto l
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto j
m:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn11869(m, B, 8608460, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn302(m *base.Module, l0 int32) int32 {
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
	c = Fn9493(m, q, b+q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if b != 0 {
		goto f
	}
g:
	e = 9384768
	d = 8531921
h:
	f = Fn27955(m, c)
	a = m.M
	g = Fn27955(m, d)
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
	Fn9438(m, c)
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
func Fn365(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[3]))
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
	l = Fn12622(m, 8873668)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l
	p = Fn12622(m, 8708488)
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
func Fn602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, j, d, e, f, g, h, c int32
	b = l0 - 6
	if 5 < uint32(b) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[4])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[5]))))
	d = i
	e = base.B2i32(l3&j == 0)
c:
	if e != 0 {
		goto d
	}
	f = 0
e:
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	g = l1 + 4
	if 11 < uint32(l0) {
		c = g
		goto a
	}
	h = int32(1) << (uint(l0) % 32)
	if h&192 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 196621
	return l1 + 8
b:
	d = -2145910768
	e = 1
	goto c
d:
	f = l2 & 131072
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 - 2145910784
	return l1 + 4
a:
	return c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 458752
	c = l1 + 8
	goto a
g:
	if h&768 != 0 {
		goto h
	}
	if int32(1)<<(uint(l0)%32)&3072 == 0 {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 589824
	return l1 + 8
}
func Fn765(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, c, g, h, b, i, j, k, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
c:
	b = Fn9459(m)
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
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = l
	return
d:
	c = Fn9459(m)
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
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	i = *(*int32)(unsafe.Add(a, _consts[10]))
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
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[11]))))
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	u = Fn27816(m, s+24457136, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	n = 0
	Fn9216(m, l0, n, 8, n, 3, 8568579, b)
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
	j = 25709480
	*(*int32)(unsafe.Add(a, _consts[10])) = j
	k = j
	goto f
g:
	l = d
	goto h
i:
	return
}
func Fn1138(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, c, g, h, u, v, w, x, d, i, j, e int32
	var y, f, k, l, n, o, z, A, B, p, C, D, E int32
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	s = Fn9560(m, r, 8580241, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = c - 16
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		goto e
	}
	i = 1
	j = 0
	e = Fn12257(m, d, -1, j)
	a = m.M
	if e == j {
		f = i
		goto c
	}
	if d == e {
		f = i
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = base.B2i32(y&255 != 0)
c:
	k = f
f:
	if k != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = Fn12434(m, x, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if p == 0 {
		goto h
	}
	Fn1506(m, p, l1, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11869(m, 0, 9034556, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	k = -1
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(c-12)))
	if l != 0 {
		goto i
	}
j:
	o = 9908232
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	Fn1201(m, 5, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n != 0 {
		o = n
		goto k
	}
	goto j
h:
	Fn1201(m, 11, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1158(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, k, v, d, l, n, o, p, w, x, q, r, y int32
	var z, h, i, c, j, A, s, B, C, t, u int32
	_ = w
	e = 0
	if l2 == e {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = f - 16
	g = 0
	if b == g {
		d = g
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		d = g
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	d = v
b:
	if d == 0 {
		goto e
	}
	l = f - 12
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	w = Fn393(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	y = Fn395(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		h = p
		i = r
		c = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	h = p
	i = r
	c = o
c:
	j = f - 12
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	Fn394(m, b, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(s)+24)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	Fn392(m, b, l2, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	h = 1
	i = e
	c = e
	goto c
a:
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	t = c + 1
	if t != 0 {
		goto h
	}
	u = c
i:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = u
	goto g
h:
	u = t
	goto i
}
func Fn1250(m *base.Module, l0 int32, l1 int32) {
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
	u = 9908232
r:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	Fn1201(m, e, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	return
g:
	Fn9523(m)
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
	Fn11869(m, 0, 9034556, d)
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
	Fn12449(m, b)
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
func Fn1339(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn9548(m, c, b+12, i)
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
	Fn9525(m, k, l, n, n, j)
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
	Fn9524(m, g, g)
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
	Fn9533(m, 1, 8958312, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, q, g, i, j, k, r, l, h, n, s, f, e, t, o, p int32
	var u, v, w, x, b, c int32
	d = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if l3 < q {
		b = l3
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		b = l3
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i == 0 {
		b = l3
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j == 0 {
		b = l3
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		b = l3
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r != l {
		b = l3
		c = d
		goto a
	}
	if l == -1 {
		b = l3
		c = d
		goto a
	}
	h = 0
	if g == h {
		f = h
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		f = h
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	f = s
b:
	if f == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b = l3 - x
	c = f
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
	b = l3
	c = d
	goto a
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = t - 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	p = e + 16
	if o == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v&-1008 != 0 {
		goto c
	}
	Fn11207(m, p)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto f
g:
	Fn11591(m, p)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto c
	}
h:
	return
}
func Fn1512(m *base.Module, l0 int32) {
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
	Fn11595(m, l0)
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
	Fn397(m, b)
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
	z = Fn393(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn395(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	i = Fn393(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn395(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[o].(func(*base.Module, int32))(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1570(m *base.Module, l0 int32, l1 int32) {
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
	Fn11869(m, v, 9223788, v)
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
	Fn11307(m, H, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	Fn1570(m, l0, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	Fn12410(m, s)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto o
	}
b:
	return
}
func Fn1682(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, k, f, c, y, l, z, A, B, n, C, o int32
	var D, p, q, g, E, F, r, i, h, G, s, d, e, H, t, I int32
	var j int32
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	w = Fn9560(m, v, 8719175, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto f
	}
g:
	m.G0 = b + 16
	return
a:
	return
f:
	k = 2
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn1683(m, 9928064)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z&4 != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o+(D|f)<<2)))
	if p == -1 {
		i = l
		goto b
	}
	q = p
i:
	g = q + o
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if E != f {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if F != 0 {
		goto c
	}
	h = g
d:
	if h == 0 {
		j = k
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G < 0 {
		j = k
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = Fn27955(m, s)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(I)
	j = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto g
b:
	h = i
	goto d
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(f) < uint32(A) {
		goto l
	}
m:
	h = 0
	goto d
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = B + f<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if C != 0 {
		i = n
		goto b
	}
	goto m
n:
	i = l
	goto b
c:
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if r != -1 {
		q = r
		goto i
	}
	goto n
j:
	base.MemoryCopy(m, t, s, d)
	goto k
}
func Fn1717(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, g, d, e, h, c, i, f, j int32
	a = Fn9493(m, 1, 240)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
	f = 0
d:
	return f
b:
	Fn9438(m, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	if a == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l0
	d = 0
f:
	if d == -1 {
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 10
	e = Fn9469(m)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = -1
	c = 0
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+232)) = 134217728
	i = 32768
	*(*uint16)(unsafe.Add(b, uint32(a)+212)) = uint16(i)
	*(*int32)(unsafe.Add(b, uint32(a)+208)) = 9830450
	*(*uint16)(unsafe.Add(b, uint32(a)+60)) = uint16(c)
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 8640610
	*(*int64)(unsafe.Add(b, uint32(a))) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 281474984050688
	*(*int64)(unsafe.Add(b, uint32(a)+214)) = 18049582898350080
	f = a
	goto d
e:
	d = -1
	goto f
g:
	*(*int32)(unsafe.Add(b, _consts[9])) = 28
	goto b
}
func Fn1774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, n, b, i, j, d, k, o, p, e, f, q, r, h, l, s int32
	var g int32
	c = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == i {
		goto b
	}
	d = j
	k = c
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = 0
	f = Fn1775(m, l0, o, p, l1, e, l2, l3, e, b, b+2, b+12, b+8, b+4, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	switch f + 1 {
	case 0:
		g = f
		goto a
	case 1:
		h = k
		goto e
	default:
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if r&32 == 0 {
		g = f
		goto a
	}
	h = f
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != s {
		d = l
		k = h
		goto c
	}
	g = h
a:
	m.G0 = b + 16
	return g
b:
	g = 0
	goto a
d:
	return 0
}
func Fn1794(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, o, g, b, p, h, i, j, q, k, c, r, s, l, t int32
	var u, v, w, d, x, y, n, z int32
	var A, B int64
	e = 37
	f = Fn27947(m, l0, e)
	a = m.M
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == e {
		goto d
	}
	g = 0
e:
	if g == 0 {
		goto f
	}
	b = Fn9460(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(h)
	A = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = B
	i = -1
	j = Fn640(m, b, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if j == 0 {
		d = i
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	c = Fn644(m, 0, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		d = i
		goto b
	}
	s = Fn27955(m, l0)
	a = m.M
	l = 0
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	u = Fn624(m, k, l0, s, l, l, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn645(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = base.B2i32(0 < u)
b:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	n = y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	return d
d:
	g = f
	goto e
f:
	return 0
a:
	return 0
}
func Fn2108(m *base.Module, l0 int32) {
	a := m.M
	var d, p, b, e, q, r, s, f, t, u, g, v, h, w, i, c int32
	var j, x, y, z, k, A, B, l, C, n, D, o, E, F int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	if h != 0 {
		goto e
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	if n != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	if o != 0 {
		goto i
	}
b:
	Fn9438(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < p {
		goto j
	}
	g = d
k:
	Fn9438(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
j:
	b = 0
	e = 0
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q+b)))
	Fn9438(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = e + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f < t {
		b = b + 4
		e = f
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = u
	goto k
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < w {
		goto m
	}
	l = h
n:
	Fn9438(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
m:
	i = 0
	c = i
	j = i
o:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	y = *(*int32)(unsafe.Add(a, uint32(x+c)))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = j + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k < A {
		c = c + 4
		j = k
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	l = B
	goto n
g:
	Fn9438(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	Fn9438(m, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2244(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, g, n int64
	var c, b, h, d, i, j, f, k, l int32
	e = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	g = e + base.I64_extend_i32_u(l2)<<3
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = g
	c = int32(uint32(base.I32_wrap_i64(e))>>3) & 127
	if uint64(g) < uint64(e) {
		n = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = n + 1
	} else {
	}
	b = 128 - c
	if uint32(b) <= uint32(l2) {
		h = l0 + 80
		if b != 0 {
			base.MemoryCopy(m, h+c, l1, b)
		} else {
		}
		Fn2245(m, l0, h)
		a = m.M
		if uint32(c^255) < uint32(l2) {
			d = b
			for {
				Fn2245(m, l0, l1+d)
				a = m.M
				i = d + 128
				if uint32(d+255) < uint32(l2) {
					d = i
					continue
				}
				break
				break
			}
			j = i
		} else {
			j = b
		}
		f = j
		k = 0
	} else {
		f = 0
		k = c
	}
	l = l2 - f
	if l != 0 {
		base.MemoryCopy(m, l0+k+80, l1+f, l)
	} else {
	}
	return
}
func Fn2400(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn2409(m, e+16, int32(uint32(k)>>1), b+12, b)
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
func Fn2587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, l, n, o, e, p, q, r, f, g, s, h, i int32
	var t, c, u, v int32
	var w int64
	d = 0
	j = m.G0
	b = j - 32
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
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	g = f - 16
	Fn2371(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if h == 0 {
		goto e
	}
	c = Fn2558(m, h, g, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 32
	return
a:
	return
c:
	e = l0 + 16
	goto d
e:
	i = 0
	Fn11869(m, i, 8817516, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
	goto b
}
func Fn2611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, d, l, c, n, o, p, e, q, f, g, r int32
	var s, t, u, v int32
	h = m.G0
	b = h - 48
	m.G0 = b
	Fn2371(m, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	d = 16
	*(*int32)(unsafe.Add(a, uint32(b+d))) = b + 36
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if k == 8 {
		goto c
	}
	c = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	n = Fn9561(m, j, c, 8710549, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn2371(m, e-16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn22826(m, f, s, t, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	c = l0 + d
	goto d
e:
	g = 0
	Fn11869(m, g, 8621991, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2728(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, q, b, r, f, s, g, t, d, u, v, h, w, x, i, j int32
	var k, l, y, n, z, e, o, A, B, C, D, E, F, p int32
	c = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	Fn2371(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != f {
		goto d
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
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
		goto b
	}
	i = d
	j = h
	k = 9
f:
	l = 0
	Fn9525(m, k, j, l, l, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2371(m, n-40)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(n-32)))
	if e == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+68))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, e, B)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	p = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	goto c
d:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = c
	j = c
	k = f
	goto f
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	goto b
g:
	o = 0
	Fn11869(m, o, 8586021, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
h:
	p = 3
	goto i
}
func Fn2955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, d, g, h, c, i, j, e, k, f, l, q int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn2963(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
d:
	return
a:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	return
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g == l2 {
		goto g
	}
	h = g
	c = d
h:
	if uint32(h) < uint32(l2) {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		goto j
	}
	e = j
k:
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if k != l2 {
		h = k
		c = e
		goto h
	}
	f = e
	goto a
g:
	f = d
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	return
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != 0 {
		e = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	goto f
}
func Fn3297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn3534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, e, o, p, f, g, c, h, i, q, r, j, k, d, s, t int32
	var b, u, l int32
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l3-1))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	p = base.I32_rem_u_s(n*(e*e)+l3, o)
	f = p << 4
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	if g == 0 {
		goto a
	}
	c = f + 21184448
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if k != 0 {
		c = j + 21184432
		h = k
		goto b
	}
a:
	d = 0
e:
	if d != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[24]))
	b = Fn2973(m, l0, t, l2, l3)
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
	q = Fn27942(m, h, l2, l3)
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
func Fn3597(m *base.Module) {
	a := m.M
	var l, t, b, g, u, n, v, w, c, h, x, d, o, y, p, i int32
	var j, z, q, k, r, e, f, s, A int32
	l = 0
	t = *(*int32)(unsafe.Add(a, _consts[25]))
	if t == l {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[26]))
	if b == 0 {
		goto c
	}
	g = Fn9488(m, b, 4, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = b << 2
	if n == 0 {
		e = b
		f = g
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[25]))
	base.MemoryCopy(m, g, v, n)
	e = b
	f = g
b:
	s = *(*int32)(unsafe.Add(a, _consts[27]))
	if s != 0 {
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, _consts[28])) = e
	*(*int32)(unsafe.Add(a, _consts[27])) = f
	return
c:
	w = *(*int32)(unsafe.Add(a, _consts[29]))
	c = *(*int32)(unsafe.Add(a, _consts[30]))
	h = Fn9488(m, c, 4, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	d = l
	o = c
h:
	y = *(*int32)(unsafe.Add(a, uint32(d+w)))
	p = *(*int32)(unsafe.Add(a, _consts[31]))
	if p == 0 {
		goto i
	}
	i = p
	j = 25486388
j:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if z == y {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q != 0 {
		i = q
		j = j + 4
		goto j
	}
	k = 0
e:
	*(*int32)(unsafe.Add(a, uint32(d+h))) = k
	r = o - 1
	if r != 0 {
		d = d + 4
		o = r
		goto h
	}
	e = c
	f = h
	goto b
a:
	return
g:
	e = 0
	f = h
	goto b
i:
	k = 0
	goto e
k:
	k = i
	goto e
f:
	Fn9438(m, s)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3695(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, h, b, i, j, k, l, n, c, o, f, e, p, q, r, g int32
	var s int32
	var t int64
	_ = k
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[32])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9272114
	i = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	t = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	j = *(*int32)(unsafe.Add(a, _consts[35]))
	k = Fn9248(m, j, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[35]))
	c = Fn9252(m, n, -1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	f = 0
d:
	e = Fn3694(m, b+8, l1, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[36])) = e
	if e != 0 {
		goto e
	}
f:
	m.G0 = b + 32
	return
a:
	return
c:
	f = c + 16
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[32])) = e
	goto f
}
func Fn3866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aV, aa, A, W, ab, I, ac, j, b, ad, aW, ae, af, ag, aX, ah int32
	var ai, k, w, aj, l, f, J, B, K, ak, C, X, al, L, am, n int32
	var c, an, aY, ao, ap, aq, aZ, ar, as, o, x, at, p, g, N, D int32
	var O, Y, au, av, aw, ax, ay, az, aA, E, Z, aB, P, aC, q, d int32
	var aD, a0, aE, aF, aG, a1, aH, aI, r, y, aJ, s, h, Q, F, R int32
	var aK, S, aL, G, aM, T, aN, t, e, aO, a2, aP, aQ, aR, a3, aS int32
	var aT, u, z, aU, v, i, U, H, V int32
	aV = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch aV - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(Y) < 2 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = au + 2
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	ax = 8
	ay = (aw<<(uint(ax)%32) | int32(uint32(aw)>>(uint(ax)%32))) & 65535
	if ay == 65534 {
		goto t
	}
	if ay != 65279 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y - 2
m:
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = az
	aA = base.B2i32(uint32(az) < uint32(l3))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = Z & -2
	P = E + aB
	if aB == 0 {
		goto u
	}
	if uint32(l3) < 2 {
		s = E
		h = l2
		Q = aA
		goto a
	}
	aC = l2 + l3<<2 - 4
	q = E
	d = l2
v:
	aD = q + 2
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aF = a0 | aE<<8
	switch aE&252 - 216 {
	case 0:
		goto w
	default:
	case 4:
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
x:
	r = d + 4
	y = aD
n:
	aJ = base.B2i32(uint32(r) < uint32(aC))
	if uint32(P) <= uint32(y) {
		s = y
		h = r
		Q = aJ
		goto a
	}
	if uint32(r) < uint32(aC) {
		q = y
		d = r
		goto v
	}
	s = y
	h = r
	Q = aJ
a:
	if s != P {
		F = s
		R = h
		goto c
	}
	if Z&1 == 0 {
		F = s
		R = h
		goto c
	}
	if Q == 0 {
		F = s
		R = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	F = P + 1
	R = h + 4
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + Z - F
	return (R - l2) >> 2
s:
	ak = base.B2i32(1 < uint32(l3))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = X & -2
	L = C + al
	if al == 0 {
		goto y
	}
	if uint32(l3) < 2 {
		p = C
		g = l2
		N = ak
		goto d
	}
	am = l2 + l3<<2 - 4
	n = C
	c = l2
z:
	an = n + 2
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	ap = aY | ao<<8
	switch ao&252 - 216 {
	case 0:
		goto A
	default:
	case 4:
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
B:
	o = c + 4
	x = an
o:
	at = base.B2i32(uint32(o) < uint32(am))
	if uint32(L) <= uint32(x) {
		p = x
		g = o
		N = at
		goto d
	}
	if uint32(o) < uint32(am) {
		n = x
		c = o
		goto z
	}
	p = x
	g = o
	N = at
d:
	if p != L {
		D = p
		O = g
		goto f
	}
	if X&1 == 0 {
		D = p
		O = g
		goto f
	}
	if N == 0 {
		D = p
		O = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	D = L + 1
	O = g + 4
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	*(*int32)(unsafe.Add(a, uint32(l1))) = C + X - D
	return (O - l2) >> 2
r:
	aa = base.B2i32(1 < uint32(l3))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = W & -2
	I = A + ab
	if ab == 0 {
		goto C
	}
	if uint32(l3) < 2 {
		l = A
		f = l2
		J = aa
		goto g
	}
	ac = l2 + l3<<2 - 4
	j = A
	b = l2
D:
	ad = j + 2
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	af = aW | ae<<8
	switch ae&252 - 216 {
	case 0:
		goto E
	default:
	case 4:
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = af
F:
	k = b + 4
	w = ad
p:
	aj = base.B2i32(uint32(k) < uint32(ac))
	if uint32(I) <= uint32(w) {
		l = w
		f = k
		J = aj
		goto g
	}
	if uint32(k) < uint32(ac) {
		j = w
		b = k
		goto D
	}
	l = w
	f = k
	J = aj
g:
	if l != I {
		B = l
		K = f
		goto i
	}
	if W&1 == 0 {
		B = l
		K = f
		goto i
	}
	if J == 0 {
		B = l
		K = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	B = I + 1
	K = f + 4
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + W - B
	return (K - l2) >> 2
C:
	l = A
	f = l2
	J = aa
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto F
E:
	if uint32(I) <= uint32(ad) {
		goto h
	}
	ag = j + 4
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	ai = aX | ah<<8
	switch ah&252 - 216 {
	case 0:
		goto h
	default:
	case 4:
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	k = b + 8
	w = ag
	goto p
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = af<<10&1047552 | ai&1023 + 65536
	k = b + 4
	w = ag
	goto p
y:
	p = C
	g = l2
	N = ak
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto B
A:
	if uint32(L) <= uint32(an) {
		goto e
	}
	aq = n + 4
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	as = aZ | ar<<8
	switch ar&252 - 216 {
	case 0:
		goto e
	default:
	case 4:
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	o = c + 8
	x = aq
	goto o
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = ap<<10&1047552 | as&1023 + 65536
	o = c + 4
	x = aq
	goto o
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	aK = 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = aK
	S = Y - aK
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	aL = base.B2i32(1 < uint32(l3))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = S & -2
	T = G + aM
	if aM == 0 {
		goto I
	}
	if uint32(l3) < 2 {
		v = G
		i = l2
		U = aL
		goto j
	}
	aN = l2 + l3<<2 - 4
	t = G
	e = l2
J:
	aO = t + 2
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	aQ = a2 | aP<<8
	switch aP&252 - 216 {
	case 0:
		goto K
	default:
	case 4:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
L:
	u = e + 4
	z = aO
q:
	aU = base.B2i32(uint32(u) < uint32(aN))
	if uint32(T) <= uint32(z) {
		v = z
		i = u
		U = aU
		goto j
	}
	if uint32(u) < uint32(aN) {
		t = z
		e = u
		goto J
	}
	v = z
	i = u
	U = aU
j:
	if v != T {
		H = v
		V = i
		goto l
	}
	if S&1 == 0 {
		H = v
		V = i
		goto l
	}
	if U == 0 {
		H = v
		V = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	H = T + 1
	V = i + 4
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	*(*int32)(unsafe.Add(a, uint32(l1))) = G + S - H
	return (V - l2) >> 2
u:
	s = E
	h = l2
	Q = aA
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	goto x
w:
	if uint32(P) <= uint32(aD) {
		goto b
	}
	aG = q + 4
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	aI = a1 | aH<<8
	switch aH&252 - 216 {
	case 0:
		goto b
	default:
	case 4:
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	r = d + 8
	y = aG
	goto n
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = aF<<10&1047552 | aI&1023 + 65536
	r = d + 4
	y = aG
	goto n
I:
	v = G
	i = l2
	U = aL
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto L
K:
	if uint32(T) <= uint32(aO) {
		goto k
	}
	aR = t + 4
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	aT = a3 | aS<<8
	switch aS&252 - 216 {
	case 0:
		goto k
	default:
	case 4:
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	u = e + 8
	z = aR
	goto q
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ<<10&1047552 | aT&1023 + 65536
	u = e + 4
	z = aR
	goto q
}
func Fn4041(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, e, k, b, l, d, f, n, o, p, c, g, q, r, s int32
	var t, u, h, v int32
	var w int64
	_ = q
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	k = m.G0
	b = k - 48
	m.G0 = b
	if e == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	d = e
	f = l
e:
	n = Fn11256(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p != 0 {
		goto f
	}
b:
	m.G0 = b + 48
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
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	d = b + 8
	f = 0
	goto e
f:
	c = 0
	g = 0
g:
	w = *(*int64)(unsafe.Add(a, uint32(c+d+8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	q = Fn9111(m, b+16, 25, 8429339, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	Fn9577(m, l1, s, t, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = g + 1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(h) < uint32(v) {
		c = c + 8
		g = h
		goto g
	}
	goto b
	goto b
}
func Fn4061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn11845(m, i, 8429339, c)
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
func Fn4065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, d, e, f, n, o, p, q, g, h, r, i, j, s, t int32
	var u, k, v, w, x, y, b int32
	l = m.G0
	c = l - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto c
	}
d:
	f = -1
	if l2 != 0 {
		b = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	Fn11869(m, 0, 8914978, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	b = f
a:
	m.G0 = c + 32
	return b
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+856))
	w = *(*int32)(unsafe.Add(a, uint32(v)+68))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	b = 0
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	g = -1
	if l2 != 0 {
		b = g
		goto a
	}
	h = 0
	Fn11869(m, h, 8479398, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = g
	goto a
g:
	j = -1
	if l2 != 0 {
		b = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	Fn11869(m, 0, 8893983, c+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = j
	goto a
}
func Fn4081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn11845(m, j, 8429339, b+16)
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
	Fn11869(m, 0, 8914978, b)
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
	Fn11869(m, h, 8479398, h)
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
func Fn4084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, d, f, l, n, o, p, g, h, q, r, i, s, t, u int32
	var j, v, w, c int32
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
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	e = m.T0[t].(func(*base.Module, int32) int64)(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if uint64(e) <= 2147483646 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	j = 0
	v = Fn11845(m, j, 8429339, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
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
	Fn11869(m, 0, 8914978, b)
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
	Fn11869(m, h, 8479398, h)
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
func Fn4085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, d, f, l, n, o, p, g, h, q, r, i, s, t, u int32
	var j, v, w, c int32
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
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+92))
	e = m.T0[t].(func(*base.Module, int32) int64)(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if uint64(e) <= 2147483646 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	j = 0
	v = Fn11845(m, j, 8429339, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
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
	Fn11869(m, 0, 8914978, b)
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
	Fn11869(m, h, 8479398, h)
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
func Fn4163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, e, l, c, n, o, p, d int32
	f = m.G0
	b = f - 32
	m.G0 = b
	if l5 == 1 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if g&1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[41]))
	i = Fn27948(m, h, 8729580)
	a = m.M
	if i == 0 {
		goto d
	}
	Fn4139(m, 2, 9339948, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = b + 32
	return d
c:
	e = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn11419(m, l1, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c < 0 {
		goto e
	}
	if 4096 <= uint32(c) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = c
	d = 0
	goto b
d:
	Fn4139(m, 2, 9328169, 0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = -1
		goto b
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn4139(m, 2, 9340442, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = e
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4095
	Fn4139(m, 2, 9340365, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = e
	goto b
}
func Fn4333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, e, l, f, b, n, g, o, p, q, r, s, t, h, u int32
	var i, j, v, d, w int32
	var x int64
	_ = q
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l&64 != 0 {
		goto d
	}
	f = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	b = Fn9460(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(g)
	x = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	o = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+23)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = Fn11554(m, p, b, c, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if s&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	if i != 0 {
		goto f
	}
c:
	m.G0 = c + 16
	return
d:
	f = 6
	goto e
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = 0
	Fn10032(m, i, j, v, d, d, d, l3, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4378(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, i, j, e, k, l, n, o, f, p, b, c, q, g, r int32
	h = m.G0
	d = h - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(e-24)))
	if k == 0 {
		goto d
	}
	f = e - 80
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if p == 0 {
		goto e
	}
	b = Fn27955(m, f)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	if b != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(r)
a:
	m.G0 = d + 16
	return
c:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 16
	Fn11869(m, 0, 8893807, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
f:
	base.MemoryCopy(m, g, f, b)
	goto g
}
func Fn4489(m *base.Module, l0 int32) {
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
	Fn4466(m, b)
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
	Fn11315(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn27097(m, A, 9050397)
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
	Fn27062(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	Fn27076(m, e)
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
	v = Fn27104(m, t, u+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn27076(m, v)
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
func Fn4539(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, c, d, u int32
	var v, e, w, f, x, g, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	_, _, _ = k, D, I
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if h&1 == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i&2 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = Fn19907(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	o = n & 253
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = Fn19905(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	switch q - 100 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = Fn19907(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4512(m, K, l0, 8975606, 72)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return 0
	}
a:
	return 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 0 {
		goto f
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f)+144)))
	g = x
g:
	Fn4358(m, l0, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = Fn19907(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	G = F | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(G)
	return 1
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	t = s | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = 0
	if c == d {
		e = d
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if u == 0 {
		e = d
		goto c
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	e = v
c:
	Fn4358(m, l0, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 1
f:
	g = 0
	goto g
}
func Fn4563(m *base.Module, l0 int32) {
	a := m.M
	var i, c, j, d, k, l, e, n, o, p, q, r, s, t, u, v int32
	var w, x, b, f, y, g, z, h, A, B, C int32
	_, _ = t, w
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn27096(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if o == 0 {
		goto e
	}
f:
	t = 25544636
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = u - 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Fn11308(m, 25544796, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&64 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	g = y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto g
	}
	Fn9438(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto h
	}
i:
	return
a:
	return
c:
	d = c
j:
	Fn27076(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn27096(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		d = e
		goto j
	}
	goto d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn27180(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn27049(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
g:
	Fn27978(m, b)
	a = m.M
	goto b
h:
	Fn11312(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9482(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto i
}
func Fn4668(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, h, i, j, k, b, t, l, n, e, u, v, w, o int32
	var x, p, y, z, A, q, r, s, B, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto c
	}
d:
	b = Fn642(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		c = -1
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn644(m, l, n)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	s = 8997060
f:
	Fn8924(m, l, 2, s, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	c = -1
b:
	return c
c:
	d = l0 + 16
	g = f
h:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if int32(1)<<(uint(h)%32)&9217 != 0 {
		goto i
	}
	i = 0
j:
	if i != 0 {
		goto g
	}
	j = 1
	k = g - j
	if k != 0 {
		d = d + j
		g = k
		goto h
	}
	goto d
i:
	i = base.B2i32(uint32(h) <= 13)
	goto j
a:
	return 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 0
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	p = Fn624(m, n, l0+16, w, o, o, e, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn645(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A - 1
	q = -1
	if p == q {
		c = q
		goto b
	}
	r = 0
	if r <= p {
		c = r
		goto b
	}
	s = 8418270
	goto f
}
func Fn4904(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, p, e, q, c, r, f, g, s, t, h, i, j, k int32
	var u, v, l, w, n, x int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != d {
		goto d
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 4 {
		goto e
	}
	g = 1
	s = Fn9548(m, c, b+12, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	h = g
	i = c
	j = 9
g:
	k = 0
	Fn9525(m, j, h, k, k, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	w = Fn12051(m)
	a = m.M
	if w != l {
		goto h
	}
	n = 0
i:
	if n < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = v
	goto c
d:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		i = 0
		j = d
		goto g
	}
a:
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	l = f
	goto c
h:
	*(*int32)(unsafe.Add(a, _consts[9])) = 63
	n = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[45])) = x
	goto b
}
func Fn4905(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, p, e, q, c, r, f, g, s, t, h, i, j, k int32
	var u, v, l, w, n, x int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != d {
		goto d
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 4 {
		goto e
	}
	g = 1
	s = Fn9548(m, c, b+12, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	h = g
	i = c
	j = 9
g:
	k = 0
	Fn9525(m, j, h, k, k, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	w = Fn12052(m)
	a = m.M
	if w != l {
		goto h
	}
	n = 0
i:
	if n < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = v
	goto c
d:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		i = 0
		j = d
		goto g
	}
a:
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	l = f
	goto c
h:
	*(*int32)(unsafe.Add(a, _consts[9])) = 63
	n = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[45])) = x
	goto b
}
func Fn4912(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p int32
	c = m.G0
	b = c - 400
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto c
	}
	f = Fn12062(m, b+10)
	a = m.M
	if f < 0 {
		goto d
	}
	h = Fn11253(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	Fn9577(m, l1, 8822638, 7, b+10)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9577(m, l1, 8823569, 8, b+75)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9577(m, l1, 8800291, 7, b+140)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9577(m, l1, 8670099, 7, b+205)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9577(m, l1, 8818402, 7, b+270)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9577(m, l1, 8822883, 10, b+335)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 400
	return
c:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto b
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[45])) = g
	goto b
}
func Fn4927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, p, e, q, c, r, f, g, s, t, h, i, j, k int32
	var u, v, l, n, w, x, y, z, A int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != d {
		goto d
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 4 {
		goto e
	}
	g = 1
	s = Fn9548(m, c, b+12, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	h = g
	i = c
	j = 9
g:
	k = 0
	Fn9525(m, j, h, k, k, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	n = Fn12057(m, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n == 0 {
		goto h
	}
	y = Fn11253(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	Fn4926(m, n, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = v
	goto c
d:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		i = 0
		j = d
		goto g
	}
a:
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	l = f
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[45])) = x
	goto b
}
func Fn4948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, c, e, k, l, n, f, o, p, d, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, g, F, G int32
	_, _ = x, F
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = c - 8
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(k) {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f != 0 {
		d = f
		goto c
	}
	o = Fn11534(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
c:
	q = Fn11278(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t == 0 {
		goto b
	}
	u = Fn11253(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Fn11290(m, w, 8542774, 8, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c-4)))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, z, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	g = 0
	F = Fn9980(m, g, 8925667, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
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
	l = Fn11495(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto c
}
func Fn4961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, n, o, d, p, q, e, f, r, s, g, t, u, h int32
	var v, w, i, x, y, j, z, A, k, B, C int32
	_, _, _, _ = p, t, x, B
	l = m.G0
	b = l - 16
	m.G0 = b
	c = Fn4973(m, l0, 8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto b
	}
	d = 262
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	p = Fn11300(m, l1, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 8
	f = Fn4973(m, l0+e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if s&64 != 0 {
		goto d
	}
	g = 262
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	t = Fn11300(m, l1, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = Fn4973(m, l0+16, 8)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if w&64 != 0 {
		goto f
	}
	i = 262
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	x = Fn11300(m, l1, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = Fn4973(m, l0+24, 8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if A&64 != 0 {
		goto h
	}
	k = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	B = Fn11300(m, l1, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 16
		return 1
	}
a:
	return 0
b:
	d = 6
	goto c
d:
	g = 6
	goto e
f:
	i = 6
	goto g
h:
	k = 6
	goto i
}
func Fn4974(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var i, u, j, a, d, k, e, f, l, n, o, p, g, q, r, s int32
	var v, h, t, b int32
	i = 1
	u = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	j = int32(uint32(u) >> (uint(i) % 32))
	if j == 0 {
		b = i
		goto a
	}
	a = l0 + 17
	d = l1
	k = j
b:
	e = 0
	f = int32(*(*uint8)(unsafe.Add(c, uint32(a-1))))
	l = f & 223
	n = l - 65 ^ (l - 71)
	o = 31
	if int32(uint32(n)>>(uint(o)%32))|(f^48-10)>>(uint(o)%32) == e {
		b = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	g = p & 223
	q = g - 65 ^ (g - 71)
	r = 31
	if int32(uint32(q)>>(uint(r)%32))|(p^48-10)>>(uint(r)%32) == 0 {
		b = e
		goto a
	}
	s = 31
	v = g + q>>(uint(s)%32)&217 - 16 | (n>>(uint(s)%32)&9+f)<<4
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(v)
	h = 1
	t = k - h
	if t != 0 {
		a = a + 2
		d = d + h
		k = t
		goto b
	}
	b = h
a:
	return b
}
func Fn5310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = Fn9560(m, e, 8531988, a+32)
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
	n = Fn5471(m, l1, l4, l2, 9114424, 8553941, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = n
	c = 0
	goto c
}
func Fn5353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = Fn9560(m, e, 8702339, a+32)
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
	n = Fn5471(m, l1, l4, l2, 9011748, 8702399, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = n
	c = 0
	goto c
}
func Fn5354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = Fn9560(m, e, 8876195, a+32)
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
	l = Fn5471(m, l1, l4, l2, 9029471, 8768167, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = l
	c = 0
	goto c
}
func Fn5375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = Fn9560(m, e, 8389589, a+32)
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
	n = Fn5471(m, l1, l4, l2, 9012763, 8425900, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = n
	c = 0
	goto c
}
func Fn5430(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, c, d, p, e, f, q, r int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	i = Fn9560(m, h, 8389964, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = Fn5474(m, l2, k, b+8, b+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Fn9485(m, c&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(f)
	if l == f {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
	base.MemoryCopy(m, e, o, c)
	goto e
}
func Fn5434(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, c, d, p, e, f, q, r int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 4
	i = Fn9560(m, h, 8389964, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = Fn5472(m, l2, k, b+8, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn9485(m, c&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(f)
	if l == f {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
	base.MemoryCopy(m, e, o, c)
	goto e
}
func Fn5534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, q, r, s, t, d int32
	var u, e, v, w, x, y, c int32
	var z int64
	_ = r
	f = m.G0
	b = f - 32
	m.G0 = b
	g = Fn5456(m, l2, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	i = Fn11253(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = Fn5526(m, l2, b+16, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if t == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	e = u - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if x == 0 {
		goto e
	}
	Fn9588(m, l3, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	c = -1
c:
	m.G0 = b + 32
	return c
a:
	return 0
d:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if o == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = Fn11301(m, q, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 0
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = z
	c = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
}
func Fn5540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, e, i, j, f, c, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	_, _, _ = l, r, v
	g = m.G0
	b = g - 48
	m.G0 = b
	d = Fn5458(m, l2, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d == 0 {
		goto b
	}
	Fn5459(m, l2, d, e, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
c:
	c = Fn11253(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	l = Fn11300(m, c, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn11253(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	Fn9572(m, b+32, 8737098, 6, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn11300(m, c, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = Fn11300(m, u, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	m.G0 = b + 48
	return f
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	f = -1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto e
}
func Fn5989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, t, h, i, j, k, l, n, o, p, u, v, b, w int32
	var q, c, d, x, y, z, A, r, B int32
	var s float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto c
	}
	h = 0
	if e == h {
		b = h
		goto a
	}
	i = l0 + 48
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == j {
		goto d
	}
	if k == 1 {
		b = 0
		goto a
	}
	l = 9
	n = i
	o = j
	p = 1
e:
	Fn9525(m, l, p, 0, o, n)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
a:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = w - 8
	s = float64(0)
	c = 0
	d = Fn5544(m, 9205271, 9, 26379, s, s, c, c, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	if b != 0 {
		goto f
	}
	r = d
g:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+160)) = uint8(B)
h:
	return
d:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	b = v
	goto a
c:
	f = 1
	g = 0
	Fn9524(m, g, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		l = f
		n = g
		o = 0
		p = 0
		goto e
	}
b:
	return
f:
	y = Fn5542(m, d, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	r = A
	goto g
}
func Fn6246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, e, f, l, n, g, o, d, b, c, p, h, q, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	r = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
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
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[47]))
	if l == n {
		goto e
	}
	goto g
d:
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
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(q)
	return
h:
	base.MemoryCopy(m, h, d, b)
	goto i
}
func Fn6247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, e, f, l, n, g, o, d, b, c, p, h, q, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	r = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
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
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[47]))
	if l == n {
		goto e
	}
	goto g
d:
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
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(q)
	return
h:
	base.MemoryCopy(m, h, d, b)
	goto i
}
func Fn6248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, e, f, l, n, g, o, d, b, c, p, h, q, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	r = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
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
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[47]))
	if l == n {
		goto e
	}
	goto g
d:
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
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(q)
	return
h:
	base.MemoryCopy(m, h, d, b)
	goto i
}
func Fn6249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, e, f, l, n, g, o, d, b, c, p, h, q, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	r = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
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
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[47]))
	if l == n {
		goto e
	}
	goto g
d:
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
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(q)
	return
h:
	base.MemoryCopy(m, h, d, b)
	goto i
}
func Fn6268(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, f, l, n, g, o, d, c, p int32
	var q int64
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if e == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+308))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	switch d - 13 {
	case 0:
		goto g
	default:
	case 3:
		goto h
	case 5:
		c = 12
		goto b
	}
	c = int32(1) << (uint(d) % 32)
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	Fn6054(m, b, l1, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
a:
	m.G0 = b + 16
	return
d:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
c:
	return
e:
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[47]))
	if l == n {
		goto a
	}
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
h:
	c = 1022
	goto b
g:
	c = 2097152
	goto b
}
func Fn6298(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, c, n, d, e, o, p, f, q, r, s int32
	var t, u, v, w, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9560(m, i, 9039558, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[49]))
	if l != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	if d == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if p == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, _consts[52]))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, 25549620, r, s, t)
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
	Fn11869(m, c, 8775793, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	e = 0
	Fn11869(m, e, 8604325, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	f = 0
	Fn8924(m, f, 2, 8684957, f)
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
func Fn6319(m *base.Module) {
	a := m.M
	var b, e, f, g, h, i, j, k, c, l, n, o, p, q, d, r int32
	b = Fn9460(m)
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
	Fn10049(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if h != 0 {
		goto d
	}
b:
	j = Fn11253(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn9460(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, _consts[53])) = 778
	n = 25549840
	*(*int32)(unsafe.Add(a, _consts[54])) = c
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
	Fn11286(m, 25636192, b, n)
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
	Fn9438(m, b)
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
	Fn11796(m, 25549840)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6353(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	var c int64
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+327)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+320)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+324)) = uint8(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+322)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+264)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+71)) = uint8(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+63)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 22788356
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l0 + 80
	*(*uint8)(unsafe.Add(a, uint32(l0)+326)) = uint8(b)
	return
}
func Fn6516(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, c, k, l, n, o, d, p, q, r int32
	var s int32
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	g = Fn9560(m, f, 8514385, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch c + 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		d = c
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = Fn27410(m, p, q, base.I64_extend_i32_u(d))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 32
	return
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn6476(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
e:
	Fn11863(m, 2, 8876846, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = o
	goto f
d:
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn9536(m, k, 2, 8750366, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn6767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, d, e, j, f, k, l, n, o, p, q, b, r, s, g int32
	var t, u, v, h, w, x, y int32
	_, _ = p, x
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if d == 0 {
		goto d
	}
	f = 0
	k = Fn9248(m, d, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if b != 0 {
		goto f
	}
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if u != 0 {
		goto h
	}
i:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = h
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if w&2 == h {
		goto b
	}
	x = Fn6768(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
d:
	e = 0
	Fn11869(m, e, 8894106, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = *(*int32)(unsafe.Add(a, _consts[56]))
	p = Fn10001(m, o, 0, 9035899, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if r&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = 0
	goto g
h:
	Fn11796(m, l1+56)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 0
	goto i
}
func Fn6793(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9560(m, j, 9226145, b)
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
	q = Fn6772(m, c-4168, d, base.B2i32(p != d), d)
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
	w = Fn7769(m, s+h, t+h, u, v, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -3 {
		goto b
	}
	Fn9517(m)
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
	Fn11869(m, f, 8894106, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, c, j, k, l, d, e, f, n, o, p, g, q, r, s int32
	var t, u, v, w, x, y, z, h int32
	_ = u
	i = m.G0
	b = i - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	k = Fn9560(m, j, 8719175, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = c - 4128
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o < 0 {
		goto d
	}
	g = 0
	q = Fn9238(m, e, 10, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = Fn9250(m, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = b + 32
	return
a:
	return
c:
	f = 0
	Fn11869(m, f, 8894106, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	Fn9533(m, 1, 9211118, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(c-4152)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[57]))
	u = Fn10001(m, t, 0, 9035875, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	h = 2
	goto g
}
func Fn6971(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, h, i, j, k, l, n, b, e, o, f, p, q, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+64))
	d = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if d == 0 {
		goto c
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if i != 0 {
		goto e
	}
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k != 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if n&-2 != 2 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if b != 0 {
		goto i
	}
j:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if q == 0 {
		goto d
	}
	Fn11796(m, l0+88)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
d:
	return
a:
	return
e:
	Fn11796(m, l0+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto f
g:
	Fn11796(m, l0+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto h
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto k
	}
	Fn9438(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto j
k:
	Fn27978(m, b)
	a = m.M
	goto b
}
func Fn7026(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	return
f:
	f = 0
	Fn11869(m, f, 8922423, f)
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
func Fn7097(m *base.Module, l0 int32, l1 int32) {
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
	az = *(*int32)(unsafe.Add(a, _consts[46]))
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
	Fn10032(m, aD, d, ab, q, q, q, q, q)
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
	Fn11207(m, d)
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
	aX = *(*int32)(unsafe.Add(a, _consts[46]))
	if aX == 0 {
		aa = S
		goto t
	}
e:
	return
n:
	Fn9523(m)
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
	Fn11591(m, d)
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
func Fn7098(m *base.Module, l0 int32, l1 int32) {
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
	az = *(*int32)(unsafe.Add(a, _consts[46]))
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
	Fn10032(m, aD, d, ab, q, q, q, q, q)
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
	Fn11207(m, d)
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
	aX = *(*int32)(unsafe.Add(a, _consts[46]))
	if aX == 0 {
		aa = S
		goto t
	}
e:
	return
n:
	Fn9523(m)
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
	Fn11591(m, d)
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
func Fn7156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, c, d, g, q, h, r, s, t, i, u, j, v, k, l int32
	var w, x, e, n, o, f int32
	p = m.G0
	b = p - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto d
	}
	if c == 0 {
		goto e
	}
	r = Fn11678(m, d, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
f:
	if e != 0 {
		f = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = base.B2i32(uint32(o) < uint32(n)) - base.B2i32(uint32(n) < uint32(o))
b:
	m.G0 = b + 32
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	w = Fn11676(m, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&64 != 0 {
		goto g
	}
	j = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = v
	l = 4
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto j
	}
	i = 262
k:
	k = c
	l = i
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q < g {
		goto l
	}
	h = -1
m:
	f = h
	goto b
l:
	h = 1
	goto m
a:
	return 0
j:
	i = 6
	goto k
g:
	j = 6
	goto h
}
func Fn7340(m *base.Module, l0 int32) {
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
	Fn9438(m, p)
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
	Fn11207(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	Fn9622(m, l0)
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
	Fn11207(m, c)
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
	Fn11796(m, l+d)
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
	Fn11591(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
g:
	Fn11591(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7382(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, e, f, g, h, i, p, q, r, s, c, d int32
	var t, j, u int32
	k = m.G0
	b = k - 272
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = Fn12061(m, b+16, 256)
	a = m.M
	if o != 0 {
		goto d
	}
	c = Fn27955(m, b+16)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(u)
b:
	m.G0 = b + 272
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
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	if f == 0 {
		goto g
	}
	h = f
h:
	if uint32(e) <= 76 {
		goto i
	}
	i = 0
j:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[11]))))
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	r = Fn27816(m, p+24457136, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn8924(m, 0, 2, 8577282, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	g = 25709480
	*(*int32)(unsafe.Add(a, _consts[10])) = g
	h = g
	goto h
i:
	i = e
	goto j
e:
	base.MemoryCopy(m, j, b+16, c)
	goto f
}
func Fn7420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, q, d, r, e, f, s, t, b, u, v, w, x, g, h, i int32
	var j, k, l, n, y, o, z, p, A int32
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
	g = *(*int32)(unsafe.Add(a, _consts[46]))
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
	p = *(*int32)(unsafe.Add(a, uint32(o)+104))
	Fn9211(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if p == -1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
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
	t = *(*int32)(unsafe.Add(a, _consts[58]))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[59]))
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn9147(m, s)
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
	x = Fn7487(m, k, l0, l3, u, v, c+12, w&1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		s = b
		goto c
	}
	Fn9147(m, b)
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
	B = Fn7487(m, k, l0, l3, i, i, c+12, A&1)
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
func Fn7508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, l, s, b, t, u, n, o, v, e, f, w, p, g, h int32
	var i, j, x, y, q, k, z, A, r int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == c {
		goto d
	}
	b = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 6 {
		goto e
	}
	n = 1
	o = Fn9542(m, b, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto b
	}
	g = 9
	h = n
	i = b
	j = 4
c:
	Fn9525(m, g, h, 0, j, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto g
	}
	q = 0
h:
	k = Fn7509(m, e+16, y, q, f, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k != 0 {
		goto i
	}
j:
	return
d:
	l = 1
	Fn9524(m, l, -1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		g = l
		h = c
		i = c
		j = 0
		goto c
	}
a:
	return
b:
	f = d - 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if w&8 == 0 {
		goto f
	}
	if f != 0 {
		goto k
	}
	p = 1
l:
	g = 10
	h = p
	i = b
	j = 0
	goto c
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	e = u
	goto b
k:
	p = d
	goto l
g:
	q = l0 - -64
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if A&64 != 0 {
		goto m
	}
	r = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	goto j
m:
	r = 6
	goto n
}
func Fn7590(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8390851
	f = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + f
	Fn8924(m, 0, 2, 8649290, b+f)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 8390851
	Fn8924(m, 0, 2, 8649290, b)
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
func Fn7632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, n, x, c, y, d, b, z, h, e, A, o, B, i, j, p int32
	var q, r, f, s, g, t, C, k, D, E, F, u, v, G, l, H int32
	var I, J int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[60]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, I+16, 0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	k = C
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D-48)))
	F = *(*int32)(unsafe.Add(a, uint32(k-8)))
	u = 1
	if int32(uint32(E)>>(uint(F-u)%32))&u != 0 {
		goto l
	}
	v = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	return
k:
	G = *(*int32)(unsafe.Add(a, _consts[60]))
	l = G
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = B
	j = o - 1
o:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto o
	}
	g = q
	goto b
n:
	t = 0
	goto j
l:
	v = 3
	goto m
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
}
func Fn7647(m *base.Module, l0 int32) {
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
	k = Fn11311(m, j, base.I32_rotl(d, int32(29)))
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
	Fn11312(m, f)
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
	Fn9438(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
b:
	Fn11796(m, l0-40)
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
	Fn11207(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	Fn11595(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return
	}
a:
	return
d:
	Fn27978(m, g)
	a = m.M
	goto e
f:
	Fn11591(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn11595(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
}
func Fn7675(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, e, o, f, p, g, c, q, h, r, s, i, j, k, l int32
	var t, u, d, v, w int32
	var x, y float64
	n = m.G0
	b = n - 16
	m.G0 = b
	e = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != e {
		goto d
	}
	c = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q&254 == 4 {
		goto e
	}
	h = 1
	r = Fn9552(m, c, b+12, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
	i = h
	j = c
	k = 9
	l = 22
g:
	Fn9525(m, k, i, 0, l, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 4 {
		goto h
	}
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_ceil(y)
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = u
	goto c
d:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		g = 0
		i = g
		j = 0
		k = e
		l = g
		goto g
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = c
	goto c
h:
	x = Fn11645(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = x
	goto b
}
func Fn7676(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, e, o, f, p, g, c, q, h, r, s, i, j, k, l int32
	var t, u, d, v, w int32
	var x, y float64
	n = m.G0
	b = n - 16
	m.G0 = b
	e = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != e {
		goto d
	}
	c = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q&254 == 4 {
		goto e
	}
	h = 1
	r = Fn9552(m, c, b+12, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
	i = h
	j = c
	k = 9
	l = 22
g:
	Fn9525(m, k, i, 0, l, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 4 {
		goto h
	}
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_floor(y)
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = u
	goto c
d:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		g = 0
		i = g
		j = 0
		k = e
		l = g
		goto g
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = c
	goto c
h:
	x = Fn11645(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = x
	goto b
}
func Fn7803(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, s, g, h, i, j, k, l, n, o, t, u, b, p int32
	var q, v, c, w, x, y, r, z int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto d
	}
	if e == 0 {
		b = d
		goto a
	}
	h = l0 + 48
	i = 7
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j == i {
		goto e
	}
	if j == 1 {
		b = d
		goto a
	}
	k = 9
	l = h
	n = i
	o = 1
f:
	Fn9525(m, k, o, 0, n, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return
a:
	p = *(*int32)(unsafe.Add(a, _consts[61]))
	if p == 0 {
		goto g
	}
	c = p
h:
	if b != 0 {
		goto i
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
j:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	b = u
	goto a
d:
	f = 1
	Fn9524(m, 0, f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		g = 0
		k = f
		l = g
		n = d
		o = g
		goto f
	}
b:
	return
g:
	q = Fn9266(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = q
	c = q
	goto h
i:
	w = Fn7796(m, c, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == -1 {
		goto j
	}
	goto c
	goto c
}
func Fn7849(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, c, n, e, o, p, q, g, r, h, s, t, d, f, i int32
	var u, v, j, k, w int32
	l = m.G0
	b = l - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n == 6 {
		d = l1
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if e&65280 != 0 {
		goto c
	}
	g = e
d:
	if g&255 == 6 {
		goto e
	}
	h = Fn9554(m, b, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != 0 {
		d = b
		f = h
		goto b
	}
	Fn9530(m, 1, 4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = b
f:
	Fn11796(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	i = Fn11704(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if v&64 != 0 {
		goto h
	}
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	if d != b {
		goto g
	}
	k = d
	goto f
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	g = q
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	d = b
	f = r
	goto b
a:
	return
h:
	j = 6
	goto i
}
func Fn7851(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, c, n, e, o, p, q, g, r, h, s, t, d, f, i int32
	var u, v, j, k, w int32
	l = m.G0
	b = l - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n == 6 {
		d = l1
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if e&65280 != 0 {
		goto c
	}
	g = e
d:
	if g&255 == 6 {
		goto e
	}
	h = Fn9554(m, b, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != 0 {
		d = b
		f = h
		goto b
	}
	Fn9530(m, 1, 4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = b
f:
	Fn11796(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	i = Fn11703(m, f, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if v&64 != 0 {
		goto h
	}
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	if d != b {
		goto g
	}
	k = d
	goto f
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	g = q
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	d = b
	f = r
	goto b
a:
	return
h:
	j = 6
	goto i
}
func Fn7869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, G, n, H, d, I, J, o, p, K, e, f, L, N, q, r int32
	var O, s, t, u, v, w, x, P, g, y, b, z, h, i, j, A int32
	var B, C, k, D, l, E, F int32
	c = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 2 {
		goto d
	}
	d = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto e
	}
	o = 1
	p = Fn9542(m, d, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		s = d
		t = o
		goto f
	}
	e = p
g:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto h
	}
	q = 2
	r = Fn9542(m, f, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if r != 0 {
		g = r
		goto b
	}
	s = f
	t = q
f:
	u = s
	v = t
	w = 4
	x = 9
i:
	Fn9525(m, x, v, 0, w, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
b:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(b) <= uint32(y) {
		goto j
	}
	F = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	return
d:
	n = 2
	Fn9524(m, n, n)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		u = c
		v = c
		w = c
		x = 1
		goto i
	}
a:
	return
e:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	e = J
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	g = N
	goto b
j:
	z = 16
	h = 0
	if b == h {
		l = h
		goto c
	}
	i = y + e - b + z
	j = g + z
	A = b
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if B == C {
		goto m
	}
	l = B - C
c:
	if l != 0 {
		goto n
	}
	E = 3
o:
	F = E
	goto k
m:
	k = 1
	D = A - k
	if D != 0 {
		i = i + k
		j = j + k
		A = D
		goto l
	}
	l = h
	goto c
n:
	E = 2
	goto o
}
func Fn7885(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, e, q, f, r, c, s, g, h, t, u, i, j, k, l int32
	var v, w, d, n, x, y, o, z int32
	p = m.G0
	b = p - 16
	m.G0 = b
	e = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != e {
		goto c
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 4 {
		goto d
	}
	h = 1
	t = Fn9548(m, c, b+12, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	i = h
	j = c
	k = 9
f:
	l = 0
	Fn9525(m, k, i, l, l, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	if 256 <= uint32(d) {
		goto h
	}
	o = d
i:
	z = *(*int32)(unsafe.Add(a, uint32(o&255<<2)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto g
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = w
	goto b
c:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		i = 0
		j = 0
		k = e
		goto f
	}
a:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = g
	goto b
h:
	n = 0
	Fn8924(m, n, 8192, 9171933, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	o = y
	goto i
}
func Fn8235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, k int64
	var l, n, c, o, p, q, r, s, b, t, d, e int32
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	j = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
a:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = k
	e = 1
e:
	return e
c:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l2, 4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	if c == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto a
b:
	return 0
f:
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l2, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	if b == 0 {
		e = 0
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	h = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto a
}
func Fn8264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, f, k, d, b, l, n, c, o, p, h, i, e, q, r, s int32
	var t, j int32
	_ = p
	if uint32(l1) < uint32(l2) {
		goto c
	}
d:
	j = l2
e:
	return j
c:
	g = *(*int32)(unsafe.Add(a, _consts[63]))
	f = l1
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k != 47 {
		goto g
	}
	d = f + 1
	b = Fn8262(m, l0, d, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		j = 0
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, r, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	return 0
g:
	return f
a:
	return 0
b:
	if uint32(b) < uint32(l2) {
		f = b
		goto f
	}
	goto d
i:
	t = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = c
	goto b
h:
	p = base.B2i32(b == d)
	if b == d {
		goto j
	}
	h = b
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if b == d {
		goto l
	}
	i = d
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if q != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = c
	goto b
j:
	h = g
	goto k
l:
	i = g
	goto m
}
func Fn8383(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, c, h, d, e, q, f, i, r, j, k, l, g, b int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if c == 0 {
		goto c
	}
	h = -1
	if c == 0 {
		b = h
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d == 0 {
		b = h
		goto a
	}
	e = 0
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q != 1 {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch r - 2 {
	case 0:
		goto g
	default:
		b = e
	case 16:
		goto h
	}
a:
	if b != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
e:
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	b = 1
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if l == 0 {
		b = e
		goto a
	}
	g = l
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if i != 0 {
		g = i
		goto b
	}
	goto d
g:
	k = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if k == 0 {
		b = e
		goto a
	}
	g = k
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto d
	}
	g = j
	goto b
}
func Fn8527(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn9560(m, y, 8701631, b)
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
	Fn11873(m, 8490889, 0)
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
	G = Fn27542(m, w, d+4, c+8)
	a = m.M
	if G < 0 {
		goto j
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	l = d + 8
	n = 0
	J = Fn27541(m, c, v, n, n)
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
	Fn11869(m, k, 8915667, k)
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
	Fn27552(m, c+8, 28, 0)
	a = m.M
	g = -1
	goto a
p:
	Fn27552(m, c+8, 25, 0)
	a = m.M
	g = -1
	goto a
q:
	Fn27552(m, c+8, 34, 0)
	a = m.M
	g = -1
	goto a
b:
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q != 0 {
		e = q
		goto e
	}
	j = Fn27535(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	if j != 0 {
		e = j
		goto e
	}
	Fn27552(m, c+8, 14, 0)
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
func Fn8533(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, c, d, n, o, e, p, q, r, s int32
	var t, u, f int32
	var v int64
	g = m.G0
	b = g - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	i = Fn9560(m, h, 8580241, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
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
	m.G0 = b + 80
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = Fn27663(m, d, q, 0, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto h
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	t = Fn27675(m, d, v)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto i
	}
	f = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto f
	}
	goto e
g:
	e = 0
	Fn11869(m, e, 8915667, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	f = 2
	goto j
}
func Fn8663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n, d, o, p, q, r, s int32
	var t, u, v, w, e int32
	var x, y, z, A int64
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+64))
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, b+24, i, h, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	e = 1
c:
	m.G0 = b + 32
	return e
a:
	return 0
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)+36))
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, d, o, p)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+852))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+16, b+8, b, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
	goto c
}
func Fn8669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, 33, 8823783, 8883084)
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
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, 33, 8438690, k)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	m.T0[o].(func(*base.Module, int32, int32, int32, int32))(m, l5, 2027, 9209277, 8485458)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = 1
	Fn8924(m, 0, d, 8652187, b+16)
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
	s = *(*int32)(unsafe.Add(a, uint32(l3<<(uint(e)%32))+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn8924(m, 0, e, 8951794, b)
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
func Fn9001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, d, j, k, l, n, e, o, p, q, f, g, r, h int32
	var s int64
	i = m.G0
	b = i - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto a
	}
	h = -1
b:
	m.G0 = b + 16
	return h
a:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, j, k, b+12, b+8, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = q
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f & g
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = r&g | f&1
e:
	h = 0
	goto b
c:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = p | 1
	goto e
}
func Fn9034(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = Fn9111(m, a - -64, 4096, 8559674, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn12064(m, a - -64, a+4160)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	if i&61440 != 32768 {
		goto b
	}
	j = Fn27895(m, a - -64, 8622652)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn11753(m, a+24, j, a - -64)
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
	Fn11761(m, a+24)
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
	*(*uint8)(unsafe.Add(b, _consts[66])) = uint8(c)
	*(*int32)(unsafe.Add(b, _consts[67])) = c
	o = Fn11388(m, a+24, 1, c, 7156, l2)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9045(m *base.Module) int32 {
	a := m.M
	var n, c, f, o, p, y, z, A, B, C, D, g, h, q, i, E int32
	var j, r, k, l, F, s, G, t, d, b, H, u, v, I, w, J int32
	var K, L, N, e, x int32
	n = *(*int32)(unsafe.Add(a, _consts[68]))
	if n == 0 {
		goto f
	}
	x = n
g:
	return x
f:
	c = *(*int32)(unsafe.Add(a, _consts[69]))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 2 <= uint32(f) {
		goto h
	}
	if f == 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if B == 47 {
		goto b
	}
i:
	C = Fn9495(m, c+16, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	e = C
d:
	*(*int32)(unsafe.Add(a, _consts[68])) = e
	x = e
	goto g
b:
	g = 9057270
	h = 0
	Fn27733(m)
	a = m.M
	q = Fn27947(m, g, 61)
	a = m.M
	if g == q {
		goto j
	}
	i = q - g
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[70]))))
	if E != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[71]))
	if j == 0 {
		d = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if r == 0 {
		d = h
		goto a
	}
	k = r
	l = j + 4
k:
	F = Fn27958(m, g, k, i)
	a = m.M
	if F == 0 {
		goto l
	}
m:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t != 0 {
		k = t
		l = l + 4
		goto k
	}
	d = h
a:
	b = d
n:
	if b == 0 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if H == 0 {
		goto e
	}
	u = Fn27955(m, b)
	a = m.M
	v = u - 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+v))))
	if I == 47 {
		goto o
	}
	w = u
p:
	J = Fn9495(m, b, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	e = J
	goto d
h:
	o = c + 16
	p = f - 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	if y != 47 {
		goto i
	}
	z = Fn9495(m, o, p)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		e = z
		goto d
	}
c:
	return 0
e:
	L = Fn9494(m, 9355702)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	e = L
	goto d
j:
	b = 0
	goto n
q:
	d = s + 1
	goto a
l:
	s = k + i
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if G == 61 {
		goto q
	}
	goto m
o:
	w = v
	goto p
}
func Fn9186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, h, i, c, e, n, o, p, j, q, r, s, t, d, u int32
	var f, v, g, k int32
	l = m.G0
	b = l - 272
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 0 <= i {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = Fn27911(m, l1, 1, l2, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
b:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if u != 1 {
		g = d
		goto c
	}
	f = 0
	Fn7451(m, f, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = d
c:
	k = g
e:
	m.G0 = b + 272
	return k
d:
	c = Fn12018(m, i, l1, l2)
	a = m.M
	if 0 <= c {
		d = c
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	if e == 6 {
		k = 0
		goto e
	}
	if e == 27 {
		g = c
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if n&1 != 0 {
		d = c
		goto b
	}
	o = Fn8972(m, e, b+16, 256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	j = 0
	Fn9216(m, l0, j, 8, j, 4, 8568619, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = c
		goto b
	}
a:
	return 0
}
func Fn9255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, f, g, i, h, j, k, l, p, c, q, r, s, d, t int32
	var u, n, e int32
	o = m.G0
	b = o - 16
	m.G0 = b
	f = Fn27955(m, l0)
	a = m.M
	if f != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, _consts[73]))
	c = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	r = Fn11283(m, 25634944, c, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto f
	}
	d = -1
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	n = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		e = d
		goto a
	}
	Fn27978(m, c)
	a = m.M
	e = d
a:
	m.G0 = b + 16
	return e
c:
	e = -1
	goto a
d:
	g = l0
	i = f
h:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(uint32(h-48) < 10)|base.B2i32(uint32(h|32-97) < 26) == 0 {
		goto i
	}
j:
	k = 1
	l = i - k
	if l != 0 {
		g = g + k
		i = l
		goto h
	}
	goto e
i:
	j = h - 43
	if 3 < uint32(j) {
		goto c
	}
	if j == 1 {
		goto c
	}
	goto j
b:
	return 0
f:
	d = 0
	goto g
}
func Fn9269(m *base.Module, l0 int32) {
	a := m.M
	var i, f, j, c, d, k, l, n, o, p, b, q, g, r, s, t int32
	var u, e, h, v, w, x int32
	_ = w
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 8702339
	j = Fn27955(m, f)
	a = m.M
	c = Fn11250(m, i, f, j)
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
	l = Fn11278(m, d)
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
	g = Fn11278(m, b)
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
	h = 8824089
	v = Fn27955(m, h)
	a = m.M
	w = Fn11310(m, e, h, v)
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
func Fn9372(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, d, p, q, h, i, b, j, k, e, r, s, t, u, v int32
	var w, f, g, l, n, x, y int32
	_, _, _ = p, s, x
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	d = *(*int32)(unsafe.Add(a, _consts[74]))
	p = Fn27900(m, d, 8389253, c)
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
	x = Fn27911(m, 9299942, 2, 1, d)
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
	Fn9364(m, l0, 8, b)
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
	s = Fn27911(m, 9298037, 2, 1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9400(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, l, h, n, i, b, o, c, p, j, q, k, r, s, t, d int32
	var u, e, f int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g == 8 {
		goto c
	}
	if g&6 != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = b + o<<4
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		d = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	k = q - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		d = b
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	d = t
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d+u<<4)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = -1
	e = -1
	f = 12
b:
	*(*int32)(unsafe.Add(a, uint32(f+l1))) = e
	return
c:
	l = 49
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(l)
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+26)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -1
	e = h
	f = 16
	goto b
d:
	n = 70
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(n)
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+26)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -1
	e = i
	f = 16
	goto b
e:
	return
}
func Fn9457(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[75]))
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
	u = Fn9447(m, b, 0)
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
	Fn9435(m, 8903246)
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
func Fn9458(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[75]))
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
	u = Fn9447(m, b, 1)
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
	Fn9435(m, 8903246)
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
func Fn9459(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[75]))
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
	u = Fn9447(m, b, 2)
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
	Fn9435(m, 8903246)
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
func Fn9460(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[75]))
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
	u = Fn9447(m, b, 3)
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
	Fn9435(m, 8903246)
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
func Fn9461(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[75]))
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
	u = Fn9447(m, b, 4)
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
	Fn9435(m, 8903246)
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
	b = *(*int32)(unsafe.Add(a, _consts[75]))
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
	u = Fn9447(m, b, 5)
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
	Fn9435(m, 8903246)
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
	b = *(*int32)(unsafe.Add(a, _consts[75]))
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
	u = Fn9447(m, b, 6)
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
	Fn9435(m, 8903246)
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
	b = *(*int32)(unsafe.Add(a, _consts[75]))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = r + 80
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(h) {
		goto f
	}
	i = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c != 0 {
		goto h
	}
	u = Fn9447(m, b, 8)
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
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 80)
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
	Fn9435(m, 8903246)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	g = c
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+76))
	f = s ^ (t ^ (c + 76))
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
	b = *(*int32)(unsafe.Add(a, _consts[75]))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = r + 96
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(h) {
		goto f
	}
	i = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if c != 0 {
		goto h
	}
	u = Fn9447(m, b, 9)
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
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 96)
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
	Fn9435(m, 8903246)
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = c
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+92))
	f = s ^ (t ^ (c + 92))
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
	b = *(*int32)(unsafe.Add(a, _consts[75]))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = r + 112
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(h) {
		goto f
	}
	i = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c != 0 {
		goto h
	}
	u = Fn9447(m, b, 10)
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
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 112)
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
	Fn9435(m, 8903246)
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	g = c
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+108))
	f = s ^ (t ^ (c + 108))
	j = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f, j) {
		goto i
	}
	goto c
	goto c
}
func Fn9469(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[75]))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = r + 160
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(h) {
		goto f
	}
	i = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c != 0 {
		goto h
	}
	u = Fn9447(m, b, 12)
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
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 160)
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
	Fn9435(m, 8903246)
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
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	g = c
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+156))
	f = s ^ (t ^ (c + 156))
	j = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f, j) {
		goto i
	}
	goto c
	goto c
}
func Fn9471(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[75]))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = r + 224
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(h) {
		goto f
	}
	i = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c != 0 {
		goto h
	}
	u = Fn9447(m, b, 14)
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
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 224)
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
	Fn9435(m, 8903246)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	g = c
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+220))
	f = s ^ (t ^ (c + 220))
	j = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f, j) {
		goto i
	}
	goto c
	goto c
}
func Fn9472(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[75]))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = r + 256
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(h) {
		goto f
	}
	i = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c != 0 {
		goto h
	}
	u = Fn9447(m, b, 15)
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
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 256)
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
	Fn9435(m, 8903246)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	g = c
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+252))
	f = s ^ (t ^ (c + 252))
	j = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f, j) {
		goto i
	}
	goto c
	goto c
}
func Fn9521(m *base.Module, l0 int32) int32 {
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
	case 0, 1, 16:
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
		goto h
	case 7:
		goto i
	case 8, 9, 13, 15:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 14:
		goto n
	case 17:
		goto o
	default:
		f = 8710061
	}
p:
	return f
c:
	f = 8704188
	goto p
j:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	return 8493834
n:
	return 8894789
m:
	return 8890053
g:
	return 8414624
l:
	return 8837936
k:
	return 8838188
i:
	return 8868385
f:
	return 8757634
e:
	return 8493975
d:
	return 8459706
h:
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
func Fn9550(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var g, c, d, h, e, i, j, k, l, n int32
	var o, f, a float64
	g = m.G0
	c = g - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if d != 4 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = base.F64_convert_i32_s(n)
a:
	m.G0 = c + 16
	return a
c:
	if d == 6 {
		goto d
	}
	if uint32(d) <= 2 {
		goto e
	}
	if d == 3 {
		goto f
	}
	f = math.Float64frombits(uint64(0x7ff8000000000000))
g:
	a = f
	goto a
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = Fn11694(m, h, c+12, c)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if e != 5 {
		goto h
	}
	o = *(*float64)(unsafe.Add(b, uint32(c)))
	a = o
	goto a
b:
	return float64(0)
h:
	if e != 0 {
		j = *(*int32)(unsafe.Add(b, uint32(c)+12))
		a = base.F64_convert_i32_s(j)
		goto a
	}
	a = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
e:
	if d == 1 {
		goto i
	}
j:
	a = float64(0)
	goto a
i:
	k = Fn9544(m, 8493975, l1)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		a = math.Float64frombits(uint64(0x7ff8000000000000))
		goto a
	}
	goto j
f:
	f = float64(1)
	goto g
}
func Fn9666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, h, f, i, j, g, b, n, c, k, o, e, p int32
	l = l0
	d = *(*int32)(unsafe.Add(a, _consts[76]))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 16 <= uint32(h-f) {
		goto b
	}
	i = 32
	j = h - d
	if uint32(j) <= uint32(i) {
		goto c
	}
	g = j
d:
	b = Fn9485(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[76])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	c = b + 16
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	if l1 == k {
		e = 25635608
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch o + -64 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	e = l1 + 4
a:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 16
	c = f
	goto f
c:
	g = i
	goto d
e:
	return 0
h:
	e = l1 + 20
	goto a
g:
	e = l1 + 20
	goto a
}
func Fn9792(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, i, j, k, b, l, n, o, d, p, e, q, f, r int32
	var s, t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[77]))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+27)))
	if k&2 != 0 {
		goto d
	}
	f = Fn10050(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f == 0 {
		goto e
	}
	s = Fn11278(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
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
	b = Fn10019(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	Fn11869(m, 0, 8403319, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	e = p - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto f
	}
	Fn9438(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
f:
	Fn27978(m, b)
	a = m.M
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto a
}
func Fn9799(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9560(m, h, 8709073, b)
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
	Fn9800(m, b+8, 1, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = Fn9995(m, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, _consts[78]))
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
	Fn9438(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	Fn11796(m, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
e:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn9816(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, d, e, f, i, g, j, k, l int32
	var n, o, p, q, r, s, t int64
	b = Fn9469(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	c = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = d & 30720
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 786433
	f = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if base.B2i32(d&67108864 == f)&base.B2i32(i == c) == f {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 67895297
	} else {
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7392
	j = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, _consts[80]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	return b
}
func Fn9858(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = 1
	c = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+24)))
	switch c - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		a = b
		goto a
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto b
	default:
	}
	d = c - 180
	if 16 < uint32(d) {
		goto b
	}
	if int32(1)<<(uint(d)%32)&82433 != 0 {
		a = b
		goto a
	}
b:
	a = 0
a:
	return a
}
func Fn9865(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9866(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn9867(m, l1, b+31)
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
	r = Fn9485(m, D+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn9683(m, e, r+8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r))) = 115964116993
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 267
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9684(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	E = Fn9662(m, b+8)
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
	P = Fn9682(m, w)
	a = m.M
	l = P + k
	goto u
q:
	Q = Fn9682(m, B)
	a = m.M
	q = Q + p
	goto r
f:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Y + 1
	goto g
}
func Fn9987(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, h, y, z, l, d, b, A, n, B, i, j, o, p, q, e int32
	var r, f, s, t, C, D, u, v, E, F, k, G, H, c, I, J int32
	var K, L, g, N, w int32
	x = m.G0
	h = x - 16
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b = *(*int32)(unsafe.Add(a, _consts[81]))
	if d != b {
		goto e
	}
	u = l
	v = b
f:
	E = *(*int32)(unsafe.Add(a, _consts[80]))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	k = Fn9653(m, v, u, F, 0, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if H == 6 {
		goto g
	}
	K = Fn11646(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	g = K
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if N&64 != 0 {
		goto h
	}
	w = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
j:
	m.G0 = h + 16
	return
d:
	Fn9523(m)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto j
	}
b:
	return
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if A&1 != 0 {
		goto k
	}
	q = d
l:
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(e == b)
	if e == b {
		f = r
		goto a
	}
	if e != 0 {
		q = e
		goto l
	}
	f = r
a:
	s = f
m:
	if s&1 != 0 {
		goto n
	}
	t = 25637984
o:
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = D
	v = C
	goto f
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if n == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+288))
	i = B
	j = n - 1
q:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		f = p
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto q
	}
	f = p
	goto a
p:
	s = 0
	goto m
n:
	t = 25637860
	goto o
g:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		g = c
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	g = c
	goto c
h:
	w = 6
	goto i
}
func Fn9989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, h, y, z, l, d, b, A, n, B, i, j, o, p, q, e int32
	var r, f, s, t, C, D, u, v, E, F, k, G, H, c, I, J int32
	var K, L, g, N, w int32
	x = m.G0
	h = x - 16
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b = *(*int32)(unsafe.Add(a, _consts[81]))
	if d != b {
		goto e
	}
	u = l
	v = b
f:
	E = *(*int32)(unsafe.Add(a, _consts[80]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+112))
	k = Fn9653(m, v, u, F, 0, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if H == 6 {
		goto g
	}
	K = Fn11646(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	g = K
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if N&64 != 0 {
		goto h
	}
	w = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
j:
	m.G0 = h + 16
	return
d:
	Fn9523(m)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto j
	}
b:
	return
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if A&1 != 0 {
		goto k
	}
	q = d
l:
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(e == b)
	if e == b {
		f = r
		goto a
	}
	if e != 0 {
		q = e
		goto l
	}
	f = r
a:
	s = f
m:
	if s&1 != 0 {
		goto n
	}
	t = 25637984
o:
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = D
	v = C
	goto f
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if n == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+288))
	i = B
	j = n - 1
q:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		f = p
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto q
	}
	f = p
	goto a
p:
	s = 0
	goto m
n:
	t = 25637860
	goto o
g:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		g = c
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	g = c
	goto c
h:
	w = 6
	goto i
}
func Fn10077(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, d, o, p, q, c, e, f, r, g, s int32
	var h, t int32
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = Fn10075(m, j, k, b+28)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if p&64 != 0 {
		goto c
	}
	e = 8470431
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if o == 1 {
		goto e
	}
	f = 16384
f:
	Fn11863(m, f, 9030198, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&64 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		goto g
	}
	Fn9438(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
b:
	return
c:
	e = 8800912
	goto d
e:
	f = 8192
	goto f
g:
	Fn27978(m, c)
	a = m.M
	goto a
}
func Fn10081(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10082(m, l1)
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
	Fn9438(m, l1)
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
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	if p != 0 {
		b = c
		goto b
	}
	q = Fn11284(m, l0, l1, 25636024)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
	goto b
i:
	Fn11314(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = c
	goto b
j:
	Fn27978(m, l1)
	a = m.M
	return b
}
func Fn10104(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn9486(m, b, c<<3+8)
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
	Fn9438(m, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		return
	}
f:
	return
}
func Fn10390(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10389(m, f, l0+o, c, l1, l0)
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
	Fn11795(m, v)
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
	Fn11795(m, A)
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
func Fn10413(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11693(m, c)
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
	Fn10091(m, l0)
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
	Fn11174(m, e, 0, l1, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = h
		goto f
	}
b:
	return 0
}
func Fn10419(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11695(m, c)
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
	Fn10091(m, l0)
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
	Fn11174(m, e, 0, l1, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = h
		goto f
	}
b:
	return 0
}
func Fn10550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, d, n, o, e, g, h, p, f, q, r, b, i, s, t int32
	var u, v, w, j, x, y, z, k, A, B int32
	_ = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d != 6 {
		goto d
	}
	h = c
e:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	b = 0
	i = p
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if s&10 != 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if t&16 == 0 {
		goto h
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = w
i:
	Fn11309(m, j, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	k = z - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B + 28
j:
	f = Fn11641(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		b = f
		i = f
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	return r
d:
	if d == 0 {
		goto k
	}
	e = c
	g = d
l:
	if g&255 != 6 {
		goto j
	}
	h = e
	goto e
k:
	Fn10091(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
		e = 25636024
		g = o
		goto l
	}
a:
	return 0
g:
	j = 25636192
	goto i
h:
	u = Fn10050(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10563(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn11641(m, c)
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
	Fn9438(m, b)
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
	Fn10097(m, e, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
		c = 25636024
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
func Fn10604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, g, o, p, q, h, r, d, s, i, t, b, u int32
	var e, f, v, j, w, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 12 {
		goto d
	}
	g = c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10605(m, g, o, 1, l1, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if r == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	i = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u != 12 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if j&65280 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
c:
	Fn11795(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return y + 28
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = n
	goto e
a:
	return 0
}
func Fn10607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, o, g, h, p, q, i, r, d, s, j, t, b, u int32
	var e, f, v, k, w, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 12 {
		goto d
	}
	g = c
e:
	h = 0
	Fn10605(m, g, h, h, l1, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if r == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u != 12 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if k&65280 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
c:
	Fn11795(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return y + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = o
	goto e
a:
	return 0
}
func Fn10625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, g, o, p, q, h, r, d, s, i, t, b, u int32
	var e, f, v, j, w, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 12 {
		goto d
	}
	g = c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10626(m, g, o, 1, l1, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if r == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	i = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u != 12 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if j&65280 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
c:
	Fn11795(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return y + 28
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = n
	goto e
a:
	return 0
}
func Fn10628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, o, g, h, p, q, i, r, d, s, j, t, b, u int32
	var e, f, v, k, w, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 12 {
		goto d
	}
	g = c
e:
	h = 0
	Fn10626(m, g, h, h, l1, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if r == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u != 12 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if k&65280 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
c:
	Fn11795(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return y + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = o
	goto e
a:
	return 0
}
func Fn10706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, g, o, p, q, h, r, d, s, i, t, b, u int32
	var e, f, v, j, w, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 12 {
		goto d
	}
	g = c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10707(m, g, o, 1, l1, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if r == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	i = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u != 12 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if j&65280 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
c:
	Fn11795(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return y + 28
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = n
	goto e
a:
	return 0
}
func Fn10759(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn9460(m)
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
	Fn10755(m, l0, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn10483(m, l0, l1)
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
func Fn10855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, c, j, f, k, l, d, n, o, b, p, q, r, s, e int32
	var t, u, g, v, w, x, y int32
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
	Fn10852(m, c, f, d, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = m.G0
	m.G0 = y + 32
	return x + 28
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
	u = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if u&33554431 != 0 {
		goto g
	}
	g = 0
h:
	Fn10426(m, b, g, l1, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 1
	goto b
f:
	Fn10426(m, b, 0, l1, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	g = e
	goto h
}
func Fn10881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, l, b, n, c, o, p, e, q, r, f, g, s, h, i int32
	var j int32
	var t, u int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l == 12 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0+h))) = u
	i = h
	j = s
b:
	*(*int32)(unsafe.Add(a, uint32(l0+i)+8)) = j
	return l1 + 28
a:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n != 10 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	f = r
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = f
	i = g
	j = 778
	goto b
c:
	c = Fn9460(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
		t = *(*int64)(unsafe.Add(a, uint32(b)))
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		f = c
		goto d
	}
	return 0
}
func Fn10930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, i, j, k, l, n, o, c, p, q, d, r, s int32
	var e int32
	var t int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if f&2 != 0 {
		goto b
	}
	Fn11796(m, b+56)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if l&16 != 0 {
		goto c
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
b:
	g = Fn10924(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn11863(m, 8, 8870686, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	goto f
}
func Fn10995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, y, z, l, b, f, n, A, o, g, p, c, d, B, q, C int32
	var D, r, h, s, i, e, E, F, G, t, u, H, I, J, v, K int32
	var w, L, x, N, O, j int32
	_, _ = F, I
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if y != 6 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(z)))
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	f = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f+(n|A)<<2)))
	if o == -1 {
		goto f
	}
	g = o + f
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p == b {
		i = g
		goto b
	}
	c = g
	d = p
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B != n {
		goto a
	}
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != C {
		goto a
	}
	D = Fn27942(m, d+16, b+16, q)
	a = m.M
	if D == 0 {
		i = c
		goto b
	}
a:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == -1 {
		goto h
	}
	h = r + f
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s != b {
		c = h
		d = s
		goto g
	}
	i = h
b:
	e = i
c:
	if e != 0 {
		goto i
	}
	I = 25491588
	J = *(*int32)(unsafe.Add(a, _consts[83]))
	v = J - 1
	*(*int32)(unsafe.Add(a, _consts[83])) = v
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if v == 0 {
		goto j
	}
k:
	w = l1 + K
	L = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if L != 1 {
		j = w
		goto d
	}
	x = w
l:
	N = Fn10119(m, l0, x)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto m
	}
	j = N
d:
	return j
e:
	return l1 + 28
f:
	e = 0
	goto c
h:
	e = 0
	goto c
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = 25491588
	G = *(*int32)(unsafe.Add(a, _consts[83]))
	t = G - 1
	*(*int32)(unsafe.Add(a, _consts[83])) = t
	if t == 0 {
		goto n
	}
o:
	u = l1 + E
	H = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if H == 1 {
		x = u
		goto l
	}
	j = u
	goto d
n:
	*(*int32)(unsafe.Add(a, _consts[83])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
j:
	*(*int32)(unsafe.Add(a, _consts[83])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
m:
	return 0
}
func Fn11006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, p, c, q, r, f, s, t, e, u, v, w, x, i, j int32
	var y, k, l, z, A, B, n, b, C, D, g, h, E int32
	o = m.G0
	d = o - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q {
	case 0:
		goto e
	default:
	case 8:
		goto f
	case 10:
		goto g
	}
h:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i == 10 {
		goto i
	}
	k = c
	l = i
j:
	switch l&255 - 2 {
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
		n = 8710061
	}
z:
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11871(m, 8679011, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + D
	h = 0
c:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	return E + 28
e:
	Fn10091(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto h
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	c = w + 8
	goto d
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + r
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	e = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if u&64 != 0 {
		g = f
		h = 6
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	g = f
	h = 262
	goto c
b:
	return 0
x:
	n = 8704188
	goto z
l:
	b = 8779819
	goto a
k:
	b = 8799752
	goto a
s:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b = 8493834
	goto a
w:
	b = 8894789
	goto a
v:
	b = 8890053
	goto a
p:
	b = 8414624
	goto a
u:
	b = 8837936
	goto a
t:
	b = 8838188
	goto a
r:
	b = 8868385
	goto a
o:
	b = 8757634
	goto a
n:
	b = 8493975
	goto a
m:
	b = 8459706
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b = B + 16
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = y
	goto j
}
func Fn11177(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, c, i, j, d, k, e, l, f, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l2 + g
	switch l0 - 1 {
	case 0, 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if h == 8 {
		c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Fn11863(m, 2, 8534653, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	Fn11869(m, f, 8534611, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	Fn11869(m, e, 8534630, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if j != 8 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	return
a:
	return
}
func Fn11204(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, d, i, j, k, e, l, n, o, f, p, q int32
	var c int64
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if h != 2 {
		m.G0 = b + 32
		return
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	d = Fn11597(m, 25638340)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	k = j | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(k)
	e = *(*int32)(unsafe.Add(a, _consts[85]))
	if e != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[85])) = l0
	n = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d))) = o + f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn11188(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	l = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = l
	goto c
}
func Fn11236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, d, e, f, g, q, h, r, s, t int32
	var c, u, v, i, w, x, y, z, A int32
	_ = z
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn11253(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	d = *(*int32)(unsafe.Add(a, uint32(n)+192))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		i = 6
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
e:
	i = 262
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, _consts[80]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = Fn11285(m, w, y, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = 16
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = Fn11779(m, f+g, q, 9158084, 2, h+g, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	goto e
}
func Fn11257(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, b, g, d, h, i, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	b = Fn9497(m, 44)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23159960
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
	Fn9433(m, 1, 9228268, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn9438(m, b)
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
func Fn11264(m *base.Module, l0 int32) {
	a := m.M
	var d, i, j, k, b, l, n, o, p, f, g, e, h int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if i&128 != 0 {
		goto b
	}
	if d == 8 {
		goto c
	}
	o = Fn9485(m, d<<5)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
d:
	g = 0 - d<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	e = d << 3
	h = f + e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	if e != 0 {
		goto e
	}
f:
	return
b:
	j = Fn9436(m, d<<5)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		f = j
		goto d
	}
a:
	return
c:
	b = Fn9472(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	n = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(n)
	c = -1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - -64
	return
e:
	base.MemoryFill(m, h+g<<2, int32(255), e)
	goto f
}
func Fn11272(m *base.Module, l0 int32) int32 {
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
func Fn11282(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, d, f, g, l, n, o, h, c, p, i, q, r, j, s int32
	var k int32
	e = *(*int32)(unsafe.Add(a, _consts[87]))
	if e == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, _consts[88]))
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
func Fn11330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, o, p, q, e, f, r, i, j, g, h, s, k, l, c int32
	var n int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(b) < uint32(d) {
		goto b
	}
	n = -1
c:
	return n
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o&4 != 0 {
		goto d
	}
	if b == 0 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = q + b*24 - 16
	h = 1 - b
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if s == 0 {
		goto f
	}
	c = 0 - h
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = 0
	goto c
g:
	e = p + b<<4 - 8
	f = 1 - b
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r == 0 {
		goto i
	}
	c = 0 - f
	goto a
d:
	if b == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	goto g
i:
	i = 1
	j = f + i
	if j != i {
		e = e - 16
		f = j
		goto h
	}
	c = d
	goto a
f:
	k = 1
	l = h + k
	if l != k {
		g = g - 24
		h = l
		goto e
	}
	c = d
	goto a
}
func Fn11333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, q, k, r, f, g, s, l, n, t, h, i, u, o, d int32
	var v, j, w, x, p, e int32
	_ = v
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = q & 4
	if k == 0 {
		goto c
	}
	n = 3
	if uint32(b) <= uint32(c) {
		e = n
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = c
	i = t + c<<4 + 8
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u != 0 {
		d = h
		goto b
	}
	o = h + 1
	if b != o {
		h = o
		i = i + 16
		goto d
	}
	e = n
a:
	return e
b:
	v = base.B2i32(uint32(b) <= uint32(d))
	if uint32(b) <= uint32(d) {
		goto e
	}
	j = 2
f:
	if k != 0 {
		e = j
		goto a
	}
	if uint32(b) <= uint32(d) {
		e = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w+d*24)+20))
	if x != 0 {
		goto g
	}
	p = 2
h:
	e = p
	goto a
c:
	if uint32(b) <= uint32(c) {
		d = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = c
	g = r + c*24 + 8
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if s != 0 {
		d = f
		goto b
	}
	l = f + 1
	if b != l {
		f = l
		g = g + 24
		goto i
	}
	return 3
e:
	j = 3
	goto f
g:
	p = 1
	goto h
}
func Fn11394(m *base.Module, l0 int32) {
	a := m.M
	var g, b, e, c, h, i, f, j, k, l, n, o, p, d, q, r int32
	var s, t, u, v int32
	_, _ = l, s
	g = m.G0
	b = g - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[89]))
	if e != 0 {
		goto c
	}
	c = 8640633
d:
	if c != 0 {
		goto e
	}
	o = Fn9494(m, 9318127)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
f:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if q == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn11863(m, 2, 8580213, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	Fn9438(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.G0 = b + 48
	return
c:
	c = e + 16
	goto d
e:
	h = Fn27955(m, l0)
	a = m.M
	i = Fn27955(m, c)
	a = m.M
	f = Fn9485(m, h+i+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	l = Fn27918(m, f, 9302936, b+32)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = f
		goto f
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	r = *(*int32)(unsafe.Add(a, _consts[74]))
	s = Fn27900(m, r, 8579982, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11422(m *base.Module, l0 int32, l1 int32) {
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
	j = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if j == 1 {
		goto e
	}
	o = Fn27955(m, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[78]))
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
	f = *(*int32)(unsafe.Add(a, _consts[78]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if s == 1 {
		goto g
	}
	v = m.T0[f].(func(*base.Module, int32, int32) int32)(m, 8781536, 8)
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
	k = *(*int32)(unsafe.Add(a, _consts[93]))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, 9139040, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return
g:
	t = m.T0[f].(func(*base.Module, int32, int32) int32)(m, 9139344, 15)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, j, b, k, c, l, d, n, o, e, p, f, q, r int32
	if l0 == l1 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if g&64 == 0 {
		goto e
	}
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if i&64 == 0 {
		goto g
	}
h:
	b = Fn11340(m, l0, l1, 8576, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = l - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d == 0 {
		goto i
	}
	if c&-1008 != 0 {
		goto b
	}
	Fn11207(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if f == 0 {
		goto j
	}
	if e&-1008 != 0 {
		goto c
	}
	Fn11207(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	return b
d:
	return 0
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
i:
	Fn11795(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
j:
	Fn11795(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return b
}
func Fn11743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn11809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, c, i, j, d, k, l, e, n, f, o, p, q, r int32
	var s int32
	_, _, _ = k, p, r
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h | 128
	c = Fn11304(m, 25637200, int32(uint32(l0)>>3))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j == 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&3 == 2 {
		goto d
	}
	e = Fn9462(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn11252(m, e, f, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	p = Fn11299(m, e, d, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	r = Fn11299(m, e, l1, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = e | 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	k = Fn11299(m, d&-4, l1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11810(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, q, b, r, s, t, i, u, j, v, k, l, d, w, x, n int32
	var f, e, y, g, c, o, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, p, N, O int32
	_, _, _, _, _, _ = q, z, C, E, K, N
	h = 0
	q = 25637200
	b = int32(uint32(l0) >> 3)
	r = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if r&4 != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, _consts[95]))
	v = *(*int32)(unsafe.Add(a, _consts[96]))
	k = *(*int32)(unsafe.Add(a, uint32(j+(v|b)<<2)))
	if k == -1 {
		f = h
		goto b
	}
	l = k
g:
	d = l + j
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w != b {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if x != 0 {
		goto c
	}
	e = d
d:
	if e != 0 {
		goto h
	}
	g = 0
i:
	c = g & -4
	o = g & 3
	if o != 2 {
		goto j
	}
	E = Fn11311(m, c, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if G == 0 {
		goto k
	}
l:
	if l2 == 0 {
		goto e
	}
	p = l1 & -4
	if l1&3 == 0 {
		goto m
	}
	N = Fn11311(m, p, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	return
b:
	e = f
	goto d
f:
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(b) < uint32(s) {
		goto n
	}
o:
	e = 0
	goto d
n:
	t = *(*int32)(unsafe.Add(a, _consts[95]))
	i = t + b<<4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if u != 0 {
		f = i
		goto b
	}
	goto o
p:
	f = h
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != -1 {
		l = n
		goto g
	}
	goto p
h:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	g = y
	goto i
j:
	z = Fn11311(m, 25637200, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B & -129
	if l2 == 0 {
		goto e
	}
	if o == 0 {
		goto q
	}
	C = Fn11311(m, c, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return
	}
a:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	return
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H & -129
	Fn11312(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn9482(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn11311(m, 25637200, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	return
}
func Fn11869(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, c, j, k, l, d, n, o, e, p, f, q, r int32
	_ = n
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	if h == -1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	c = Fn11844(m, 0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[77]))
	if k == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if l&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l0 != 0 {
		goto d
	}
	d = i
e:
	n = Fn10001(m, d, 0, 9036597, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 == 0 {
		goto f
	}
	Fn27978(m, c)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	return
f:
	Fn9438(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn11865(m, 1, 9036597, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = l0
	goto e
}
func Fn11987(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, e, c, d, j, k, l, n, o, p, q, r int32
	var s int32
	_, _ = o, r
	f = m.G0
	b = f - 32
	m.G0 = b
	g = Fn11950(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if i&1 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[101]))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	n = *(*int32)(unsafe.Add(a, _consts[74]))
	o = Fn27900(m, n, 9313814, b)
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
	q = *(*int32)(unsafe.Add(a, _consts[74]))
	r = Fn27900(m, q, 9313814, b+16)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
d:
	c = Fn27955(m, l0)
	a = m.M
	d = Fn27977(m, c+2)
	a = m.M
	if c != 0 {
		goto e
	}
f:
	j = 10
	*(*uint16)(unsafe.Add(a, uint32(c+d))) = uint16(j)
	k = Fn11957(m, e, 7, d, c+1)
	a = m.M
	Fn27978(m, d)
	a = m.M
	if 0 <= k {
		goto b
	}
	Fn8945(m)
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
func Fn12001(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, n, g, b, h, o, c, i, j, k, d, f, l int32
	e = *(*int32)(unsafe.Add(a, _consts[102]))
	if l0 < e {
		goto a
	}
	if e != 0 {
		goto b
	}
	g = 64
c:
	b = g
d:
	if b <= l0 {
		b = b << 1
		goto d
	}
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[103]))
	c = Fn27980(m, o, b*12)
	a = m.M
	if c == h {
		l = h
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[102]))
	j = (b - i) * 12
	if j != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[102])) = b
	*(*int32)(unsafe.Add(a, _consts[103])) = c
	k = c
h:
	d = k + l0*12
	*(*int64)(unsafe.Add(a, uint32(d))) = 12884901888
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 6
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(f)
	l = f
e:
	return l
a:
	n = *(*int32)(unsafe.Add(a, _consts[103]))
	k = n
	goto h
b:
	g = e
	goto c
f:
	base.MemoryFill(m, c+i*12, int32(0), j)
	goto g
}
func Fn12014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, j, k, l, t, d, b, n, u, v, w, e, f, x, g, o int32
	var p, q, y, h, r, i, c int32
	if l0 < 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[104]))
	if s <= l0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[105]))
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 8
	d = -1
c:
	b = d
b:
	if b < 0 {
		c = -1
		goto a
	}
	n = 57
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	if u <= b {
		i = n
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[103]))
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
	*(*int32)(unsafe.Add(a, _consts[9])) = i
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))))
	o = e
	p = x
	goto j
}
func Fn12049(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, c, l, f, d, n, e, i, o, p, q, r, g, h, s int32
	var j int32
	_ = q
	k = m.G0
	b = k - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[107]))
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 == l {
		e = c
		i = 25665100
		goto b
	}
	f = c
c:
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if l0 != n {
		f = d
		goto c
	}
	e = d
	i = f + 8
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn27978(m, e)
	a = m.M
	q = Fn27885(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
e:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = m.Gophper.Proc_wait(m, p, g, b+12)
	a = m.M
	if g <= h {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 0 - h
	if h == -27 {
		goto e
	}
g:
	j = -1
h:
	m.G0 = b + 16
	return j
a:
	*(*int32)(unsafe.Add(a, _consts[9])) = 12
	goto g
d:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = s
	goto h
}
func Fn12060(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[104]))
	if A <= l0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[105]))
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 8
	i = -1
e:
	b = i
d:
	if b < 0 {
		goto j
	}
	c = 0
	p = *(*int32)(unsafe.Add(a, _consts[104]))
	C = base.B2i32(b < c)
	if b < c {
		goto f
	}
	if p <= b {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[105]))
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 8
	g = 0
l:
	if g == 0 {
		goto m
	}
	F = Fn27955(m, g)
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[108]))))
	if l1&8 != 0 {
		goto o
	}
	H = int32(int64(x) | int64(y))
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[108]))) = uint8(H)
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
	t = *(*int32)(unsafe.Add(a, _consts[105]))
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 28
	d = -1
	goto a
n:
	*(*int32)(unsafe.Add(a, _consts[9])) = w
	d = -1
	goto a
o:
	G = y & int32(int64(x)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[108]))) = uint8(G)
	d = j
	goto a
}
func Fn12388(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, e, s, c, d, t, f, g int32
	var h, i int32
	if l0 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn12434(m, j, l1)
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
	Fn12324(m, l0)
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
func Fn12391(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, e, s, c, d, t, f, g int32
	var h, i int32
	if l0 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn12428(m, j, l1, l2)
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
	Fn12324(m, l0)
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
func Fn12392(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, e, s, c, d, t, f, g int32
	var h, i int32
	if l0 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn12437(m, j, l1)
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
	Fn12324(m, l0)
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
func Fn12402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, W, x, e, l, y, X, c, z, A, B, C, D, E, Y, n int32
	var g, o, F, G, H, I, Z, p, b, aa, h, J, ab, d, K, L int32
	var N, O, P, Q, ac, q, i, r, R, S, T, U, ad, s, f, t int32
	var u, v, V, ae, w, k int32
	if l0 == 0 {
		goto h
	}
	if l1 == 0 {
		e = l0
		goto d
	}
	j = l0
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	x = W - 9
	if 23 < uint32(x) {
		e = j
		goto d
	}
	if int32(1)<<(uint(x)%32)&8388627 == 0 {
		e = j
		goto d
	}
	j = j + 1
	goto i
h:
	return -1
d:
	l = 1
	y = -1
	X = m.G0
	c = X - 16
	m.G0 = c
	z = 58
	A = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if A < 0 {
		goto j
	}
	C = A & 255
	if z == C {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	D = C
k:
	E = 0
	Y = Fn12259(m, D, E)
	a = m.M
	if Y == 0 {
		b = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(y) < uint32(n) {
		goto e
	}
	g = e + n
	o = y - n
l:
	F = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= F {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	H = Fn12639(m, g, c+12)
	a = m.M
	if H < 0 {
		b = g
		goto a
	}
	I = H
n:
	Z = Fn12258(m, I, E)
	a = m.M
	if Z == 0 {
		b = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(o) < uint32(p) {
		goto e
	}
	g = g + p
	o = o - p
	goto l
c:
	return k
o:
	if b == 0 {
		k = l
		goto c
	}
	if e == b {
		k = l
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aa == 58 {
		goto p
	}
	t = b
q:
	if l1 != 0 {
		goto r
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	w = ae
f:
	k = base.B2i32(w&255 != 0)
	goto c
a:
	m.G0 = c + 16
	goto o
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	B = Fn12639(m, e, c+12)
	a = m.M
	if 0 <= B {
		D = B
		goto k
	}
	b = e
	goto a
e:
	b = 0
	goto a
m:
	G = F & 255
	if z == G {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	I = G
	goto n
p:
	h = b + 1
	J = -1
	ab = m.G0
	d = ab - 16
	m.G0 = d
	K = 58
	L = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if L < 0 {
		goto s
	}
	O = L & 255
	if K == O {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	P = O
t:
	Q = 0
	ac = Fn12259(m, P, Q)
	a = m.M
	if ac == 0 {
		f = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(J) < uint32(q) {
		goto g
	}
	i = h + q
	r = J - q
u:
	R = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= R {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4
	T = Fn12639(m, i, d+12)
	a = m.M
	if T < 0 {
		f = i
		goto b
	}
	U = T
w:
	ad = Fn12258(m, U, Q)
	a = m.M
	if ad == 0 {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(r) < uint32(s) {
		goto g
	}
	i = i + s
	r = r - s
	goto u
x:
	if f == 0 {
		k = l
		goto c
	}
	if h == f {
		k = l
		goto c
	}
	t = f
	goto q
b:
	m.G0 = d + 16
	goto x
s:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4
	N = Fn12639(m, h, d+12)
	a = m.M
	if 0 <= N {
		P = N
		goto t
	}
	f = h
	goto b
g:
	f = 0
	goto b
v:
	S = R & 255
	if K == S {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	U = S
	goto w
r:
	u = t
y:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	V = v - 9
	if 23 < uint32(V) {
		w = v
		goto f
	}
	if int32(1)<<(uint(V)%32)&8388627 == 0 {
		w = v
		goto f
	}
	u = u + 1
	goto y
}
func Fn12420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, q, r, s, t, f, c, e, g, h, i, u, j, k, l int32
	var v, d, b, w, x, y, z, n, A, B, C, D, E int32
	_, _, _ = s, y, D
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch o - 1 {
	case 0, 8, 10, 12, 16:
		goto f
	case 1:
		goto g
	case 2, 3, 6, 7:
		goto h
	case 4:
		goto i
	default:
	case 17:
		goto j
	}
a:
	return
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = Fn12146(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
i:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f == 0 {
		goto k
	}
	b = f
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if w == 6 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n&8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n | 8
	Fn12421(m, l0, b, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B & -9
	return
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	s = Fn12146(m, l0, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return
g:
	Fn12421(m, l0, l1, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return
f:
	Fn12421(m, l0, l1, 0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
b:
	return
k:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if h == 0 {
		goto d
	}
	i = Fn12230(m, h, e)
	a = m.M
	if i != 0 {
		d = i
		goto e
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if u == 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if k == 0 {
		goto c
	}
	l = Fn12230(m, k, e)
	a = m.M
	if l != 0 {
		d = l
		goto e
	}
c:
	v = Fn12167(m, e)
	a = m.M
	d = v
e:
	if d == 0 {
		goto a
	}
	b = d
	goto l
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	y = Fn12146(m, l0, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	return
}
func Fn12633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, f, g, h, l, n, b, i, o, c, p, q, j, r, k int32
	e = 0
	if l0 == e {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	d = Fn27955(m, l1)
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
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[109]))))
	b = l0
	i = f
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i&255)+uint32(_consts[109]))))
	if o != n {
		goto b
	}
	if b == l1 {
		goto g
	}
	c = 0
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[109]))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[109]))))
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
func Fn12640(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, j, e, f, k, l, g, u, n, o, a, p, q, r, s, t int32
	var b, v, h, w, x, i int32
	d = 0
	if l0 == d {
		i = d
		goto a
	}
	if l1 < 0 {
		i = d
		goto a
	}
	if l1 != 0 {
		goto c
	}
	b = d
d:
	v = *(*int32)(unsafe.Add(c, _consts[3]))
	h = m.T0[v].(func(*base.Module, int32) int32)(m, b+1)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if h == 0 {
		i = 0
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	x = 0
	*(*uint8)(unsafe.Add(c, uint32(h+b))) = uint8(x)
	i = h
a:
	return i
c:
	j = l1
	e = l0
h:
	f = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if f == 0 {
		q = e
		goto i
	}
	k = e + 1
	if 0 <= base.I32_extend8_s(f) {
		a = k
		goto b
	}
	if f&64 == 0 {
		a = k
		goto b
	}
	l = f
	g = k
j:
	u = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if u == 0 {
		a = g
		goto b
	}
	n = 1
	o = g + n
	if l&32 != 0 {
		l = l << (uint(n) % 32)
		g = o
		goto j
	}
	a = o
b:
	p = 1
	if p < j {
		j = j - p
		e = a
		goto h
	}
	q = a
i:
	r = q - l0
	s = 0
	if s < r {
		goto k
	}
	t = s
l:
	b = t
	goto d
k:
	t = r
	goto l
e:
	return 0
f:
	base.MemoryCopy(m, h, l0, b)
	goto g
}
func Fn12696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, B, k, l, al, am, C, an, D, E, F, G, H, b, d int32
	var n, ao, o, I, p, q, ap, aq, J, ar, K, L, N, O, r, P int32
	var s, t, as, at, Q, au, R, S, T, U, f, u, V, v, w, av int32
	var aw, W, ax, X, Y, Z, aa, i, ay, az, x, ab, y, z, aA, aB int32
	var ac, aC, ad, ae, af, ag, ah, e, c, ai, A, aj, ak, g int32
	h = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = 8994063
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
	I = 8479954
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
	P = 8460308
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
	V = 8426594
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
	ab = 8815322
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
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[109]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[109]))))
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
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[109]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[109]))))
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
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[109]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[109]))))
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
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[109]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[109]))))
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
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[109]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[109]))))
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
func Fn12763(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, b, g, n, o, h, p, d, q, i, r, j, s, k, t int32
	var e, u, v, w, x, f int32
	c = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	if l0 == c {
		f = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == 0 {
		f = c
		goto b
	}
	n = Fn12471(m, 0, g, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		f = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = Fn12158(m, r, i, -1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[w].(func(*base.Module, int32))(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = j
b:
	m.G0 = b + 16
	return f
a:
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto h
	}
	d = 0
	Fn12202(m, d, d, d, 1, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto e
h:
	Fn12324(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k != 0 {
		goto j
	}
	e = 0
	Fn12202(m, e, e, e, 1, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto g
j:
	Fn12324(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn12465(m, i, 0)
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
func Fn12874(m *base.Module, l0 int32) {
	a := m.M
	var k, f, g, l, b, h, c, e, i, w, n, o, p, q, r, s int32
	var t, u, d, j, v, x, y, z int32
	_ = y
	k = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f == k {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g <= 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = -1
	h = l
	c = 1000000
	e = k
c:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		d = b
		j = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if w != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	s = base.B2i32(b == -1) | base.B2i32(r < c)
	if s != 0 {
		goto e
	}
	t = c
f:
	if s != 0 {
		goto g
	}
	u = b
h:
	d = u
	j = t
b:
	v = e + 1
	if g != v {
		b = d
		h = h + 4
		c = j
		e = v
		goto c
	}
	if uint32(g) <= uint32(d) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l+d<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = x
	y = Fn12872(m, l0, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
a:
	return
d:
	n = 100000
	o = base.B2i32(b == -1) | base.B2i32(n < c)
	if o != 0 {
		goto j
	}
	p = c
k:
	if o != 0 {
		goto l
	}
	q = b
m:
	d = q
	j = p
	goto b
j:
	p = n
	goto k
l:
	q = e
	goto m
e:
	t = r
	goto f
g:
	u = e
	goto h
i:
	return
}
func Fn13045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[3]))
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
	l = Fn12968(m, k+48, 10, b)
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
	Fn12202(m, p, q, r, 16, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn12202(m, f, g, h, 16, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
d:
	return b
}
func Fn13614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, l, n, o, p, c, q, r, s, t, f int32
	var g, u, v, d int32
	e = 0
	h = m.G0
	b = h - 144
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+784)))
	if j&1 != 0 {
		goto d
	}
	f = 32
	g = 0
	u = Fn13612(m, l0, 8483463, 13, l0+260, f, g, g, l0+228, f, l2, l3, l1, 48, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = e
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 48
	d = 1
b:
	m.G0 = b + 144
	return d
d:
	k = Fn13359(m, l0, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	n = Fn13530(m, l0, b+16, 128, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = 0
	q = Fn13612(m, l0, 8483454, 22, b+16, p, c, c, c, c, l2, l3, l1, 48, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
c:
	d = e
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15844(m, b+16, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto e
	}
a:
	return 0
}
func Fn13649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, x, y, z, A, B, C, D, E, i, e, h, F, G, H, j int32
	var d, f, I, J, K, k, l, n, o, p, q, g, L, N, O, r int32
	var s, t, u, v, w, P, Q, R, b int32
	c = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+748))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if x&y != 0 {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z&A != 0 {
		b = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if B == 0 {
		b = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+116))
	E = *(*int32)(unsafe.Add(a, uint32(D)+40))
	i = l1 + E&8
	e = *(*int32)(unsafe.Add(a, uint32(i)+36))
	h = *(*int32)(unsafe.Add(a, uint32(i)+32))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if F&64 != 0 {
		goto c
	}
d:
	if l3 == 0 {
		d = h
		goto b
	}
	if h != 769 {
		d = h
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if H&132 != 0 {
		goto e
	}
	j = 769
f:
	d = j
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if d != f {
		goto g
	}
	p = 0
h:
	q = p
i:
	if 0 < q {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if e != g {
		goto j
	}
	v = 0
k:
	w = v
l:
	if w < 0 {
		b = c
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	Q = Fn13422(m, l0, l2, P, 0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto m
	}
	b = base.B2i32(Q == 0)
a:
	return b
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 2 < uint32(G-50336513) {
		b = c
		goto a
	}
	goto d
e:
	j = 768
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I)+116))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+40)))
	if K&8 == 0 {
		goto n
	}
	if d == 256 {
		goto o
	}
	l = d
p:
	if f == 256 {
		goto q
	}
	n = f
r:
	if n < l {
		goto s
	}
	o = 1
t:
	p = o
	goto h
n:
	if d < f {
		goto u
	}
	k = 1
v:
	q = k
	goto i
u:
	k = -1
	goto v
o:
	l = 65280
	goto p
q:
	n = 65280
	goto r
s:
	o = -1
	goto t
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+116))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+40)))
	if O&8 == 0 {
		goto w
	}
	if e == 256 {
		goto x
	}
	s = e
y:
	if g == 256 {
		goto z
	}
	t = g
A:
	if t < s {
		goto B
	}
	u = 1
C:
	v = u
	goto k
w:
	if e < g {
		goto D
	}
	r = 1
E:
	w = r
	goto l
D:
	r = -1
	goto E
x:
	s = 65280
	goto y
z:
	t = 65280
	goto A
B:
	u = -1
	goto C
m:
	return 0
}
func Fn13704(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, y, c, z, A, B, C, D, E, F, i, j, k, G, d, q int32
	var r, H, I, s, l, n, o, J, e, f, t, g, p, u, K, L int32
	var v, w, x, N, O, P, Q, R, h int32
	b = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	if l0 == b {
		h = b
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 0 {
		h = b
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)+116))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+40)))
	if C&8 == 0 {
		f = b
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2776))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	i = c + 12
	j = 0
	if i == j {
		d = j
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		d = j
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	d = k
c:
	if d == 0 {
		f = b
		goto b
	}
	q = d
	r = b
e:
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	s = I + r
	l = c + 12
	n = 0
	if l == n {
		e = n
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		e = n
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	e = o
d:
	if e != 0 {
		q = e
		r = s
		goto e
	}
	f = s
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2796))
	if t != 0 {
		goto f
	}
	x = f
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto h
	}
	h = Q + x
a:
	m.G0 = c + 16
	return h
f:
	g = l0 + 2824
	p = f
	u = t
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g-12))))
	if K != 23 {
		h = p
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	v = L + p
	w = u - 1
	if w != 0 {
		g = g + 40
		p = v
		u = w
		goto i
	}
	x = v
	goto g
h:
	return 0
}
func Fn13721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, h, i, j, k, d, e, l, n, o, p, q, r, f, s, t int32
	var u, v, w, c, g, x, y int32
	b = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2472))
	if h == b {
		c = b
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i != 23 {
		c = b
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	j = 23
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l5)))
	e = d&7 ^ 3
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	n = Fn15874(m, l4, d, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = f
	s = Fn15867(m, l4, e, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = f
		goto b
	}
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8982577, 600, 8508390)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
b:
	g = c * 28
	x = Fn13752(m, l0, l1, l2, 0, l4+g, l5+g, l6)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return x
	}
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8982577, 595, 8508390)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
}
func Fn13880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, b, c, h, d, l, n, o, i, p, q, r, j, s, t int32
	var u, e, v, k int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if f-1 != b {
		goto b
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	h = 1
	d = g + h
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + b
	l = Fn27941(m, d, c, b)
	a = m.M
	if l == c {
		goto c
	}
b:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8977694, 234, 8625454)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 50, 110, i, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2656))
	Fn15841(m, q, 8744584, 516)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = Fn15853(m, d, b, 8744584, 519)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2656)) = j
	if j == 0 {
		goto d
	}
	k = h
e:
	return k
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8977694, 239, 8625454)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	Fn13931(m, l0, 80, 786691, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = e
	goto e
}
func Fn13921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, p, q, r, i, j, k, l, s, n, o, c, t, u, e, f int32
	var g, v, w, h, x, b int32
	d = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if p == d {
		b = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if q == 0 {
		b = d
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2408)))
	if r != 65037 {
		e = 2477
		goto c
	}
	i = 50
	j = 2486
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		f = j
		g = i
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = 1
	o = k - n
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + n
	if o != 0 {
		f = j
		g = i
		goto d
	}
	if s != 1 {
		e = 2490
		goto c
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2432)) = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2424))
	if t == c {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2416))
	if u == 1 {
		b = c
		goto a
	}
	e = 2495
c:
	f = e
	g = 47
d:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	Fn14960(m, 8977694, f, 8744308)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	h = 0
	Fn13931(m, l0, g, 110, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = h
a:
	return b
b:
	return 0
}
func Fn13997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	n = Fn13356(m, l0)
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
	q = Fn13358(m, l0, b+12, 4)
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
	t = Fn13358(m, l0, g, s)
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
	i = Fn13359(m, l0, e)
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
	k = Fn13530(m, l0, f, 64, b+92)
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
	v = Fn13358(m, l0, l3, l4)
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
	A = Fn13358(m, l0, y, z+4)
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
func Fn14229(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, d, k, l, e, n, o, p, q, f, r, s int32
	var t, u, g, v int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto e
	}
	b = Fn15839(m, 80, 8987039, 83)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	g = 0
h:
	v = m.G0
	m.G0 = v + 32
	return g
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = b
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if u != 0 {
		goto b
	}
	goto c
a:
	return 0
f:
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b + 72
	k = Fn15809(m, 12, b, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto j
	}
d:
	Fn15841(m, b, 8987039, 110)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
		goto c
	}
	n = m.T0[e].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8987039, 99, 8419146)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 32, 786693, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15812(m, 12, b, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn14394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bh = Fn14344(m, l0, l1)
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
	bu = Fn14417(m, l0, l0)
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
	bz = Fn14383(m, l0, l0, l3)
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
	Fn14959(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn14960(m, 8985533, 307, 8723093)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	a6 = 0
	Fn14961(m, 3, 110, a6, a6)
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
	bs = Fn14419(m, l0, l0, ad)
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
func Fn14417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, s, t, u, v, f, w, x, y, z, g, h, A, i, c, d int32
	var j, k, l, n, o, p, q, B, e, r, C int32
	b = 0
	if l0 != l1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = Fn14345(m, l0, w+1)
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
	u = Fn14345(m, l0, t+1)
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
func Fn14607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, i, j, d, e, k, l, n, o, p, q, r, s, t int32
	var u, f, v, g int32
	c = Fn16444(m)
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
	b = Fn15838(m, 12, 8981925, 193)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	j = Fn27955(m, l1)
	a = m.M
	d = j + 1
	e = Fn15838(m, d, 8981925, 196)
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
	n = Fn15736(m, l, b)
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
	Fn16448(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15841(m, s, 8981925, 211)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = b
i:
	Fn15841(m, f, 8981925, 212)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
h:
	return g
b:
	Fn16448(m, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = 0
		goto i
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9564
	goto e
f:
	base.MemoryCopy(m, e, l1, d)
	goto g
}
func Fn14738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, o, b, i, j, p, k, l, n, q, r, e, f, s int32
	var t, u, v, w, x, y, z, A, d int32
	c = 0
	if l2 < c {
		d = c
		goto b
	}
	if l0 != 0 {
		goto f
	}
g:
	h = Fn15839(m, 8, 8988728, 1204)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h == 0 {
		d = c
		goto b
	}
	b = h
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		goto i
	}
	k = i
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l == 0 {
		goto k
	}
	e = k
	f = l
l:
	if e == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	s = Fn15750(m, e, f, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto m
	}
c:
	if l0 != 0 {
		goto n
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14337(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14337(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15841(m, b, 8988728, 1215)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
b:
	return d
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		b = g
		goto h
	}
	goto g
a:
	return 0
i:
	j = Fn14340(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	k = j
	goto j
k:
	n = Fn14340(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	e = r
	f = n
	goto l
m:
	if l0 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
e:
	d = b
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		d = c
		goto b
	}
	goto d
	goto d
}
func Fn14805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, e, f, g, h, o, i, j, p, q, r, s, b, c, t int32
	var u, k, v, d, w int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if f == 0 {
		goto f
	}
	g = 101
	h = 898
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != o {
		b = g
		c = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto c
	}
	if i != j {
		b = g
		c = h
		goto b
	}
c:
	p = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto g
	}
	r = Fn14806(m, l0, l1, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 0 < r {
		goto h
	}
	b = 107
	c = 905
b:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8987316, c, 8542880)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 16, b, k, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
d:
	w = m.G0
	m.G0 = w + 32
	return d
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = 786689
	c = 894
	goto b
a:
	return 0
g:
	d = 0
	goto d
h:
	d = 1
	goto d
}
func Fn14852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var fD, a3, fE, b, ca, fF, fG, a4, fH, c, cb, T, U, fI, fJ, s int32
	var t, h, a5, cc, a6, cd, C, D, ce, cf, a7, cg, ch, a8, ci, cj int32
	var ck, cl, cm, V, fK, cn, a9, co, ba, cp, bb, cq, cr, cs, ct, cu int32
	var W, cv, fL, X, cw, cx, bc, bd, Y, cy, cz, fM, Z, cA, cB, fN int32
	var aa, cC, cD, cE, cF, E, cG, fO, ab, cH, be, bf, ac, cI, cJ, fP int32
	var ad, cK, cL, fQ, ae, cM, cN, cO, n, cP, fR, bg, fS, d, cQ, af int32
	var ag, fT, fU, u, v, i, bh, cR, bi, cS, F, G, cT, cU, bj, cV int32
	var cW, bk, cX, cY, cZ, c0, c1, ah, fV, c2, bl, c3, bm, c4, bn, c5 int32
	var c6, c7, c8, c9, ai, da, fW, aj, db, dc, bo, bp, ak, dd, de, fX int32
	var al, df, dg, fY, am, dh, di, dj, dk, H, dl, fZ, an, dm, bq, br int32
	var ao, dn, do, f0, ap, dp, dq, f1, aq, dr, ds, dt, o, du, f2, bs int32
	var f3, e, dv, ar, as, f4, f5, w, x, j, bt, dw, bu, dx, I, J int32
	var dy, dz, bv, dA, dB, bw, dC, dD, dE, dF, dG, at, f6, dH, bx, dI int32
	var by, dJ, bz, dK, dL, dM, dN, dO, au, dP, f7, av, dQ, dR, bA, bB int32
	var aw, dS, dT, f8, ax, dU, dV, f9, ay, dW, dX, dY, dZ, K, d0, ga int32
	var az, d1, bC, bD, aA, d2, d3, gb, aB, d4, d5, gc, aC, d6, d7, d8 int32
	var p, d9, gd, bE, ge, f, ea, aD, aE, gf, gg, y, z, k, bF, eb int32
	var bG, ec, L, N, ed, ee, bH, ef, eg, bI, eh, ei, ej, ek, el, aF int32
	var gh, em, bJ, en, bK, eo, bL, ep, eq, er, es, et, aG, eu, gi, aH int32
	var ev, ew, bM, bN, aI, ex, ey, gj, aJ, ez, eA, gk, aK, eB, eC, eD int32
	var eE, O, eF, gl, aL, eG, bO, bP, aM, eH, eI, gm, aN, eJ, eK, gn int32
	var aO, eL, eM, eN, q, eO, gp, bQ, gq, g, eP, aP, aQ, gr, gs, A int32
	var B, l, bR, eQ, bS, eR, P, Q, eS, eT, bT, eU, eV, bU, eW, eX int32
	var eY, eZ, e0, aR, gt, e1, bV, e2, bW, e3, bX, e4, e5, e6, e7, e8 int32
	var aS, e9, gu, aT, fa, fb, bY, bZ, aU, fc, fd, gv, aV, fe, ff, gw int32
	var aW, fg, fh, fi, fj, R, fk, gx, aX, fl, b0, b1, aY, fm, fn, gy int32
	var aZ, fo, fp, gz, a0, fq, fr, fs, r, ft, S, gA, gB, gC, gD, b2 int32
	var gE, fu, fv, gF, fw, b3, gG, a1, fx, a2, b4, b5, fy, fz, gH, gI int32
	var b6, b7, b8, fA, gJ, gK, b9, gL, gM, fB, fC, gN int32
	if l4 != 0 {
		b = l4
		ca = 0
		goto h
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	a3 = Fn14312(m, fD)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if a3 != 0 {
		b = a3
		ca = a3
		goto h
	}
	return 0
h:
	Fn14317(m, b)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = 23367616
	a4 = 0
	fH = m.G0
	c = fH - 16
	if l1 != 0 {
		goto q
	}
	cb = a4
r:
	if cb == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, _consts[110]))
	fI = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if fI&4 == 0 {
		goto t
	}
u:
	s = *(*int32)(unsafe.Add(a, _consts[112]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s < t {
		goto v
	}
	h = t
w:
	if h <= 0 {
		W = a4
		goto x
	}
	a5 = U
	cc = a4
	a6 = T
	cd = h
y:
	C = *(*int32)(unsafe.Add(a, uint32(a5)))
	D = *(*int32)(unsafe.Add(a, uint32(a6)))
	ce = C ^ D
	cf = 31
	a7 = (C - D ^ D | ce ^ C) >> (uint(cf) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7
	cg = -1
	ch = a7 ^ cg
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ch
	a8 = (D ^ (C ^ (D - C) | ce)) >> (uint(cf) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8
	ci = a8 ^ cg
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ci
	cj = 1
	ck = ci&(a7|cc&ch) | a8&cj
	cl = 4
	cm = cd - cj
	if cm != 0 {
		a5 = a5 + cl
		cc = ck
		a6 = a6 + cl
		cd = cm
		goto y
	}
	W = ck
x:
	if s <= t {
		E = W
		goto i
	}
	cv = s - h
	if cv&1 != 0 {
		goto z
	}
	bc = W
	bd = h
A:
	if cv == 1 {
		E = bc
		goto i
	}
	Y = U + bd<<2
	cy = s - bd
	cz = bc
B:
	fM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fM != 0 {
		goto C
	}
	Z = -1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	cA = -1
	cB = Z ^ cA
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cB
	fN = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if fN != 0 {
		goto E
	}
	aa = cA
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	cC = aa ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cC
	cD = 1
	cE = cC&cD | aa&(cB&cD|cz&Z)
	cF = cy - 2
	if cF != 0 {
		Y = Y + 8
		cy = cF
		cz = cE
		goto B
	}
	E = cE
i:
	if t <= s {
		n = E
		goto b
	}
	cG = t - h
	if cG&1 != 0 {
		goto G
	}
	be = E
	bf = h
H:
	if cG == 1 {
		n = be
		goto b
	}
	ac = T + bf<<2
	cI = t - bf
	cJ = be
I:
	fP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if fP != 0 {
		goto J
	}
	ad = -1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	cK = -1
	cL = ad ^ cK
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cL
	fQ = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if fQ != 0 {
		goto L
	}
	ae = cK
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	cM = ae ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cM
	cN = cM | ae&(cL|cJ&ad)
	cO = cI - 2
	if cO != 0 {
		ac = ac + 8
		cI = cO
		cJ = cN
		goto I
	}
	n = cN
b:
	cP = n
N:
	if cP == 0 {
		S = 9602
		goto g
	}
	fR = 23367636
	bg = 0
	fS = m.G0
	d = fS - 16
	if l1 != 0 {
		goto O
	}
	cQ = bg
P:
	if cQ == 0 {
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, _consts[113]))
	fT = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if fT&4 == 0 {
		goto R
	}
S:
	u = *(*int32)(unsafe.Add(a, _consts[115]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u < v {
		goto T
	}
	i = v
U:
	if i <= 0 {
		ai = bg
		goto V
	}
	bh = ag
	cR = bg
	bi = af
	cS = i
W:
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	G = *(*int32)(unsafe.Add(a, uint32(bi)))
	cT = F ^ G
	cU = 31
	bj = (F - G ^ G | cT ^ F) >> (uint(cU) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bj
	cV = -1
	cW = bj ^ cV
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cW
	bk = (G ^ (F ^ (G - F) | cT)) >> (uint(cU) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bk
	cX = bk ^ cV
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cX
	cY = 1
	cZ = cX&(bj|cR&cW) | bk&cY
	c0 = 4
	c1 = cS - cY
	if c1 != 0 {
		bh = bh + c0
		cR = cZ
		bi = bi + c0
		cS = c1
		goto W
	}
	ai = cZ
V:
	if u <= v {
		H = ai
		goto j
	}
	da = u - i
	if da&1 != 0 {
		goto X
	}
	bo = ai
	bp = i
Y:
	if da == 1 {
		H = bo
		goto j
	}
	ak = ag + bp<<2
	dd = u - bp
	de = bo
Z:
	fX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fX != 0 {
		goto aa
	}
	al = -1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	df = -1
	dg = al ^ df
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dg
	fY = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if fY != 0 {
		goto ac
	}
	am = df
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	dh = am ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dh
	di = 1
	dj = dh&di | am&(dg&di|de&al)
	dk = dd - 2
	if dk != 0 {
		ak = ak + 8
		dd = dk
		de = dj
		goto Z
	}
	H = dj
j:
	if v <= u {
		o = H
		goto c
	}
	dl = v - i
	if dl&1 != 0 {
		goto ae
	}
	bq = H
	br = i
af:
	if dl == 1 {
		o = bq
		goto c
	}
	ao = af + br<<2
	dn = v - br
	do = bq
ag:
	f0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if f0 != 0 {
		goto ah
	}
	ap = -1
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	dp = -1
	dq = ap ^ dp
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dq
	f1 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if f1 != 0 {
		goto aj
	}
	aq = dp
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	dr = aq ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dr
	ds = dr | aq&(dq|do&ap)
	dt = dn - 2
	if dt != 0 {
		ao = ao + 8
		dn = dt
		do = ds
		goto ag
	}
	o = ds
c:
	du = o
al:
	if du == 0 {
		S = 9603
		goto g
	}
	f2 = 23367656
	bs = 0
	f3 = m.G0
	e = f3 - 16
	if l1 != 0 {
		goto am
	}
	dv = bs
an:
	if dv == 0 {
		goto ao
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, _consts[116]))
	f4 = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if f4&4 == 0 {
		goto ap
	}
aq:
	w = *(*int32)(unsafe.Add(a, _consts[118]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w < x {
		goto ar
	}
	j = x
as:
	if j <= 0 {
		au = bs
		goto at
	}
	bt = as
	dw = bs
	bu = ar
	dx = j
au:
	I = *(*int32)(unsafe.Add(a, uint32(bt)))
	J = *(*int32)(unsafe.Add(a, uint32(bu)))
	dy = I ^ J
	dz = 31
	bv = (I - J ^ J | dy ^ I) >> (uint(dz) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bv
	dA = -1
	dB = bv ^ dA
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dB
	bw = (J ^ (I ^ (J - I) | dy)) >> (uint(dz) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bw
	dC = bw ^ dA
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dC
	dD = 1
	dE = dC&(bv|dw&dB) | bw&dD
	dF = 4
	dG = dx - dD
	if dG != 0 {
		bt = bt + dF
		dw = dE
		bu = bu + dF
		dx = dG
		goto au
	}
	au = dE
at:
	if w <= x {
		K = au
		goto k
	}
	dP = w - j
	if dP&1 != 0 {
		goto av
	}
	bA = au
	bB = j
aw:
	if dP == 1 {
		K = bA
		goto k
	}
	aw = as + bB<<2
	dS = w - bB
	dT = bA
ax:
	f8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if f8 != 0 {
		goto ay
	}
	ax = -1
az:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	dU = -1
	dV = ax ^ dU
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dV
	f9 = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if f9 != 0 {
		goto aA
	}
	ay = dU
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ay
	dW = ay ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dW
	dX = 1
	dY = dW&dX | ay&(dV&dX|dT&ax)
	dZ = dS - 2
	if dZ != 0 {
		aw = aw + 8
		dS = dZ
		dT = dY
		goto ax
	}
	K = dY
k:
	if x <= w {
		p = K
		goto d
	}
	d0 = x - j
	if d0&1 != 0 {
		goto aC
	}
	bC = K
	bD = j
aD:
	if d0 == 1 {
		p = bC
		goto d
	}
	aA = ar + bD<<2
	d2 = x - bD
	d3 = bC
aE:
	gb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if gb != 0 {
		goto aF
	}
	aB = -1
aG:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aB
	d4 = -1
	d5 = aB ^ d4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d5
	gc = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if gc != 0 {
		goto aH
	}
	aC = d4
aI:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aC
	d6 = aC ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d6
	d7 = d6 | aC&(d5|d3&aB)
	d8 = d2 - 2
	if d8 != 0 {
		aA = aA + 8
		d2 = d8
		d3 = d7
		goto aE
	}
	p = d7
d:
	d9 = p
aJ:
	if d9 == 0 {
		S = 9604
		goto g
	}
	gd = 23367676
	bE = 0
	ge = m.G0
	f = ge - 16
	if l1 != 0 {
		goto aK
	}
	ea = bE
aL:
	if ea == 0 {
		goto aM
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, _consts[119]))
	gf = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if gf&4 == 0 {
		goto aN
	}
aO:
	y = *(*int32)(unsafe.Add(a, _consts[121]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y < z {
		goto aP
	}
	k = z
aQ:
	if k <= 0 {
		aG = bE
		goto aR
	}
	bF = aE
	eb = bE
	bG = aD
	ec = k
aS:
	L = *(*int32)(unsafe.Add(a, uint32(bF)))
	N = *(*int32)(unsafe.Add(a, uint32(bG)))
	ed = L ^ N
	ee = 31
	bH = (L - N ^ N | ed ^ L) >> (uint(ee) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bH
	ef = -1
	eg = bH ^ ef
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eg
	bI = (N ^ (L ^ (N - L) | ed)) >> (uint(ee) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bI
	eh = bI ^ ef
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eh
	ei = 1
	ej = eh&(bH|eb&eg) | bI&ei
	ek = 4
	el = ec - ei
	if el != 0 {
		bF = bF + ek
		eb = ej
		bG = bG + ek
		ec = el
		goto aS
	}
	aG = ej
aR:
	if y <= z {
		O = aG
		goto l
	}
	eu = y - k
	if eu&1 != 0 {
		goto aT
	}
	bM = aG
	bN = k
aU:
	if eu == 1 {
		O = bM
		goto l
	}
	aI = aE + bN<<2
	ex = y - bN
	ey = bM
aV:
	gj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if gj != 0 {
		goto aW
	}
	aJ = -1
aX:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aJ
	ez = -1
	eA = aJ ^ ez
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eA
	gk = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if gk != 0 {
		goto aY
	}
	aK = ez
aZ:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aK
	eB = aK ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eB
	eC = 1
	eD = eB&eC | aK&(eA&eC|ey&aJ)
	eE = ex - 2
	if eE != 0 {
		aI = aI + 8
		ex = eE
		ey = eD
		goto aV
	}
	O = eD
l:
	if z <= y {
		q = O
		goto e
	}
	eF = z - k
	if eF&1 != 0 {
		goto a0
	}
	bO = O
	bP = k
a1:
	if eF == 1 {
		q = bO
		goto e
	}
	aM = aD + bP<<2
	eH = z - bP
	eI = bO
a2:
	gm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if gm != 0 {
		goto a3
	}
	aN = -1
a4:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	eJ = -1
	eK = aN ^ eJ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eK
	gn = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if gn != 0 {
		goto a5
	}
	aO = eJ
a6:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aO
	eL = aO ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eL
	eM = eL | aO&(eK|eI&aN)
	eN = eH - 2
	if eN != 0 {
		aM = aM + 8
		eH = eN
		eI = eM
		goto a2
	}
	q = eM
e:
	eO = q
a7:
	if eO == 0 {
		S = 9605
		goto g
	}
	gp = 23367696
	bQ = 0
	gq = m.G0
	g = gq - 16
	if l1 != 0 {
		goto a8
	}
	eP = bQ
a9:
	if eP == 0 {
		goto ba
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, _consts[122]))
	gr = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if gr&4 == 0 {
		goto bb
	}
bc:
	A = *(*int32)(unsafe.Add(a, _consts[124]))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A < B {
		goto bd
	}
	l = B
be:
	if l <= 0 {
		aS = bQ
		goto bf
	}
	bR = aQ
	eQ = bQ
	bS = aP
	eR = l
bg:
	P = *(*int32)(unsafe.Add(a, uint32(bR)))
	Q = *(*int32)(unsafe.Add(a, uint32(bS)))
	eS = P ^ Q
	eT = 31
	bT = (P - Q ^ Q | eS ^ P) >> (uint(eT) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bT
	eU = -1
	eV = bT ^ eU
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eV
	bU = (Q ^ (P ^ (Q - P) | eS)) >> (uint(eT) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bU
	eW = bU ^ eU
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eW
	eX = 1
	eY = eW&(bT|eQ&eV) | bU&eX
	eZ = 4
	e0 = eR - eX
	if e0 != 0 {
		bR = bR + eZ
		eQ = eY
		bS = bS + eZ
		eR = e0
		goto bg
	}
	aS = eY
bf:
	if A <= B {
		R = aS
		goto m
	}
	e9 = A - l
	if e9&1 != 0 {
		goto bh
	}
	bY = aS
	bZ = l
bi:
	if e9 == 1 {
		R = bY
		goto m
	}
	aU = aQ + bZ<<2
	fc = A - bZ
	fd = bY
bj:
	gv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if gv != 0 {
		goto bk
	}
	aV = -1
bl:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aV
	fe = -1
	ff = aV ^ fe
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ff
	gw = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if gw != 0 {
		goto bm
	}
	aW = fe
bn:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aW
	fg = aW ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fg
	fh = 1
	fi = fg&fh | aW&(ff&fh|fd&aV)
	fj = fc - 2
	if fj != 0 {
		aU = aU + 8
		fc = fj
		fd = fi
		goto bj
	}
	R = fi
m:
	if B <= A {
		r = R
		goto f
	}
	fk = B - l
	if fk&1 != 0 {
		goto bo
	}
	b0 = R
	b1 = l
bp:
	if fk == 1 {
		r = b0
		goto f
	}
	aY = aP + b1<<2
	fm = B - b1
	fn = b0
bq:
	gy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if gy != 0 {
		goto br
	}
	aZ = -1
bs:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aZ
	fo = -1
	fp = aZ ^ fo
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fp
	gz = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if gz != 0 {
		goto bt
	}
	a0 = fo
bu:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a0
	fq = a0 ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fq
	fr = fq | a0&(fp|fn&aZ)
	fs = fm - 2
	if fs != 0 {
		aY = aY + 8
		fm = fs
		fn = fr
		goto bq
	}
	r = fr
f:
	ft = r
bv:
	if ft != 0 {
		goto bw
	}
	S = 9606
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = S
	gA = Fn14859(m, l0, l1, l2, l3, b)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	fu = gA
bx:
	if b != 0 {
		goto by
	}
n:
	Fn14316(m, ca)
	a = m.M
	gN = m.ExcPending
	if gN == 0 {
		return fu
	}
a:
	return 0
bw:
	Fn14959(m)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	Fn14960(m, 8975045, 116, 8774604)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	b2 = 0
	Fn14961(m, 16, 135, b2, b2)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	fu = b2
	goto bx
q:
	cb = fG
	goto r
s:
	cP = base.B2i32(l1 == 0) - 0
	goto N
bz:
	V = *(*int32)(unsafe.Add(a, _consts[112]))
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = V - fK
	if cn != 0 {
		n = cn
		goto b
	}
	a9 = 0
	if V <= a9 {
		n = a9
		goto b
	}
	co = V<<2 - 4
	ba = co + T
	cp = V + 1
	bb = U + co
bA:
	cq = *(*int32)(unsafe.Add(a, uint32(bb)))
	cr = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cq == cr {
		goto bB
	}
	if uint32(cr) < uint32(cq) {
		goto bC
	}
	cu = -1
bD:
	n = cu
	goto b
t:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if fJ&4 == 0 {
		goto bz
	}
	goto u
v:
	h = s
	goto w
bB:
	cs = 4
	ct = cp - 1
	if 2 <= ct {
		ba = ba - cs
		cp = ct
		bb = bb - cs
		goto bA
	}
	n = a9
	goto b
bC:
	cu = 1
	goto bD
z:
	fL = *(*int32)(unsafe.Add(a, uint32(U+h<<2)))
	if fL != 0 {
		goto bE
	}
	X = -1
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	cw = X ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cw
	cx = 1
	bc = cw&cx | X&W
	bd = h + cx
	goto A
bE:
	X = 0
	goto bF
C:
	Z = 0
	goto D
E:
	aa = 0
	goto F
G:
	fO = *(*int32)(unsafe.Add(a, uint32(T+h<<2)))
	if fO != 0 {
		goto bG
	}
	ab = -1
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	cH = ab ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cH
	be = cH | ab&E
	bf = h + 1
	goto H
bG:
	ab = 0
	goto bH
J:
	ad = 0
	goto K
L:
	ae = 0
	goto M
O:
	cQ = fR
	goto P
Q:
	du = base.B2i32(l1 == 0) - 0
	goto al
bI:
	ah = *(*int32)(unsafe.Add(a, _consts[115]))
	fV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = ah - fV
	if c2 != 0 {
		o = c2
		goto c
	}
	bl = 0
	if ah <= bl {
		o = bl
		goto c
	}
	c3 = ah<<2 - 4
	bm = c3 + af
	c4 = ah + 1
	bn = ag + c3
bJ:
	c5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if c5 == c6 {
		goto bK
	}
	if uint32(c6) < uint32(c5) {
		goto bL
	}
	c9 = -1
bM:
	o = c9
	goto c
R:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if fU&4 == 0 {
		goto bI
	}
	goto S
T:
	i = u
	goto U
bK:
	c7 = 4
	c8 = c4 - 1
	if 2 <= c8 {
		bm = bm - c7
		c4 = c8
		bn = bn - c7
		goto bJ
	}
	o = bl
	goto c
bL:
	c9 = 1
	goto bM
X:
	fW = *(*int32)(unsafe.Add(a, uint32(ag+i<<2)))
	if fW != 0 {
		goto bN
	}
	aj = -1
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	db = aj ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = db
	dc = 1
	bo = db&dc | aj&ai
	bp = i + dc
	goto Y
bN:
	aj = 0
	goto bO
aa:
	al = 0
	goto ab
ac:
	am = 0
	goto ad
ae:
	fZ = *(*int32)(unsafe.Add(a, uint32(af+i<<2)))
	if fZ != 0 {
		goto bP
	}
	an = -1
bQ:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	dm = an ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dm
	bq = dm | an&H
	br = i + 1
	goto af
bP:
	an = 0
	goto bQ
ah:
	ap = 0
	goto ai
aj:
	aq = 0
	goto ak
am:
	dv = f2
	goto an
ao:
	d9 = base.B2i32(l1 == 0) - 0
	goto aJ
bR:
	at = *(*int32)(unsafe.Add(a, _consts[118]))
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dH = at - f6
	if dH != 0 {
		p = dH
		goto d
	}
	bx = 0
	if at <= bx {
		p = bx
		goto d
	}
	dI = at<<2 - 4
	by = dI + ar
	dJ = at + 1
	bz = as + dI
bS:
	dK = *(*int32)(unsafe.Add(a, uint32(bz)))
	dL = *(*int32)(unsafe.Add(a, uint32(by)))
	if dK == dL {
		goto bT
	}
	if uint32(dL) < uint32(dK) {
		goto bU
	}
	dO = -1
bV:
	p = dO
	goto d
ap:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if f5&4 == 0 {
		goto bR
	}
	goto aq
ar:
	j = w
	goto as
bT:
	dM = 4
	dN = dJ - 1
	if 2 <= dN {
		by = by - dM
		dJ = dN
		bz = bz - dM
		goto bS
	}
	p = bx
	goto d
bU:
	dO = 1
	goto bV
av:
	f7 = *(*int32)(unsafe.Add(a, uint32(as+j<<2)))
	if f7 != 0 {
		goto bW
	}
	av = -1
bX:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	dQ = av ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dQ
	dR = 1
	bA = dQ&dR | av&au
	bB = j + dR
	goto aw
bW:
	av = 0
	goto bX
ay:
	ax = 0
	goto az
aA:
	ay = 0
	goto aB
aC:
	ga = *(*int32)(unsafe.Add(a, uint32(ar+j<<2)))
	if ga != 0 {
		goto bY
	}
	az = -1
bZ:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = az
	d1 = az ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d1
	bC = d1 | az&K
	bD = j + 1
	goto aD
bY:
	az = 0
	goto bZ
aF:
	aB = 0
	goto aG
aH:
	aC = 0
	goto aI
aK:
	ea = gd
	goto aL
aM:
	eO = base.B2i32(l1 == 0) - 0
	goto a7
b0:
	aF = *(*int32)(unsafe.Add(a, _consts[121]))
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	em = aF - gh
	if em != 0 {
		q = em
		goto e
	}
	bJ = 0
	if aF <= bJ {
		q = bJ
		goto e
	}
	en = aF<<2 - 4
	bK = en + aD
	eo = aF + 1
	bL = aE + en
b1:
	ep = *(*int32)(unsafe.Add(a, uint32(bL)))
	eq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if ep == eq {
		goto b2
	}
	if uint32(eq) < uint32(ep) {
		goto b3
	}
	et = -1
b4:
	q = et
	goto e
aN:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if gg&4 == 0 {
		goto b0
	}
	goto aO
aP:
	k = y
	goto aQ
b2:
	er = 4
	es = eo - 1
	if 2 <= es {
		bK = bK - er
		eo = es
		bL = bL - er
		goto b1
	}
	q = bJ
	goto e
b3:
	et = 1
	goto b4
aT:
	gi = *(*int32)(unsafe.Add(a, uint32(aE+k<<2)))
	if gi != 0 {
		goto b5
	}
	aH = -1
b6:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aH
	ev = aH ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ev
	ew = 1
	bM = ev&ew | aH&aG
	bN = k + ew
	goto aU
b5:
	aH = 0
	goto b6
aW:
	aJ = 0
	goto aX
aY:
	aK = 0
	goto aZ
a0:
	gl = *(*int32)(unsafe.Add(a, uint32(aD+k<<2)))
	if gl != 0 {
		goto b7
	}
	aL = -1
b8:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aL
	eG = aL ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eG
	bO = eG | aL&O
	bP = k + 1
	goto a1
b7:
	aL = 0
	goto b8
a3:
	aN = 0
	goto a4
a5:
	aO = 0
	goto a6
a8:
	eP = gp
	goto a9
ba:
	ft = base.B2i32(l1 == 0) - 0
	goto bv
b9:
	aR = *(*int32)(unsafe.Add(a, _consts[124]))
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e1 = aR - gt
	if e1 != 0 {
		r = e1
		goto f
	}
	bV = 0
	if aR <= bV {
		r = bV
		goto f
	}
	e2 = aR<<2 - 4
	bW = e2 + aP
	e3 = aR + 1
	bX = aQ + e2
ca:
	e4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if e4 == e5 {
		goto cb
	}
	if uint32(e5) < uint32(e4) {
		goto cc
	}
	e8 = -1
cd:
	r = e8
	goto f
bb:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if gs&4 == 0 {
		goto b9
	}
	goto bc
bd:
	l = A
	goto be
cb:
	e6 = 4
	e7 = e3 - 1
	if 2 <= e7 {
		bW = bW - e6
		e3 = e7
		bX = bX - e6
		goto ca
	}
	r = bV
	goto f
cc:
	e8 = 1
	goto cd
bh:
	gu = *(*int32)(unsafe.Add(a, uint32(aQ+l<<2)))
	if gu != 0 {
		goto ce
	}
	aT = -1
cf:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aT
	fa = aT ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fa
	fb = 1
	bY = fa&fb | aT&aS
	bZ = l + fb
	goto bi
ce:
	aT = 0
	goto cf
bk:
	aV = 0
	goto bl
bm:
	aW = 0
	goto bn
bo:
	gx = *(*int32)(unsafe.Add(a, uint32(aP+l<<2)))
	if gx != 0 {
		goto cg
	}
	aX = -1
ch:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aX
	fl = aX ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fl
	b0 = fl | aX&R
	b1 = l + 1
	goto bp
cg:
	aX = 0
	goto ch
br:
	aZ = 0
	goto bs
bt:
	a0 = 0
	goto bu
by:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fv != 0 {
		goto ci
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fw = gF - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fw
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(gG+fw<<2)))
	if uint32(b3) <= uint32(a1) {
		goto o
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a2 = b3 - a1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fx - a2
	b4 = 1
	b5 = (fx - b4) & 15
	if a2&b4 == 0 {
		b6 = a2
		b7 = b5
		goto p
	}
	fy = 1
	fz = a2 - fy
	if b5 != 0 {
		b6 = fz
		b7 = b5 - fy
		goto p
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gI
	b6 = fz
	b7 = 15
p:
	if b3 == a1+b4 {
		goto o
	}
	b8 = b7
	fA = b6
cj:
	if b8 == 0 {
		goto ck
	}
	b9 = b8 - 1
cl:
	if b9 != 0 {
		goto cm
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gM
	fB = 15
cn:
	fC = fA - 2
	if fC != 0 {
		b8 = fB
		fA = fC
		goto cj
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1
	goto n
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fv - 1
	goto n
ck:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gK
	b9 = 15
	goto cl
cm:
	fB = b9 - 1
	goto cn
}
func Fn14880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, k, g, l, n, d, o, p, h, q, i, j, r, s int32
	var c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = 1
	switch l1 - e {
	case 0:
		goto b
	case 1:
		goto e
	case 2:
		goto c
	case 3, 4, 5, 6, 7, 8:
		goto d
	case 9:
		goto f
	case 10, 11:
		c = e
		goto a
	default:
	}
	switch l1 - 128 {
	case 0:
		goto b
	default:
	case 5:
		goto c
	}
d:
	c = 0
a:
	return c
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		c = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto d
	}
	r = Fn14237(m, j, 10, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	return r
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	return q
b:
	d = 0
	if l2 < d {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = o + p
	if h < l2 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h - l2
	return 1
e:
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f < k {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		c = 1
		goto a
	}
	l = Fn14237(m, g, 2, l2, l3)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
g:
	return 0
}
func Fn15028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8975110, 387, 8774496)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 6, 218, e, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = e
		goto b
	}
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8975110, 392, 8774496)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 148, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = f
	goto b
e:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8975110, 397, 8774496)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 144, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = g
	goto b
}
func Fn15169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, f, h, b, aj, F, c, i, j, k, ak, G, al, l, g, H int32
	var I, J, n, K, L, o, p, N, O, q, r, P, s, t, Q, u int32
	var v, R, S, T, U, V, W, X, Y, am, w, Z, aa, x, ab, y int32
	var z, ac, A, B, ad, C, D, ae, af, E, an, ao, ap, aq, d, e int32
	var ar, as, ag, at, au, ah int32
	ai = m.G0
	f = ai - 16
	m.G0 = f
	h = 106
	if l2 < 0 {
		goto d
	}
	b = Fn14349(m, l1, l2, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	F = 0
	Fn15692(m, l0+8, f+12, F, F)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == 0 {
		goto f
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = j - 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ak&4 != 0 {
		goto g
	}
	if j == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(am+k<<2)))
	Z = 0
	aa = 16
	x = int32(uint32(w) >> (uint(aa) % 32))
	if x != 0 {
		goto i
	}
	ab = Z
j:
	if x != 0 {
		goto k
	}
	y = w
l:
	z = int32(uint32(y) >> 8)
	if z != 0 {
		goto m
	}
	ac = 0
n:
	if z != 0 {
		goto o
	}
	A = y
p:
	B = int32(uint32(A) >> 4)
	if B != 0 {
		goto q
	}
	ad = 0
r:
	if B != 0 {
		goto s
	}
	C = A
t:
	D = int32(uint32(C) >> 2)
	if D != 0 {
		goto u
	}
	ae = 0
v:
	if D != 0 {
		goto w
	}
	af = C
x:
	E = k<<5 | base.B2i32(w != Z) | ab | ac | ad | ae + base.B2i32(1 < uint32(af))
c:
	if uint32(E+14) < 15 {
		goto y
	}
	an = Fn15165(m, l0, b, f+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto z
	}
	ap = Fn15185(m, l0, b, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 1 {
		ah = 1
		goto A
	}
	d = b
	e = h
b:
	Fn14959(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14960(m, 8972880, 413, 8407671)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ag = 0
	Fn14961(m, 5, e, ag, ag)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14339(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ah = 0
A:
	m.G0 = f + 16
	return ah
d:
	d = 0
	e = h
	goto b
a:
	return 0
e:
	d = 0
	e = h
	goto b
f:
	d = b
	e = 107
	goto b
g:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < G {
		goto B
	}
	X = i
C:
	if j != 0 {
		goto D
	}
	Y = 0
E:
	E = Y
	goto c
B:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	l = al
	g = k
	H = i
	I = G
	J = i
F:
	if g != 0 {
		goto G
	}
	n = -1
H:
	K = 0
	L = 16
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	p = int32(uint32(o) >> (uint(L) % 32))
	if p != 0 {
		goto I
	}
	N = K
J:
	O = 0
	if p != 0 {
		goto K
	}
	q = o
L:
	r = int32(uint32(q) >> 8)
	if r != 0 {
		goto M
	}
	P = O
N:
	if r != 0 {
		goto O
	}
	s = q
P:
	t = int32(uint32(s) >> 4)
	if t != 0 {
		goto Q
	}
	Q = 0
R:
	if t != 0 {
		goto S
	}
	u = s
T:
	v = int32(uint32(u) >> 2)
	if v != 0 {
		goto U
	}
	R = 0
V:
	if v != 0 {
		goto W
	}
	S = u
X:
	if g != 0 {
		goto Y
	}
	T = N | base.B2i32(o != O) | P | Q | R + base.B2i32(1 < uint32(S))
Z:
	U = (n^-1)&32 + H + T
	V = 1
	W = I - V
	if W != 0 {
		l = l + 4
		g = g - V
		H = U
		I = W
		J = n
		goto F
	}
	X = U
	goto C
G:
	n = J
	goto H
I:
	N = L
	goto J
K:
	q = p
	goto L
M:
	P = 8
	goto N
O:
	s = r
	goto P
Q:
	Q = 4
	goto R
S:
	u = t
	goto T
U:
	R = 2
	goto V
W:
	S = v
	goto X
Y:
	T = K
	goto Z
D:
	Y = X
	goto E
h:
	E = 0
	goto c
i:
	ab = aa
	goto j
k:
	y = x
	goto l
m:
	ac = 8
	goto n
o:
	A = z
	goto p
q:
	ad = 4
	goto r
s:
	C = B
	goto t
u:
	ae = 2
	goto v
w:
	af = D
	goto x
y:
	d = b
	e = 107
	goto b
z:
	d = b
	e = 102
	goto b
}
func Fn15244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, o, b, i, j, p, k, l, n, q, r, e, f, s int32
	var t, u, v, w, x, y, z, A, d int32
	c = 0
	if l2 < c {
		d = c
		goto b
	}
	if l0 != 0 {
		goto f
	}
g:
	h = Fn15839(m, 8, 8979623, 36)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h == 0 {
		d = c
		goto b
	}
	b = h
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		goto i
	}
	k = i
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l == 0 {
		goto k
	}
	e = k
	f = l
l:
	if e == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	s = Fn15750(m, e, f, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto m
	}
c:
	if l0 != 0 {
		goto n
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14337(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14337(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15841(m, b, 8979623, 47)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
b:
	return d
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		b = g
		goto h
	}
	goto g
a:
	return 0
i:
	j = Fn14340(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	k = j
	goto j
k:
	n = Fn14340(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	e = r
	f = n
	goto l
m:
	if l0 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
e:
	d = b
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		d = c
		goto b
	}
	goto d
	goto d
}
func Fn15268(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, d, e, p, f, g, q, r, h int32
	var s, t, u int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if i != 23381776 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b = Fn15254(m, j)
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
	s = Fn15810(m, 7, b+h, l0+h)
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
	Fn15255(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
f:
	c = 8
	l = Fn15699(m, b+c, l0+c)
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
	e = Fn14343(m, d)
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
	g = Fn14343(m, f)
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
func Fn15398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, v, f, c, w, b, x, g, d, h, y, i, j, k, l, e int32
	var n, z, o, p, q, A, B, r, C, s, D, E, F, G, H, t int32
	u = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch l2 - 1034 {
	case 0:
		goto f
	case 1:
		c = 1
		goto b
	default:
	}
	if l2 != 1087 {
		goto g
	}
f:
	if l2 != 1034 {
		goto h
	}
	f = 0
i:
	c = f
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn15371(m, v, c, 0, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto c
	}
	d = l0
	h = g
j:
	y = Fn27948(m, 8990353, h)
	a = m.M
	if y == 0 {
		goto k
	}
	i = d + 20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		d = i
		h = j
		goto j
	}
c:
	k = 0
l:
	if l0 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto d
	}
	e = l0
	n = l
m:
	z = Fn27948(m, 8426733, n)
	a = m.M
	if z == 0 {
		goto n
	}
	o = e + 20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		e = o
		n = p
		goto m
	}
d:
	q = 0
o:
	if b == 0 {
		goto p
	}
	s = 1
	D = Fn15376(m, b, k, q, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto q
	}
e:
	Fn15372(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 0
r:
	return t
g:
	c = 3
	goto b
h:
	f = 2
	goto i
a:
	return 0
k:
	k = d
	goto l
n:
	q = e
	goto o
p:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8982276, 395, 8694156)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 5, 524304, r, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
q:
	F = Fn15603(m, u, l2, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		t = s
		goto r
	}
	goto e
	goto e
}
func Fn15616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, c, s, f, g, t, i, u, j, v, d, h, k, l, n int32
	var o, w, e, p int32
	var q, x, y int64
	r = m.G0
	b = r - 80
	m.G0 = b
	c = b + 32
	if l1 == 0 {
		f = l2
		goto b
	}
	if l2 != 0 {
		f = l2
		goto b
	}
	s = Fn27955(m, l1)
	a = m.M
	f = s
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8624315
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(g))) = q
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	x = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = y
	i = Fn15617(m, l0, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	if i == 0 {
		goto e
	}
	j = b + 32
	if j == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = base.B2i32(v != -1)
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if l3 == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
c:
	k = 0
	if l2 == h {
		goto h
	}
	l = k
i:
	if l != 0 {
		p = k
		goto j
	}
	n = 0
	o = base.B2i32(d != n)
	if l1 == n {
		e = o
		goto a
	}
	if d == 0 {
		e = o
		goto a
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+h))) = uint8(w)
	e = 1
a:
	p = e & i
j:
	m.G0 = b + 80
	return p
d:
	return 0
e:
	e = 0
	goto a
f:
	d = 0
	goto g
h:
	l = d
	goto i
}
func Fn15849(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto g
	}
	f = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4104)))
	b = Fn27977(m, f)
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
	l = Fn27732(m, l1, g+12, 25709156, 25709160, 1)
	a = m.M
	if l == -1 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, _consts[125]))
	h = Fn27725(m, l, C, 67117060)
	a = m.M
	if h == -1 {
		i = 0
		goto b
	}
	n = Fn12040(m, h)
	a = m.M
	if n != 0 {
		i = n
		goto b
	}
	D = Fn12021(m, h)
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
	E = 25709124
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn27978(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = F
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	return p
d:
	j = l0
	goto e
f:
	*(*int32)(unsafe.Add(a, _consts[9])) = 28
	return 0
c:
	r = Fn27698(m, q)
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
	I = Fn27955(m, y)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	return J + 4
g:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	q = z
	goto c
h:
	*(*int32)(unsafe.Add(a, _consts[9])) = 48
	return 0
i:
	*(*int32)(unsafe.Add(a, _consts[9])) = 44
	c = 0
	goto j
k:
	return 0
m:
	x = u
	y = v
	goto n
}
func Fn15944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1721, 8581165)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 15, 129, b, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = b
e:
	return f
b:
	Fn14959(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1712, 8581165)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 15, 786690, c, c)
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
	o = Fn15928(m, l0, l1, l2, 5)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return o
f:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1454, 8754255)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 15, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
}
func Fn16282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, c, u, v, w, i, x, y, b, j, g, z, f, A, k, l int32
	var n, B, d, C, D, E, F, G, H, o, I, h, J int32
	var p, q, r, K, L, N, s, O, P, t int64
	_ = C
	e = 0
	c = Fn16303(m, e, e, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 42
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	j = 16
	g = b + j
	z = m.G0
	f = z - j
	m.G0 = f
	A = *(*int32)(unsafe.Add(a, _consts[126]))
	k = Fn27713(m, A, 1, f+8)
	a = m.M
	if k != 0 {
		goto e
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	p = *(*int64)(unsafe.Add(a, uint32(f)+8))
	q = 1000000000
	r = base.I64_div_u_s(p, q)
	*(*int64)(unsafe.Add(a, uint32(g))) = r
	K = p - r*q
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(K)
	n = l
f:
	m.G0 = f + 16
	if n == 0 {
		goto g
	}
	B = m.G0
	d = B - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	s = 1000000000
	C = Fn27713(m, 0, s, d+8)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	P = base.I64_div_u_s(O, s)
	m.G0 = d + 16
	t = P
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	D = Fn16309(m, c, b, 16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.G0 = b + 32
	if D == 0 {
		h = e
		goto b
	}
	if l3 != 0 {
		goto i
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	h = H
b:
	Fn16304(m, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return h
	}
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8985961, 84, 8868779)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 36, 524324, i, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
e:
	*(*int32)(unsafe.Add(a, _consts[9])) = k
	n = -1
	goto f
g:
	L = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	t = L + N<<32
	goto h
i:
	F = Fn16309(m, c, l3, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		h = e
		goto b
	}
	goto c
	goto c
}
func Fn16492(m *base.Module) int32 {
	a := m.M
	var b, i, c, j, k, l, d, n, e, f, g, o, p, q, r, s int32
	var t, u, v, w, x, y, z, h, A int32
	b = Fn15839(m, 28, 8987163, 25)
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
	c = Fn16041(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[127]))
	if e != 0 {
		goto f
	}
	f = 23550272
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = b + 12
	o = Fn15809(m, 11, b, g)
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
	Fn16460(m, v, 10405)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15812(m, 11, b, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn16043(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 81
j:
	Fn15841(m, b, 8987163, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
e:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8987163, 32, 8878767)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 40, 524303, d, d)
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
func Fn16601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, p, c, f, q, b, g, r, h, s, t, d, u, i, v, j int32
	var k, w, x, l, y, n, z, o int32
	e = Fn14038(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != e {
		goto c
	}
	h = f
d:
	s = Fn15852(m, h, 8979868, 50)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return s
	}
a:
	return 0
b:
	if l1 != 0 {
		goto e
	}
	o = 0
f:
	return o
c:
	b = c + 12
g:
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if g == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != r {
		b = b + 12
		goto g
	}
	h = g
	goto d
e:
	d = Fn14036(m, l1, 0, 10)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	i = Fn16790(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		n = i
		goto i
	}
	j = 176
	k = 524322
j:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8980752, j, 9122196)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 34, k, l, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
i:
	Fn14339(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = n
	goto f
h:
	j = 174
	k = 524301
	goto j
}
func Fn16733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, i, d, j, e, g, f, h, k, l, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+132))
	if a&4 == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+140)))
	if i&2 == 0 {
		return 0
	}
c:
	d = a & 2
	if l2 != 0 {
		goto d
	}
	if d == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if k&136 != 0 {
		goto b
	}
	return 0
a:
	return c
d:
	if d == 0 {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if j&4 == 0 {
		return 0
	}
e:
	e = 1
	if a&e != 0 {
		goto f
	}
	g = 8256
	if a&g == g {
		c = e
		goto a
	}
	if d != 0 {
		c = e
		goto a
	}
	f = 0
	if a&8 == f {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+144))
	if h&7 == 0 {
		c = f
		goto a
	}
	return int32(uint32(h)>>2) & 1
f:
	return int32(uint32(a)>>4) & 1
b:
	if a&8 == 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+144)))
	if l&128 == 0 {
		return 0
	}
g:
	c = 1
	goto a
}
func Fn16734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, i, f, j, d, g, e, h, k, l, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+132))
	if a&4 == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+140)))
	if i&17 == 0 {
		return 0
	}
c:
	if l2 != 0 {
		goto d
	}
	if a&8 == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+144)))
	if k&64 != 0 {
		goto b
	}
	return 0
a:
	return c
d:
	f = a & 2
	if f == 0 {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if j&4 == 0 {
		return 0
	}
e:
	d = 1
	if a&d != 0 {
		goto f
	}
	g = 8256
	if a&g == g {
		c = d
		goto a
	}
	if f != 0 {
		c = d
		goto a
	}
	e = 0
	if a&8 == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+144))
	if h&7 == 0 {
		c = e
		goto a
	}
	return int32(uint32(h)>>2) & 1
f:
	return int32(uint32(a)>>4) & 1
b:
	if a&2 == 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if l&168 == 0 {
		return 0
	}
g:
	c = 1
	goto a
}
func Fn16808(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = Fn16956(m, l0, g+z, 4097, A, q)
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
func Fn16909(m *base.Module, l0 int32) int32 {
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
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8972590, 2600, 8516384)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 11, 107, p, p)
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
	I = Fn16834(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn15587(m, I, g)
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
	g = Fn16834(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	z = Fn15597(m, g)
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
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8972590, 2592, 8516384)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 11, 108, l, l)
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
func Fn16944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, g, n, o, p, c, q, r, h, b, d, s, t, u, e int32
	var f, v, w, x, y, i, z, j, A, B int32
	if l0 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn16460(m, o, 10492)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	c = Fn16444(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c == 0 {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = r
j:
	if h <= 0 {
		goto c
	}
	b = 0
k:
	d = 0
	if l1 == d {
		e = d
		goto b
	}
	if b < 0 {
		e = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s <= b {
		e = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t+b<<2)))
	e = u
b:
	f = Fn16084(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = Fn16457(m, w, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto m
	}
	Fn14046(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8979890, 613, 8550667)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 11, 786690, g, g)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	return 1
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10722
	goto g
h:
	return 0
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B | 128
	return 1
i:
	h = -1
	goto j
l:
	return 0
m:
	i = b + 1
	if l1 == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = z
o:
	if j <= i {
		goto c
	}
	b = i
	goto k
n:
	j = -1
	goto o
}
func Fn17230(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, f, g, d, c, h, n, o, e, p, i, q, j, r, k int32
	var s int32
	b = Fn15838(m, 848, 8987504, 339)
	a = m.M
	l = m.ExcPending
	if l != 0 {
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
	base.MemoryCopy(m, b, l0, int32(848))
	f = b + 376
	g = 624
	d = b + g
	c = l0 + g
	base.MemoryCopy(m, d, c, int32(152))
	h = b + 128
	if h != 0 {
		goto e
	}
f:
	if f != 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = Fn15743(m, o, 16, 8987899, 203)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = e
	i = 0
	if e == i {
		k = i
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = q<<4 + 16
	if j == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+64))
	base.MemoryCopy(m, e, r, j)
b:
	k = 1
i:
	if k != 0 {
		goto j
	}
	Fn15841(m, b, 8987504, 344)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	goto h
j:
	return b
}
func Fn17417(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn17598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, j, f, c, k, g, l, n, h, d, i, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	b = 128 - e
	if uint32(l2) <= uint32(b) {
		h = l1
		d = l2
		i = e
	} else {
		if e != 0 {
			j = l0 + 96
			if b != 0 {
				base.MemoryCopy(m, e+j, l1, b)
			} else {
			}
			Fn17599(m, l0, j, 128)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
			f = l1 + b
			c = l2 - b
		} else {
			f = l1
			c = l2
		}
		if uint32(c) < 129 {
			h = f
			d = c
			i = 0
		} else {
			k = c & 127
			if k != 0 {
				g = k
			} else {
				g = 128
			}
			l = c - g
			Fn17599(m, l0, f, l)
			a = m.M
			n = *(*int32)(unsafe.Add(a, uint32(l0)+224))
			h = f + l
			d = g
			i = n
		}
	}
	if d != 0 {
		base.MemoryCopy(m, l0+i+96, h, d)
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = o + d
	return 1
}
func Fn17622(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = 9167800
d:
	if d == 128 {
		goto e
	}
	h = 9171479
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
	j = Fn15034(m, r, e, s)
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
	g = 9162810
	goto d
e:
	h = 9162908
	goto f
g:
	e = g
	goto h
b:
	c = b + 32
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 548
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = 8685915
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
	x = Fn15018(m, v, w, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = x
	goto k
i:
	p = Fn15101(m, i, e)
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
func Fn17761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, d, c int32
	var g, h, i, j, k, l, n, o, p, q, r int64
	b = 0
	if l0 == b {
		c = b
	} else {
		if l1 == 0 {
			c = b
		} else {
			if l2 != 224 {
				c = b
			} else {
				g = *(*int64)(unsafe.Add(a, uint32(l1)))
				if g != 3564091342038583379 {
					c = b
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
					f = *(*int32)(unsafe.Add(a, uint32(l0)+212))
					if e != f {
						c = b
					} else {
						d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
						if 127 < uint32(d) {
							c = b
						} else {
							*(*int32)(unsafe.Add(a, uint32(l0)+208)) = d
							h = *(*int64)(unsafe.Add(a, uint32(l1)+16))
							*(*int64)(unsafe.Add(a, uint32(l0))) = h
							i = *(*int64)(unsafe.Add(a, uint32(l1)+24))
							*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
							j = *(*int64)(unsafe.Add(a, uint32(l1)+32))
							*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
							k = *(*int64)(unsafe.Add(a, uint32(l1)+40))
							*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k
							l = *(*int64)(unsafe.Add(a, uint32(l1)+48))
							*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
							n = *(*int64)(unsafe.Add(a, uint32(l1)+56))
							*(*int64)(unsafe.Add(a, uint32(l0)+40)) = n
							o = *(*int64)(unsafe.Add(a, uint32(l1)+64))
							*(*int64)(unsafe.Add(a, uint32(l0)+48)) = o
							p = *(*int64)(unsafe.Add(a, uint32(l1)+72))
							*(*int64)(unsafe.Add(a, uint32(l0)+56)) = p
							q = *(*int64)(unsafe.Add(a, uint32(l1)+80))
							*(*int64)(unsafe.Add(a, uint32(l0)+64)) = q
							r = *(*int64)(unsafe.Add(a, uint32(l1)+88))
							*(*int64)(unsafe.Add(a, uint32(l0)+72)) = r
							base.MemoryCopy(m, l0+80, l1+96, int32(128))
							c = 1
						}
					}
				}
			}
		}
	}
	return c
}
func Fn17876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, d, e, i, j, k, l, f, n, o, g, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == 0 {
		goto b
	}
	c = Fn15855(m, b, 400, 8982681, 456)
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
	g = Fn15838(m, 400, 8982681, 471)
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
	e = Fn15855(m, d, 400, 8982681, 461)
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
	Fn15841(m, k, 8982681, 463)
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
func Fn17885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var e, k, d, l, f, n, b, c, g, h, o, p, q, r, i, s int32
	var t, u, v, w, x, j, y int32
	_, _, _, _ = o, p, q, r
	e = 0
	k = m.G0
	d = k - 96
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l)+144))
	n = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = base.B2i32(c == e)
	if g == e {
		goto b
	}
c:
	if g == 0 {
		goto d
	}
e:
	h = 32
	base.MemoryFill(m, b+h, int32(0), int32(76))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(b))) = -4942790177982912921
	o = Fn17712(m, b, l1, c)
	a = m.M
	p = Fn17712(m, b, l2, c)
	a = m.M
	q = Fn17712(m, b, l3, c)
	a = m.M
	r = Fn17712(m, b, l4, l5)
	a = m.M
	i = c << 1
	s = Fn17714(m, d+i, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	j = 0
g:
	Fn15844(m, d, 96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.G0 = d + 96
	return j
b:
	base.MemoryCopy(m, d, l1, c)
	goto c
d:
	base.MemoryCopy(m, c+d, l2, c)
	goto e
a:
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+156))
	w = Fn16406(m, l6, n, d, i+32, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = base.B2i32(w == 0)
	goto g
}
func Fn17891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var e, k, d, l, f, n, b, c, g, o, p, q, r, h, s, t int32
	var u, v, w, i, x int32
	var j int64
	_, _, _, _ = o, p, q, r
	e = 0
	k = m.G0
	d = k - 128
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l)+144))
	n = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = base.B2i32(c == e)
	if g == e {
		goto a
	}
b:
	if g == 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b))) = 7640891576956012808
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 274877906944
	o = Fn17721(m, b, l1, c)
	a = m.M
	p = Fn17721(m, b, l2, c)
	a = m.M
	q = Fn17721(m, b, l3, c)
	a = m.M
	r = Fn17721(m, b, l4, l5)
	a = m.M
	h = c << 1
	s = Fn17719(m, d+h, b)
	a = m.M
	if s != 0 {
		goto e
	}
	i = 0
f:
	Fn15844(m, d, 128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	m.G0 = d + 128
	return i
a:
	base.MemoryCopy(m, d, l1, c)
	goto b
c:
	base.MemoryCopy(m, c+d, l2, c)
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+160))
	v = Fn16406(m, l6, n, d, h - -64, u)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		i = base.B2i32(v == 0)
		goto f
	}
g:
	return 0
}
func Fn17923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var p, h, c, q, r, f, g, b, a, i, d, j, k, s, l, t int32
	var n, o, u int32
	p = m.G0
	h = 128
	c = p - h
	m.G0 = c
	q = Fn17933(m, c, h, l1, l2, l3)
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
	Fn15844(m, c, 128)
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
func Fn17940(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn27948(m, 8549431, g)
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
	q = Fn15924(m, e, b+12, 256)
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
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn14960(m, 8963451, 38, 8610696)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn14961(m, 57, 252, 8908320, b)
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
func Fn18047(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn27948(m, 8549431, g)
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
	q = Fn15924(m, e, b+12, 256)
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
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn14960(m, 8965740, 38, 8611506)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn14961(m, 57, 252, 8908320, b)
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
func Fn18078(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn27948(m, 8549431, g)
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
	q = Fn15924(m, e, b+12, 256)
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
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn14960(m, 8963510, 38, 8610727)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn14961(m, 57, 252, 8908320, b)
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
func Fn18085(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn27948(m, 8549431, g)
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
	q = Fn15924(m, e, b+12, 256)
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
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn14960(m, 8965675, 38, 8611469)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn14961(m, 57, 252, 8908320, b)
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
func Fn18097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var h, i, j, k, e, l, n, o, f, p, b, q, r, s, t, u int32
	var c, v, w, x, y, g, z, d, A int32
	_ = v
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	if l6 == 0 {
		goto b
	}
	if l5 != 0 {
		goto h
	}
i:
	f = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17066(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		c = f
		goto c
	}
	if l7 != 0 {
		goto j
	}
d:
	t = m.T0[l6].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, l2, l3, l4, l9, l10, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
c:
	v = Fn14230(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = c
e:
	A = m.G0
	m.G0 = A + 32
	return d
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 786690, e, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = 0
		goto e
	}
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 524550, g, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	goto e
h:
	n = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	goto i
j:
	r = Fn15952(m, l0+16, l7, l8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		c = f
		goto c
	}
	goto d
	goto d
}
func Fn18139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, b, g, n, o, p, q, r, h, i, d, s, e, t, u, f int32
	var j, v, w, x, c, y, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if l4 != 0 {
		goto c
	}
	h = g
	i = 0
d:
	d = Fn18392(m, l1, l2, i, h, l5, l6)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch v - 6 {
	case 0:
		goto f
	default:
		c = f
	case 10:
		goto g
	}
b:
	Fn17002(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = c
h:
	m.G0 = b + 16
	return k
c:
	n = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	o = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, n, b+12, b+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = q
	i = r
	goto d
a:
	return 0
i:
	k = 0
	goto h
e:
	e = 0
	t = Fn16133(m, 10236, 9011543, l0, d, e, e, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto b
g:
	Fn14084(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = f
	goto b
f:
	Fn14046(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = f
	goto b
}
func Fn18326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, c, D, E, F, G, H, I, J, i, d, K, j, v, k, L int32
	var e, w, l, n, o, x, b, f, g, y, z, p, q, A, N, h int32
	var r, O, P, Q, R, S, T, U, B int32
	var s, t, u, V, W, X, Y int64
	C = m.G0
	c = C - 32
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if D == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d = Fn15838(m, i, 8977582, 421)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if d == 0 {
		goto b
	}
	j = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v == j {
		r = j
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if i != L {
		r = j
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if 0 < w {
		goto f
	}
g:
	N = *(*int32)(unsafe.Add(a, uint32(k)+24))
	h = d + N
	V = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(h))) = Y
	r = 1
c:
	if r != 0 {
		B = i
		goto h
	}
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8977582, 424, 8406671)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	Fn14961(m, 59, 786691, 8409737, c+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn15841(m, T, 8977582, 427)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	B = 0
h:
	m.G0 = c + 32
	return B
e:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8977582, 413, 8406671)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	Fn14961(m, 57, 220, 8839154, c)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	return 0
f:
	l = v
	n = w
	o = d
i:
	x = 0
	b = x
	s = 0
	f = o
	g = x
j:
	y = b + 12
	t = int64(*(*uint16)(unsafe.Add(a, uint32(l+g))))
	if b <= 51 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = t<<(uint(base.I64_extend_i32_u(b))%64) | s
	z = f + 8
	if y == 64 {
		goto l
	}
	u = int64(uint64(t) >> (uint(base.I64_extend_i32_u(64-b)) % 64))
	p = z
	q = b - 52
d:
	if uint32(g) < 510 {
		b = q
		s = u
		f = p
		g = g + 2
		goto j
	}
	A = 1
	if A < n {
		l = l + 512
		n = n - A
		o = o + 384
		goto i
	}
	goto g
k:
	u = t<<(uint(base.I64_extend_i32_u(b))%64) | s
	p = f
	q = y
	goto d
l:
	u = 0
	p = z
	q = 0
	goto d
}
func Fn18585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, c, i, d, g, h, j, r, k, e, l, n, o, s, p int32
	var t, u, v, w, x, f int32
	b = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == b {
		f = b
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
	h = b
	j = b
d:
	r = Fn27948(m, 8773817, g)
	a = m.M
	if r != 0 {
		goto e
	}
	if h != 0 {
		goto f
	}
	k = d
	e = d
g:
	l = d + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		d = l
		g = n
		h = k
		j = e
		goto d
	}
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o != 0 {
		goto h
	}
	p = 64
i:
	t = Fn15914(m, e, p)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto a
	}
	f = 0
c:
	m.G0 = c + 16
	return f
f:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	Fn14960(m, 8966718, 124, 8613389)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = 0
	goto c
a:
	f = 1
	goto c
e:
	k = h
	e = j
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = s
	goto i
b:
	return 0
}
func Fn18710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, k, l, d, e, n, f, o, p, q, r, s, t, u int32
	var g, h, v, w, b int32
	c = 0
	if l1 == 8192 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15372(m, j)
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
	d = 9159098
g:
	e = Fn15723(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 9100185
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
	v = Fn18702(m, l0, l4)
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
	d = 9162276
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
	Fn15372(m, t)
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
func Fn18874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, p, b, g, j, e, h, k, i, q, f, l, n, o, r, s int32
	var t, u, v, c int32
	d = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	if l0 == d {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	g = 1
	if l1 == 0 {
		c = g
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		c = g
		goto a
	}
	e = l1
	h = j
	k = d
	i = d
d:
	q = Fn27948(m, 8426733, h)
	a = m.M
	if q != 0 {
		goto e
	}
	if i != 0 {
		goto f
	}
	f = e
	l = e
g:
	n = e + 20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		e = n
		h = o
		k = f
		i = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		c = g
		goto a
	}
	r = Fn18875(m, l0, b+4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = r
a:
	m.G0 = b + 16
	return c
c:
	c = d
	goto a
f:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn14960(m, 8964295, 273, 8614449)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = 0
	goto a
e:
	f = k
	l = i
	goto g
b:
	return 0
}
func Fn18936(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn15838(m, c, 8975846, 371)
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
	Fn15843(m, d, c, 8975846, 377)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
j:
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8975846, 382, 8967568)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	Fn14961(m, 57, 158, 8932966, i)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
k:
	Fn17908(m, l1)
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
	Fn15843(m, 0, c, 8975846, 377)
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
	Fn15843(m, d, c, 8975846, 377)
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
func Fn19064(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, c, l, d, n, e, o, p, q, v, r, f, w, h, s int32
	var i, t, x, j, k, u, y int32
	g = 0
	b = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if uint32(l2) < 2 {
		j = b
		k = g
		goto a
	}
	c = l2 - 1
	if l2 != 2 {
		goto b
	}
	s = b
	i = g
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i)+1)))
	x = s<<1 | int32(uint32(t)>>7)
	*(*uint8)(unsafe.Add(a, uint32(l0+i))) = uint8(x)
	j = t
	k = c
a:
	if l2 == 16 {
		goto d
	}
	u = 27
e:
	y = int32(uint32(b)>>7)&u ^ j<<1
	*(*uint8)(unsafe.Add(a, uint32(l0+k))) = uint8(y)
	return
b:
	l = b
	d = g
f:
	n = l0 + d
	e = 1
	o = l1 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+e))))
	q = 7
	v = l<<(uint(e)%32) | int32(uint32(p)>>(uint(q)%32))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(v)
	r = 2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(o+r))))
	w = p<<(uint(e)%32) | int32(uint32(f)>>(uint(q)%32))
	*(*uint8)(unsafe.Add(a, uint32(n+e))) = uint8(w)
	h = d + r
	if c&-2 != h {
		l = f
		d = h
		goto f
	}
	if c&1 == 0 {
		j = f
		k = c
		goto a
	}
	s = f
	i = h
	goto c
d:
	u = -121
	goto e
}
func Fn19238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, o, b, p, c, f, q, r, s, t, u, v, w, x, h, i int32
	var y, j, k, g, l, z, A, B, d int32
	var n, C, D int64
	e = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == 32768 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if h != 0 {
		goto d
	}
	g = e
e:
	if l4 != g {
		goto f
	}
	l = 0
g:
	if l != 0 {
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = Fn15246(m, l3, l4, l1, l2, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = A
a:
	m.G0 = b + 80
	return d
c:
	c = b + 32
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = 8803315
	f = b + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(f))) = n
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = D
	r = Fn19239(m, l0, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	u = Fn15023(m, t, l3, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u <= 0 {
		d = e
		goto a
	}
	w = Fn19240(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		d = w
		goto a
	}
b:
	return 0
d:
	i = Fn15111(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	j = 0
	if j < i {
		goto h
	}
	k = j
i:
	g = k
	goto e
h:
	k = i
	goto i
f:
	l = g
	goto g
}
func Fn19440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, d, h, i, e, j, k, l, n, f, o, p, g, q, r, s int32
	var t, u, v, w, x, c int32
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if d&32 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 16384 {
		goto d
	}
	w = Fn19442(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
b:
	return c
c:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8983269, 903, 8676595)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 239, e, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
d:
	if l1 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		c = b
		goto b
	}
	if d&8 == 0 {
		goto f
	}
	r = d & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(r)
	s = Fn15023(m, f, l4, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = b
		goto b
	}
	u = Fn19441(m, l0, l1, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
e:
	l = Fn19441(m, l0, 0, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
f:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8983269, 847, 8792038)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 240, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
}
func Fn19609(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn27948(m, 8802118, g)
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
	q = Fn15924(m, e, b+12, 32)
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
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn14960(m, 8965616, 38, 8611438)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn14961(m, 57, 252, 8908320, b)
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
func Fn19774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, be, ce, bf, bV, cf, cg, ch, ci, b, bW, o, bg, r, Y, bh int32
	var bi, bj, bk, bl, h, Z, aE, aa, j, ab, aF, ac, ad, bm, bn, bo int32
	var bp, ae, af, ag, ah, bq, br, bs, bt, ai, aj, ak, al, bu, bv, bw int32
	var am, s, t, d, u, aG, v, k, w, aH, x, y, z, A, B, C int32
	var D, E, F, G, an, bx, by, bX, e, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, bY, bz, bZ, b0, b1, b2, b3, bA, b4 int32
	var cj, ck, cl, cm, c, b5, p, bB, H, ao, bC, bD, bE, bF, bG, i int32
	var ap, aW, aq, l, ar, aX, as, at, bH, bI, bJ, bK, au, av, aw, ax int32
	var bL, bM, bN, bO, ay, az, aA, aB, bP, bQ, bR, aC, I, J, f, K int32
	var aY, L, n, N, aZ, O, P, Q, R, S, T, U, V, W, X, aD int32
	var bS, bT, b6, g, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, b7, bU, b8, b9, ca, cb, cc, cn, co, cp, cq, cr, cd int32
	var cs int64
	if 16 <= uint32(l3) {
		goto a
	}
	cd = 0
b:
	return cd
a:
	q = l0 + 24
	be = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ce = 128
	*(*uint8)(unsafe.Add(a, uint32(q+be))) = uint8(ce)
	bf = be + 1
	if uint32(bf) < 57 {
		goto c
	}
	bV = 63 - be
	if bV != 0 {
		goto d
	}
e:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = q
	bW = 1
	o = cg
	bg = cf
	r = ch
	Y = ci
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bi = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	bl = *(*int32)(unsafe.Add(a, uint32(b+16)))
	h = 3
	Z = base.I32_rotl(bk+((r^Y)&o^Y+bg), h)
	aE = 7
	aa = base.I32_rotl(Y+bi+(Z&(o^r)^r), aE)
	j = 11
	ab = base.I32_rotl(r+bj+(aa&(Z^o)^o), j)
	aF = 19
	ac = base.I32_rotl(o+bh+(ab&(Z^aa)^Z), aF)
	ad = base.I32_rotl(bl+Z+(ac&(ab^aa)^aa), h)
	bm = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bn = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bo = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bp = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ae = base.I32_rotl(aa+bp+(ad&(ac^ab)^ab), aE)
	af = base.I32_rotl(ab+bo+(ae&(ac^ad)^ac), j)
	ag = base.I32_rotl(ac+bn+(af&(ae^ad)^ad), aF)
	ah = base.I32_rotl(ad+bm+(ag&(af^ae)^ae), h)
	bq = *(*int32)(unsafe.Add(a, uint32(b+48)))
	br = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bs = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bt = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ai = base.I32_rotl(ae+bt+(ah&(af^ag)^af), aE)
	aj = base.I32_rotl(af+bs+(ai&(ag^ah)^ag), j)
	ak = base.I32_rotl(ag+br+(aj&(ai^ah)^ah), aF)
	al = base.I32_rotl(ah+bq+(ak&(ai^aj)^ai), h)
	bu = *(*int32)(unsafe.Add(a, uint32(b+60)))
	bv = *(*int32)(unsafe.Add(a, uint32(b+56)))
	bw = *(*int32)(unsafe.Add(a, uint32(b+52)))
	am = base.I32_rotl(ai+bw+(al&(ak^aj)^aj), aE)
	s = base.I32_rotl(aj+bv+(am&(ak^al)^ak), j)
	t = base.I32_rotl(ak+bu+(s&(al^am)^al), aF)
	d = 1518500249
	u = base.I32_rotl(bk+al+(t&(s|am)|s&am)+d, h)
	aG = 5
	v = base.I32_rotl(am+bl+(u&(s|t)|s&t)+d, aG)
	k = 9
	w = base.I32_rotl(s+bm+(v&(u|t)|u&t)+d, k)
	aH = 13
	x = base.I32_rotl(t+bq+(w&(v|u)|v&u)+d, aH)
	y = base.I32_rotl(bi+u+(x&(v|w)|v&w)+d, h)
	z = base.I32_rotl(v+bp+(y&(x|w)|x&w)+d, aG)
	A = base.I32_rotl(w+bt+(z&(x|y)|x&y)+d, k)
	B = base.I32_rotl(x+bw+(A&(z|y)|z&y)+d, aH)
	C = base.I32_rotl(bj+y+(B&(z|A)|z&A)+d, h)
	D = base.I32_rotl(z+bo+(C&(B|A)|B&A)+d, aG)
	E = base.I32_rotl(A+bs+(D&(B|C)|B&C)+d, k)
	F = base.I32_rotl(B+bv+(E&(D|C)|D&C)+d, aH)
	G = base.I32_rotl(bh+C+(F&(D|E)|D&E)+d, h)
	an = base.I32_rotl(D+bn+(G&(F|E)|F&E)+d, aG)
	bx = base.I32_rotl(E+br+(an&(F|G)|F&G)+d, k)
	by = base.I32_rotl(F+bu+(bx&(an|G)|an&G)+d, aH)
	bX = by ^ bx
	e = 1859775393
	aI = base.I32_rotl(bk+G+(bX^an)+e, h)
	aJ = base.I32_rotl(an+bm+(aI^bX)+e, k)
	aK = base.I32_rotl(bx+bl+(aJ^(aI^by))+e, j)
	aL = 15
	aM = base.I32_rotl(by+bq+(aJ^aI^aK)+e, aL)
	aN = base.I32_rotl(bj+aI+(aK^aJ^aM)+e, h)
	aO = base.I32_rotl(aJ+bs+(aK^aM^aN)+e, k)
	aP = base.I32_rotl(aK+bo+(aO^(aM^aN))+e, j)
	aQ = base.I32_rotl(aM+bv+(aO^aN^aP)+e, aL)
	aR = base.I32_rotl(bi+aN+(aP^aO^aQ)+e, h)
	aS = base.I32_rotl(aO+bt+(aP^aQ^aR)+e, k)
	aT = base.I32_rotl(aP+bp+(aS^(aQ^aR))+e, j)
	aU = base.I32_rotl(aQ+bw+(aS^aR^aT)+e, aL)
	aV = base.I32_rotl(bh+aR+(aT^aS^aU)+e, h)
	bY = bg + aV
	*(*int32)(unsafe.Add(a, uint32(l0))) = bY
	bz = base.I32_rotl(aS+br+(aT^aU^aV)+e, k)
	bZ = bz + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bZ
	b0 = base.I32_rotl(aT+bn+(aU^aV^bz)+e, j)
	b1 = b0 + r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = base.I32_rotl(aU+bu+(bz^aV^b0)+e, aL) + o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b2
	b3 = bW - 1
	if b3 != 0 {
		b = b - -64
		bW = b3
		o = b2
		bg = bY
		r = b1
		Y = bZ
		goto f
	}
	bA = 0
g:
	b4 = 56 - bA
	if b4 != 0 {
		goto h
	}
i:
	cs = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = cs
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = q
	b5 = 1
	p = ck
	bB = cj
	H = cl
	ao = cm
j:
	bC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	i = 3
	ap = base.I32_rotl(bF+((H^ao)&p^ao+bB), i)
	aW = 7
	aq = base.I32_rotl(ao+bD+(ap&(p^H)^H), aW)
	l = 11
	ar = base.I32_rotl(H+bE+(aq&(ap^p)^p), l)
	aX = 19
	as = base.I32_rotl(p+bC+(ar&(ap^aq)^ap), aX)
	at = base.I32_rotl(bG+ap+(as&(ar^aq)^aq), i)
	bH = *(*int32)(unsafe.Add(a, uint32(c+32)))
	bI = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bK = *(*int32)(unsafe.Add(a, uint32(c+20)))
	au = base.I32_rotl(aq+bK+(at&(as^ar)^ar), aW)
	av = base.I32_rotl(ar+bJ+(au&(as^at)^as), l)
	aw = base.I32_rotl(as+bI+(av&(au^at)^at), aX)
	ax = base.I32_rotl(at+bH+(aw&(av^au)^au), i)
	bL = *(*int32)(unsafe.Add(a, uint32(c+48)))
	bM = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bN = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bO = *(*int32)(unsafe.Add(a, uint32(c+36)))
	ay = base.I32_rotl(au+bO+(ax&(av^aw)^av), aW)
	az = base.I32_rotl(av+bN+(ay&(aw^ax)^aw), l)
	aA = base.I32_rotl(aw+bM+(az&(ay^ax)^ax), aX)
	aB = base.I32_rotl(ax+bL+(aA&(ay^az)^ay), i)
	bP = *(*int32)(unsafe.Add(a, uint32(c+60)))
	bQ = *(*int32)(unsafe.Add(a, uint32(c+56)))
	bR = *(*int32)(unsafe.Add(a, uint32(c+52)))
	aC = base.I32_rotl(ay+bR+(aB&(aA^az)^az), aW)
	I = base.I32_rotl(az+bQ+(aC&(aA^aB)^aA), l)
	J = base.I32_rotl(aA+bP+(I&(aB^aC)^aB), aX)
	f = 1518500249
	K = base.I32_rotl(bF+aB+(J&(I|aC)|I&aC)+f, i)
	aY = 5
	L = base.I32_rotl(aC+bG+(K&(I|J)|I&J)+f, aY)
	n = 9
	N = base.I32_rotl(I+bH+(L&(K|J)|K&J)+f, n)
	aZ = 13
	O = base.I32_rotl(J+bL+(N&(L|K)|L&K)+f, aZ)
	P = base.I32_rotl(bD+K+(O&(L|N)|L&N)+f, i)
	Q = base.I32_rotl(L+bK+(P&(O|N)|O&N)+f, aY)
	R = base.I32_rotl(N+bO+(Q&(O|P)|O&P)+f, n)
	S = base.I32_rotl(O+bR+(R&(Q|P)|Q&P)+f, aZ)
	T = base.I32_rotl(bE+P+(S&(Q|R)|Q&R)+f, i)
	U = base.I32_rotl(Q+bJ+(T&(S|R)|S&R)+f, aY)
	V = base.I32_rotl(R+bN+(U&(S|T)|S&T)+f, n)
	W = base.I32_rotl(S+bQ+(V&(U|T)|U&T)+f, aZ)
	X = base.I32_rotl(bC+T+(W&(U|V)|U&V)+f, i)
	aD = base.I32_rotl(U+bI+(X&(W|V)|W&V)+f, aY)
	bS = base.I32_rotl(V+bM+(aD&(W|X)|W&X)+f, n)
	bT = base.I32_rotl(W+bP+(bS&(aD|X)|aD&X)+f, aZ)
	b6 = bT ^ bS
	g = 1859775393
	a0 = base.I32_rotl(bF+X+(b6^aD)+g, i)
	a1 = base.I32_rotl(aD+bH+(a0^b6)+g, n)
	a2 = base.I32_rotl(bS+bG+(a1^(a0^bT))+g, l)
	a3 = 15
	a4 = base.I32_rotl(bT+bL+(a1^a0^a2)+g, a3)
	a5 = base.I32_rotl(bE+a0+(a2^a1^a4)+g, i)
	a6 = base.I32_rotl(a1+bN+(a2^a4^a5)+g, n)
	a7 = base.I32_rotl(a2+bJ+(a6^(a4^a5))+g, l)
	a8 = base.I32_rotl(a4+bQ+(a6^a5^a7)+g, a3)
	a9 = base.I32_rotl(bD+a5+(a7^a6^a8)+g, i)
	ba = base.I32_rotl(a6+bO+(a7^a8^a9)+g, n)
	bb = base.I32_rotl(a7+bK+(ba^(a8^a9))+g, l)
	bc = base.I32_rotl(a8+bR+(ba^a9^bb)+g, a3)
	bd = base.I32_rotl(bC+a9+(bb^ba^bc)+g, i)
	b7 = bB + bd
	*(*int32)(unsafe.Add(a, uint32(l0))) = b7
	bU = base.I32_rotl(ba+bM+(bb^bc^bd)+g, n)
	b8 = bU + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b8
	b9 = base.I32_rotl(bb+bI+(bc^bd^bU)+g, l)
	ca = b9 + H
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ca
	cb = base.I32_rotl(bc+bP+(bU^bd^b9)+g, a3) + p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cb
	cc = b5 - 1
	if cc != 0 {
		c = c - -64
		b5 = cc
		p = cb
		bB = b7
		H = ca
		ao = b8
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	Fn15844(m, q, 64)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	cd = 1
	goto b
c:
	bA = bf
	goto g
d:
	base.MemoryFill(m, q+bf, int32(0), bV)
	goto e
h:
	base.MemoryFill(m, bA+q, int32(0), b4)
	goto i
k:
	return 0
}
func Fn19913(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, j, k, l, f, n, g, d, o, h, p, q, r, i, s int32
	var t, u, c, v, w, x int32
	_ = q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if j != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if c == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if v&144 != 0 {
		goto d
	}
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(x)
a:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	return e
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	l = k + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(l)
	f = *(*int32)(unsafe.Add(a, _consts[128]))
	if f != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if g == 0 {
		goto g
	}
	h = g
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	q = Fn19921(m, h, p, -1, 1, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
i:
	i = *(*int32)(unsafe.Add(a, _consts[129]))
	if i != 0 {
		goto j
	}
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	u = t - 1
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(u)
	goto a
e:
	m.T0[f].(func(*base.Module))(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto f
	}
b:
	return 0
g:
	d = Fn19932(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d
	if d == 0 {
		goto i
	}
	h = d
	goto h
j:
	m.T0[i].(func(*base.Module))(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto k
d:
	Fn19922(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn19943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, l, h, n, b, c, o, p, q, r, s, t, i, u, v int32
	var w, x, y, z, e, j, k, f int32
	d = l2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = *(*int32)(unsafe.Add(a, uint32(h)+56))
	b = *(*int32)(unsafe.Add(a, uint32(h)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if o&4 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(p) < uint32(q) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if r == 0 {
		goto e
	}
	s = Fn19946(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	e = s
d:
	if e != 0 {
		f = e
		goto a
	}
e:
	j = 8
	*(*int32)(unsafe.Add(a, uint32(n+l1<<2+36))) = int32(uint32((d^base.I32_rotr(d, int32(16)))&-16711936)>>(uint(j)%32)) ^ base.I32_rotr(d, j)
	k = 0
	if l1 != 7 {
		f = k
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(d)
	f = k
a:
	return f
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if i != 0 {
		f = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+156))
	v = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if uint32(v) < uint32(u) {
		goto f
	}
	y = Fn19948(m, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		e = y
		goto d
	}
c:
	return 0
f:
	w = Fn19947(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	e = w
	goto d
}
func Fn19959(m *base.Module, l0 int32) {
	a := m.M
	var f, b, d, c, h, e, i, j, k, l, n, o, p, q, g int32
	var r int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto d
	}
e:
	return
d:
	b = f
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b == h {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = d
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
b:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	k = j&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(k)
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if r != 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[p].(func(*base.Module, int32, int32, int32))(m, n, o, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto j
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		b = g
		goto f
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	goto b
k:
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d == 0 {
		goto k
	}
	goto a
j:
	return
}
func Fn19993(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, l, f, g, n, o, h, p, q, r, s, t, i, c, u int32
	var v, w, j, x, y, d, z, e int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if b&18 == 0 {
		d = b
		goto a
	}
	if b&1024 == 0 {
		c = b
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = k + l
	if f <= 0 {
		goto f
	}
	g = f
g:
	n = Fn19918(m, l0, g, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n != 0 {
		e = 7
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + s
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	i = t & -1537
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(i)
	c = i
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u != 0 {
		goto j
	}
e:
	j = Fn19994(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if j != 0 {
		e = j
		goto d
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	d = y
a:
	z = d & 49151
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(z)
	e = 0
d:
	return e
f:
	if b&16 == 0 {
		c = b
		goto b
	}
	g = 1
	goto g
c:
	return 0
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, p+q, int32(0), h)
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v == w {
		d = c
		goto a
	}
	goto e
	goto e
}
func Fn20022(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, n, g, h, o, b, d, p, i, j, k, q, r, s, l int32
	var t, u, c float64
	var v int64
	e = 23766712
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
	u = Fn19869(m, b)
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
	Fn19925(m, g, h)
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
	r = Fn19916(m, i, j)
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
func Fn20147(m *base.Module, l0 int32) int32 {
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
	Fn20129(m, l0)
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
	h = *(*int32)(unsafe.Add(a, _consts[131]))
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
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	if d == 44 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	goto b
f:
	n = *(*int32)(unsafe.Add(a, _consts[132]))
	if n != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
i:
	o = *(*int32)(unsafe.Add(a, _consts[133]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 25702016
	s = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = s - p
	t = 25702052
	u = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = u - 1
	goto j
}
func Fn20763(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn20815(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn20814(m, l0, l1-1, l2+4, d, f)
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
	p = Fn19987(m, b, 1)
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
	t = Fn19870(m, c, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	f = t
	goto f
}
func Fn20962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, e, k, l, c, b, n, f, g, h, o, d int32
	var i, p int64
	j = Fn27955(m, l1)
	a = m.M
	e = 7
	k = Fn19861(m)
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
	b = Fn19863(m, i)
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 14153
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 14151
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 14152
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
func Fn21011(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, e, b, o, p, q, f, c, r, s, t, g, u, d, v, h int32
	var w, x, y, i, j, k, l, z, A int32
	var B int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if e != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	B = *(*int64)(unsafe.Add(a, uint32(s)+40))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn21013(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if h == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	x = Fn20067(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if i != 0 {
		goto h
	}
	j = x
i:
	k = j
j:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	l = k
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = B
	return l
c:
	b = e
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != 1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != l0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q | 32
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		b = f
		goto l
	}
	goto d
e:
	g = Fn21025(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g != 0 {
		l = g
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto f
a:
	return 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)+44))
	k = w
	goto j
h:
	j = i
	goto i
}
func Fn21061(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = Fn19861(m)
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
	Fn19866(m, b+8, l1, i)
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
	q = Fn19879(m, b+8)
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
func Fn21353(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, f, g, h, i, j, k, l, n, e, c, o, p, q, r int32
	var s, t, u, v, w, x int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	Fn21687(m, l0+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn21687(m, l0+36)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn21687(m, l0+40)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
e:
	b = d
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g != 0 {
		goto j
	}
k:
	Fn21687(m, b+4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn21687(m, b+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn21687(m, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[137]))
	m.T0[l].(func(*base.Module, int32))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		b = e
		goto i
	}
	goto f
j:
	Fn21294(m, b+80, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto k
	}
a:
	return
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if o != 0 {
		goto l
	}
b:
	Fn21687(m, c+4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn21687(m, c+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn21687(m, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	m.T0[t].(func(*base.Module, int32))(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
l:
	Fn21294(m, c+80, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, l, d, n, o, h, e, i, p, q, r, s, f, j, b, t int32
	var k, u, v, w, x, y, c int32
	g = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if n&1 != 0 {
		c = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if h == 0 {
		goto c
	}
	e = h
d:
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if p == i {
		goto e
	}
	f = i
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		b = f
		goto b
	}
	if f == 0 {
		e = j
		goto d
	}
	b = f
b:
	if l1 == 0 {
		c = b
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if t&8 == 0 {
		c = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if k != 0 {
		goto g
	}
	if l0 == 0 {
		c = b
		goto a
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w <= 0 {
		c = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn21452(m, l1, l0, 8533795, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	c = b
a:
	m.G0 = d + 16
	return c
c:
	b = g
	goto b
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)+80))
	r = Fn21324(m, q, l1, l2)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = r
		goto f
	}
i:
	return 0
g:
	if l0 == 0 {
		c = b
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 0 < u {
		goto h
	}
	c = b
	goto a
}
func Fn21412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, r, s, b, d, t, u, v, w, g, x, y, z, A, h, l int32
	var i, B, C, D, E, n, o, e, p, q, F, G, f, H int32
	var I, J, j, k, K, L, N int64
	c = 0
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < c {
		goto e
	}
	b = l1 + 1056
	Fn22133(m, b)
	a = m.M
	d = l2 + 152
	I = *(*int64)(unsafe.Add(a, uint32(b)))
	J = *(*int64)(unsafe.Add(a, uint32(d)))
	j = I - J
	if 9223372036854774 < j {
		goto f
	}
	if j < -9223372036854774 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = base.I32_div_s(t-u, int32(1000))
	k = base.I64_extend_i32_s(v) + j*1000
d:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+968))
	if k < K {
		f = c
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = N
	Fn21644(m, l1, l2, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+192))
	if g != 0 {
		goto h
	}
	h = 0
i:
	if h == 0 {
		goto j
	}
	o = h
k:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+444))
	if p == 0 {
		goto c
	}
	q = p - 1
	*(*int32)(unsafe.Add(a, uint32(e)+444)) = q
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	if o == 0 {
		f = c
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+444))
	if F != 0 {
		f = c
		goto b
	}
	Fn21406(m, l0, l1, l2, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 1
b:
	H = m.G0
	m.G0 = H + 32
	return f
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = 9223372036854775807
	goto d
g:
	k = int64(-9223372036854775807 - 1)
	goto d
a:
	return 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+48))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
	goto i
j:
	l = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)+196))
	if i == l {
		n = l
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+48))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, i, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = D
l:
	o = n
	goto k
}
func Fn21414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn27893(m, c, 128, l1)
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
	C = Fn27882(m, l1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == 0 {
		g = j
		goto c
	}
	Fn27883(m, l1)
	a = m.M
	g = j
c:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(base.B2i32(int32(uint32(g)>>4)&1 != k))
	l = Fn27955(m, d)
	a = m.M
	if l == k {
		goto d
	}
	n = Fn22102(m, l0, d, l)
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
	H = Fn22102(m, l0, 9355080, 1)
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
	w = Fn27882(m, l1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		e = h
		goto g
	}
	Fn27883(m, l1)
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
	z = Fn27882(m, l1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		f = i
		goto h
	}
	Fn27883(m, l1)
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
func Fn21429(m *base.Module, l0 int32) {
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
	ad = Fn27777(m, b)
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
	af = 25709512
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
	ak = Fn27777(m, b)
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
	am = 25709512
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
	as = Fn27777(m, b)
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
	au = 25709512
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
	Fn21427(m, l0)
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
	Fn27768(m)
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
	D = 25709512
	if l == 25709584 {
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
	Fn27768(m)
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
	N = 25709512
	if q == 25709584 {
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
	Fn27768(m)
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
	Y = 25709512
	if u == 25709584 {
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
func Fn21642(m *base.Module, l0 int32, l1 int32) {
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
	Fn21455(m, l1, 9005389, b)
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
func Fn21932(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, t, u, v, d, l, c, w, h, n, o, x, i, p, f int32
	var y, z, A, B, C, g, D, j, E, F, G, H, I, J int32
	var q, e, k, r int64
	s = *(*int32)(unsafe.Add(a, _consts[143]))
	b = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 1, 2296)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	q = -1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = -1059136595
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1524)))
	v = u | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1524)) = uint8(v)
	d = b + 96
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 14765
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 14601
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 14600
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 23
	c = b + 780
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = e
	w = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+62)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 832
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b + 824
	*(*int32)(unsafe.Add(a, uint32(c))) = b + 792
	h = b + 1560
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 102400
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	n = b + 1920
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	o = b + 1932
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	base.MemoryFill(m, b+120, int32(0), int32(160))
	Fn21479(m, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		i = b + 1956
		p = 0
		*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
		*(*int64)(unsafe.Add(a, uint32(i))) = 0
		f = b + 2028
		Fn22099(m, f, 131072)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
		y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
		z = y & 254
		*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(z)
		A = *(*int32)(unsafe.Add(a, _consts[144]))
		*(*int32)(unsafe.Add(a, uint32(b)+296)) = A
		B = *(*int32)(unsafe.Add(a, _consts[145]))
		*(*int32)(unsafe.Add(a, uint32(b)+292)) = B
		C = *(*int32)(unsafe.Add(a, _consts[74]))
		*(*int32)(unsafe.Add(a, uint32(b)+280)) = C
		Fn21912(m, b+780)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+348)) = 14623
		*(*int32)(unsafe.Add(a, uint32(b)+336)) = 14757
		k = -1
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
		g = 0
		*(*int32)(unsafe.Add(a, uint32(b)+400)) = g
		*(*uint8)(unsafe.Add(a, uint32(b)+1024)) = uint8(g)
		D = 30
		*(*uint16)(unsafe.Add(a, uint32(b)+1004)) = uint16(D)
		*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
		j = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+1018)) = uint8(j)
		r = 60000
		*(*int64)(unsafe.Add(a, uint32(b)+728)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+720)) = 86400
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = j
		E = *(*int32)(unsafe.Add(a, uint32(b)+1029))
		*(*int32)(unsafe.Add(a, uint32(b)+1029)) = E&-245769 | 180224
		Fn22079(m, b+520)
		a = m.M
		Fn22079(m, b+616)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+308)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+716)) = 83886080
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = 15
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+876)) = 420
		F = *(*int32)(unsafe.Add(a, uint32(b)+1033))
		*(*int32)(unsafe.Add(a, uint32(b)+1033)) = F | 196608
		Fn21859(m, b, 32)
		a = m.M
		Fn21859(m, b, 250)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+904)) = g
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = 0
		G = 1000
		*(*uint16)(unsafe.Add(a, uint32(b)+1006)) = uint16(G)
		*(*int64)(unsafe.Add(a, uint32(b)+988)) = 257698037820
		H = 16
		*(*uint8)(unsafe.Add(a, uint32(b)+1027)) = uint8(H)
		*(*int64)(unsafe.Add(a, uint32(b)+736)) = 281474976727040
		*(*int64)(unsafe.Add(a, uint32(b)+996)) = 21474836489
		*(*int64)(unsafe.Add(a, uint32(b)+968)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+936)) = 200
		*(*uint8)(unsafe.Add(a, uint32(b)+1025)) = uint8(g)
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = 86400000
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = 118000
		I = *(*int32)(unsafe.Add(a, uint32(b)+1033))
		*(*int32)(unsafe.Add(a, uint32(b)+1033)) = I&-3670241 | 128
		J = *(*int32)(unsafe.Add(a, uint32(b)+1029))
		*(*int32)(unsafe.Add(a, uint32(b)+1029)) = J&2147221359 | -2147483632
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return 0
	}
a:
	return 0
b:
	return 27
}
func Fn21938(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, e, j, k, b, c, l, n, g, o, p, q, f, d, r int32
	var s int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto e
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	if b&3072 == 1024 {
		goto f
	}
	if b&512 == 0 {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1034)))
	if l&2 == 0 {
		d = b
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1032)))
	if n&8 == 0 {
		f = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+2024))
	if g != 0 {
		goto g
	}
c:
	Fn21450(m, c, 8482620, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	f = q
b:
	d = f | 128
a:
	r = d & 65279
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(r)
i:
	s = m.G0
	m.G0 = s + 32
	return base.B2i32(e != 0)
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn21644(m, j, e, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto i
	}
h:
	return 0
f:
	d = b & 63359
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if o <= 0 {
		f = b
		goto b
	}
	goto c
	goto c
}
func Fn22076(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, v, w, b, x, c, j, f, d, k, g, h, l, y, z int32
	var A, n, o, p, q, B, i, r, s, C, D, e, E, F, G, H int32
	var I, J int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[146]))
	if v != 23808756 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[147]))
	if w == 0 {
		goto c
	}
	b = Fn21677(m, 9119441)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[147]))
	if b == 0 {
		e = c
		goto b
	}
	if c == 0 {
		e = c
		goto b
	}
	j = c
	f = 25519140
h:
	d = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if b == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k != 0 {
		goto i
	}
	q = d
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	i = base.B2i32(B == 0)
e:
	if i == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	e = C
b:
	*(*int32)(unsafe.Add(a, _consts[146])) = e
	E = *(*int32)(unsafe.Add(a, _consts[137]))
	m.T0[E].(func(*base.Module, int32))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[146]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+56))
	m.T0[H].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	J = m.G0
	m.G0 = J + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	D = *(*int32)(unsafe.Add(a, _consts[147]))
	e = D
	goto b
d:
	i = base.B2i32(b|d == 0)
	goto e
i:
	g = b + 1
	h = d
	l = k
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[148]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[148]))))
	if y != A {
		goto m
	}
	n = 1
	o = h + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p != 0 {
		g = g + n
		h = o
		l = p
		goto l
	}
	q = o
	goto j
m:
	i = 0
	goto e
k:
	r = f + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		j = s
		f = r
		goto h
	}
	goto f
	goto f
}
func Fn22089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, o, p, b, q, r, s, e, i, t, j, f, k, u, g int32
	var v, h, l int32
	var c int64
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	n = *(*int32)(unsafe.Add(a, _consts[143]))
	d = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, 112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	l = 27
d:
	return l
a:
	return 0
c:
	p = *(*int32)(unsafe.Add(a, _consts[143]))
	b = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 1, 52)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 922961
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4295053696
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if l0 != 0 {
		goto f
	}
b:
	g = b + 20
	v = m.G0
	h = v - 32
	c = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(g))) = c
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	l = 0
	goto d
e:
	r = *(*int32)(unsafe.Add(a, _consts[137]))
	m.T0[r].(func(*base.Module, int32))(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 27
f:
	e = 100
	i = 0
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = t + e
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	f = j - 88
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 14844
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	k = i + 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(k) < uint32(u) {
		e = e + 112
		i = k
		goto g
	}
	goto b
	goto b
}
func Fn22116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, h, o, c, i, d, p, j, k, l, q, r, s, t, e int32
	var u, v, f, w, x, g int32
	_ = r
	n = m.G0
	b = n - 16
	m.G0 = b
	if l2 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(o)
	c = Fn27759(m, l0)
	a = m.M
	i = Fn27955(m, c)
	a = m.M
	if uint32(l2) <= uint32(i) {
		goto f
	}
	j = i + 1
	if j != 0 {
		goto g
	}
h:
	k = 0
i:
	l = k
j:
	if uint32(l2) < 36 {
		goto a
	}
	if l == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	r = Fn21616(m, l1, l2, 8954591, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto k
	}
a:
	t = Fn27955(m, l1)
	a = m.M
	e = Fn27943(m, l1, 10, t+1)
	a = m.M
	if e == 0 {
		goto b
	}
	if e-l1 < 2 {
		goto b
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
b:
	v = Fn27955(m, l1)
	a = m.M
	f = Fn27943(m, l1, 13, v+1)
	a = m.M
	if f == 0 {
		goto c
	}
	if f-l1 <= 0 {
		goto c
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
c:
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	if x == h {
		g = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = h
	g = l1
d:
	m.G0 = b + 16
	return g
e:
	g = 0
	goto d
f:
	if l2 == 0 {
		k = 68
		goto i
	}
	d = l2 - 1
	if d != 0 {
		goto l
	}
m:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+d))) = uint8(p)
	l = 68
	goto j
l:
	base.MemoryCopy(m, l1, c, d)
	goto m
g:
	base.MemoryCopy(m, l1, c, j)
	goto h
k:
	return 0
}
func Fn22200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, i, b, c, j, y, z, A, k, l, B, C, D, n, o, E int32
	var F, G, p, q, H, I, J, f, r, s, t, u, v, w, e, g int32
	var K, L, N, h, x int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto a
	}
	i = d & 3
	if 4 <= uint32(d) {
		goto b
	}
	u = l1
	v = l2
c:
	w = i
	e = u
	g = v
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	N = K + L
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(N)
	h = 1
	x = w - h
	if x != 0 {
		w = x
		e = e + h
		g = g + h
		goto d
	}
a:
	return
b:
	b = l1
	c = l2
	j = d & -4
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	A = y + z
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	k = 1
	l = b + k
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+k))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	D = B + C
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(D)
	n = 2
	o = b + n
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c+n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	G = E + F
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(G)
	p = 3
	q = b + p
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+p))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	J = H + I
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(J)
	f = 4
	r = c + f
	s = b + f
	t = j - f
	if t != 0 {
		b = s
		c = r
		j = t
		goto e
	}
	if i == 0 {
		goto a
	}
	u = s
	v = r
	goto c
}
func Fn22214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, g, s, h, i, j, t, k, u, v, d, w, x, e, l int32
	var n, c, o, f, p, y, z, q int32
	r = m.G0
	b = r - 16
	m.G0 = b
	if l0 != 0 {
		goto c
	}
d:
	d = 0
	w = Fn22194(m, l0, d, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto e
	}
	q = d
f:
	m.G0 = b + 16
	return q
c:
	g = 8
	Fn22187(m, l0, b+g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = 8
	i = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	j = 768
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if t&32 != 0 {
		goto g
	}
	k = base.B2i32(i&2048 == 0)
h:
	if k == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	v = Fn13275(m, u, b+h, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = v
i:
	goto d
b:
	return 0
g:
	k = base.B2i32(i&j != j)
	goto h
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = 16
	n = -16711936
	c = 8
	o = int32(uint32((e^base.I32_rotr(e, l))&n)>>(uint(c)%32)) ^ base.I32_rotr(e, c)
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = int32(uint32((f^base.I32_rotr(f, l))&n)>>(uint(c)%32)) ^ base.I32_rotr(f, c)
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	if p|o < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = o
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z | 262144
a:
	q = 3
	goto f
j:
	Fn22176(m, l0, 8475801)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn22351(m *base.Module, l0 int32) {
	a := m.M
	var f, r, b, s, g, h, c, i, t, u, d, j, v, k, l, n int32
	var w, o, x, y, z, e, p int32
	var q int64
	f = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if f < g {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	h = g
	c = l0 + 248
	i = f
c:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	d = u << 2
	j = b + d
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if v == 0 {
		goto d
	}
	e = h
e:
	p = i + 1
	if p < e {
		h = e
		c = c + 4
		i = p
		goto c
	}
	goto b
d:
	k = d + (l0 + 88)
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		goto f
	}
	o = l
g:
	x = *(*int32)(unsafe.Add(a, uint32(d+(s+92))))
	Fn22335(m, l0, o, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	e = z
	goto e
f:
	n = Fn22409(m, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(k))) = n
		o = n
		goto g
	}
h:
	return
}
func Fn22394(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, d, e, o, p, f, q, r, s, g, t, u, c, h int32
	var i, v, w, j, x, y, z, k, A, B, C int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + e
	o = 255
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = p - e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 24
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h + i
	v = 217
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = w - i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	if j != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 24
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	m.T0[A].(func(*base.Module, int32))(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = m.G0
	m.G0 = C + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn23017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, c, d, i, j, b, k, l, n, o, p, q, r, s, t int32
	var u, v, w, f, x, y, z, g int32
	_, _ = o, q
	e = 0
	h = m.G0
	c = h + -64
	m.G0 = c
	d = Fn23123(m, l0+12, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < j {
		goto c
	}
	b = Fn25405(m, 80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
c:
	if d != 0 {
		f = e
		goto b
	}
	g = e
e:
	m.G0 = c - -64
	return g
a:
	return 0
b:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = f
	goto e
d:
	Fn23140(m, c, d, l0+48, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23890852
	o = Fn26640(m, b+16, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26647(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s <= 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = e
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t + 1
	f = b
	goto b
}
func Fn23040(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, c, n, o, p, q, r, E, s, d, h, F, t, e, u int32
	var i, G, H, I, v, w, x, y, z, J, A, f, j, K, B, g int32
	var C, L, N, k, O, P, Q, l, R, S, T int32
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23891848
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
	Fn24872(m, c)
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
	Fn26371(m, C)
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
func Fn23301(m *base.Module) {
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
	j = Fn25527(m, b+12, 8424764, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn23286(m, b+48, j, b+284)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn25523(m, j)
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
	J = Fn22805(m, b+48)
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
	y = Fn27704(m, d)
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
	P = Fn22818(m, b+48, b+284)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[149])) = P
	H = Fn22823(m, b+48, 1, b+284)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = H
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
	A = Fn25718(m, g)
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
	Fn22840(m, b+48, 1, -80, b+284)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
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
func Fn23387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, w, x, i, e, y, z, c, A, B, C, D, E, F, j int32
	var k, G, l, n, H, I, d, o, p, J, K, L, g, N, q, r int32
	var O, P, h, s, t, u, f int32
	v = m.G0
	b = v - 16
	m.G0 = b
	if l1 != 1 {
		goto f
	}
	i = 0
	e = Fn22823(m, l0, i, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < z {
		f = i
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[151]))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A+B-1 == e {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = e + 1
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G <= j {
		goto h
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, _consts[151]))
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N <= 0 {
		goto i
	}
j:
	t = 2147483647
k:
	u = 1
	f = L - t + (base.B2i32(K != u) | base.B2i32(J != u))
a:
	m.G0 = b + 16
	return f
f:
	w = Fn23268(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = w
		goto a
	}
d:
	return 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+152))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	f = E
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k < l {
		goto b
	}
	n = k - l
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H <= n {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(I+n<<2)))
	if d == 0 {
		goto b
	}
	o = 255
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d & o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(d)>>8) & o
	if d == -2147483391 {
		goto l
	}
	p = d >> 16
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto e
l:
	p = -1
	goto m
i:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e < q {
		goto c
	}
	r = e - q
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if O <= r {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(P+r<<2)))
	if h == 0 {
		goto c
	}
	if h == -2147483391 {
		goto n
	}
	s = h >> 16
o:
	t = s
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto j
n:
	s = -1
	goto o
}
func Fn23454(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, b, i, y, z, j, k, c, A, B, l, n, d, C, e int32
	var D, E, F, f, G, H, I, J, K, L, o, p, q, r, N, O int32
	var s, t, u, v, P, g, Q, R, S, h, T, U, V, W int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto i
	}
	b = l0 + 76
	i = 9355702
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch y {
	case 0:
		c = i
		goto b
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
i:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	W = m.G0
	m.G0 = W + 32
	return
n:
	if base.B2i32(C == 0) == 0 {
		goto o
	}
p:
	goto m
c:
	C = Fn27948(m, c, d)
	a = m.M
	goto n
q:
	d = l0 + 95
	goto c
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch A {
	case 0:
		d = i
		goto c
	case 1:
		goto q
	case 2:
		goto r
	default:
		goto l
	}
j:
	c = l1 + 19
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if j != 0 {
		goto s
	}
	k = 9355702
t:
	c = k
	goto b
s:
	k = j
	goto t
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if l != 0 {
		goto u
	}
	n = 9355702
v:
	d = n
	goto c
u:
	n = l
	goto v
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if e != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if f != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
	Fn25530(m, b, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch K {
	case 0:
		q = 9355702
		goto d
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.T0[E].(func(*base.Module, int32))(m, e)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto x
	}
a:
	return
y:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32))(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto z
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch N {
	case 0:
		u = 9355702
		goto f
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = q
	goto e
A:
	q = l0 + 95
	goto d
B:
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if o != 0 {
		goto E
	}
	p = 9355702
F:
	r = p
	goto e
E:
	p = o
	goto F
g:
	Fn23204(m, l0, r, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if g != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if h != 0 {
		goto I
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = 0
	goto p
f:
	v = u
	goto g
C:
	u = l0 + 95
	goto f
D:
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if s != 0 {
		goto J
	}
	t = 9355702
K:
	v = t
	goto g
J:
	t = s
	goto K
G:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.T0[R].(func(*base.Module, int32))(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto H
I:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	m.T0[U].(func(*base.Module, int32))(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn23665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn23666(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_, _, _, _, _, _, _, _ = b, d, f, h, j, l, o, q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23909832
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23909808
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = 23910712
	b = Fn26647(m, l0+684)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = 23910712
	d = Fn26647(m, l0+588)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = 23910712
	f = Fn26647(m, l0+492)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = 23910712
	h = Fn26647(m, l0+396)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 23910712
	j = Fn26647(m, l0+300)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 23910712
	l = Fn26647(m, l0+204)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 23910712
	o = Fn26647(m, l0+108)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 23910712
	q = Fn26647(m, l0+12)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return l0
	}
a:
	return 0
}
func Fn24172(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn24191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	C = Fn26563(m, i, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn26570(m, C, d)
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
	Fn24192(m, l0, H, J-1, l3)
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
	Fn24192(m, l0, l1, l2, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
k:
	L = Fn26530(m, l0+20, l1, l2)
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
	x = Fn26551(m, d, l1)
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
func Fn24262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, c, d, k, e, l, n, o, p, q, f, r, s, g, t int32
	var h, b, u int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23927688
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	if c < d {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto a
	}
	f = Fn25405(m, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = Fn24262(m, f, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h <= 0 {
		goto a
	}
	b = h
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
a:
	u = m.G0
	m.G0 = u + 32
	return l0
d:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = 7
	goto c
e:
	e = Fn25405(m, 36)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = Fn24259(m, e, n)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
		goto f
	}
b:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = 7
	goto c
}
func Fn24500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn25405(m, d)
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
	Fn25407(m, r)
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
func Fn24581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, b, i, j, k, g, l, n, o, p, q, r, f, s, h int32
	var t, u, v, w, d int32
	_ = p
	e = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn26516(m, l1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23936720
	l = Fn25528(m, c+-36, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn22808(m, i, c+-48, 0, c+-52, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23936720
	p = Fn25523(m, l)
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
	f = Fn25405(m, 564)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto c
	}
	Fn25951(m, h)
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
	Fn24589(m, f, h+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn25951(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn24641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ah = Fn26873(m, v+l1<<1, I-l1, x, K, L, c+8, c+4, c+12)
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
	as = Fn26873(m, C+l1<<1, S-l1, E, U, V, e+8, e+4, e+12)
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
	aB = *(*int32)(unsafe.Add(a, _consts[152]))
	if aA == aB {
		goto L
	}
	ab = h
M:
	Fn22825(m, l5, 2, ab)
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
func Fn24691(m *base.Module) int32 {
	a := m.M
	var j, b, k, l, n, o, g, c, p, e, q, r, s, t, u, v int32
	var w, x, y, h, d, i, f, z, A, B, C, D, E, F, G, H int32
	var I, J int32
	_, _, _, _ = u, w, D, F
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[153]))
	if k == 2 {
		goto b
	}
	l = Fn26496(m, 25704800)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	Fn24923(m, 20, 16924)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23938620
	g = 0
	c = b + 16
	p = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	e = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if e == g {
		goto e
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e+6))))
	if r != 0 {
		goto f
	}
	t = 104
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
c:
	u = Fn24556(m, 25704636, g, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26647(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23938544
	h = 0
	d = b + 16
	i = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	f = *(*int32)(unsafe.Add(a, uint32(b+i)))
	if f == h {
		goto g
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(f+22))))
	if A != 0 {
		goto h
	}
	C = 360
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 12
d:
	D = Fn24556(m, 25704500, h, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn26647(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = 1
	*(*uint8)(unsafe.Add(a, _consts[154])) = uint8(I)
	Fn26497(m, 25704800)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return 25704500
a:
	return 0
e:
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(q)
	goto c
f:
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto c
g:
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(z)
	goto d
h:
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(B)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto d
}
func Fn24693(m *base.Module) int32 {
	a := m.M
	var j, b, k, l, n, o, g, c, p, e, q, r, s, t, u, v int32
	var w, x, y, h, d, i, f, z, A, B, C, D, E, F, G, H int32
	var I, J int32
	_, _, _, _ = u, w, D, F
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[153]))
	if k == 2 {
		goto b
	}
	l = Fn26496(m, 25704800)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	Fn24923(m, 20, 16924)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23938620
	g = 0
	c = b + 16
	p = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	e = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if e == g {
		goto e
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e+6))))
	if r != 0 {
		goto f
	}
	t = 104
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
c:
	u = Fn24556(m, 25704636, g, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26647(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23938544
	h = 0
	d = b + 16
	i = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	f = *(*int32)(unsafe.Add(a, uint32(b+i)))
	if f == h {
		goto g
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(f+22))))
	if A != 0 {
		goto h
	}
	C = 360
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 12
d:
	D = Fn24556(m, 25704500, h, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn26647(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = 1
	*(*uint8)(unsafe.Add(a, _consts[154])) = uint8(I)
	Fn26497(m, 25704800)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return 25704636
a:
	return 0
e:
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(q)
	goto c
f:
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto c
g:
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(z)
	goto d
h:
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(B)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto d
}
func Fn24703(m *base.Module, l0 int32) int32 {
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
	r = Fn25546(m, l0, 8816709, g, h, b+76)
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
	D = Fn24702(m)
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
	d = Fn26638(m, b+12, b+80, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	l = Fn24698(m, d, b+188)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto b
	}
	n = Fn24699(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto b
	}
	o = Fn24691(m)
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
	B = Fn26647(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = e
	goto h
}
func Fn24901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn25407(m, c)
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
	Fn25994(m, e, l2, 8, 17045, 0, 1, l3)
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
	d = Fn25405(m, h)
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
	Fn25407(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto i
}
func Fn25166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, n, o, f, b, g, p, h, q, r, i, s, t, u, j, v int32
	var k, l, c, w, x, d, y int32
	e = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < e {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = e
	g = f
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(p) <= uint32(b) {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	i = m.T0[r].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	j = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l1, l2, l3, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if j == 2 {
		goto g
	}
	if l4 == 0 {
		c = b
		goto a
	}
	if j != 1 {
		c = b
		goto a
	}
	d = 1
b:
	y = m.G0
	m.G0 = y + 32
	return d
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l4 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w != l3 {
		goto d
	}
	d = 1
	goto b
c:
	return 0
g:
	k = b + 1
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(g == l) == 0 {
		b = k
		g = l
		goto f
	}
	c = k
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if !(uint32(x) <= uint32(c)) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		d = 0
		goto b
	}
	d = 2
	goto b
}
func Fn25167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, n, o, f, b, g, p, h, q, r, i, s, t, u, j, v int32
	var k, l, c, w, x, d, y int32
	e = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < e {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = e
	g = f
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(p) <= uint32(b) {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	i = m.T0[r].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	j = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l1, l2, l3, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if j == 2 {
		goto g
	}
	if l4 == 0 {
		c = b
		goto a
	}
	if j != 1 {
		c = b
		goto a
	}
	d = 1
b:
	y = m.G0
	m.G0 = y + 32
	return d
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l4 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w != l3 {
		goto d
	}
	d = 1
	goto b
c:
	return 0
g:
	k = b + 1
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(g == l) == 0 {
		b = k
		g = l
		goto f
	}
	c = k
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(x) <= uint32(c)) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		d = 0
		goto b
	}
	d = 2
	goto b
}
func Fn25195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn27004(m, d, l1, l2)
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
func Fn25332(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, n, k, o, C, c, e, D, p, q, r, s, f, g, t int32
	var h, E, u, i, F, v, l, w, G, H, j, x, y, z, A, d int32
	var I, J, K, L, N, O, P, Q int32
	_, _ = J, L
	B = m.G0
	b = B - 160
	m.G0 = b
	n = b + 16
	k = 0
c:
	o = k + 2
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0+k))))
	if C != 0 {
		k = o
		goto c
	}
	c = (o - 2) >> 1
	if c <= 0 {
		goto b
	}
	if c&1 != 0 {
		goto d
	}
	q = l0
	r = n
	s = c
e:
	if c == 1 {
		goto b
	}
	f = q
	g = r
	t = s + 2
f:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(h) <= 127 {
		goto g
	}
h:
	u = 0
i:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(u)
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
	if uint32(i) <= 127 {
		goto j
	}
k:
	v = 0
l:
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(v)
	l = 2
	w = t - l
	if l < w {
		f = f + 4
		g = g + l
		t = w
		goto f
	}
b:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c+(b+16)))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if H != 0 {
		goto m
	}
n:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	d = Fn26805(m, A, 23947936, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn26792(m, d, 23947948, d, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn26792(m, d, 23947956, d, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn26794(m, d, b+16, 0, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn26767(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.G0 = b + 160
	return O
d:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(e) <= 127 {
		goto o
	}
p:
	p = 0
q:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(p)
	q = l0 + 2
	r = b + 17
	s = c - 1
	goto e
o:
	D = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[155])))
	if int32(uint32(D)>>(uint(e)%32))&1 != 0 {
		p = e
		goto q
	}
	goto p
g:
	E = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[155])))
	if int32(uint32(E)>>(uint(h)%32))&1 != 0 {
		u = h
		goto i
	}
	goto h
j:
	F = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[155])))
	if int32(uint32(F)>>(uint(i)%32))&1 != 0 {
		v = i
		goto l
	}
	goto k
m:
	j = b + 16 | 1
r:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if x == 47 {
		goto s
	}
	z = x
t:
	if z != 0 {
		j = j + 1
		goto r
	}
	goto n
s:
	y = 58
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(y)
	z = y
	goto t
a:
	return 0
}
func Fn25386(m *base.Module, l0 int32) {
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
	Fn25407(m, l)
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
	Fn24872(m, i)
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
	q = Fn26647(m, d)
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
	Fn25407(m, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto e
f:
	Fn25407(m, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto g
}
func Fn25652(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, L, v, i, N, j, d, w, O, P, x, Q, r, R, s, g int32
	var S, y, z, b, A, T, e, U, V, W, X, Y, Z, aa, k, B int32
	var C, D, l, E, t, n, ab, u, h, ac, F, G, c, H, ad, f int32
	var ae, af, ag, ah, ai, aj, ak, o, I, J, K, p, al int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	i = Fn26651(m, q, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 7
		return 0
	}
	if v < 0 {
		j = L
	} else {
		j = v >> 5
	}
	d = i + j<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)+12))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	if P&2 != 0 {
		x = 29
	} else {
		x = O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x - j
	if j == 0 {
		Q = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(Q)
		return 1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) <= uint32(R) {
		l = r
	} else {
		s = d - 2
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
		g = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
		if g&64512 != 56320 {
			b = g
		} else {
			S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if uint32(s) <= uint32(S) {
				b = g
			} else {
				y = d - 4
				z = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
				if z&64512 != 55296 {
					b = g
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
					b = g + z<<10 - 56613888
				}
			}
		}
		if b&-1024 == 55296 {
			l = r
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)))
			T = int32(*(*uint16)(unsafe.Add(a, uint32(A)+6)))
			if uint32(b) < uint32(T) {
				l = r
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(A)+32))
				U = *(*int32)(unsafe.Add(a, uint32(e)+4))
				if uint32(b) <= 65535 {
					V = *(*int32)(unsafe.Add(a, uint32(e)))
					W = int32(*(*uint16)(unsafe.Add(a, uint32(V+int32(uint32(b)>>5)&134217726))))
					k = W + b&63
				} else {
					if uint32(b) <= 1114111 {
						X = *(*int32)(unsafe.Add(a, uint32(e)+16))
						if X <= b {
							Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
							k = Y - 2
						} else {
							Z = Fn26316(m, e, b)
							a = m.M
							k = Z
						}
					} else {
						aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
						k = aa - 1
					}
				}
				B = 1
				C = int32(*(*uint16)(unsafe.Add(a, uint32(U+k<<(uint(B)%32)))))
				if 64511 < uint32(C) {
					D = int32(uint32(C) >> (uint(B) % 32))
				} else {
					D = 0
				}
				l = D
			}
		}
	}
	E = l & 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(E)
	if 2 <= uint32(E) {
		for {
			t = 0
			n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
			ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if uint32(n) <= uint32(ab) {
				p = t
			} else {
				u = n - 2
				*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
				h = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
				if h&64512 != 56320 {
					c = h
				} else {
					ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					if uint32(u) <= uint32(ac) {
						c = h
					} else {
						F = n - 4
						G = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
						if G&64512 != 55296 {
							c = h
						} else {
							*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F
							c = h + G<<10 - 56613888
						}
					}
				}
				if c&-1024 == 55296 {
					p = t
				} else {
					H = *(*int32)(unsafe.Add(a, uint32(l0)))
					ad = int32(*(*uint16)(unsafe.Add(a, uint32(H)+6)))
					if uint32(c) < uint32(ad) {
						p = t
					} else {
						f = *(*int32)(unsafe.Add(a, uint32(H)+32))
						ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
						if uint32(c) <= 65535 {
							af = *(*int32)(unsafe.Add(a, uint32(f)))
							ag = int32(*(*uint16)(unsafe.Add(a, uint32(af+int32(uint32(c)>>5)&134217726))))
							o = ag + c&63
						} else {
							if uint32(c) <= 1114111 {
								ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
								if ah <= c {
									ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
									o = ai - 2
								} else {
									aj = Fn26316(m, f, c)
									a = m.M
									o = aj
								}
							} else {
								ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
								o = ak - 1
							}
						}
						I = 1
						J = int32(*(*uint16)(unsafe.Add(a, uint32(ae+o<<(uint(I)%32)))))
						if 64511 < uint32(J) {
							K = int32(uint32(J) >> (uint(I) % 32))
						} else {
							K = 0
						}
						p = K
					}
				}
			}
			if 1 < uint32(p&255) {
				continue
			}
			break
			break
		}
	} else {
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = al
	return 1
}
func Fn25726(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, d, D, V, E, W, h, i, F, n, X, o, G, p, q, Y int32
	var H, Z, I, e, r, c, j, J, s, aa, t, K, u, v, ab, L int32
	var ac, N, f, w, k, l, O, x, ad, y, P, z, A, ae, Q, af int32
	var R, g, B, b, S, ag, T, ah, U int32
	if uint32(l0-1) < 4 {
		goto d
	}
	C = 0
	d = Fn27818(m, l0, C)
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
	W = Fn27948(m, 9012803, d)
	a = m.M
	if W != 0 {
		b = d
		goto e
	}
f:
	h = 9081751
	i = 0
	Fn27733(m)
	a = m.M
	F = Fn27947(m, h, 61)
	a = m.M
	if h == F {
		goto i
	}
	n = F - h
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[156]))))
	if X != 0 {
		e = i
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[71]))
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
	Y = Fn27958(m, h, p, n)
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
	c = 9107926
o:
	j = 0
	Fn27733(m)
	a = m.M
	J = Fn27947(m, c, 61)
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
	t = *(*int32)(unsafe.Add(a, _consts[71]))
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
	ab = Fn27958(m, c, u, s)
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
	k = 9097726
	l = 0
	Fn27733(m)
	a = m.M
	O = Fn27947(m, k, 61)
	a = m.M
	if k == O {
		goto u
	}
	x = O - k
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[157]))))
	if ad != 0 {
		g = l
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[71]))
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
	ae = Fn27958(m, k, z, x)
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
	ah = Fn27948(m, 9012803, b)
	a = m.M
	if ah != 0 {
		U = b
		goto B
	}
d:
	U = 9012797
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
	c = 9050135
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
func Fn25955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn25956(m, f, e, b+12, l2, 0, 1, l3)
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
func Fn25957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, k, b, l, h, c, i, n, d, j, o, e, p, q, f, r int32
	g = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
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
	if uint32(p) < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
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
	Fn25956(m, f, e, b+8, l3, 0, 1, l4)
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
func Fn26237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, k, l, n, f, g, o, p, q, r, d, h int32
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
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 4
	f = l<<16 | n<<24
	if uint32(f) <= 1114111 {
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(o)+37)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = 4
	*(*uint8)(unsafe.Add(a, uint32(q)+36)) = uint8(r)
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
	g = f | k
	if g&2095104 != 55296 {
		h = g
		goto e
	}
	goto b
	goto b
}
func Fn26601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 24307284
	c = b + 28
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18081
	q = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn26610(m, l0, c, l4, b+48, l3, b+8, d, l5)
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
	Fn26604(m, l0, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = Fn26647(m, b+48)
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
func Fn26660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn26664(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, u, c, v, w, x, j, b, y, z, A, B, C, e, D, k int32
	var E, l, n, h, o, p, F, i, q, r, G, s, H, t, I, f int32
	var J, g int32
	d = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	v = Fn26591(m, c+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	if uint32(l2-72) < 4294967281 {
		g = d
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if 0 < x {
			g = d
		} else {
			j = int32(*(*int8)(unsafe.Add(a, uint32(l2)+uint32(_consts[158]))))
			if j < 0 {
				g = d
			} else {
				b = *(*int32)(unsafe.Add(a, uint32(v)+4))
				y = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if uint32(l1) <= 65535 {
					z = *(*int32)(unsafe.Add(a, uint32(b)))
					A = int32(*(*uint16)(unsafe.Add(a, uint32(z+int32(uint32(l1)>>5)&134217726))))
					f = A + l1&63
				} else {
					if uint32(l1) <= 1114111 {
						B = *(*int32)(unsafe.Add(a, uint32(b)+16))
						if B <= l1 {
							C = *(*int32)(unsafe.Add(a, uint32(b)+12))
							f = C - 2
						} else {
							e = *(*int32)(unsafe.Add(a, uint32(b)))
							D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
							if D != 0 {
								k = 128
							} else {
								k = 2040
							}
							E = int32(*(*uint16)(unsafe.Add(a, uint32(e+l1>>14<<1+k))))
							l = int32(*(*int16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>8)&62+E<<1))))
							n = l & 65535
							h = int32(uint32(l1) >> 4)
							o = h & 31
							if 0 <= l {
								p = 1
								F = int32(*(*uint16)(unsafe.Add(a, uint32(e+o<<(uint(p)%32)+n<<(uint(p)%32)))))
								t = F
							} else {
								i = 1
								q = 2
								r = e + n&32767<<(uint(i)%32) + h&24<<(uint(i)%32) + int32(uint32(o)>>(uint(q)%32))&6
								G = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
								s = h & 7 << (uint(i) % 32)
								H = int32(*(*uint16)(unsafe.Add(a, uint32(r+s)+2)))
								t = G<<(uint(s+q)%32)&196608 | H
							}
							f = t + l1&15
						}
					} else {
						I = *(*int32)(unsafe.Add(a, uint32(b)+12))
						f = I - 1
					}
				}
				J = int32(*(*uint8)(unsafe.Add(a, uint32(f+y))))
				g = int32(uint32(J) >> (uint(j) % 32))
			}
		}
	}
	m.G0 = c + 16
	return g & 1
}
func Fn26738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn26752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, g, h, i, b, c, e int32
	if uint32(l1) <= 55295 {
		f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[159]))))
		b = l1&31 + f<<2
	} else {
		if uint32(l1) <= 65535 {
			if uint32(l1) < 56320 {
				d = 640
			} else {
				d = 0
			}
			g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+d)+uint32(_consts[159]))))
			b = l1&31 + g<<2
		} else {
			if 1114111 < uint32(l1) {
				b = 4756
			} else {
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[160]))))
				i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+h<<1)+uint32(_consts[159]))))
				b = l1&31 + i<<2
			}
		}
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[159]))))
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
func Fn26852(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, i, n, d, o, p, q, r, s, t, e, b, u, v, j int32
	var f, w, x, y, g, h, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c <= l {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i < n {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if u <= b {
		k = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(v)+44))
	f = 0
	if b < f {
		g = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if w <= b {
		g = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x+b<<2)))
	g = y
a:
	h = g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	k = 1
e:
	return k
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c + 1
	h = 0
	goto b
d:
	d = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p+d<<3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s+d<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t - 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e + 1
	h = 0
	goto b
}
func Fn26915(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, l, n, o, p, q, r, d, h, e, i, b, s, t, u, v int32
	var w, x, y, f, j, k, c int32
	var z, A int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l <= g {
		goto c
	}
	d = g
d:
	h = 1
	e = d + h
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(i+d<<(uint(h)%32)))))
	if b&64512 != 55296 {
		c = b
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if s <= e {
		goto e
	}
	f = e
	j = i
f:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+f<<1))))
	if k&64512 != 56320 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f + 1
	c = b<<10 + k - 56613888
a:
	return c
c:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	p = m.T0[o].(func(*base.Module, int32, int64, int32) int32)(m, l0, z, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = r
	goto d
b:
	return 0
g:
	return -1
e:
	A = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	v = m.T0[u].(func(*base.Module, int32, int64, int32) int32)(m, l0, A, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		c = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = y
	j = x
	goto f
}
func Fn26916(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, l, n, o, p, q, d, h, e, i, b, r, s, t, u, v int32
	var w, f, j, k, c int32
	var x, y int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g <= 0 {
		goto c
	}
	d = g
d:
	h = 1
	e = d - h
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(i+e<<(uint(h)%32)))))
	if b&64512 != 56320 {
		c = b
		goto a
	}
	if d <= 1 {
		goto e
	}
	f = e
	j = i
f:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+f<<1-2))))
	if k&64512 != 55296 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f - 1
	c = b + k<<10 - 56613888
a:
	return c
c:
	x = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	o = m.T0[n].(func(*base.Module, int32, int64, int32) int32)(m, l0, x, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = q
	goto d
b:
	return 0
g:
	return -1
e:
	y = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	t = m.T0[s].(func(*base.Module, int32, int64, int32) int32)(m, l0, y, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		c = b
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = w
	j = v
	goto f
}
func Fn26964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[161]))))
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
func Fn26965(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, d, e, n, g, c, o, f, p, h, i, j, k int32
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
	d = b + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < e {
		goto d
	}
	if 1073741824 <= e {
		goto e
	}
	g = e << 1
	if d < g {
		goto f
	}
	c = d
g:
	if 536870912 <= uint32(c) {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = Fn25406(m, o, c<<2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto i
	}
	if f == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = h
	j = f
	k = h + 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j+i<<2))) = l1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = b
	j = n
	k = d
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
func Fn27005(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = Fn25406(m, q, c<<2)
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
func Fn27024(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, f, b, h, c, i, d, l, j, n, o, e, k, p int32
	if l1 < 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 <= g {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f < l1 {
		goto c
	}
	e = g
d:
	if l1 <= e {
		goto b
	}
	k = (l1 - e) << 2
	if k == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, p+e<<2, int32(0), k)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
a:
	return
c:
	if 1073741823 < f {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(0 < b)&base.B2i32(b < l1) != 0 {
		goto a
	}
	h = f << 1
	if l1 < h {
		goto e
	}
	c = l1
f:
	if c < b {
		goto g
	}
	i = b
h:
	if 0 < b {
		goto i
	}
	d = c
j:
	if 536870911 < d {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = Fn25406(m, l, d<<2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto k
	}
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = o
	goto d
e:
	c = h
	goto f
g:
	i = c
	goto h
i:
	d = i
	goto j
k:
	return
}
func Fn27100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, i, e, j, k, l, n, o, p, q, r, f, d, s, t, g int32
	var h, u, b int32
	c = 0
	i = m.G0
	e = i - 16
	m.G0 = e
	j = Fn27098(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		b = c
		goto b
	}
	l = Fn27085(m, l0, 1)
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
	q = Fn27089(m, l0, l1, 9355702, l2, l3, l4, l5, l6)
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
	d = Fn27096(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	Fn27076(m, f)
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
	Fn27161(m, l0, 8598704, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = c
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65535
	Fn27161(m, l0, 8957960, e)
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
func Fn27196(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, l, b, i, n, o, j, p, g, q, h, e, k, r, c int32
	d = 0
	f = Fn12051(m)
	a = m.M
	l = m.G0
	b = l - 1088
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = d
	i = Fn12054(m, f, b+1060, b+32, 1024, b+1056)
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
	q = Fn27955(m, g)
	a = m.M
	h = q + 1
	e = Fn27977(m, h)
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
	Fn27166(m, l0, 8397341, k)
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
	*(*int32)(unsafe.Add(a, _consts[9])) = i
	if l0 == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn27166(m, l0, 8701489, b+16)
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
	Fn27166(m, l0, 8440268, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = d
	goto a
}
func Fn27254(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, b, d, z, A, B, e, c int32
	if l0 == 0 {
		c = -1
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch f {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
j:
	d = Fn14949(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	e = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	c = -1
c:
	return c
b:
	if 0 < b {
		c = 0
		goto c
	}
	goto j
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = Fn15711(m, w, l1, l2, 23438860)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = x
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = Fn15711(m, t, l1, l2, 23438748)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = u
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn15711(m, q, l1, l2, 23438412)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = r
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = Fn15711(m, n, l1, l2, 23438300)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = o
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn15711(m, j, l1, l2, 23438188)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = k
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn15711(m, g, l1, l2, 23469684)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto b
	}
a:
	return 0
k:
	A = Fn14954(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
	goto l
}
func Fn27300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn15713(m, i, l1, c+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if 0 < j {
		d = 0
		goto d
	}
	e = Fn14949(m)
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
	n = Fn14954(m, e)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	f = n
	goto l
}
func Fn27376(m *base.Module, l0 int32, l1 int32, l2 int64) {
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
	Fn27369(m, b, d+15, n, V)
	a = m.M
	ax = 128
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(b+228)))
	W = ay - V
h:
	Fn27369(m, b, d+15, W, 1)
	a = m.M
	Fn27368(m, b)
	a = m.M
i:
	X = 0
	az = *(*int32)(unsafe.Add(a, uint32(b+232)))
	Fn27370(m, b, l0, X, az)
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
	Fn27368(m, b)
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
	Fn27368(m, b)
	a = m.M
	goto i
e:
	Fn27368(m, b)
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
func Fn27485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, b, h, e, d, o, p, q, r, s, t, u, v, w, x int32
	var y, z, f, i, g, j, A, B, C, k, l, D int32
	c = 0
	n = m.G0
	b = n - 16
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(c)
	if l1 == c {
		goto a
	}
	h = l1 & 3
	if 4 <= uint32(l1) {
		goto b
	}
	i = c
c:
	g = l0 + i
	j = h
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	C = A | B
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(C)
	k = 1
	l = j - k
	if l != 0 {
		g = g + k
		j = l
		goto d
	}
a:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	return int32(uint32(D-1) >> 31)
b:
	e = c
e:
	d = l0 + e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	q = o | p
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	t = r | s
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	w = u | v
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	z = x | y
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(z)
	f = e + 4
	if l1&-4 != f {
		e = f
		goto e
	}
	if h == 0 {
		goto a
	}
	i = f
	goto c
}
func Fn27494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, j, d, k, e, l, f, n, g, b, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c = Fn27941(m, 8389322, i, 65)
	a = m.M
	if c == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	d = Fn27941(m, 8389322, j, 65)
	a = m.M
	if d == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	e = Fn27941(m, 8389322, k, 65)
	a = m.M
	if e == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	f = Fn27941(m, 8389322, l, 65)
	a = m.M
	if f == 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	g = Fn27941(m, 8389322, n, 65)
	a = m.M
	if g != 0 {
		b = 8389322
		*(*int32)(unsafe.Add(a, uint32(l0))) = (g-b)<<24 | (c - b | (d-b)<<6 | (e-b)<<12 | (f-b)<<18)
		return l1 + 5
	}
a:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	return h
}
func Fn27515(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	a := m.M
	var e, s, t, k, b, c, l, n, d, f, g, u, h, i int64
	var v, o, w, p, q, r, j int32
	e = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if v != 1 {
		i = e
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	k = s - t
	if uint64(k) < uint64(l2) {
		goto d
	}
	b = l2
e:
	if b == 0 {
		i = e
		goto a
	}
	c = e
f:
	l = 4294967295
	n = b - c
	if uint64(l) <= uint64(n) {
		goto g
	}
	d = n
h:
	o = base.I32_wrap_i64(d)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w != 1 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	g = f + d
	if uint64(g) < uint64(f) {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(g) <= uint64(u) {
		goto i
	}
b:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	j = p
c:
	if o != 0 {
		goto j
	}
k:
	h = d + c
	if uint64(h) < uint64(b) {
		c = h
		goto f
	}
	i = h
a:
	return i
d:
	b = k
	goto e
g:
	d = l
	goto h
i:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == q {
		j = q
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	j = r + base.I32_wrap_i64(f)
	goto c
j:
	base.MemoryCopy(m, l1+base.I32_wrap_i64(c), j, o)
	goto k
}
func Fn27534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn27671(m, l1, f+12, 64, e)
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
	h = Fn27977(m, base.I32_wrap_i64(o))
	a = m.M
	if h == 0 {
		i = v
		goto b
	}
	d = Fn27977(m, 24)
	a = m.M
	if d != 0 {
		goto k
	}
	Fn27978(m, h)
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
	y = Fn13275(m, j, j, j)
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
	c = Fn27977(m, 16)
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
	Q = Fn13275(m, y, O, P)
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
	C = Fn27592(m, X, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	if C != 0 {
		goto x
	}
	Fn27978(m, c)
	a = m.M
	n = 0
	goto i
z:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Y == 1 {
		goto J
	}
K:
	Fn27978(m, b)
	a = m.M
	goto A
J:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, Z)
	a = m.M
	goto K
}
func Fn27595(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, f, g, e int32
	var h, c int64
	b = Fn27977(m, 112)
	a = m.M
	if b == 0 {
		if l0 != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
			*(*int32)(unsafe.Add(a, uint32(l0))) = 14
		} else {
		}
		return 0
	}
	d = Fn27977(m, 24)
	a = m.M
	if d == 0 {
		if l0 != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
			*(*int32)(unsafe.Add(a, uint32(l0))) = 14
		} else {
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(d))) = f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d == 0 {
		Fn27978(m, b)
		a = m.M
		return 0
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	g = b + 8
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+33)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	return b
}
func Fn27600(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var e, f, n, o, p, g, q, r, s, t, c int32
	var u, h, d, i, j, v, k, b, l float64
	e = 0
	if l0 == e {
		c = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	h = float64(0)
	if base.F64_gt(l1, h) != 0 {
		goto e
	}
	d = h
f:
	i = float64(1)
	if base.F64_lt(d, i) != 0 {
		goto g
	}
	j = i
h:
	v = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	k = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	b = base.F64_add(base.F64_mul(j, base.F64_sub(v, k)), k)
	l = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	if base.F64_lt(u, base.F64_sub(b, l)) == 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[f].(func(*base.Module, int32, float64, int32))(m, n, b, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = b
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		goto k
	}
d:
	c = 0
b:
	return c
e:
	d = l1
	goto f
g:
	j = d
	goto h
i:
	if base.F64_lt(l, float64(1)) == 0 {
		goto a
	}
	if base.F64_ne(b, float64(1)) != 0 {
		goto a
	}
	goto j
c:
	return 0
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = m.T0[g].(func(*base.Module, int32, int32) int32)(m, q, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s != 0 {
		c = -1
		goto b
	}
	goto d
	goto d
}
func Fn27651(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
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
	e = Fn27609(m, l0, l1+base.I32_wrap_i64(b), l2-b, 1)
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
func Fn27745(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, d, g, h, i, e, f, j, o, p, k, l, b int32
	n = m.G0
	c = n - 16
	m.G0 = c
	d = Fn27732(m, l0, c+12, 25709156, 25709160, 1)
	a = m.M
	g = -1
	if d == g {
		goto c
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[125]))
	e = Fn27728(m, d, i)
	a = m.M
	if e == h {
		b = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	switch f - 44 {
	case 0, 19:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		b = e
		goto a
	default:
	}
	if f == 31 {
		goto b
	}
	if f != 2 {
		b = e
		goto a
	}
b:
	j = Fn27729(m, d, i)
	a = m.M
	o = 25709124
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	if p != 54 {
		b = j
		goto a
	}
	k = j
	l = o
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = 44
	b = k
a:
	m.G0 = c + 16
	return b
c:
	k = g
	l = 25709124
	goto d
}
func Fn27758(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 28
	return -1
n:
	ao = *(*int32)(unsafe.Add(a, _consts[71]))
	if ao == -1 {
		goto o
	}
p:
	q = *(*int32)(unsafe.Add(a, _consts[71]))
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
	t = *(*int32)(unsafe.Add(a, _consts[162]))
	if t != 0 {
		goto w
	}
	G = ag
x:
	if G == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, _consts[163]))
	ak = t << 2
	H = Fn27980(m, as, ak+4)
	a = m.M
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[163])) = H
	*(*int32)(unsafe.Add(a, _consts[162])) = t + 1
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
	Fn27734(m)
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
	ar = *(*int32)(unsafe.Add(a, _consts[163]))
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
	Fn27978(m, d)
	a = m.M
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	goto F
}
func Fn27913(m *base.Module, l0 int32) {
	a := m.M
	var l, n, o, p, q, D, E, r, F, G, H, I, i, J, j, s int32
	var t, f, u, v, c, w, k, x, b, K, d, y, L, N, O, P int32
	var z, Q, R, S, g, A, h, B, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, e, C int32
	_, _, _, _, _, _, _ = R, X, Z, ab, ae, ag, ai
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	if n == 0 {
		goto e
	}
	p = n
f:
	if uint32(l) <= 76 {
		goto g
	}
	q = 0
h:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[11]))))
	E = *(*int32)(unsafe.Add(a, uint32(p)+20))
	r = Fn27816(m, D+24457136, E)
	a = m.M
	F = *(*int32)(unsafe.Add(a, _consts[164]))
	if F < 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, _consts[164]))
	H = 25709512
	I = *(*int32)(unsafe.Add(a, _consts[138]))
	if I != H {
		goto j
	}
k:
	i = *(*int32)(unsafe.Add(a, _consts[139]))
	if G&-1073741825 == i {
		h = 0
		goto c
	}
	J = 25525260
	j = *(*int32)(unsafe.Add(a, _consts[164]))
	if j != 0 {
		goto l
	}
	s = i
m:
	*(*int32)(unsafe.Add(a, _consts[164])) = s
	t = 1
	if j == 0 {
		h = t
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[164]))
	u = i | 1073741824
	if f != 0 {
		goto n
	}
	v = u
o:
	*(*int32)(unsafe.Add(a, _consts[164])) = v
	if f == 0 {
		h = t
		goto c
	}
	c = f
p:
	if c&1073741824 == 0 {
		goto q
	}
	b = c
r:
	K = m.G0
	d = K - 16
	m.G0 = d
	y = -100
s:
	L = *(*int32)(unsafe.Add(a, _consts[164]))
	if L != b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	N = *(*int32)(unsafe.Add(a, _consts[164]))
	if N != b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	O = *(*int32)(unsafe.Add(a, _consts[164]))
	if O != b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	P = *(*int32)(unsafe.Add(a, _consts[164]))
	if P != b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	z = y + 4
	if z != 0 {
		y = z
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, _consts[164]))
	if Q != b {
		goto a
	}
t:
	R = Fn27966(m, J, b, 0)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[164]))
	if S == b {
		goto t
	}
a:
	m.G0 = d + 16
u:
	g = *(*int32)(unsafe.Add(a, _consts[164]))
	if g != 0 {
		goto v
	}
	A = u
w:
	*(*int32)(unsafe.Add(a, _consts[164])) = A
	if g != 0 {
		c = g
		goto p
	}
	h = 1
c:
	B = base.B2i32(h == 0)
x:
	T = *(*int32)(unsafe.Add(a, _consts[165]))
	U = *(*int32)(unsafe.Add(a, _consts[166]))
	if l0 == 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if V == 0 {
		goto d
	}
	W = Fn27955(m, l0)
	a = m.M
	X = Fn27911(m, l0, W, 1, 25525192)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = Fn27903(m, 58, 25525192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = Fn27903(m, 32, 25525192)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
d:
	ad = Fn27955(m, r)
	a = m.M
	ae = Fn27911(m, r, ad, 1, 25525192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = Fn27903(m, 10, 25525192)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = U
	*(*int32)(unsafe.Add(a, _consts[165])) = T
	if B == 0 {
		goto y
	}
z:
	return
e:
	o = 25709480
	*(*int32)(unsafe.Add(a, _consts[10])) = o
	p = o
	goto f
g:
	q = l
	goto h
i:
	B = 1
	goto x
j:
	Fn27768(m)
	a = m.M
	goto k
l:
	s = j
	goto m
n:
	v = f
	goto o
q:
	w = c | 1073741824
	k = *(*int32)(unsafe.Add(a, _consts[164]))
	if c == k {
		goto A
	}
	x = k
B:
	*(*int32)(unsafe.Add(a, _consts[164])) = x
	if c != k {
		goto u
	}
	b = w
	goto r
A:
	x = w
	goto B
v:
	A = g
	goto w
b:
	return
y:
	ai = 25525260
C:
	e = *(*int32)(unsafe.Add(a, _consts[164]))
	if e != e {
		goto D
	}
	C = 0
E:
	*(*int32)(unsafe.Add(a, _consts[164])) = C
	if e != e {
		goto C
	}
	goto z
D:
	C = e
	goto E
}
func Fn27950(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn27955(m, l0)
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
