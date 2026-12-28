//go:build !arm64 && !amd64

package p183

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p182"
	"math"
	"unsafe"
)

func Fn81(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn11587(m, l0, l1)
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
	q = Fn11536(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = Fn11278(m, q)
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
	Fn156(m, f, e)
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
	b = Fn11539(m, l0, d+12)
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
func Fn100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, k, l, c, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch f - 1 {
	case 0:
		goto c
	default:
	case 3:
		goto d
	case 5:
		goto e
	}
a:
	k = Fn11564(m, l0, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	e = k
g:
	return e
b:
	c = 0
	if l3 == c {
		e = c
		goto g
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	return d
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j == 1937334628 {
		goto b
	}
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if h^1702260329|(i^29810) != 0 {
		goto a
	}
	goto b
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	b = g - 100
	if 21 < uint32(b) {
		goto a
	}
	if int32(1)<<(uint(b)%32)&2130485 != 0 {
		goto b
	}
	goto a
f:
	return 0
}
func Fn258(m *base.Module, l0 int32) {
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
	e = 8865642
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	t = Fn10001(m, r, 0, 8572342, b)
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
	d = 8865642
i:
	p = Fn9980(m, n, d, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	c = 0
	k = Fn10001(m, j, c, 8632827, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
c:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn9980(m, g, 9230319, 0)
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
func Fn280(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	n := m.M
	var b, c, a, k, d, g, h, e, i int64
	var j, f, l int32
	b = base.I64_rem_s(l0, int64(100))
	c = base.I64_rem_s(l0, int64(400))
	if l0&3 == 0 {
		goto b
	}
c:
	f = 9365792
a:
	a = 7
	k = int64(*(*int32)(unsafe.Add(n, uint32(f)+4)))
	d = 63
	g = b>>(uint(d)%64)&100 + b
	l = base.I32_div_u_s(base.I32_wrap_i64(c>>(uint(d)%64)&400+c)&65535, int32(100))
	h = base.I64_rem_s(k+(g+int64(uint64(g)>>2)-base.I64_extend_i32_u(l<<1))+a, a)
	e = h>>(uint(d)%64)&a + h
	if 4 < e {
		goto d
	}
	i = e
e:
	return l1*a + l2 - i - 7
b:
	j = 9365728
	if b != 0 {
		f = j
		goto a
	}
	if c == 0 {
		f = j
		goto a
	}
	goto c
d:
	i = e - a
	goto e
}
func Fn334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, i, r, j, s, k, h, l, n, o, p int32
	var q int32
	b = Fn27955(m, l0)
	a = m.M
	c = Fn27955(m, l1)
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
func Fn371(m *base.Module, l0 int32) {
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
	Fn8924(m, 0, 2, 8580213, b)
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
	g = Fn12622(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn11514(m, i, d+-56)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	return
}
func Fn439(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, i, j, c, k, l, n, o, d, e, p, q, f, r int32
	var s int32
	_ = p
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	b = l0 + 8
	i = Fn15759(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn15839(m, 164, 8974848, 486)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	d = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d == 0 {
		goto f
	}
	e = 0
	p = Fn14642(m, d, e, e, 50)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = l0 + 16
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = m.G0
	m.G0 = s + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	l = Fn15757(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = c
		goto e
	}
	Fn15841(m, c, 8974848, 489)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
f:
	f = l0 + 12
	goto g
}
func Fn457(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, q, z, r, A, g, b, B, C, d, D, s, E, h, i, t int32
	var u, v, e, w, f, x, F, j, y, G, k, l, n, o, p, H int32
	c = 0
	q = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != q {
		goto d
	}
	g = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[5]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto e
	}
	j = b
f:
	y = 1
	if j == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = 3
	l = g
	n = G + 16
	o = y
	p = 0
c:
	Fn9525(m, k, o, n, p, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
a:
	return
d:
	r = 1
	Fn9524(m, r, r)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		k = q
		l = c
		n = c
		o = c
		p = 0
		goto c
	}
h:
	return
e:
	if b == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	d = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if d == b {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto i
	}
	v = d
j:
	e = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(e == b)
	if e == b {
		f = w
		goto b
	}
	if e != 0 {
		v = e
		goto j
	}
	f = w
b:
	x = f
k:
	if x != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	j = F
	goto f
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if s == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+288))
	h = E
	i = s - 1
m:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = base.B2i32(t == b)
	if t == b {
		f = u
		goto b
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto m
	}
	f = u
	goto b
l:
	x = 0
	goto k
g:
	k = 9
	l = g
	n = c
	o = y
	p = 18
	goto c
}
func Fn505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, c, o, f, p, q, g, r, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9560(m, i, 9051863, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l == 0 {
		goto c
	}
	c = Fn542(m, e+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	if c == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = q
f:
	Fn544(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = g
g:
	if d == -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
b:
	m.G0 = b + 16
	return
a:
	return
c:
	Fn9538(m, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	f = 0
	Fn8924(m, f, 2, 8696057, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = -1
	goto g
e:
	g = 0
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn506(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, c, n, f, o, p, q, d int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	i = Fn9560(m, h, 9051863, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == 0 {
		goto c
	}
	c = Fn542(m, e+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn544(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
e:
	if d == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
b:
	m.G0 = b + 16
	return
a:
	return
c:
	Fn9538(m, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	f = 0
	Fn8924(m, f, 2, 8696057, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = -1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn683(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, b, i, c, j, d, k, e, l, n, o int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto b
	}
	Fn11312(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[6]))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	if e != 0 {
		goto i
	}
j:
	Fn11312(m, 25531120)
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
	Fn617(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	goto d
e:
	Fn617(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 0
	goto f
g:
	Fn617(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 0
	goto h
i:
	Fn622(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	goto j
}
func Fn747(m *base.Module, l0 int32) {
	a := m.M
	var c, d, g, h, i, j, k, l, b, n, e, f, o, p, q, r int32
	var s int32
	c = l0 - 4
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto c
	}
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0-8))))
	if j == 1 {
		goto e
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	f = b + 72
	if e == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q&-1008 != 0 {
		goto b
	}
	Fn11207(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	Fn11595(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
c:
	Fn11312(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9482(m, h)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 0
		goto d
	}
a:
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	Fn11515(m, k+40, l0-16, 368)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto f
g:
	Fn11591(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn11595(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
}
func Fn836(m *base.Module, l0 int32) {
	a := m.M
	var b, h, i, c, j, k, d, l, n int32
	var e, f, g int64
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	b = Fn9436(m, 24)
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
	*(*int32)(unsafe.Add(a, _consts[10])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	c = Fn9436(m, 24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, _consts[11])) = c
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	d = Fn9436(m, 24)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		g = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = g
		*(*int64)(unsafe.Add(a, uint32(d)+12)) = g
		*(*int32)(unsafe.Add(a, _consts[12])) = d
		n = 2
		*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(n)
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 20
		return
	}
a:
	return
}
func Fn961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var a, d, e, f, b, q, g, h, i, j, k, l, r, n, o, p int32
	a = 0
	if 3758128467 <= uint32(l0-536838830) {
		d = l0<<2 + 128331
		e = 1461
		f = base.I32_div_u_s(d, e)
		b = d - f*e
		q = base.B2i32(1223 < uint32(b))
		g = f + q
		if uint32(g) < 4801 {
			h = -4801
		} else {
			h = -4800
		}
		i = 2
		j = int32(uint32(b)>>(uint(i)%32))*5 + i
		k = base.I32_div_u_s(j&65535, int32(153))
		if 1223 < uint32(b) {
			l = -9
		} else {
			l = 3
		}
		r = base.I32_div_u_s((j-k*153)&255, int32(5))
		n = h + g
		o = r + 1
		p = k + l
	} else {
		n = a
		o = a
		p = a
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = n
	*(*int32)(unsafe.Add(c, uint32(l2))) = p
	*(*int32)(unsafe.Add(c, uint32(l3))) = o
	return
}
func Fn969(m *base.Module, l0 int32, l1 int32) {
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
	Fn970(m, l0+48, l1, 603, 1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
func Fn972(m *base.Module, l0 int32, l1 int32) {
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
	Fn970(m, l0+48, l1, 605, j, j)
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
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn9525(m, 1, b, b, b, b)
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
func Fn973(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, d, j, b, k, l, e, f, g, c, n, h, o int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 1 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l == 6 {
		goto d
	}
	Fn970(m, l0+48, l1, 606, 1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
c:
	d = 1
	Fn9524(m, d, d)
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
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((n-48)&255) < 10 {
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
func Fn974(m *base.Module, l0 int32, l1 int32) {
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
	Fn970(m, l0+48, l1, 607, i, i)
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
	if uint32((o-97)&255) < 26 {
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
func Fn975(m *base.Module, l0 int32, l1 int32) {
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
	i = 1
	Fn970(m, l0+48, l1, 608, i, i)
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
	if uint32((o-33)&255) < 94 {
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
func Fn976(m *base.Module, l0 int32, l1 int32) {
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
	i = 1
	Fn970(m, l0+48, l1, 609, i, i)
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
	if uint32((o-32)&255) < 95 {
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
func Fn977(m *base.Module, l0 int32, l1 int32) {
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
	Fn970(m, l0+48, l1, 610, k, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
c:
	d = 1
	Fn9524(m, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	Fn9525(m, 1, b, b, b, b)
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
	q = Fn27796(m, h)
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
func Fn978(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, l, b, n, o, e, f, g, c, h, i, j, p int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 1 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o == 6 {
		goto c
	}
	j = 0
	Fn970(m, l0+48, l1, 611, j, j)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
b:
	d = 1
	Fn9524(m, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn9525(m, 1, b, b, b, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto e
	}
	g = e + 16
	c = g
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(5 <= uint32(h-9))&base.B2i32(h != 32) != 0 {
		goto d
	}
	i = c + 1
	if uint32(i) < uint32(g+f) {
		c = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn979(m *base.Module, l0 int32, l1 int32) {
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
	Fn970(m, l0+48, l1, 612, i, i)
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
	if uint32((o-65)&255) < 26 {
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
func Fn980(m *base.Module, l0 int32, l1 int32) {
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
	Fn970(m, l0+48, l1, 613, 1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
func Fn1057(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, q, z, r, A, g, b, B, C, d, D, s, E, h, i, t int32
	var u, v, e, w, f, x, F, j, y, G, k, l, n, o, p, H int32
	c = 0
	q = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != q {
		goto d
	}
	g = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[13]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto e
	}
	j = b
f:
	y = 1
	if j == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = 3
	l = g
	n = G + 16
	o = y
	p = 0
c:
	Fn9525(m, k, o, n, p, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
a:
	return
d:
	r = 1
	Fn9524(m, r, r)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		k = q
		l = c
		n = c
		o = c
		p = 0
		goto c
	}
h:
	return
e:
	if b == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	d = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if d == b {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto i
	}
	v = d
j:
	e = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(e == b)
	if e == b {
		f = w
		goto b
	}
	if e != 0 {
		v = e
		goto j
	}
	f = w
b:
	x = f
k:
	if x != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[13]))
	j = F
	goto f
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if s == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+288))
	h = E
	i = s - 1
m:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = base.B2i32(t == b)
	if t == b {
		f = u
		goto b
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto m
	}
	f = u
	goto b
l:
	x = 0
	goto k
g:
	k = 9
	l = g
	n = c
	o = y
	p = 18
	goto c
}
func Fn1069(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, d, k, l, n, o, b, p, f, g, h, q, e, i, r, c int32
	var s int32
	var t int64
	j = m.G0
	d = j - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9654(m, n, o, 8826753, 4, 1, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f&65280 == 0 {
		c = b
		goto a
	}
	if f&255 == 10 {
		goto d
	}
	e = b
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = e
a:
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
f:
	m.G0 = d + 16
	return
b:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto f
	}
c:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = g + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if q == 0 {
		c = h
		goto a
	}
	e = h
	goto e
}
func Fn1070(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, d, k, l, n, o, b, p, f, g, h, q, e, i, r, c int32
	var s int32
	var t int64
	j = m.G0
	d = j - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9654(m, n, o, 8820839, 4, 1, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f&65280 == 0 {
		c = b
		goto a
	}
	if f&255 == 10 {
		goto d
	}
	e = b
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = e
a:
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
f:
	m.G0 = d + 16
	return
b:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto f
	}
c:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = g + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if q == 0 {
		c = h
		goto a
	}
	e = h
	goto e
}
func Fn1071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, d, k, l, n, o, b, p, f, g, h, q, e, i, r, c int32
	var s int32
	var t int64
	j = m.G0
	d = j - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9654(m, n, o, 8822391, 8, 1, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f&65280 == 0 {
		c = b
		goto a
	}
	if f&255 == 10 {
		goto d
	}
	e = b
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = e
a:
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
f:
	m.G0 = d + 16
	return
b:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto f
	}
c:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = g + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if q == 0 {
		c = h
		goto a
	}
	e = h
	goto e
}
func Fn1132(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, e, k, l, n, o, p, f, q, r int32
	var s int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	i = Fn9560(m, h, 8580241, b+16)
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = Fn12437(m, o, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	Fn1506(m, f, l1, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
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
	Fn1201(m, 11, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, u, L, N, O, P, Q, v, w, l, b, n, c, o, R int32
	var S, p, x, y, z, g, h, T, U, V, A, B, q, d, r, e int32
	var s, W, X, t, C, D, E, i, j, Y, Z, aa, F, G, H, k int32
	var ab, ac, ad, ae, af, I, J, ag int32
	f = Fn12497(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	u = Fn12512(m, l0, 9158226)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn12508(m, f, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[O].(func(*base.Module, int32))(m, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q == 0 {
		k = l0
		goto d
	}
	v = 9215171
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w != 0 {
		goto f
	}
	z = v
g:
	g = z
	h = 0
b:
	T = Fn27806(m, h)
	a = m.M
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	V = Fn27806(m, U)
	a = m.M
	if T-V == 0 {
		goto h
	}
	A = 9212265
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if B != 0 {
		goto i
	}
	E = A
j:
	i = E
	j = 0
c:
	Y = Fn27806(m, j)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aa = Fn27806(m, Z)
	a = m.M
	F = Y - aa
	if F != 0 {
		goto k
	}
	G = 16
l:
	H = l0 + G
	if F != 0 {
		J = H
		goto m
	}
	k = H
d:
	ab = Fn11807(m, k, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto n
	}
	ae = Fn8905(m, k, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto o
	}
	I = 0
p:
	J = I
m:
	Fn12496(m, f)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		return J
	}
a:
	return 0
e:
	return 0
f:
	l = l0 + 1
	b = v
	n = 7
	c = w
q:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if o == 0 {
		g = b
		h = c
		goto b
	}
	if n == 0 {
		g = b
		h = c
		goto b
	}
	if c != o {
		goto r
	}
s:
	p = 1
	x = b + p
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != 0 {
		l = l + p
		b = x
		n = n - p
		c = y
		goto q
	}
	z = x
	goto g
r:
	R = Fn27806(m, c)
	a = m.M
	S = Fn27806(m, o)
	a = m.M
	if R != S {
		g = b
		h = c
		goto b
	}
	goto s
h:
	k = l0 + 7
	goto d
i:
	q = l0 + 1
	d = A
	r = 16
	e = B
t:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s == 0 {
		i = d
		j = e
		goto c
	}
	if r == 0 {
		i = d
		j = e
		goto c
	}
	if e != s {
		goto u
	}
v:
	t = 1
	C = d + t
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if D != 0 {
		q = q + t
		d = C
		r = r - t
		e = D
		goto t
	}
	E = C
	goto j
u:
	W = Fn27806(m, e)
	a = m.M
	X = Fn27806(m, s)
	a = m.M
	if W != X {
		i = d
		j = e
		goto c
	}
	goto v
k:
	G = 0
	goto l
n:
	Fn12496(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return l1
o:
	I = l1
	goto p
}
func Fn1185(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	return 0
b:
	Fn1201(m, 11, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return -1
	}
d:
	return 0
c:
	b = Fn27955(m, f)
	a = m.M
	c = Fn9485(m, b&-8+24)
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
func Fn1188(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	return 0
b:
	Fn1201(m, 11, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return -1
	}
d:
	return 0
c:
	b = Fn27955(m, f)
	a = m.M
	c = Fn9485(m, b&-8+24)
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
func Fn1189(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	return 0
b:
	Fn1201(m, 11, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return -1
	}
d:
	return 0
c:
	b = Fn27955(m, f)
	a = m.M
	c = Fn9485(m, b&-8+24)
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
func Fn1216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, n, b, o, e, p, i, q, f, r, c, s, j, k, t int32
	var g, l int32
	d = 0
	if l0 == d {
		b = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	b = n
a:
	if b == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = p + 1
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn1556(m, b, 0, 8893217, q+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if f == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if s != 2 {
		goto f
	}
g:
	if c != 0 {
		goto h
	}
i:
	return 0
c:
	Fn1201(m, 11, 1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return -1
	}
d:
	return 0
e:
	return -1
f:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 2
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = 2
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if t == k {
		goto j
	}
	g = 3
k:
	if uint32(g) < uint32(j) {
		goto l
	}
	l = g
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	goto i
j:
	g = k
	goto k
l:
	l = j
	goto m
}
func Fn1243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, e, k, l, n, o, p, q, r, s int32
	var f int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	i = Fn9560(m, h, 8580241, b+16)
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
	r = Fn1218(m, d, o, p, q)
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
	Fn11869(m, 0, 9034556, b)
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
func Fn1278(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1201(m, 11, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return -1
	}
e:
	return 0
f:
	c = Fn27955(m, f)
	a = m.M
	d = Fn9485(m, c&-8+24)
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
func Fn1381(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn27955(m, f)
	a = m.M
	c = Fn9485(m, b&-8+24)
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
	Fn1201(m, 11, 1)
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
func Fn1439(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, e, p, f, q, c, r, g, h, s, t, i, j, k int32
	var l, u, v, n, w, x, y int32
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
	s = Fn9548(m, c, b+12, h)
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
	Fn9525(m, j, k, l, l, i)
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
	x = *(*int32)(unsafe.Add(a, uint32(w-16)))
	Fn1445(m, x, n, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = v
	goto b
c:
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
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	n = g
	goto b
}
func Fn1551(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9111(m, a+16, 50, 8472682, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn12479(m, l0, a+16)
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
	n = Fn9111(m, a+16, 50, 8949465, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn12479(m, l0, a+16)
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
	r = Fn12404(m, l0, l1, a+16)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
	goto b
}
func Fn1589(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn9548(m, c, b+12, h)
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
	Fn9525(m, j, k, l, l, i)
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
	Fn1583(m, w-72, l1, n)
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
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	n = g
	goto b
}
func Fn1597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, p, j, q, b, r, k, l, s, n, c, o, t, u, d int32
	var e, f, g, v, w, x int32
	h = 0
	i = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != i {
		goto d
	}
	b = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r != 6 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == 0 {
		goto b
	}
	c = n
f:
	o = 16
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = Fn27955(m, c+o)
	a = m.M
	if t == u {
		goto b
	}
	d = b
	e = 9
	f = o
	g = 1
c:
	Fn9525(m, e, g, 0, f, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
b:
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn11869(m, w, 8527613, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = 0
		e = i
		f = h
		g = h
		goto c
	}
a:
	return
e:
	k = 1
	l = Fn9542(m, b, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto f
	}
	d = b
	e = 9
	f = 16
	g = k
	goto c
}
func Fn1603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, e, x, c, J, y, K, i, h, L, N, j, k, O, z, P int32
	var l, n, Q, A, o, R, S, T, B, b, f, U, C, V, p, q int32
	var W, D, X, r, s, Y, E, d, F, Z, aa, t, u, ab, G, v int32
	var w, ac, H, g, ad, ae, af int32
	I = m.G0
	e = I - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = x - 72
	Fn1584(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(x-24)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if base.B2i32(y == K)&base.B2i32(y != -1) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	i = e + 12
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if L&4 != 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
e:
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if R == S {
		goto d
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = T + 1
	B = e + 12
	b = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = U & 4
	if C != 0 {
		goto l
	}
	if uint32(b) <= uint32(f) {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = f
	s = X + f*24 + 8
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Y != 0 {
		d = r
		goto f
	}
	E = r + 1
	if b != E {
		r = E
		s = s + 24
		goto m
	}
a:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ad != ae {
		goto k
	}
d:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	m.G0 = e + 16
	return
h:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	goto e
g:
	o = h
	goto c
j:
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = 0
	n = P + 8
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Q != 0 {
		o = l
		goto c
	}
	A = l + 1
	if h != A {
		l = A
		n = n + 24
		goto n
	}
	goto g
o:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = 0
	k = N + 8
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if O != 0 {
		o = j
		goto c
	}
	z = j + 1
	if h != z {
		j = z
		k = k + 16
		goto p
	}
	goto g
i:
	if h != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto e
f:
	if uint32(b) <= uint32(d) {
		goto a
	}
	F = b - 1
	if C != 0 {
		goto q
	}
	if d == F {
		g = b
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = aa + d*24 + 32
	w = d + 1
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ac == 0 {
		goto s
	}
	g = w
b:
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	goto a
l:
	if uint32(b) <= uint32(f) {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = f
	q = V + f<<4 + 8
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if W != 0 {
		d = p
		goto f
	}
	D = p + 1
	if b != D {
		p = D
		q = q + 16
		goto t
	}
	goto a
u:
	t = Z + d<<4 + 24
	u = d + 1
v:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ab == 0 {
		goto w
	}
	g = u
	goto b
q:
	if d == F {
		g = b
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto u
w:
	G = u + 1
	if G != b {
		t = t + 16
		u = G
		goto v
	}
	g = b
	goto b
s:
	H = w + 1
	if H != b {
		v = v + 24
		w = H
		goto r
	}
	g = b
	goto b
}
func Fn1616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var h, a, c, i, d, j, k, e, l, n, f, o, g, p int32
	h = m.G0
	a = h - 32
	m.G0 = a
	c = Fn9462(m)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	d = 0
	Fn11252(m, c, 8, d, d)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn1617(m, a+28, 8708488, 0, 8873668, 36)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 1
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1
	l = Fn1618(m, a+12, a+28, l2, 0, a+24, l3-e, l4)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+28))
	o = *(*int32)(unsafe.Add(b, uint32(f)))
	g = o - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = g
	if g == 0 {
		goto c
	}
b:
	m.G0 = a + 32
	return l
a:
	return 0
c:
	Fn1619(m, a+28)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1625(m *base.Module, l0 int32) {
	a := m.M
	var b, c, h, e, i, j, k, l, d, n, f, o, p, q, r int32
	var g int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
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
	Fn9438(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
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
func Fn1628(m *base.Module, l0 int32) {
	a := m.M
	var d, k, l, b, f, n, c, g, o, h, p, q, i, j, r, s int32
	var e, t, u int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto c
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto g
	}
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Fn11312(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto d
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f != 0 {
		goto h
	}
i:
	Fn11312(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9482(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = n
	g = f * 24
j:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if o != 0 {
		goto k
	}
l:
	i = 24
	j = g - i
	if j != 0 {
		c = c + i
		g = j
		goto j
	}
	goto i
k:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11312(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9438(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	Fn11312(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9482(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k, l, n, c, e, o, p int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if h == 8 {
		goto d
	}
	d = 0
e:
	j = Fn9561(m, g, d, 8719011, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = *(*int32)(unsafe.Add(a, uint32(n-8)))
	if c == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
d:
	d = l0 + 16
	goto e
a:
	return
f:
	e = 0
	Fn11869(m, e, 8490925, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto c
}
func Fn1903(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, k, t, c, u, g, b, v, w, d, x, l, y, h, i, n int32
	var o, p, e, q, f, r, z, j, A, B, C int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 1 {
		goto d
	}
	g = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn9525(m, 3, 1, B+16, 0, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
d:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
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
	z = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn9525(m, 9, 1, 0, 18, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
}
func Fn2307(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn9560(m, e, 8989336, a)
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
	Fn2308(m, l1, h, i, j, k, l, n, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2309(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn9560(m, e, 8989336, a)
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
	Fn2308(m, l1, h, i, j, k, l, n, 1)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, c, d, n, e, f, o, p, q, r int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	j = Fn9560(m, h, 9041271, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	d = *(*int32)(unsafe.Add(a, uint32(c-12)))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = 16
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = *(*int32)(unsafe.Add(a, uint32(c-f)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, d, e+f, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9532(m, 1, 8435162, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2315(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, k, c, l, n, o, p, d, q, r, e int32
	var s int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	i = Fn9560(m, g, 9067766, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(c-12)))
	if l == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if r != 0 {
		goto b
	}
	e = 0
	Fn11869(m, e, 8739935, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	Fn9532(m, 1, 8435162, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2317(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, k, d, l, b, e, n, o, p, c, q, r, s, f int32
	var g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	j = Fn11253(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	d = *(*int32)(unsafe.Add(a, _consts[21]))
	if d != 0 {
		goto d
	}
e:
	return
c:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, _consts[22]))
	b = l
	e = d * 24
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+44)))
	if p&1 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+20)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 == 0 {
		goto g
	}
h:
	Fn9591(m, l1, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	f = 24
	g = e - f
	if g != 0 {
		b = b + f
		e = g
		goto f
	}
	goto e
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	goto h
}
func Fn2335(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, c, l, n, o, p, q int32
	d = m.G0
	b = d - 48
	m.G0 = b
	e = Fn9954(m, 9079378, 10)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9954(m, 9071469, 13)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn7596(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8446569
	Fn7598(m, 2, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8657326
	c = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + c
	Fn7598(m, 2, b+c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 8668753
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 16
	Fn7598(m, 2, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9028(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn2435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, j, k, d, l, n, o, b, p, e, q, f, g, r int32
	var s, t, u, v int32
	c = l0 - 8
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != 0 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = f
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != 0 {
		goto a
	}
	return 0
b:
	i = 25637248
	j = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[24])) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, _consts[24]))
	l = *(*int32)(unsafe.Add(a, _consts[25]))
	if d == l {
		goto d
	}
	b = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	p = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = p + 16
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	q = *(*int32)(unsafe.Add(a, _consts[24]))
	g = (q - e) >> 4
	goto c
d:
	Fn11217(m, i)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[24]))
		b = o
		goto e
	}
f:
	return 0
a:
	u = Fn11536(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	return u
}
func Fn2460(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, d, r, s, e, k, f, t, u, v, l, g, w, x, h, n int32
	var y, z, i, j, o, b, A, B, C, D, E, F, G, H, p, c int32
	var I int32
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = e - 56
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn2380(m, e-8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if f == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+24))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = int32(*(*int8)(unsafe.Add(a, uint32(v)+69)))
	if l == 2 {
		goto h
	}
	o = l
i:
	b = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if 0 < b {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
b:
	m.G0 = d + 16
	return
f:
	Fn9523(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
c:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if w == 1 {
		j = 0
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+200)))
	if x == 12 {
		j = 9
		goto d
	}
	h = 2
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+70)))
	if y != h {
		i = h
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+71)))
	if z != 2 {
		i = h
		goto e
	}
	i = 1
e:
	j = i
d:
	o = j
	goto i
j:
	if uint32(b) <= 31 {
		goto k
	}
	if uint32(b+128) <= 8 {
		goto l
	}
	if uint32(b-65536) <= 34 {
		goto m
	}
	if uint32(b-65792) <= 32 {
		goto n
	}
	if uint32(b-66048) <= 13 {
		goto o
	}
	if uint32(b-66304) <= 21 {
		goto p
	}
	if uint32(b-66560) <= 8 {
		goto q
	}
	if b&-2 == 66816 {
		goto r
	}
	p = 9005711
s:
	c = p
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn2451(m, k, b, 8576972, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[26])))
	c = A
	goto a
l:
	B = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[27])))
	c = B
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[28])))
	c = C
	goto a
n:
	D = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[29])))
	c = D
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[30])))
	c = E
	goto a
p:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[31])))
	c = F
	goto a
q:
	G = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[32])))
	c = G
	goto a
r:
	H = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[33])))
	p = H
	goto s
}
func Fn2461(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, d, q, r, e, f, s, t, u, k, g, v, w, h, l, x int32
	var y, i, j, n, b, z, A, B, C, D, E, F, G, o, c, H int32
	p = m.G0
	d = p - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e-52)))
	Fn2380(m, e-8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if f == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	k = int32(*(*int8)(unsafe.Add(a, uint32(u)+69)))
	if k == 2 {
		goto h
	}
	n = k
i:
	b = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if 0 < b {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
b:
	m.G0 = d + 16
	return
f:
	Fn9523(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
c:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if v == 1 {
		j = 0
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+200)))
	if w == 12 {
		j = 9
		goto d
	}
	h = 2
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if x != h {
		i = h
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+71)))
	if y != 2 {
		i = h
		goto e
	}
	i = 1
e:
	j = i
d:
	n = j
	goto i
j:
	if uint32(b) <= 31 {
		goto k
	}
	if uint32(b+128) <= 8 {
		goto l
	}
	if uint32(b-65536) <= 34 {
		goto m
	}
	if uint32(b-65792) <= 32 {
		goto n
	}
	if uint32(b-66048) <= 13 {
		goto o
	}
	if uint32(b-66304) <= 21 {
		goto p
	}
	if uint32(b-66560) <= 8 {
		goto q
	}
	if b&-2 == 66816 {
		goto r
	}
	o = 9005711
s:
	c = o
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn2451(m, e-56, b, 8576972, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[26])))
	c = z
	goto a
l:
	A = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[27])))
	c = A
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[28])))
	c = B
	goto a
n:
	C = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[29])))
	c = C
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[30])))
	c = D
	goto a
p:
	E = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[31])))
	c = E
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[32])))
	c = F
	goto a
r:
	G = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[33])))
	o = G
	goto s
}
func Fn2503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, b, l, n, c, f, g, o, h, i, j, p, q, r, s int32
	var t, u, v, d int32
	_ = p
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e < l {
		d = e
		goto a
	}
	n = Fn27955(m, l1)
	a = m.M
	c = Fn11250(m, l0, l1, n)
	a = m.M
	if c == 0 {
		d = e
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f == 10 {
		goto c
	}
	h = c
	i = f
d:
	if i&255 != 4 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	d = v
a:
	m.G0 = b + 16
	return d
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	i = o
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	j = 0
	p = Fn11843(m, b+12, j, 9261129, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2377(m, l2, 1, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, t)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		d = j
		goto a
	}
b:
	return 0
}
func Fn2552(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w int32
	_, _, _, _, _, _, _ = a, c, i, k, n, t, v
	a = Fn25523(m, l0+484)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn25523(m, l0+424)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn23861(m, l0+400)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn23861(m, l0+388)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn23744(m, l0+376)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn23854(m, l0+352)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn23435(m, l0+268)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn23435(m, l0+256)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn25523(m, l0+192)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn23861(m, l0+168)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn23861(m, l0+156)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn23744(m, l0+144)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn23854(m, l0+120)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn23435(m, l0+36)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn23435(m, l0+24)
	w = m.ExcPending
	if w == 0 {
		return l0
	}
a:
	return 0
}
func Fn2699(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn11582(m, l0, l1)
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
func Fn2718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, b, j, k, d, l, e, n, c, o, f, p int32
	Fn2371(m, 0)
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
	Fn2371(m, b-40)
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
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
c:
	d = 0
	Fn11869(m, d, 8586021, d)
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
func Fn2742(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, d, h, b, i, f, j, k, l, e, n, o, p, q int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = Fn25405(m, 124)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	b = Fn25341(m, d, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b))) = 20840920
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if l0 == b {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k = Fn26925(m, 0, j, c+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if e != 0 {
		goto d
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 4294967295
	q = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
b:
	m.G0 = c + 16
	return d
a:
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32))(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2750(m *base.Module, l0 int32) int32 {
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
	h = Fn26916(m, b)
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
func Fn2751(m *base.Module, l0 int32) int32 {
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
	h = Fn26915(m, b)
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
func Fn2852(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, l, b, n, e, o, f, p, d, q, r, g, s, t, h, i int32
	var j, k, u int32
	c = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	Fn2371(m, c)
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
	s = Fn9548(m, d, b+12, g)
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
	Fn9525(m, i, j, k, k, h)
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
	Fn9524(m, f, f)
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
func Fn3070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, d, e, j, k, b, f, c, l, g int32
	var h int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(i) <= uint32(d+52) {
		goto a
	}
	b = d
b:
	f = b + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l4
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = h
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2143
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2144
	g = f
c:
	return g
a:
	e = Fn3108(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = e
	if e != 0 {
		g = 0
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = k
	goto b
d:
	return 0
}
func Fn3124(m *base.Module, l0 int32) {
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
func Fn3476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, B, h, r, C, e, s, t, u, D, E, f, F, G, H, v int32
	var w, j, I, J, K, x, L, N, O, P, Q, y, z, R, S, T int32
	var g, d, U, V, W, i, c, X, Y, Z, b, aa, ab, ac, ad, A int32
	var ae, af, l, ag, n, o, p, q int32
	k = 0
	B = m.G0
	h = B - 16
	m.G0 = h
	if l2 == k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	c = l2
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = Fn3317(m, X, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	if b == 0 {
		q = k
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	A = Fn3354(m, l1, b+52, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = A
	if A != 0 {
		q = k
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if af == 1 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b
m:
	q = b
e:
	m.G0 = h + 16
	return q
h:
	r = h + 12
	C = m.G0
	e = C - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u == s {
		f = s
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	E = *(*int32)(unsafe.Add(a, uint32(D+u<<2-4)))
	f = E
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if F != 1 {
		g = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G != 2 {
		d = f
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = H - 178
	if 11 < uint32(v) {
		d = f
		goto b
	}
	if int32(1)<<(uint(v)%32)&2371 == 0 {
		d = f
		goto b
	}
	w = Fn3527(m, l0, 181, e+12)
	a = m.M
	j = Fn3527(m, l0, 178, e+8)
	a = m.M
	if w != 0 {
		goto o
	}
	if j != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if L == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	g = O
a:
	if g != 0 {
		d = g
		goto b
	}
	i = 0
c:
	m.G0 = e + 16
	c = i
	goto i
b:
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if U != 181 {
		i = d
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V != 2 {
		i = d
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+92))
	i = W
	goto c
f:
	P = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if P != 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = Q - 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(R) <= uint32(y) {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	T = *(*int32)(unsafe.Add(a, uint32(S+y<<2)))
	g = T
	goto a
o:
	if j != 0 {
		goto s
	}
t:
	K = *(*int32)(unsafe.Add(a, uint32(w)+92))
	i = K
	goto c
s:
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(I) <= uint32(J) {
		goto f
	}
	goto t
p:
	g = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	g = j
	goto a
r:
	g = 0
	goto a
d:
	return 0
j:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if l != 0 {
		goto u
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if n == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = b
	o = n
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	goto m
u:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = b
	ag = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = ag
	goto g
v:
	o = 0
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = b
	goto l
}
func Fn3687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, c, i, j, b, k, d, e, l, n, f, g, o int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[34]))
	j = *(*int32)(unsafe.Add(a, _consts[35]))
	b = Fn3931(m, l2, l3, l5, l4, i, j, c+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	e = Fn9485(m, d+1)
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
	Fn9438(m, b)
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
	Fn27978(m, b)
	a = m.M
	goto b
}
func Fn3705(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, d, e, f, j, k, l, n, o, p, q, r, c, g, s int32
	var t, u, b, v int32
	_ = t
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	if e < 2 {
		goto c
	}
	f = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>16)&255, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 0 {
		b = f
		goto b
	}
	if e == 2 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>8)&255, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		b = f
		goto b
	}
c:
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == c {
		b = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = m.T0[g].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = c
b:
	v = m.G0
	m.G0 = v + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn3727(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[36]))))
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
	a = int32(*(*uint16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[36]))))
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
func Fn3890(m *base.Module, l0 int32) int32 {
	var c, b, d, e, a int32
	c = l0 - 65
	if uint32(c&255) < 26 {
		a = c
		goto a
	}
	if uint32((l0-97)&255) <= 25 {
		goto b
	}
	if uint32((l0-48)&255) <= 9 {
		goto c
	}
	switch l0 - 43 {
	case 0:
		a = 62
		goto a
	default:
	case 2:
		goto d
	case 4:
		goto e
	}
	b = 253
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(l0))%64)))&base.B2i32(uint32(l0) < 64) != 0 {
		a = b
		goto a
	}
	switch l0 - 33 {
	case 0, 1, 2, 3, 4, 5, 9, 26, 27, 28, 29, 31, 58, 60, 61, 62, 63, 90, 91, 92:
		d = 1
		goto f
	default:
	}
	d = 0
f:
	if l0 == 0 {
		a = b
		goto a
	}
	if d != 0 {
		a = b
		goto a
	}
	if 0 <= base.I32_extend8_s(l0) {
		goto g
	}
	e = -1
h:
	a = e
a:
	return a & 255
b:
	return (l0 - 71) & 255
c:
	return (l0 + 4) & 255
d:
	return 252
e:
	return 63
g:
	e = -2
	goto h
}
func Fn4148(m *base.Module, l0 int32) int32 {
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
	e = Fn4243(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[37]))
	o = C + 24
	k = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p == k {
		goto e
	}
	q = p
f:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, _consts[38]))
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
	P = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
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
	S = Fn4242(m, j, h+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Fn11761(m, h+8)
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
	D = Fn11765(m, e)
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
	K = Fn27942(m, l+16, e+16, t)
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
func Fn4272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, d, e, o, f, g, b, h, i, p, q, j, r, s int32
	var t, k int32
	var u int64
	l = m.G0
	c = l - 16
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if n&64 != 0 {
		goto a
	}
	f = l1
	g = l1 + 8
b:
	b = f
c:
	h = b + 4
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&4194304 != 0 {
		goto d
	}
	j = i
e:
	if j&16777216 != 0 {
		goto f
	}
g:
	k = b + 8
	if uint32(k) < uint32(g) {
		b = k
		goto c
	}
	m.G0 = c + 16
	return
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = d + 4
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e
	g = e + o<<3
	goto b
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	Fn4272(m, l0, c+8)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(h)))
		j = q
		goto e
	}
h:
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = m.T0[l0].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	goto g
}
func Fn4298(m *base.Module, l0 int32, l1 int32) {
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if v&127 == 0 {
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
func Fn4300(m *base.Module, l0 int32, l1 int32) {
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
	if uint32(v-1) <= 254 {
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
func Fn4302(m *base.Module, l0 int32, l1 int32) {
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
e:
	l = 0
	Fn9525(m, j, k, l, l, i)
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
	Fn9524(m, f, f)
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
func Fn4350(m *base.Module, l0 int32) {
	a := m.M
	var c, d, h, i, e, j, f, k, b, l, n, g, o, p, q, r int32
	var s int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if h&64 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	e = i - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if f != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	Fn11312(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p&128 != 0 {
		goto f
	}
	Fn9438(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	Fn11613(m, c, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
d:
	Fn9438(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto e
f:
	Fn27978(m, b)
	a = m.M
	goto b
}
func Fn4362(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, d, i, e, j, k, c, l, n, f, o, p, q, r int32
	var s, t, u int32
	_ = j
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if e != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 0 {
		goto g
	}
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if r != 0 {
		goto i
	}
c:
	Fn9438(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = m.G0
	m.G0 = u + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, b, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto f
	}
a:
	return
g:
	Fn11796(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto h
i:
	Fn11796(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4425(m *base.Module, l0 int32) {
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
	Fn9438(m, b)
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
	Fn9438(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto h
k:
	Fn27978(m, d)
	a = m.M
	goto l
i:
	Fn27978(m, b)
	a = m.M
	goto j
}
func Fn4540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn19905(m, d)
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
	Fn4512(m, s, l0, 8975606, 233)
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
	n = Fn19907(m, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	return 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = Fn19907(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, i, E, b, F, o, j, e, Y, G, p, Z, q, r, aa, H int32
	var s, ab, t, u, ac, I, k, J, ad, K, L, ae, f, N, c, g int32
	var af, O, ag, v, w, ah, P, ai, x, y, aj, Q, d, R, ak, al int32
	var z, A, am, S, B, C, an, T, h, D, ao, U, V, W, l, ap int32
	var n int32
	X = m.G0
	i = X - 16
	m.G0 = i
	if l2 != 4097 {
		n = -1
		goto d
	}
	E = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = i + 8
	o = b + 32
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = Y & 4
	if G != 0 {
		goto g
	}
	s = 3
	if uint32(j) <= uint32(e) {
		f = s
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = e
	u = ab + e*24 + 8
h:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ac != 0 {
		k = t
		J = s
		goto e
	}
	I = t + 1
	if j != I {
		t = I
		u = u + 24
		goto h
	}
	f = s
a:
	N = f
i:
	if N == 3 {
		n = E
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = af & 4
	if O != 0 {
		goto j
	}
	if uint32(c) <= uint32(g) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = g
	y = ai + g*24 + 8
k:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aj != 0 {
		d = x
		goto f
	}
	Q = x + 1
	if c != Q {
		x = Q
		y = y + 24
		goto k
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if 4095 < uint32(ao) {
		n = E
		goto d
	}
	U = 4097
	base.MemoryFill(m, l1, int32(0), U)
	V = 4095
	W = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(V) <= uint32(W) {
		goto l
	}
	l = W
m:
	if l != 0 {
		goto n
	}
o:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l+l1))) = uint8(ap)
	n = U
d:
	m.G0 = i + 16
	return n
e:
	if uint32(j) <= uint32(k) {
		f = J
		goto a
	}
	if G != 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = ad + k*24
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if L != 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae
r:
	f = 2
	goto a
g:
	p = 3
	if uint32(j) <= uint32(e) {
		f = p
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = e
	r = Z + e<<4 + 8
s:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aa != 0 {
		k = q
		J = p
		goto e
	}
	H = q + 1
	if j != H {
		q = H
		r = r + 16
		goto s
	}
	f = p
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	goto r
q:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = L
	N = 1
	goto i
f:
	if uint32(c) <= uint32(d) {
		goto b
	}
	R = c - 1
	if O != 0 {
		goto t
	}
	if d == R {
		h = c
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = al + d*24 + 32
	C = d + 1
u:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if an == 0 {
		goto v
	}
	h = C
c:
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	goto b
j:
	if uint32(c) <= uint32(g) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = g
	w = ag + g<<4 + 8
w:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ah != 0 {
		d = v
		goto f
	}
	P = v + 1
	if c != P {
		v = P
		w = w + 16
		goto w
	}
	goto b
x:
	z = ak + d<<4 + 24
	A = d + 1
y:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if am == 0 {
		goto z
	}
	h = A
	goto c
t:
	if d == R {
		h = c
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto x
z:
	S = A + 1
	if S != c {
		z = z + 16
		A = S
		goto y
	}
	h = c
	goto c
v:
	T = C + 1
	if T != c {
		B = B + 24
		C = T
		goto u
	}
	h = c
	goto c
l:
	l = V
	goto m
n:
	base.MemoryCopy(m, l1, D+16, l)
	goto o
}
func Fn4729(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, b, g, h, i, j, k, l, n, d, e, o, p, q, r int32
	var s int32
	_ = p
	c = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	h = Fn9560(m, g, 8719160, b+16)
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
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = Fn4837(m, k, b+40)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	d = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	o = *(*int32)(unsafe.Add(a, _consts[40]))
	p = Fn10001(m, o, 0, 8580213, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9438(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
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
func Fn4816(m *base.Module, l0 int32) {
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
	n = Fn9230(m, c, 3)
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
	Fn4814(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9438(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn4813(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn9438(m, l0)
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
func Fn4820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8039(m, l1, e+16, i, l2, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, _consts[41]))
	if k == 0 {
		goto i
	}
	Fn11796(m, l1)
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
func Fn4952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, al, d, am, e, an, ao, ap, D, aq, E, ar, F, G, h, as int32
	var at, H, o, f, au, p, av, I, aw, J, i, q, K, r, s, L int32
	var N, O, P, t, Q, R, S, ax, u, T, j, v, U, ay, az, aA int32
	var V, aB, W, aC, X, Y, k, aD, aE, Z, w, g, aF, x, aG, aa int32
	var aH, ab, l, y, ac, z, A, ad, ae, af, ag, B, ah, ai, aj, aI int32
	var C, ak, n, b int32
	var aJ, aK int64
	c = 0
	al = m.G0
	d = al - 16
	m.G0 = d
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if am != 2 {
		b = c
		goto a
	}
	e = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if an&4 != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E+(ar|e)<<2)))
	if F == -1 {
		o = e
		goto b
	}
	G = F
l:
	h = G + E
	as = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if as != e {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if at != 0 {
		goto f
	}
	f = h
g:
	if f == 0 {
		b = c
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if au != 6 {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if av != 16 {
		b = c
		goto a
	}
	I = 1
	aw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	J = int32(uint32(aw) >> (uint(I) % 32))
	if J == 0 {
		j = I
		goto c
	}
	i = p + 17
	q = d
	K = J
m:
	r = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i-1))))
	L = s & 223
	N = L - 65 ^ (L - 71)
	O = 31
	if int32(uint32(N)>>(uint(O)%32))|(s^48-10)>>(uint(O)%32) == r {
		j = r
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	t = P & 223
	Q = t - 65 ^ (t - 71)
	R = 31
	if int32(uint32(Q)>>(uint(R)%32))|(P^48-10)>>(uint(R)%32) == 0 {
		j = r
		goto c
	}
	S = 31
	ax = t + Q>>(uint(S)%32)&217 - 16 | (N>>(uint(S)%32)&9+s)<<4
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ax)
	u = 1
	T = K - u
	if T != 0 {
		i = i + 2
		q = q + u
		K = T
		goto m
	}
	j = u
c:
	if j == 0 {
		b = c
		goto a
	}
	v = 1
	U = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ay&4 != 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W+(aC|v)<<2)))
	if X == -1 {
		w = U
		goto d
	}
	Y = X
o:
	k = Y + W
	aD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aD != v {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aE != 0 {
		goto h
	}
	g = k
i:
	if g == 0 {
		b = c
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aF != 6 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aG != 16 {
		b = c
		goto a
	}
	aa = 1
	aH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ab = int32(uint32(aH) >> (uint(aa) % 32))
	if ab == 0 {
		n = aa
		goto e
	}
	l = x + 17
	y = d | 8
	ac = ab
p:
	z = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l-1))))
	ad = A & 223
	ae = ad - 65 ^ (ad - 71)
	af = 31
	if int32(uint32(ae)>>(uint(af)%32))|(A^48-10)>>(uint(af)%32) == z {
		n = z
		goto e
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	B = ag & 223
	ah = B - 65 ^ (B - 71)
	ai = 31
	if int32(uint32(ah)>>(uint(ai)%32))|(ag^48-10)>>(uint(ai)%32) == 0 {
		n = z
		goto e
	}
	aj = 31
	aI = B + ah>>(uint(aj)%32)&217 - 16 | (ae>>(uint(aj)%32)&9+A)<<4
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aI)
	C = 1
	ak = ac - C
	if ak != 0 {
		l = l + 2
		y = y + C
		ac = ak
		goto p
	}
	n = C
e:
	if n == 0 {
		b = c
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	b = 1
a:
	m.G0 = d + 16
	return b
b:
	f = o
	goto g
k:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(e) < uint32(ao) {
		goto q
	}
r:
	f = 0
	goto g
q:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = ap + 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aq != 0 {
		o = D
		goto b
	}
	goto r
s:
	o = e
	goto b
f:
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H != -1 {
		G = H
		goto l
	}
	goto s
d:
	g = w
	goto i
n:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(v) < uint32(az) {
		goto t
	}
u:
	g = 0
	goto i
t:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = aA + 16
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aB != 0 {
		w = V
		goto d
	}
	goto u
j:
	w = U
	goto d
h:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if Z != -1 {
		Y = Z
		goto o
	}
	goto j
	goto j
}
func Fn4994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, d, j, k, c, l, n, o, p, e, q int32
	var f, r, g int64
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto c
	}
	Fn9523(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(d-12)))
	k = *(*int32)(unsafe.Add(a, uint32(d-16)))
	c = 0
	f = 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32, int32))(m, b, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[41]))
	if o != 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	g = r<<(uint(base.I64_extend_i32_u(c<<3))%64) | f
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = p + c
	if uint32(e) < 8 {
		c = e
		f = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_mul(base.F64_convert_i64_u(int64(uint64(g)>>11)), float64(1.1102230246251565e-16))
	goto b
a:
	return
}
func Fn5014(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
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
	l = Fn5446(m, b, 9350522, 17)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 0 {
		goto b
	}
	e = Fn5458(m, b, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	Fn9438(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	Fn5546(m, b)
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
func Fn5245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, e, b, k, l, n, d, f, o, p, g, q, r, h, s, i int32
	var c int32
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	d = 2
	if l == 8 {
		f = l0 + e
	} else {
		f = 0
	}
	o = Fn9561(m, k, f, 9067766, b)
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
func Fn5421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, n, f, o, p, c, b, g, h, q, e, i, j, r, s int32
	var t, u, k float64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = Fn9493(m, 1, l<<2)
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
	Fn5441(m, l0, d, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9438(m, d)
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
	u = Fn11645(m, b)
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
func Fn5437(m *base.Module, l0 int32) {
	a := m.M
	var b, d, h, e, i, c, f, j, g, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto g
i:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn5500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn5458(m, l2, b+28)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5459(m, l2, c, j, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9438(m, c)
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
	q = Fn11301(m, p, b+8)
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
	g = Fn5463(m, b, l1, l2, l3, b)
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
func Fn5958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, e, h, i, j, k, l, d, n, o, p, q, r, f, s int32
	var t, b int32
	var u, v int64
	c = -1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[43])))
	if g != 42 {
		b = c
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[44])))
	if u != 2 {
		b = c
		goto a
	}
	e = l1 + 83024
	h = Fn5912(m, l1, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[43])))
	if j != 36 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[45])))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[44])))
	d = Fn5452(m, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if d == 0 {
		b = c
		goto a
	}
	v = Fn27937(m, d, 0, 10)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = v
	Fn9438(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = Fn5912(m, l1, e)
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
	s = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[46])))
	Fn5935(m, l0, l1, 1, s, f)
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
func Fn6215(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[41]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	Fn11869(m, e, 8491073, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn6217(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto a
	}
c:
	return
e:
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	Fn11869(m, f, 8491073, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[47]))
	if k == l {
		goto a
	}
	goto h
i:
	q = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn6054(m, b+8, l1, 1)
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
func Fn6363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c, k, l int32
	if l5 != 16 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if d&1 == 0 {
		goto b
	}
	b = 0
	Fn11869(m, b, 8689123, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return -1
b:
	f = *(*int32)(unsafe.Add(a, _consts[48]))
	if f == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if h&1 == 0 {
		goto c
	}
	Fn6315(m, 8462013)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return -1
	}
a:
	return 0
d:
	Fn6317(m, 2, 8775968)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return -1
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn11419(m, l1, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if !(c < 0) {
		*(*int32)(unsafe.Add(a, uint32(l2+l3))) = c
		return 0
	}
	Fn8924(m, 8394293, 2, 9210828, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return -1
}
func Fn6364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c, k, l int32
	if l5 != 16 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if d&1 == 0 {
		goto b
	}
	b = 0
	Fn11869(m, b, 8689123, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return -1
b:
	f = *(*int32)(unsafe.Add(a, _consts[48]))
	if f == 2 {
		goto d
	}
	if l5 == 8 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if h&1 == 0 {
		goto c
	}
	Fn6315(m, 8462013)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return -1
	}
a:
	return 0
d:
	Fn6317(m, 2, 8775968)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return -1
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn11419(m, l1, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if !(c <= 0) {
		*(*int32)(unsafe.Add(a, uint32(l2+l3))) = c
		return 0
	}
	Fn8924(m, 8587783, 2, 9211711, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return -1
}
func Fn6426(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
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
	Fn11869(m, f, 8893834, f)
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
func Fn6462(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn27955(m, f)
	a = m.M
	k = 0
	if k < j {
		goto c
	}
	l = k
d:
	b = l
e:
	c = Fn9485(m, b&-8+24)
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
func Fn6822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, c, f, l, d, n, g, o, p, q, r, s, t int32
	var u, e, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if f != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c-24)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	e = u
b:
	if e != 0 {
		goto e
	}
	h = 3
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
g:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto g
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = 0
	Fn10032(m, f, c, l, b, d, d, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch g {
	case 0:
		e = g
		goto b
	default:
	case 4:
		goto h
	}
	q = Fn11633(m, b, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = q
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11796(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
	goto b
e:
	h = 2
	goto f
}
func Fn6824(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, c, l, d, e, f, n, o, p, g int32
	_ = o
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
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = l - 12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e & 4
	if f == 0 {
		goto c
	}
	if (c^e)&2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[51]))
	o = Fn9980(m, n, 8676995, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	g = c&3 | f
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
}
func Fn6905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, b, j, d, g, k, l, n, o, p, q, r, s, t, e int32
	var h, u, v, w, c int32
	_ = n
	f = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[41]))
	if j != 0 {
		c = f
		goto a
	}
	if l2 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = d - 8
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = Fn11432(m, d, l, g, 8806858, 7, b, 2, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[41]))
	if p != 0 {
		c = f
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q == 4 {
		goto d
	}
	s = Fn11633(m, b, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = s
e:
	h = 0
	Fn11796(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = base.B2i32(h < e) - base.B2i32(e < h)
a:
	m.G0 = b + 16
	return c
c:
	v = Fn11676(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = v
		goto a
	}
b:
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	e = r
	goto e
}
func Fn6908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, b, j, d, g, k, l, n, o, p, q, r, s, t, e int32
	var h, u, v, w, c int32
	_ = n
	f = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[41]))
	if j != 0 {
		c = f
		goto a
	}
	if l2 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = d - 8
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = Fn11432(m, d, l, g, 8806858, 7, b, 2, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[41]))
	if p != 0 {
		c = f
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q == 4 {
		goto d
	}
	s = Fn11633(m, b, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = s
e:
	h = 0
	Fn11796(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = base.B2i32(h < e) - base.B2i32(e < h)
a:
	m.G0 = b + 16
	return c
c:
	v = Fn11676(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = v
		goto a
	}
b:
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	e = r
	goto e
}
func Fn6942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, s, c, t, u, v, w, x, k, y, d, b, z, l, A, i int32
	var j, n, o, p, e, q, f, r, B, C, D, E, F, g int32
	_, _ = u, D
	h = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)+244))
	u = Fn11432(m, l2, l1, t, 8584837, 11, l0, h, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[41]))
	if w != 0 {
		g = -1
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if x == 8 {
		goto d
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	C = *(*int32)(unsafe.Add(a, _consts[52]))
	D = Fn10001(m, C, 0, 8837645, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11796(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = c + 16
	return g
a:
	return 0
d:
	k = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(y)+16))
	b = *(*int32)(unsafe.Add(a, _consts[53]))
	if d == b {
		g = k
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if z&1 != 0 {
		goto f
	}
	p = d
g:
	e = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = base.B2i32(e == b)
	if e == b {
		f = q
		goto c
	}
	if e != 0 {
		p = e
		goto g
	}
	f = q
c:
	r = f
h:
	if r != 0 {
		g = k
		goto b
	}
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if l == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+288))
	i = A
	j = l - 1
j:
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	o = base.B2i32(n == b)
	if n == b {
		f = o
		goto c
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto j
	}
	f = o
	goto c
i:
	r = 0
	goto h
}
func Fn7032(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, c, e, k, l, n, o, p, q, f, r, d, s int32
	var t, g, u, v, w int32
	_, _ = p, s
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = c - 48
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	f = c - 40
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	d = 0
	s = Fn9570(m, f, r, d, d, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[56]))
	u = *(*int32)(unsafe.Add(a, uint32(g)+256))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, g, f, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-24))) = v
b:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, _consts[54]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	p = Fn10001(m, o, 0, 8871473, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7047(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn9469(m)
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
	Fn10032(m, e, r, s, b, f, f, k, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn11659(m, b)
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
func Fn7052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, l, n, C, f, o, p, q, r, D, E, g, h, F, s int32
	var i, t, b, c, G, u, H, I, v, j, w, k, d, x, J, y int32
	var K, L, N, O, e, z, P int32
	_ = D
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = Fn11575(m, l0, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if n != 0 {
		e = n
		goto a
	}
	f = 0
	o = *(*int32)(unsafe.Add(a, uint32(l-104)))
	if o == f {
		e = f
		goto a
	}
	p = l - 120
	q = o + 44
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto g
	}
	g = r
h:
	h = *(*int32)(unsafe.Add(a, uint32(q)+16))
	F = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(h+(F|g)<<2)))
	if s == -1 {
		goto i
	}
	i = s + h
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == l1 {
		k = i
		goto d
	}
	b = i
	c = t
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G != g {
		goto b
	}
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u != H {
		goto b
	}
	I = Fn27942(m, c+16, l1+16, u)
	a = m.M
	if I == 0 {
		k = b
		goto d
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == -1 {
		goto k
	}
	j = v + h
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if w != l1 {
		b = j
		c = w
		goto j
	}
	k = j
d:
	d = k
e:
	if d == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	e = N
a:
	z = e
m:
	P = m.G0
	m.G0 = P + 32
	return z
f:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
g:
	D = Fn11765(m, l1)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = E
	goto h
i:
	d = 0
	goto e
k:
	d = 0
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	J = *(*int32)(unsafe.Add(a, uint32(x)+20))
	y = *(*int32)(unsafe.Add(a, uint32(J)+60))
	if y == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	K = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	z = K
	goto m
}
func Fn7376(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, e, g, n, o, h, f, c, d, p, i, q int32
	j = m.G0
	b = j - 4096
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[57]))
	if b == 0 {
		goto d
	}
	n = Fn27955(m, e)
	a = m.M
	if 4096 < uint32(n+1) {
		goto e
	}
	o = Fn27949(m, b, e)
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
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
h:
	return
d:
	g = Fn27951(m, e)
	a = m.M
	if g != 0 {
		h = g
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 48
	f = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[58])) = 68
	f = 0
	goto a
g:
	c = Fn27955(m, b)
	a = m.M
	d = Fn9485(m, c&-8+24)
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
func Fn7460(m *base.Module, l0 int32, l1 int32) {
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
	Fn7459(m, p, 0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
func Fn7461(m *base.Module, l0 int32, l1 int32) {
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
	Fn7459(m, p, 1, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
func Fn7462(m *base.Module, l0 int32, l1 int32) {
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
	Fn7459(m, p, 2, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
func Fn7463(m *base.Module, l0 int32, l1 int32) {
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
	Fn7459(m, p, 3, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
func Fn7464(m *base.Module, l0 int32, l1 int32) {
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
	Fn7459(m, p, 4, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
	Fn7459(m, p, 5, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
	Fn7459(m, p, 6, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
	Fn7459(m, p, 7, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
	Fn7459(m, p, 8, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
	Fn7459(m, p, 9, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
	Fn7459(m, p, 10, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
	Fn7459(m, p, 11, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
	Fn7459(m, p, 12, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
	Fn7459(m, p, 13, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
	Fn7459(m, p, 14, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
	Fn7459(m, p, 15, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
	Fn7459(m, p, 16, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
	Fn7459(m, p, 17, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	Fn9525(m, f, h, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9524(m, j, j)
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
	v = Fn27955(m, c+o)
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
	l = Fn9542(m, b, k)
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
func Fn7489(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, c, i, j, f, k, l, d, n, o, e, p, q, r int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if k == 1 {
		goto e
	}
	Fn9438(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n == 1 {
		goto f
	}
	Fn9438(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if p == 1 {
		goto g
	}
	Fn9438(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
h:
	r = m.G0
	m.G0 = r + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	Fn27978(m, f)
	a = m.M
	goto b
f:
	Fn27978(m, d)
	a = m.M
	goto c
g:
	Fn27978(m, e)
	a = m.M
	goto h
}
func Fn7637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, e, i, b, j, c, k, l, n, o, f, p, d, q, g, r int32
	_ = n
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if k == 0 {
		goto c
	}
	f = c - 40
	Fn11796(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c-32))) = g
	*(*int32)(unsafe.Add(a, uint32(c-36))) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	if g&65280 != 0 {
		goto d
	}
e:
	return
b:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn9525(m, 1, b, b, b, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	n = Fn9980(m, l, 8607596, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	goto e
}
func Fn7741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c int32
	var k, l, n int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	b = Fn9102(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[60]))
	if g != -1 {
		goto d
	}
e:
	if b != 0 {
		goto f
	}
	i = Fn12051(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[60])) = i
	j = Fn12052(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[61])) = j
a:
	c = *(*int32)(unsafe.Add(a, _consts[62]))
	if c < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return
b:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
c:
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[61]))
	if h != -1 {
		goto a
	}
	goto e
f:
	k = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, _consts[60])) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*uint32)(unsafe.Add(a, _consts[63])) = uint32(l)
	n = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, _consts[62])) = n
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7764(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, d, l, e, b, f, n, g, h, i, j, o, p, q, r int32
	var s, t, u, v int32
	c = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != c {
		goto b
	}
	b = l0 + 48
	f = 9
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if n == f {
		goto c
	}
	g = 14
	h = b
	i = f
	j = 1
d:
	Fn9525(m, i, j, 0, g, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, _consts[64]))
	r = Fn11502(m, p, 8511751, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
f:
	return
b:
	d = 1
	Fn9524(m, d, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		e = 0
		g = e
		h = 0
		i = c
		j = e
		goto d
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, _consts[65])) = 1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11499(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	v = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto f
}
func Fn8012(m *base.Module) int32 {
	a := m.M
	var i, d, b, j, e, k, l, n, f, g, h int32
	var c int64
	i = *(*int32)(unsafe.Add(a, _consts[67]))
	if i == 0 {
		goto a
	}
b:
	b = Fn9477(m, 4112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	k = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int32)(unsafe.Add(a, _consts[67]))
	if l != 0 {
		h = b
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = b
	f = b
	g = 1
e:
	*(*int32)(unsafe.Add(a, _consts[68])) = g
	h = f
d:
	return h
f:
	n = *(*int32)(unsafe.Add(a, _consts[69]))
	f = n
	g = d + 1
	goto e
a:
	d = *(*int32)(unsafe.Add(a, _consts[68]))
	if d != 0 {
		goto f
	}
	goto b
c:
	return 0
}
func Fn8041(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, r, f, g, h, i, j, k, s, l, n, o, p, t int32
	var b, u, q, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(c) {
		goto c
	}
	f = 0
	if c == f {
		b = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g == 3 {
		b = 1
		goto a
	}
	h = 2
	if g == h {
		goto d
	}
	i = 1
	j = l0 + 48
	k = Fn9545(m, j, i)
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
	Fn9525(m, n, o, 0, p, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return
a:
	u = *(*int32)(unsafe.Add(a, _consts[71]))
	if b != 0 {
		goto g
	}
	q = 8
h:
	v = *(*int32)(unsafe.Add(a, uint32(u+q)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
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
	Fn9524(m, e, d)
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
	q = 140
	goto h
}
func Fn8087(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, c, h, i, j, k, l, n, o, p, q, r, d, s int32
	var t, u, v, w, b, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(g-4)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[72]))
	k = Fn9971(m, j, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = k
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
e:
	Fn9523(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[72]))
	q = Fn9971(m, p, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
	goto b
d:
	d = *(*int32)(unsafe.Add(a, _consts[72]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if s != 0 {
		goto f
	}
	v = Fn9971(m, d, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = v
	goto b
f:
	t = Fn9971(m, d, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = t
	goto b
}
func Fn8115(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[73]))
	if o != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = *(*int32)(unsafe.Add(a, _consts[74]))
	t = Fn10001(m, s, 0, 8757044, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	Fn9513(m)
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
func Fn8116(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[73]))
	if n != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, _consts[74]))
	s = Fn10001(m, r, 0, 8757044, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	Fn9513(m)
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
func Fn8128(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[73]))
	if n != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, _consts[74]))
	s = Fn10001(m, r, 0, 8757044, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	Fn9513(m)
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
func Fn8189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, l, c, d, n, f, o, g, p, q int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[75]))
	j = Fn3571(m, l0, l1, b+8, i, 1, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	g = e
c:
	p = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn2992(m, b+8, p)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 16
		return g
	}
a:
	return 0
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn9485(m, c&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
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
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(f+c))) = uint8(o)
	g = d
	goto c
d:
	base.MemoryCopy(m, f, l, c)
	goto e
}
func Fn8355(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, d, e, f, b, c, n, g, h, o, i, p, q, r int32
	var s, t, u, v int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l != 0 {
		goto c
	}
d:
	v = m.G0
	m.G0 = v + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l1 == 0 {
		goto e
	}
	d = Fn27955(m, l1)
	a = m.M
	e = 0
	if e < d {
		goto f
	}
	f = e
g:
	b = f
h:
	c = Fn9485(m, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 757932348
	g = c + 4
	if b != 0 {
		goto i
	}
j:
	h = b + 7
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(o)
	i = b + g
	p = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(p)
	q = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, r, c, h)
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
	goto d
e:
	b = 0
	goto h
f:
	f = d
	goto g
a:
	return
i:
	base.MemoryCopy(m, g, l1, b)
	goto j
}
func Fn8359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, t, I, J, h, i, K, u, j, v, c, d, L int32
	var w, N, O, x, k, y, l, e, P, Q, R, z, S, T, n, o int32
	var U, A, p, B, f, g, V, C, W, X, D, q, E, r, s, Y int32
	var Z, aa, ab int32
	_, _, _, _ = H, I, R, S
	F = m.G0
	b = F - 16
	m.G0 = b
	if l2 != 0 {
		goto j
	}
	R = 25632956
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto k
	}
	n = z
l:
	o = *(*int32)(unsafe.Add(a, _consts[78]))
	U = *(*int32)(unsafe.Add(a, _consts[79]))
	A = *(*int32)(unsafe.Add(a, uint32(o+(U|n)<<2)))
	if A == -1 {
		goto m
	}
	p = A + o
	B = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if B == l1 {
		r = p
		goto d
	}
	f = p
	g = B
n:
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if V != n {
		goto a
	}
	if g == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C != W {
		goto a
	}
	X = Fn27942(m, g+16, l1+16, C)
	a = m.M
	if X == 0 {
		r = f
		goto d
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D == -1 {
		goto o
	}
	q = D + o
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if E != l1 {
		f = q
		g = E
		goto n
	}
	r = q
d:
	s = r
e:
	if s != 0 {
		goto b
	}
f:
	Fn11565(m, l0, l1, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto g
	}
p:
	m.G0 = b + 16
	return
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	Fn11869(m, 0, 9032026, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto g
	}
	goto p
j:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G != 25632956 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Q == 0 {
		goto f
	}
	goto b
q:
	H = 25632956
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto r
	}
	h = t
s:
	i = *(*int32)(unsafe.Add(a, _consts[78]))
	K = *(*int32)(unsafe.Add(a, _consts[79]))
	u = *(*int32)(unsafe.Add(a, uint32(i+(K|h)<<2)))
	if u == -1 {
		goto t
	}
	j = u + i
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v == l1 {
		l = j
		goto h
	}
	c = j
	d = v
u:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L != h {
		goto c
	}
	if d == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != N {
		goto c
	}
	O = Fn27942(m, d+16, l1+16, w)
	a = m.M
	if O == 0 {
		l = c
		goto h
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == -1 {
		goto v
	}
	k = x + i
	y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if y != l1 {
		c = k
		d = y
		goto u
	}
	l = k
h:
	e = l
i:
	if e == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l2))) = 25632956
	goto b
r:
	I = Fn11765(m, l1)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = J
	goto s
t:
	e = 0
	goto i
v:
	e = 0
	goto i
k:
	S = Fn11765(m, l1)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = T
	goto l
m:
	s = 0
	goto e
o:
	s = 0
	goto e
g:
	return
}
func Fn8515(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, d, k, l, n, e, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	h = Fn9560(m, g, 8701652, b)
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
	m.G0 = b + 16
	return
a:
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n&8 != 0 {
		goto f
	}
	e = 24
g:
	o = *(*int32)(unsafe.Add(a, uint32(d+e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.B2i32(l&o != 0)
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto e
	}
	goto d
f:
	e = 20
	goto g
}
func Fn8551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, q, r, s, t, h, i, u, v, j, d, c, w, x int32
	var y, k, l, z, A, n int32
	var o, p, e int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b == 0 {
		goto f
	}
	g = 255
	if b == 0 {
		d = g
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != 0 {
		d = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = Fn27653(m, r, base.I64_extend_i32_s(l1), l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if 0 <= s {
		d = 0
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto g
	}
	i = Fn27625(m, h)
	a = m.M
	if b == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = v
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
d:
	d = 255
a:
	o = -1
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c == 0 {
		e = o
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w != 0 {
		e = o
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = Fn27658(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if 0 <= p {
		e = p
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto i
	}
	l = Fn27625(m, k)
	a = m.M
	if c == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	A = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = A
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
e:
	e = -1
b:
	*(*uint32)(unsafe.Add(a, uint32(l3))) = uint32(e)
	return base.I32_extend8_s(d)
f:
	return -1
c:
	return 0
g:
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 18
	j = 0
	goto h
i:
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 18
	n = 0
	goto j
}
func Fn8556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, i, j, b, f, g, h int32
	var k, l int64
	c = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if c != 0 {
		goto b
	}
	e = l1
c:
	d = Fn9493(m, l0, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	j = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if j != 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[82]))
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 67 {
		goto e
	}
f:
	l = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l + base.I64_extend_i32_u(l1)
a:
	if d != 0 {
		goto g
	}
	g = 0
h:
	if c != 0 {
		goto i
	}
	h = 0
j:
	return d + h
b:
	e = l1 + 8
	goto c
d:
	return 0
e:
	k = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = k + 1
	if f == 68 {
		goto a
	}
	goto f
g:
	g = 8
	goto h
i:
	h = g
	goto j
}
func Fn8558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, d, k, l, b, h, i, j int32
	var n, o int64
	c = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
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
	d = Fn9486(m, l0+f, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	l = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if l != 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[82]))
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
func Fn8560(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, i, j, b, f int32
	var k, g, h, l, n int64
	c = 0
	d = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if l0 == c {
		goto c
	}
	if d&1 == 0 {
		goto d
	}
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l0-4))))
	e = -8
	g = k
e:
	Fn9438(m, l0+e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto f
	}
	h = g
g:
	if d&1 == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if j != 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[82]))
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 71 {
		goto h
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n + h
a:
	return
c:
	h = 0
	goto g
d:
	e = c
	g = 0
	goto e
f:
	return
h:
	l = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = l + 1
	if f == 72 {
		goto a
	}
	goto b
	goto b
}
func Fn8582(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, k, l, n, o, p, q, d, r, s, e, t int32
	var u, v, w, f, g, x, y, z, A int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	p = *(*int32)(unsafe.Add(a, uint32(o)+180))
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 14, c, c, 1, l0+692, k, l, n, p, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	f = d
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	x = *(*int32)(unsafe.Add(a, uint32(g)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = m.G0
	m.G0 = A + 32
	return f
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, s, 4, e, 14, e, t, u, l0+120)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
	goto d
}
func Fn8662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, f, g, h, i, p, q, j, d, b, r, s, t, u, v int32
	var c, k, w, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	f = o | l1
	g = f | 696965
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto c
	}
	d = g
d:
	if h == 0 {
		c = d
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if v == 0 {
		c = d
		goto b
	}
a:
	c = d | 2048
b:
	k = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if k != 0 {
		goto e
	}
	n = c
f:
	return n
c:
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if q&1 != 0 {
		goto g
	}
	j = g
h:
	d = j
	goto d
g:
	j = f | 696997
	goto h
e:
	w = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if w != 0 {
		goto i
	}
	l = c
j:
	n = l
	goto f
i:
	l = c | 1048576
	goto j
}
func Fn8685(m *base.Module, l0 int32) int32 {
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
func Fn8688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8783(m *base.Module, l0 int32) {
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
	Fn11796(m, l+c)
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
func Fn8939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, g, d, f, j, k, l, n, o, e, p, q, h, r, s int32
	var c int32
	_ = n
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	i = m.G0
	g = 16
	d = i - g
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	f = Fn9264(m, l0+g, 8990680, 65705, l1, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if f == 0 {
		c = b
		goto a
	}
	k = Fn9138(m, f, -1073741824, d+12, 8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = s
a:
	m.G0 = d + 16
	return c
b:
	return 0
c:
	n = Fn9230(m, f, 3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if l1 == 0 {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		c = b
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if p&64 != 0 {
		c = b
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	h = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		c = b
		goto a
	}
	Fn9438(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = b
	goto a
}
func Fn8956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, c, d, o, e, f, g, h int32
	if l1 == 0 {
		goto b
	}
	if base.B2i32(l5 == 16)|base.B2i32(l5 == 32) == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 6 {
		goto c
	}
d:
	if b == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[86]))
	if k == 0 {
		goto a
	}
	l = Fn8907(m, l1+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	if l != 0 {
		h = -1
		goto f
	}
a:
	d = l2 + l3
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o != 0 {
		goto h
	}
	e = 0
i:
	f = d
	g = e
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	h = 0
f:
	return h
b:
	c = l2 + l3
	if l1 != 0 {
		d = c
		goto g
	}
	f = c
	g = 0
	goto j
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if i^1819507059|(j^26479) == 0 {
		goto a
	}
	goto d
e:
	return 0
h:
	e = l1
	goto i
}
func Fn8994(m *base.Module, l0 int32) {
	a := m.M
	var d, b, h, c, i, e, j, k, f, g int32
	d = *(*int32)(unsafe.Add(a, _consts[87]))
	if d == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if b != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[16]))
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
	c = Fn9485(m, b&-8+24)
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
func Fn9015(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, d, b, j, c, k, e, l, n, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[87]))
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if b != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	f = n
	g = 6
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = Fn9485(m, b&-8+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if b != 0 {
		goto f
	}
g:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(l)
	f = c
	g = 262
	goto e
f:
	base.MemoryCopy(m, e, j, b)
	goto g
}
func Fn9157(m *base.Module, l0 int32) {
	a := m.M
	var b, c, h, i, e, d, j, f, k, l, g, n, o, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
c:
	if b != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	d = e
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j - 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if g != 0 {
		goto h
	}
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if o == 1 {
		goto j
	}
	Fn9438(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
k:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = i
	goto e
f:
	Fn11497(m, f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto g
	}
a:
	return
h:
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto i
j:
	Fn27978(m, l0)
	a = m.M
	goto k
}
func Fn9179(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, g, j, k, d, l, n, e, o, f, p, b, q, r, h int32
	var s, t int32
	c = Fn9493(m, 1, 40)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16384
	if l0 != 0 {
		goto b
	}
c:
	d = Fn9228(m, 23125904, c, 0, 8993324)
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
	f = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	b = Fn9228(m, 23125868, e, f, 8993324)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = b
		r = *(*int32)(unsafe.Add(a, uint32(b)+84))
		h = r | 2
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
		s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
		t = s | 16
		*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(t)
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = h | 128
		return d
	}
a:
	return 0
b:
	j = Fn9494(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	goto c
}
func Fn9247(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, c, h, d, i, j, e, k, l, n, o, p, q, f, r int32
	var s, t int32
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	c = Fn11842(m, b+12, l1, l2)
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
	p = Fn9239(m, l0, d, c)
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
	Fn9438(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	e = 0
	Fn9216(m, l0, e, 8, e, 13, 8836280, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
f:
	n = Fn9231(m, l0, d, c, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
	goto g
}
func Fn9345(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn11311(m, q, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
n:
	A = 0
	goto e
b:
	J = Fn11308(m, q, d)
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
func Fn9361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn9361(m, l0, l1, l2, D)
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
func Fn9396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, d, f, j, k, l, b, g, n, o, p, q, r, h int32
	var i float64
	c = 0
	if l1 == 14 {
		goto d
	}
	e = c
e:
	if l1 == 13 {
		goto f
	}
	d = e
g:
	if d != 0 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if p != 5 {
		goto b
	}
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(i, i) != 0 {
		goto b
	}
	return -1
d:
	e = 8569
	goto e
f:
	d = 8568
	goto g
h:
	switch l1 - 13 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	if l1 != 52 {
		b = c
		goto a
	}
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	b = base.B2i32(l == 5)
a:
	g = b
k:
	if g != 0 {
		goto l
	}
	n = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	return n
i:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if f == 6 {
		b = c
		goto a
	}
	if uint32(f) < 4 {
		b = 1
		goto a
	}
	j = Fn9863(m, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		g = j ^ 1
		goto k
	}
c:
	return 0
l:
	return -1
b:
	q = Fn11659(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != 0 {
		goto m
	}
	h = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	return 0
m:
	h = 3
	goto n
}
func Fn9437(m *base.Module, l0 int32) {
	a := m.M
	var b, d, h, e, i, c, f, j, g, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto g
i:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn9480(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, i, c, j, d, k, l int32
	b = *(*int32)(unsafe.Add(a, _consts[71]))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if b == h {
		goto c
	}
	Fn9435(m, 8903246)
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
	Fn9435(m, 9238065)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i - 8
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l0 == c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j ^ (l0 + 4 ^ (int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(d)%32)) ^ base.I32_rotr(c, d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	return
}
func Fn9483(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, i, c, j, d, k, l int32
	b = *(*int32)(unsafe.Add(a, _consts[71]))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if b == h {
		goto c
	}
	Fn9435(m, 8903246)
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
	Fn9435(m, 9238065)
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
func Fn9510(m *base.Module) int32 {
	a := m.M
	var c, b, j, k, l, n, o, p, d, e, f, g, h, q, r, i int32
	c = 0
	b = *(*int32)(unsafe.Add(a, _consts[71]))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto b
	}
	d = c
	e = c
	f = c
	g = c
	h = c
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	q = Fn9439(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if e != 0 {
		goto a
	}
	if d != 0 {
		goto a
	}
	if f == 0 {
		i = c
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	i = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	return q
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+224))
	l = *(*int32)(unsafe.Add(a, uint32(b)+220))
	n = *(*int32)(unsafe.Add(a, uint32(b)+216))
	o = *(*int32)(unsafe.Add(a, uint32(b)+208))
	p = *(*int32)(unsafe.Add(a, uint32(b)+212))
	d = p
	e = n
	f = o
	g = l
	h = k
	goto c
d:
	return 0
}
func Fn9576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	E = Fn11302(m, o, D, b+8)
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
	G = Fn11292(m, o, l1, l2, b+8)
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
func Fn9604(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, s, j, d, k, e, c, b, t, l, n, f, g, u, v int32
	var o, p, w, x, y, z, q, r int32
	_ = x
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == h {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[88]))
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
	c = Fn27955(m, k)
	a = m.M
	b = Fn9485(m, c&-8+24)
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
	x = Fn11308(m, j, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn9438(m, b)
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[89]))))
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
func Fn9621(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l int32
	_ = j
	c = m.G0
	b = c - 16
	m.G0 = b
	switch l1 - 3 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[88]))
	j = Fn11310(m, i, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
g:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn11863(m, 2, 9252329, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto g
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 1953069157 {
		goto b
	}
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if f^1852796003|(g^101) != 0 {
		goto a
	}
	goto b
d:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	if d^26980|(e^101) == 0 {
		goto b
	}
	goto a
c:
	return
}
func Fn9627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, b, f, k, g, d, l, n, o, p, h, i int32
	var q, j int64
	c = 0
	e = *(*int32)(unsafe.Add(a, _consts[90]))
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
	l = Fn9559(m, l0, c, d, 0, l2, l3)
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
func Fn9639(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, j, b, c, k, f, g, l, h, i, n, d, o, p int32
	_ = o
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	c = Fn9485(m, l2&-8+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	if l2 != 0 {
		goto c
	}
d:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+f))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	l = *(*int32)(unsafe.Add(a, _consts[90]))
	h = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if h == g {
		d = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i == 0 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = int32(uint32(n) >> 31)
a:
	o = Fn9630(m, l0, b, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 16
		return
	}
b:
	return
c:
	base.MemoryCopy(m, f, l1, l2)
	goto d
}
func Fn9647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, b, h, c, d, i, j, k, l, n, e, o int32
	_ = f
	f = 25636348
	g = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = l0
	b = Fn9485(m, l3&-8+24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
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
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(a, uint32(i)+44))
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, l1, b, d)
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
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[91])) = g
	return
a:
	return
c:
	base.MemoryCopy(m, c, l2, l3)
	goto d
}
func Fn9664(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, d, g, e, h, i, f, b, k, c int32
	j = *(*int32)(unsafe.Add(a, _consts[92]))
	d = *(*int32)(unsafe.Add(a, _consts[93]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 24 <= uint32(g-e) {
		goto a
	}
	h = 40
	i = g - d
	if uint32(i) <= uint32(h) {
		goto b
	}
	f = i
c:
	b = Fn9485(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[93])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	c = b + 16
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = 64
	return c
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 24
	c = e
	goto e
b:
	f = h
	goto c
d:
	return 0
}
func Fn9674(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, d, g, e, h, i, f, b, l, c, j, n int32
	k = l0
	d = *(*int32)(unsafe.Add(a, _consts[93]))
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
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[93])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	c = b + 16
e:
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(j)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	n = *(*int32)(unsafe.Add(a, _consts[92]))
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
func Fn9721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, x, b, o, y, c, z, A, p, d, e, f, B, q, g, h int32
	var i, r, s, t, j, u, k, v, w, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n != 0 {
		goto d
	}
e:
	l = 0
b:
	return l
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = x
	o = n << 4
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if y == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == l1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z != A {
		goto a
	}
	p = 1
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == e {
		l = p
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != B {
		goto a
	}
	q = 16
	g = 0
	if f == g {
		k = g
		goto c
	}
	h = d + q
	i = e + q
	r = f
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if s == t {
		goto h
	}
	k = s - t
c:
	if k == 0 {
		l = p
		goto b
	}
a:
	v = 16
	w = o - v
	if w != 0 {
		b = b + v
		o = w
		goto f
	}
	goto e
h:
	j = 1
	u = r - j
	if u != 0 {
		h = h + j
		i = i + j
		r = u
		goto g
	}
	k = g
	goto c
}
func Fn9893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, x, h, i, j, y, k, z, f, l, n, c, A, B, o int32
	var p, q, C, r, D, g, s, t, E, u, d, F, v, e, G int32
	b = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < b {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(h) < uint32(i) {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h - i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto e
	}
f:
	e = 1
a:
	G = m.G0
	m.G0 = G + 32
	return e
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = 8
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = z + k
	l = j
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 7 <= uint32(n) {
		goto h
	}
i:
	v = l - 1
	if v != 0 {
		f = f + (y<<1&k ^ 24)
		l = v
		goto g
	}
	goto f
h:
	if n != 7 {
		e = b
		goto a
	}
	c = 0
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < c {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(o) < uint32(p) {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o - p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q != 0 {
		goto k
	}
l:
	d = 1
b:
	F = m.G0
	m.G0 = F + 32
	if d == 0 {
		e = b
		goto a
	}
	goto i
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 8
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = D + r
	s = q
m:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 7 <= uint32(t) {
		goto n
	}
c:
	u = s - 1
	if u != 0 {
		g = g + (C<<1&r ^ 24)
		s = u
		goto m
	}
	goto l
n:
	if t != 7 {
		d = c
		goto b
	}
	E = Fn9893(m, l0, l1)
	a = m.M
	if E == 0 {
		d = c
		goto b
	}
	goto c
	goto c
}
func Fn9936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[94]))
	if uint32(b) <= uint32(i) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[95]))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn9904(m, b+8, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9905(m, j, b+8, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l2 == 18 {
		goto d
	}
	f = 0
	p = Fn9900(m, l0, 51, b+8, f)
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
	Fn9876(m)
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
	n = Fn9900(m, l0, 52, b+8, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = e
	goto b
}
func Fn9981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, i, d, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	_ = g
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[96]))
	if l0 != 0 {
		goto c
	}
	c = f
d:
	g = Fn9569(m, b+16, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
f:
	if l2 != 0 {
		goto g
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9975(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + 32
	return u
c:
	c = l0
	goto d
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i&64 != 0 {
		goto h
	}
	d = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, _consts[97]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+112))
	Fn9644(m, c, j, l, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto f
h:
	d = 6
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, _consts[97]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+108))
	Fn9644(m, c, o, q, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, c, d, l, e, n, f, o int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = Fn10075(m, h, 0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if k&-256 == 2147483392 {
		goto c
	}
	d = 8192
d:
	Fn11863(m, d, 9030266, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto e
	}
	Fn9438(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
c:
	d = 16384
	goto d
e:
	Fn27978(m, c)
	a = m.M
	goto a
}
func Fn10383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, c, d, j, k, e, l, f, n, o, p, g, q int32
	var r, s int64
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j == 10 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = d
a:
	return l1 + 28
b:
	r = *(*int64)(unsafe.Add(a, uint32(d)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	f = l - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9481(m, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
	return 0
}
func Fn10405(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10389(m, l0+j, f, g, l1, l0)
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
	Fn11795(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	return w + 56
c:
	Fn10097(m, d, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		f = 25636024
		goto d
	}
a:
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	g = p
	goto f
}
func Fn10420(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn10419(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	return p
}
func Fn10490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, i, j, k, l, b, n, o, d, e, p, f, q, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn10116(m, l0+4, j, c+12, k+l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	if b == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = o
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		p = *(*int32)(unsafe.Add(a, uint32(d)+4))
		f = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		if f&65280 != 0 {
			q = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
		} else {
		}
		g = l1 + 28
	}
	m.G0 = c + 16
	return g
}
func Fn10520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, i, d, j, k, l, n, o, b, p, q, r, s, e int32
	var t, f, u, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = Fn11256(m, int32(uint32(h)>>2))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = l0 + g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if j&2 != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + o
	p = Fn11300(m, n, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	Fn10086(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	f = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	return w + 28
a:
	return 0
d:
	Fn11264(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, h, i, b, j, k, c, l, n, e, o, p, f int32
	var q, r int64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	q = *(*int64)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = h + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k != 10 {
		goto a
	}
	f = l1
b:
	return f + 28
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = Fn9460(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn11863(m, 8, 8870537, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = p
		goto b
	}
c:
	return 0
}
func Fn10754(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, b, h, i, e, j, f, k, l, n, o int32
	var p int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11863(m, 8, 8870582, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = Fn9460(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 111669149697
	p = *(*int64)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if j == e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
b:
	Fn10755(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn10483(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
}
func Fn10762(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10761(m, r, d)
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
	Fn11795(m, w)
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
	Fn11869(m, e, 8757181, e)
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
func Fn10835(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11795(m, E)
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
	u = *(*int32)(unsafe.Add(a, _consts[98]))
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
	x = *(*int32)(unsafe.Add(a, _consts[99]))
	if x-1 == b {
		goto l
	}
m:
	goto i
j:
	Fn11276(m, b)
	a = m.M
	goto k
l:
	f = 0
	if b == f {
		i = f
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[98]))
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
	*(*int32)(unsafe.Add(a, _consts[99])) = i
	goto m
o:
	i = g
	goto d
g:
	return 0
}
func Fn10888(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[100]))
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
	D = Fn27942(m, d+16, b+16, s)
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
	I = Fn11377(m, j, v, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, _consts[41]))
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
func Fn10922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, i, j, e, k, l, f, n, b, o, g, p, q, r int32
	var s int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + h
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == -1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+68))
	e = j + d*28
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if k&6 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = l0 + l
	Fn11796(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	return s + 28
a:
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q&-1008 != 0 {
		goto b
	}
	Fn11207(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto e
f:
	Fn11591(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, d, i, j, k, l, n, e, o, p, q, r int32
	var s, t, u int32
	_ = g
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + f
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != -1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[41])) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+68))
	s = base.I32_div_s(l1-r, int32(28))
	t = Fn10903(m, l0, l1, p, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return t
a:
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[101]))
	d = h - 1
	*(*int32)(unsafe.Add(a, _consts[101])) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if d == 0 {
		goto c
	}
d:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if k == 1 {
		goto e
	}
	e = 28
	return j + c*e + e
c:
	*(*int32)(unsafe.Add(a, _consts[101])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto d
e:
	l = Fn10119(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
b:
	return 0
}
func Fn11005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, k, l, d, n, o, b, p, q, e, r int32
	var s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto a
	}
	Fn11863(m, 8192, 8909587, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p&64 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
	e = 262
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	r = *(*int32)(unsafe.Add(a, _consts[41]))
	if r != 0 {
		goto e
	}
	return l1 + 28
a:
	c = 0
	Fn11869(m, c, 8513740, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+i)+8)) = 0
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		return j
	}
b:
	return 0
c:
	e = 6
	goto d
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	return s
}
func Fn11327(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, k, c, d, l, h, n, e, f, o, i, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j&4 != 0 {
		goto c
	}
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return
b:
	g = b
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = 0
	f = n + 8
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o != 0 {
		g = e
		goto a
	}
	i = e + 1
	if b != i {
		e = i
		f = f + 24
		goto e
	}
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 0
	d = k + 8
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l != 0 {
		g = c
		goto a
	}
	h = c + 1
	if b != h {
		c = h
		d = d + 16
		goto g
	}
	goto b
c:
	if b != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
}
func Fn11447(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, d, c, e, k, l, n, o, f, p, q, r, b int32
	var s, t, u, v, w int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if c == 0 {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if l != 0 {
		b = c
		goto c
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if f == 0 {
		b = c
		goto c
	}
	m.T0[f].(func(*base.Module, int32))(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[41]))
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+48))
	b = r
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	m.T0[u].(func(*base.Module, int32))(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	w = m.G0
	m.G0 = w + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	return
f:
	e = 0
	Fn11869(m, e, 8893921, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11448(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
f:
	e = 0
	Fn11869(m, e, 8893921, e)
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
func Fn11482(m *base.Module) int32 {
	a := m.M
	var d, i, b, j, k, e, l, n, c, f, o, g, p, q, r, s int32
	var t, u, v, h int32
	_, _, _ = j, r, u
	d = 0
	i = m.G0
	b = i - 288
	m.G0 = b
	j = 25640760
	k = *(*int32)(unsafe.Add(a, _consts[103]))
	if base.B2i32(k == d) == 0 {
		goto c
	}
	h = d
d:
	m.G0 = b + 288
	return h
c:
	e = *(*int32)(unsafe.Add(a, _consts[103]))
	if e <= 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[104]))
	n = *(*int32)(unsafe.Add(a, _consts[105]))
	c = l + n*(e-1)
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	g = Fn27917(m, b+32, 256, 9267547, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[92]))
	if q != f {
		goto g
	}
b:
	t = *(*int32)(unsafe.Add(a, _consts[106]))
	u = Fn9980(m, t, b+32, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = -1
	goto d
e:
	c = 0
	goto f
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	r = Fn27917(m, b+32+g, 256-g, 8957236, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11515(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, e, b, f, l, n, c, g, d, h, i, o, p, q, r int32
	var s int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto b
	}
	e = l0
c:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto d
	}
	f = b + 8
	l = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, f, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		e = b
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
		goto e
	}
	g = l0
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	if d != 0 {
		goto g
	}
	h = l0
h:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto i
	}
j:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if p != 0 {
		goto k
	}
	Fn9438(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r - 1
d:
	s = m.G0
	m.G0 = s + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	g = c
	goto f
g:
	h = d
	goto h
i:
	m.T0[i].(func(*base.Module, int32))(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto j
k:
	Fn27978(m, b)
	a = m.M
	goto l
}
func Fn11558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, c, j, k, l, n, o int32
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn11863(m, 8192, 8912444, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = i - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11591(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[41]))
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn11869(m, 0, 9031985, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return base.B2i32(c != 0)
a:
	return 0
}
func Fn11815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, c, l, b, d, n, e, o, p, q, f, r, s, g, h int32
	var i, t int32
	j = 25637248
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[24])) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if c != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	t = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (t - i) >> 4
	return
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	b = l
	d = c * 24
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if n != 0 {
		goto d
	}
e:
	g = 24
	h = d - g
	if h != 0 {
		b = b + g
		d = h
		goto c
	}
	goto b
d:
	e = *(*int32)(unsafe.Add(a, _consts[24]))
	o = *(*int32)(unsafe.Add(a, _consts[25]))
	if e == o {
		goto f
	}
	f = e
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	r = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 13
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = s + 16
	goto e
f:
	Fn11217(m, j)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[24]))
		f = q
		goto g
	}
	return
}
func Fn11824(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, f, i, j, z, k, l, A, B, c, n, d int32
	var o, C, D, E, p, F, q, G, r, s, e, H, I, t, g, h int32
	var u, J int32
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	x = Fn9560(m, w, 8389964, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i == 10 {
		goto g
	}
	k = f
	l = i
h:
	if l&255 != 8 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = B - 48
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	d = int32(uint32(n) >> 3)
	o = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C&4 != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+(G|d)<<2)))
	if r == -1 {
		g = o
		goto c
	}
	s = r
k:
	e = s + q
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if H != d {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if I != 0 {
		goto d
	}
	h = e
e:
	if h == 0 {
		goto b
	}
	u = 1
	Fn11810(m, n, c|u, u)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = z
	goto h
i:
	Fn11871(m, 8491377, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	h = g
	goto e
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d) < uint32(D) {
		goto l
	}
m:
	h = 0
	goto e
l:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = E + d<<4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if F != 0 {
		g = p
		goto c
	}
	goto m
f:
	g = o
	goto c
d:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != -1 {
		s = t
		goto k
	}
	goto f
	goto f
}
func Fn12004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, d, o, f, g, h, p, e, b, q, r, i, s, j, k, t int32
	var u, l, c int32
	n = m.G0
	d = n - 160
	m.G0 = d
	if l0 < 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[107]))
	if o <= l0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[108]))
	if f == 0 {
		goto f
	}
	g = f + l0*20
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= h {
		e = h
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if p != 1 {
		e = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 8
	e = -1
c:
	b = e
b:
	if b < 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[109]))
	if b < q {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[58])) = 57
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
	j = -1
	k = Fn12005(m, l1, l2, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto k
	}
	if k < 0 {
		c = j
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	l = m.Gophper.Sock_connect(m, b, d, k, u)
	a = m.M
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = l
	c = j
	goto a
h:
	r = *(*int32)(unsafe.Add(a, _consts[110]))
	i = r + b*12
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if s != 0 {
		goto j
	}
	goto i
k:
	return 0
l:
	c = 0
	goto a
}
func Fn12020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, e, f, g, q, c, b, r, s, t, u, h, i, j, k, l int32
	var n, o, d int32
	if l0 < 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[107]))
	if p <= l0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, _consts[108]))
	if e == 0 {
		goto g
	}
	f = e + l0*20
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= g {
		c = g
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if q != 1 {
		c = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 8
	c = -1
c:
	b = c
a:
	if b < 0 {
		d = -1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[109]))
	if b < r {
		goto h
	}
i:
	if uint32(l1-4) < 4294967293 {
		i = 28
		goto d
	}
	u = m.Wasi_snapshot_preview1.Sock_shutdown(m, b, l1)
	a = m.M
	h = u & 65535
	if h != 0 {
		i = h
		goto d
	}
	j = 0
j:
	return j
b:
	return d
e:
	b = l0
	goto a
f:
	b = l0
	goto a
g:
	b = l0
	goto a
k:
	k = 2
	if l1 == k {
		goto l
	}
	l = 3
m:
	if l1 == 1 {
		goto n
	}
	n = l
o:
	o = m.Gophper.Sock_shutdown(m, b, n)
	a = m.M
	if o == 0 {
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = o
	d = -1
	goto b
h:
	s = *(*int32)(unsafe.Add(a, _consts[110]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+b*12))))
	if t != 0 {
		goto k
	}
	goto i
d:
	*(*int32)(unsafe.Add(a, _consts[58])) = i
	j = -1
	goto j
l:
	l = k
	goto m
n:
	n = 1
	goto o
}
func Fn12050(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, j, b, f, k, l, c, d, g, h, i int32
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	f = Fn12044(m, b+8, l0, e, e, l1, l2)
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
				Fn27720(m, i)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, _consts[58])) = 0 - d
				if d == -27 {
					continue
				}
				Fn27720(m, 127)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[58])) = f
		m.G0 = b + 16
		return
	}
}
func Fn12063(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[57]))
	if f == 0 {
		goto c
	}
	k = Fn27955(m, d)
	a = m.M
	if 4096 < uint32(k+1) {
		goto d
	}
	l = Fn27949(m, f, d)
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
	n = Fn27917(m, b+16, 4096, 8561871, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	c = b + 16
a:
	p = Fn27955(m, c)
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
	g = Fn27951(m, d)
	a = m.M
	if g != 0 {
		h = g
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 48
	e = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, _consts[58])) = 68
	e = 0
	goto b
f:
	return
g:
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = t
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = r | s&61440
	goto h
}
func Fn12123(m *base.Module, l0 int32) {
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
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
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
func Fn12153(m *base.Module, l0 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn12153(m, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto f
	}
a:
	return
g:
	l = *(*int32)(unsafe.Add(a, _consts[15]))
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
	o = *(*int32)(unsafe.Add(a, _consts[15]))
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
func Fn12192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, e, c, j, d, g, b, h, i int32
	_ = j
	if l3 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	j = base.B2i32(e < c)
	if e < c {
		goto b
	}
	d = c
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	if e < c {
		goto d
	}
	g = c
e:
	if 0 < d {
		goto f
	}
g:
	return g
a:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	return f
b:
	d = e
	goto c
d:
	g = -3
	goto e
f:
	b = 0
h:
	h = int32(*(*int8)(unsafe.Add(a, uint32(b+l3))))
	if h < 0 {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(b+l1))) = uint8(h)
	i = b + 1
	if uint32(l3+i) < uint32(d+l3) {
		b = i
		goto h
	}
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	return -2
}
func Fn12315(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, d, b, e, k, f, g int32
	if l0 == 0 {
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h != 0 {
		if l0 == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
			c = l1 & 256
			*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(c)>>8) == 0)
			i = *(*int32)(unsafe.Add(a, uint32(l0)+360))
			*(*int32)(unsafe.Add(a, uint32(l0)+360)) = i&6889572 | l1&74000869
			if c != 0 {
				j = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*int32)(unsafe.Add(a, uint32(j)+72)) = 8811
			} else {
			}
			if l1&524288 == 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l0)+296))
				if d == 0 {
				} else {
					Fn12155(m, d, 0)
					a = m.M
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
		}
		return
	}
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = l1 & b
	e = int32(uint32(l1) >> (uint(b) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e & b
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = int32(uint32(l1)>>7) & b
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = int32(uint32(l1)>>4) & b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = k&8087648 | l1&133921791
	f = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = e&6 | int32(uint32(l1)>>24)&f
	g = l1 ^ -1
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = int32(uint32(g)>>12) & b
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = int32(uint32(g)>>(uint(f)%32)) & b
	return
}
func Fn12329(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var l, b, i, g, j, a, n, k, d, e, f, o, h, p int32
	l = m.G0
	b = l - 32
	m.G0 = b
	i = 3
	g = 1
	switch l1 - g {
	case 0:
		goto d
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		j = 8782231
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 17:
		goto l
	case 18:
		goto m
	case 19:
		goto n
	case 20:
		goto o
	case 22:
		goto p
	case 23:
		goto q
	case 24:
		goto r
	case 31:
		goto s
	case 32:
		goto t
	case 33:
		goto u
	case 35, 36:
		goto v
	case 37:
		goto w
	case 38:
		goto x
	case 42:
		goto y
	case 43:
		goto z
	case 45:
		goto A
	case 47:
		goto B
	case 48:
		goto C
	case 49:
		goto D
	case 50:
		goto E
	case 51:
		goto F
	case 53:
		goto G
	case 54:
		goto H
	case 55:
		goto I
	case 56:
		goto J
	case 58:
		goto K
	case 59:
		goto L
	case 60:
		goto M
	case 61:
		goto N
	case 63:
		goto O
	case 66:
		goto P
	case 68:
		goto Q
	case 69:
		goto R
	case 70:
		goto S
	case 72:
		goto T
	case 73:
		goto U
	case 74:
		goto V
	case 77:
		goto W
	case 78:
		goto X
	case 79:
		goto Y
	case 80:
		goto Z
	case 81:
		goto aa
	case 82:
		goto ab
	case 83:
		goto ac
	case 84:
		goto ad
	case 85:
		goto ae
	case 87:
		goto af
	case 88:
		goto ag
	case 91:
		goto ah
	case 94:
		goto ai
	case 95:
		goto aj
	case 109:
		goto ak
	case 113:
		goto al
	case 114:
		goto b
	case 115:
		goto am
	case 116:
		goto an
	case 117:
		goto ao
	default:
	}
	switch l1 - 1500 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto au
	case 6:
		goto av
	case 7:
		goto aw
	case 8:
		goto ax
	case 9:
		goto ay
	case 10:
		goto az
	case 11:
		goto aA
	case 12:
		goto aB
	case 13:
		goto aC
	case 14:
		goto aD
	case 15:
		goto b
	case 16:
		goto aE
	case 17:
		goto aF
	case 18:
		goto aG
	case 19:
		goto aH
	case 20:
		goto aI
	case 21:
		goto aJ
	case 22:
		goto aK
	case 23:
		goto aL
	case 24:
		goto aM
	case 25:
		goto aN
	case 26:
		goto aO
	case 27:
		goto aP
	case 28:
		goto aQ
	case 29:
		goto aR
	case 30:
		goto aS
	case 31:
		goto aT
	case 32:
		goto aU
	case 33:
		goto aV
	case 34:
		goto aW
	case 35:
		goto aX
	case 36:
		goto aY
	case 37:
		goto aZ
	case 38:
		goto a0
	case 39:
		goto a1
	case 40:
		goto a2
	case 41:
		goto a3
	case 42:
		goto a4
	case 43:
		goto a5
	case 44:
		goto a6
	case 45:
		goto a7
	case 46:
		goto a8
	case 47:
		goto a9
	case 48:
		goto ba
	case 49:
		goto bb
	case 50:
		goto bc
	case 51:
		goto bd
	case 52:
		goto be
	case 53:
		goto bf
	case 54:
		goto bg
	case 55:
		goto bh
	case 56:
		goto bi
	case 57:
		goto bj
	default:
	}
e:
	j = 8847984
h:
	a = j
a:
	if l0 == 0 {
		d = i
		e = g
		goto c
	}
	n = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if n == 0 {
		d = i
		e = g
		goto c
	}
	if l1 == 32 {
		goto bk
	}
	k = 3
bl:
	d = k
	e = 5
c:
	if l2 == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = a
	h = 0
	Fn12326(m, l0, e, l1, d, l2, h, h, h, 9312218, b+16)
	c = m.M
	p = m.ExcPending
	if p != 0 {
		goto bn
	}
bo:
	m.G0 = b + 32
	return
bj:
	a = 8704451
	goto a
bi:
	a = 8403380
	goto a
bh:
	a = 8796871
	goto a
bg:
	a = 8796945
	goto a
bf:
	a = 8719826
	goto a
be:
	a = 8913087
	goto a
bd:
	a = 8907313
	goto a
bc:
	a = 8484498
	goto a
bb:
	a = 8590991
	goto a
ba:
	a = 8710124
	goto a
a9:
	a = 8436728
	goto a
a8:
	a = 8591069
	goto a
a7:
	a = 8590796
	goto a
a6:
	a = 8589328
	goto a
a5:
	a = 8392755
	goto a
a4:
	a = 8721439
	goto a
a3:
	a = 8437914
	goto a
a2:
	a = 8511675
	goto a
a1:
	a = 8722333
	goto a
a0:
	a = 8698073
	goto a
aZ:
	a = 8843456
	goto a
aY:
	a = 8816206
	goto a
aX:
	a = 8897885
	goto a
aW:
	a = 8510638
	goto a
aV:
	a = 8659806
	goto a
aU:
	a = 8902004
	goto a
aT:
	a = 8391051
	goto a
aS:
	a = 8396211
	goto a
aR:
	a = 8903988
	goto a
aQ:
	a = 8872648
	goto a
aP:
	a = 8874390
	goto a
aO:
	a = 8838796
	goto a
aN:
	a = 8588863
	goto a
aM:
	a = 8395825
	goto a
aL:
	a = 8872672
	goto a
aK:
	a = 8698000
	goto a
aJ:
	a = 8750773
	goto a
aI:
	a = 8736022
	goto a
aH:
	a = 8533634
	goto a
aG:
	a = 8547728
	goto a
aF:
	a = 8396337
	goto a
aE:
	a = 8588482
	goto a
aD:
	a = 8711800
	goto a
aC:
	a = 8510551
	goto a
aB:
	a = 8843851
	goto a
aA:
	a = 8510759
	goto a
az:
	a = 8501018
	goto a
ay:
	a = 8590169
	goto a
ax:
	a = 8934476
	goto a
aw:
	a = 8543642
	goto a
av:
	a = 8927668
	goto a
au:
	a = 8394596
	goto a
at:
	a = 8848283
	goto a
as:
	a = 8582861
	goto a
ar:
	a = 8838233
	goto a
aq:
	a = 8929579
	goto a
ap:
	a = 8592251
	goto a
k:
	a = 8601802
	goto a
s:
	a = 8762507
	goto a
an:
	a = 8392786
	goto a
am:
	a = 8551947
	goto a
b:
	a = 8464191
	goto a
al:
	a = 8934763
	goto a
Z:
	a = 8762168
	goto a
ak:
	a = 8750872
	goto a
aj:
	a = 8669475
	goto a
ae:
	a = 8720911
	goto a
ad:
	a = 8935852
	goto a
g:
	a = 8464673
	goto a
f:
	a = 8391071
	goto a
W:
	a = 9265304
	goto a
X:
	a = 8826196
	goto a
t:
	a = 9286225
	goto a
u:
	a = 9271275
	goto a
V:
	a = 9268582
	goto a
U:
	a = 8880471
	goto a
M:
	a = 8907543
	goto a
p:
	a = 9268599
	goto a
aa:
	a = 8817123
	goto a
J:
	a = 8907029
	goto a
I:
	a = 8917191
	goto a
K:
	a = 8915280
	goto a
ai:
	a = 8906663
	goto a
L:
	a = 8481132
	goto a
ao:
	a = 8481272
	goto a
ab:
	a = 8906954
	goto a
T:
	a = 9268569
	goto a
o:
	a = 8481211
	goto a
H:
	a = 8907108
	goto a
G:
	a = 8907146
	goto a
Q:
	a = 8906991
	goto a
F:
	a = 8907068
	goto a
E:
	a = 8660290
	goto a
P:
	a = 8660250
	goto a
D:
	a = 8660208
	goto a
ah:
	a = 8895295
	goto a
ac:
	a = 8917005
	goto a
C:
	a = 8660751
	goto a
B:
	a = 8806536
	goto a
O:
	a = 8826742
	goto a
A:
	a = 8825374
	goto a
Y:
	a = 9235406
	goto a
S:
	a = 8753033
	goto a
R:
	a = 8753184
	goto a
N:
	a = 8460261
	goto a
z:
	a = 8907211
	goto a
y:
	a = 8907181
	goto a
w:
	a = 8538880
	goto a
x:
	a = 8907287
	goto a
af:
	a = 8481169
	goto a
v:
	a = 8907258
	goto a
ag:
	a = 8626288
	goto a
r:
	a = 9268624
	goto a
q:
	a = 8825789
	goto a
n:
	a = 8745530
	goto a
m:
	a = 8745492
	goto a
l:
	a = 8464618
	goto a
d:
	a = 8590594
	goto a
j:
	a = 8783238
	goto a
i:
	a = 8782266
	goto a
bk:
	k = 2
	goto bl
bm:
	*(*int32)(unsafe.Add(c, uint32(b))) = a
	f = 0
	Fn12326(m, l0, e, l1, d, f, f, f, f, 9313814, b)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		goto bo
	}
bn:
	return
}
func Fn12397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, h, i, k, j, l, f, g, n, o, e int32
	b = 0
	if l0 == b {
		e = b
		goto a
	}
	if l3 < 0 {
		e = b
		goto a
	}
	if l1 == 0 {
		goto b
	}
	c = Fn27955(m, l0)
	a = m.M
	d = Fn27955(m, l1)
	a = m.M
	if uint32(-2-d) <= uint32(c) {
		e = b
		goto a
	}
	h = c + d + 2
	if uint32(h) <= uint32(l3) {
		goto c
	}
	i = 0
d:
	if i == 0 {
		goto e
	}
	f = l2
f:
	if d != 0 {
		goto g
	}
h:
	g = f + d
	n = 58
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(n)
	if c != 0 {
		goto i
	}
j:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c+1))) = uint8(o)
	e = f
a:
	return e
b:
	return l0
c:
	i = l2
	goto d
e:
	k = *(*int32)(unsafe.Add(a, _consts[113]))
	j = m.T0[k].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto k
	}
	if j == 0 {
		e = b
		goto a
	}
	f = j
	goto f
k:
	return 0
g:
	base.MemoryCopy(m, f, l1, d)
	goto h
i:
	base.MemoryCopy(m, g+1, l0, c)
	goto j
}
func Fn12416(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, i, a, j, d, e, k, l, n, f, g, o, p, h int32
	c = 0
	i = *(*int32)(unsafe.Add(b, _consts[113]))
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
	d = 9210684
e:
	e = Fn12622(m, d)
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
	g = 25496368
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
	l = *(*int32)(unsafe.Add(b, _consts[114]))
	if l == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(b, _consts[115]))
	if n == 0 {
		goto i
	}
	f = a
	g = 25695204
	goto g
h:
	return a
i:
	return a
}
func Fn12432(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, h, d, i, j, k, l, n int32
	var c int64
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[113]))
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 11
	i = *(*int32)(unsafe.Add(a, _consts[114]))
	if i == d {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[115]))
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	n = m.G0
	m.G0 = n + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn12468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12517(m *base.Module, l0 int32) int32 {
	d := m.M
	var e, a, f, g, h, b, c int32
	e = 1
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if 9 < uint32((f-48)&255) {
		c = e
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
	if 9 < uint32((g-48)&255) {
		b = a + 1
		goto a
	}
	if f == 48 {
		c = e
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(d, uint32(a)+2)))
	if 9 < uint32((h-48)&255) {
		b = a + 2
		goto a
	}
	switch f - 49 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = e
	}
b:
	return c
a:
	*(*int32)(unsafe.Add(d, uint32(l0))) = b
	c = 0
	goto b
d:
	if uint32(g) <= 52 {
		b = a + 3
		goto a
	}
	if g != 53 {
		c = e
		goto b
	}
	b = a + 3
	goto a
c:
	b = a + 3
	goto a
}
func Fn12733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, c, d, n, o, p, e, f, g, h, q, r int32
	var s int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if b != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if c != 0 {
		goto d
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.T0[b].(func(*base.Module, int32, int32))(m, k, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto a
	}
e:
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch p - 4 {
	case 0, 19:
		goto f
	default:
	}
	if d == 1 {
		goto g
	}
	g = 4
h:
	h = g
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, n, o, h, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	goto a
f:
	e = 1
	if d == e {
		goto j
	}
	f = 2
k:
	h = f
	goto i
j:
	f = e
	goto k
g:
	g = 3
	goto h
}
func Fn12742(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn12463(m, l2, k, 1)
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
	Fn12720(m, l1, q, b, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn12410(m, b)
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
	Fn12720(m, l1, i, l2, e, e)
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
	Fn12202(m, d, d, d, 1, d)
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
	Fn12202(m, c, c, c, 1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
g:
	Fn12324(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12756(m *base.Module, l0 int32) int32 {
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
	t = Fn12470(m, s)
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
func Fn12913(m *base.Module, l0 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[15]))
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
	l = *(*int32)(unsafe.Add(a, _consts[15]))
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
	s = *(*int32)(unsafe.Add(a, _consts[15]))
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
	o = *(*int32)(unsafe.Add(a, _consts[15]))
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
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[q].(func(*base.Module, int32))(m, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ag = 9001877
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
	u = Fn13095(m, l1, l2)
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
	k = 9272401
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
	bI = Fn27948(m, a4, k)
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
	bQ = Fn27948(m, br, l1)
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
	bA = Fn27948(m, aF, l1)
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
func Fn13058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, d, l, e, n, c, o, f, p, q int32
	_ = i
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	i = Fn12938(m, b+12, l2, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = l - 1000
	if uint32(e) <= 11 {
		goto c
	}
	c = 8592920
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn12946(m, l0, k, l1, 2, d, c, 0, 9341699, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto e
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[116])))
	c = n
	goto d
e:
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[p].(func(*base.Module, int32))(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13096(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, j, d, k, g, l, c, e, n, h, i int32
	f = 0
	if l0 == f {
		goto a
	}
	b = f
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	switch j {
	case 0:
		goto a
	default:
	case 9, 10, 13:
		goto e
	}
	b = b + 1
	goto d
b:
	return i
a:
	i = 0
	goto b
e:
	d = Fn12622(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	if d == 0 {
		goto a
	}
	g = b + d
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = g + 1
	e = l
g:
	if 13 < uint32(e) {
		goto c
	}
	if int32(1)<<(uint(e)%32)&9728 == 0 {
		goto c
	}
	n = 32
	*(*uint8)(unsafe.Add(a, uint32(c-1))) = uint8(n)
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if h != 0 {
		c = c + 1
		e = h
		goto g
	}
	i = d
	goto b
f:
	return 0
}
func Fn13132(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, o, p, d, q, e, r, s, h, t, i, u, j, v int32
	var k, w, x, l, y, n, z, A, b int32
	f = 0
	c = -1
	if l0 == f {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	d = p
e:
	if d == 0 {
		b = c
		goto a
	}
	if d == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = q
g:
	if e == 0 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch r - 13 {
	case 0, 2:
		i = f
		goto c
	case 1:
		goto h
	default:
		b = c
	}
a:
	return b
d:
	d = 0
	goto e
f:
	e = 0
	goto g
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = Fn12618(m, u, 9154849)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if j < 0 {
		b = c
		goto a
	}
	k = j + i
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w != 0 {
		goto i
	}
	n = k
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12525(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	b = n
	goto a
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn12586(m, s, 1, l0+28)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if h < 0 {
		b = c
		goto a
	}
	i = h
	goto c
b:
	return 0
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = Fn12618(m, x, 9355080)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if l < 0 {
		b = c
		goto a
	}
	n = k + l
	goto j
}
func Fn13184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, C, k, l, D, ak, E, h, al, F, i, G, H, am, I, n int32
	var o, p, J, an, K, e, ao, q, L, f, c, N, O, P, Q, R int32
	var S, r, T, U, s, V, W, t, X, Y, Z, aa, u, v, w, x int32
	var ab, ac, y, ad, ae, af, b, ag, z, ah, ap, aq, ar, as, at, au int32
	var ai, A, B, aj, av, d, j, aw, ax, ay int32
	g = 0
	if l0 == g {
		j = g
		goto c
	}
	if l1 == 0 {
		j = g
		goto c
	}
	C = 8708488
	if l1 == C {
		goto i
	}
	if l1 == 0 {
		goto j
	}
	k = l1
	l = C
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if D != ak {
		goto l
	}
	E = 1
	if D != 0 {
		k = k + E
		l = l + E
		goto k
	}
	h = 1
d:
	if h != 0 {
		j = 8873668
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if al == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if F <= 0 {
		goto g
	}
	i = 0
	G = F
	H = g
m:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(am+i)))
	if I != 0 {
		goto n
	}
	q = G
o:
	L = H + 1
	if L < q {
		i = i + 4
		G = q
		H = L
		goto m
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c = 0
	if f == c {
		d = c
		goto a
	}
	if l1 == 0 {
		d = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if N == 0 {
		d = c
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = base.I32_rotl(O, int32(15))
	Q = O ^ 15104
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R != 0 {
		goto p
	}
	t = Q
	X = P
q:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = t * 81
	aa = 7
	u = 5
	v = base.I32_rotl(Z+base.I32_rotl(X+t*9, aa)*u, aa) * u
	w = v ^ Z + base.I32_rotl(v, int32(14))
	x = w ^ v + base.I32_rotl(w, int32(26))
	ab = x ^ w + base.I32_rotl(x, u)
	ac = ab ^ x + base.I32_rotl(ab, int32(24))
	y = N - 1
	ad = ac & y
	ae = Y + ad*20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		d = c
		goto a
	}
	b = ae
	ag = af
	z = 0
r:
	if ag != ac|-2147483648 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ap == 0 {
		goto f
	}
	if l1 != ah {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq != 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ar == 0 {
		goto h
	}
f:
	as = Fn27948(m, ah, l1)
	a = m.M
	if as != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if at != 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if au == 0 {
		goto h
	}
e:
	ai = z + (ad + 1)
	if ai&y != 0 {
		goto s
	}
	A = Y
t:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		d = c
		goto a
	}
	aj = z + 1
	if uint32(aj) <= uint32((ai-B)&y) {
		b = A
		ag = B
		z = aj
		goto r
	}
	d = c
a:
	j = d
c:
	return j
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+i)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	return ay
i:
	h = 1
	goto d
j:
	h = 0
	goto d
l:
	h = 0
	goto d
n:
	n = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if n == l1 {
		goto v
	}
	if n == 0 {
		goto w
	}
	if l1 == 0 {
		goto x
	}
	o = n
	p = l1
y:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if J != an {
		goto z
	}
	K = 1
	if J != 0 {
		o = o + K
		p = p + K
		goto y
	}
	e = 1
b:
	if e != 0 {
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = ao
	goto o
v:
	e = 1
	goto b
w:
	e = 0
	goto b
x:
	e = 0
	goto b
z:
	e = 0
	goto b
p:
	S = R
	r = l1 + 1
	T = Q
	U = P
A:
	s = (T + S&255) * 9
	V = base.I32_rotl(s+U, int32(7)) * 5
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if W != 0 {
		S = W
		r = r + 1
		T = s
		U = V
		goto A
	}
	t = s
	X = V
	goto q
B:
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = av
	goto a
h:
	goto B
s:
	A = b + 20
	goto t
}
func Fn13293(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, c, l, e, d, n, o, f, p, q, r, s, g, h, t int32
	var u, i, b, v int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto b
	}
	c = -2
	if l0 == 0 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != l0 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 31 < uint32(o-16180) {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if f != 0 {
		goto c
	}
	g = d
	h = e
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[h].(func(*base.Module, int32, int32))(m, t, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	b = i
a:
	v = m.G0
	m.G0 = v + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[e].(func(*base.Module, int32, int32))(m, p, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		g = s
		h = r
		goto d
	}
e:
	return 0
}
func Fn13328(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, r, h, s, t, e, u, i, v, w, f, j, k, l, x, b int32
	var y, c, z, A, B, n, o, C, p int32
	var q, D, g int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	r = *(*int32)(unsafe.Add(a, uint32(d)+352))
	h = r + 1
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = h
	if uint32(h) < 3 {
		c = d
		goto b
	}
	q = 0
	if l0 == 0 {
		g = q
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		g = q
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	g = D
c:
	if g&4096 != 0 {
		goto e
	}
	e = 0
	if l0 == e {
		f = e
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		f = e
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = w
d:
	j = f
g:
	k = 0
	l = Fn14237(m, j, 47, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	y = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(y) <= uint32(l) {
		c = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = l
	c = b
b:
	z = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if 13 <= uint32(z) {
		goto h
	}
	p = 0
i:
	return p
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	c = t
	goto b
f:
	v = Fn14255(m, i)
	a = m.M
	j = v
	goto g
a:
	return 0
h:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8987491, 372, 8690507)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = -1
	o = 0
	Fn13931(m, l0, n, 312, o, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = n
	goto i
}
func Fn13358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, j, i, k, l, n, b, c, o, p, d, q, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if f == 0 {
		goto d
	}
	l = Fn15023(m, f, l1, l2)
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
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8986388, c, 8972048)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	Fn13931(m, l0, 80, b, d, d)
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
	i = Fn14242(m, j, l1, l2)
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
func Fn13360(m *base.Module) int32 {
	return 167
}
func Fn13406(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, l, n, i, o, d, j, b, p, q, r, k, s, e int32
	var f int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if base.I32_popcnt(h) != 1 {
		e = g
		goto a
	}
	c = base.I32_ctz(h)
	if uint32(c-6) < 20 {
		goto b
	}
	switch c {
	case 0, 1, 2, 3, 4:
		goto b
	case 5:
		goto d
	default:
		e = g
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
e:
	f = 1
c:
	return f
b:
	d = 0
	j = l0 + c<<2
	b = *(*int32)(unsafe.Add(a, uint32(j)+736))
	if b == d {
		f = d
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p != 0 {
		goto f
	}
	k = 1
g:
	if k == 0 {
		f = d
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+736)))
	e = s
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	i = Fn15078(m, l, 9081039, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	if i != 0 {
		goto e
	}
	return 0
h:
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q == 0 {
		goto i
	}
j:
	k = 1
	goto g
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r + 1
	goto j
}
func Fn13547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, c, e, A, f, B, l, n, C, o, d, g, D, h, E int32
	var p, q, F, r, G, s, t, H, u, v, w, I, x, y, J, K int32
	var z, L, N, i, b int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j&2 != 0 {
		goto c
	}
	s = j
d:
	t = 1
	if s&t != 0 {
		goto e
	}
f:
	u = 0
	v = 58
	w = Fn27947(m, l1, v)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if I == v {
		goto g
	}
	x = u
h:
	if x != 0 {
		b = u
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		i = 1
		goto b
	}
	L = Fn13470(m, z, 92, 0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto j
	}
	i = L
b:
	b = base.B2i32(0 < i)
a:
	return b
c:
	k = 1
	c = l1
	e = 8968293
k:
	A = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = Fn15801(m, A)
	a = m.M
	B = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	l = Fn15801(m, B)
	a = m.M
	if f != l {
		o = l
		goto l
	}
	n = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if C != 0 {
		c = c + n
		e = e + n
		goto k
	}
	o = f
l:
	if f-o == 0 {
		b = k
		goto a
	}
	d = l1
	g = 8968294
m:
	D = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	h = Fn15801(m, D)
	a = m.M
	E = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	p = Fn15801(m, E)
	a = m.M
	if h != p {
		r = p
		goto n
	}
	q = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if F != 0 {
		d = d + q
		g = g + q
		goto m
	}
	r = h
n:
	if h-r == 0 {
		b = k
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = G
	goto d
e:
	H = Fn27948(m, l1, 8631711)
	a = m.M
	if H == 0 {
		b = t
		goto a
	}
	goto f
g:
	x = w
	goto h
i:
	J = Fn13498(m, y, 92, 0, l1)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		i = J
		goto b
	}
j:
	return 0
}
func Fn13549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, o, p, h, b, q, f, r, s, t, u, i, j, k, c int32
	var v, w, x, y, z, A, B, d, l, n int32
	e = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto f
	}
	h = 1
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto h
	}
	n = h
i:
	return base.B2i32(0 < n)
f:
	o = Fn13432(m, g, l1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		h = o
		goto g
	}
a:
	return 0
h:
	if b == 0 {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != 0 {
		d = e
		goto b
	}
	f = b + 1000
	r = Fn13433(m, b+1008, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if t != 0 {
		goto d
	}
	if b == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if i != 0 {
		c = i
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k != 0 {
		c = k
		goto e
	}
c:
	c = 0
e:
	if c == 0 {
		goto d
	}
	v = Fn16443(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v
d:
	if r == 0 {
		d = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x == 0 {
		l = 1
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(b)+1008))
	A = Fn13434(m, y, f, b+1004, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
b:
	l = d
j:
	n = l
	goto i
}
func Fn13587(m *base.Module) int32 {
	b := m.M
	var f, g, a, h, i, j, k, l, n int32
	var c, d, e int64
	f = Fn13445(m, 2097152)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	a = Fn15839(m, 808, 8976840, 108)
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
	c = Fn16051(m)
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
	k = Fn15809(m, 2, a, a+728)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto e
	}
	Fn15841(m, a, 8976840, 125)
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
func Fn13784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, l, n, g, c, o, p, h, i, d, b, j, q, r, s, t int32
	var k, e int32
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	n = *(*int32)(unsafe.Add(a, uint32(l)+72))
	g = n + 31
	if g != 0 {
		goto e
	}
f:
	i = 1
	if l5 == 0 {
		e = i
		goto a
	}
	d = l2 + 12
	b = -1116
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if j == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if q&l1 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s != 0 {
		goto b
	}
	return 0
a:
	return e
e:
	c = f
h:
	o = Fn13783(m, l0, c, l1, l2, l3, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == 0 {
		e = f
		goto a
	}
	h = c + 1
	if g != h {
		c = h
		goto h
	}
	goto f
c:
	return 0
d:
	e = i
	goto a
b:
	k = b + 36
	if k != 0 {
		d = d + 28
		b = k
		goto g
	}
	goto d
	goto d
}
func Fn13825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, h, i, d, j, k, l, n, o, e, p, q, r, s, t int32
	var u, b, v, c int32
	var w int64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2252)))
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
	d = Fn13781(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if uint32(d) < 2 {
		c = d
		goto d
	}
b:
	k = Fn15882(m, l1, 1, 2)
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
	e = 1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2252)))
	p = Fn15882(m, l1, w, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	r = Fn15872(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = e
		goto d
	}
c:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8975409, 148, 8685559)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 80, 786691, b, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = b
d:
	return c
e:
	return 2
a:
	return 0
}
func Fn13833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, f, g, h, i, j, k, l, e, n, o, p, q, r, s, t int32
	var c, u, b int32
	d = 2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+444))
	if g == 0 {
		b = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if h != 0 {
		goto e
	}
f:
	if l2 != 128 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if l != 0 {
		goto c
	}
	e = Fn13781(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if uint32(e) < 2 {
		b = e
		goto b
	}
c:
	o = Fn15882(m, l1, 13172, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto g
	}
d:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8975409, 551, 8642457)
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
	b = c
b:
	return b
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if i != 0 {
		b = d
		goto b
	}
	goto f
a:
	return 0
g:
	q = Fn15882(m, l1, 0, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = 1
		goto b
	}
	goto d
	goto d
}
func Fn13847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b = Fn13781(m, l0, l1)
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
	k = Fn15882(m, l1, 49, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	n = Fn15871(m, l1, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	p = Fn15872(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
d:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1569, 8733501)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 0
	Fn13931(m, l0, 80, 786691, c, c)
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
func Fn13879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, j, b, k, c, d, e, l, n, f, o, g, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + e
	if 4 <= uint32((d-e)&255) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+768)))
	if p == 255 {
		goto d
	}
e:
	return 1
b:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8977694, 191, 8685593)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 50, 110, b, b)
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
	Fn14960(m, 8977694, 198, 8685593)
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
	*(*uint8)(unsafe.Add(a, uint32(g)+768)) = uint8(d)
	goto e
}
func Fn13892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, h, i, j, d, k, l, n, o, p, q, r, e, s int32
	var f int32
	b = l1
	*(*uint16)(unsafe.Add(a, uint32(l0)+936)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+930)) = uint16(b)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(g)+724)) = b
	c = Fn13387(m, l0, b)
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
	o = Fn13673(m, c, l, n)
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
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8977694, 637, 8624004)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn13931(m, l0, 80, 314, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
c:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8977694, 644, 8624004)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn13931(m, l0, 47, 108, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	goto d
}
func Fn13909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn15882(m, l1, 22, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
d:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1898, 8693068)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 80, 786691, b, b)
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
	k = Fn15882(m, l1, 0, 2)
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
func Fn13919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = Fn15882(m, l1, 20, 2)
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
	c = 1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2282)))
	o = Fn15882(m, l1, v, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = Fn15872(m, l1)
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
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2404, 8807927)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 80, 786691, b, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = b
g:
	return d
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119])))
	if h != 0 {
		goto f
	}
	goto e
a:
	return 0
}
func Fn13983(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, i, j, k, c, l, n, o, p, q, r, d, s int32
	var t, u, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2636))
	if f != 0 {
		goto b
	}
	g = Fn13359(m, l0, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	b = Fn15015(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2636)) = b
	if b == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	o = Fn15030(m, b, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8987079, 2828, 9003281)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	Fn13931(m, l0, 80, 786691, d, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2636))
	Fn15016(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2636)) = e
	return e
b:
	return 1
a:
	return 0
c:
	return 0
d:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8987079, 2823, 9003281)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn13931(m, l0, 80, 786691, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
e:
	return 1
}
func Fn14032(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn14081(m, l0, a+k+e, k-e)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	m.G0 = a + 16
	return q
}
func Fn14044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, i, j, k, e, l, n, c, o, p, f, q, r, d int32
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = h
	i = Fn14075(m, a+12, a+8, a+4, a, l2)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i&128 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+4))
	if k == 6 {
		goto d
	}
	e = 116
e:
	Fn14959(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8976585, 242, 9029061)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 13, e, c, c)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = c
b:
	m.G0 = a + 16
	return d
d:
	p = *(*int32)(unsafe.Add(b, uint32(a)+8))
	f = Fn14045(m, l0, a+12, p)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	d = f
	goto b
a:
	return 0
c:
	e = 102
	goto e
f:
	d = 0
	goto b
}
func Fn14119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn14120(m, a+12, 0, l2, f, l3)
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
	n = Fn14120(m, a+12, l1, l2, -1, l3)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		e = n
		goto c
	}
a:
	return 0
d:
	d = Fn15838(m, c, 8986317, 65)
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
	k = Fn14120(m, a+12, a+8, l2, -1, l3)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	goto e
}
func Fn14174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, d, l, n, o, p, q, r int32
	c = Fn16067(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	return 0
a:
	return 0
b:
	b = Fn14131(m, 23328664)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	Fn14126(m, b, 23328664)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
d:
	if l1 == -1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14046(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if l1 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14068(m, p, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return b
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14046(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14156(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	return b
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto e
g:
	d = Fn14131(m, 23328344)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d == 0 {
		goto j
	}
	goto h
i:
	return b
}
func Fn14178(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn16084(m, i)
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
	Fn14046(m, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto f
	}
b:
	return 0
g:
	Fn14156(m, g)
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
	d = Fn14131(m, 23328344)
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
	t = Fn14069(m, d, r, s)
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
func Fn14269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, f, c, i, g, d, j, k, l, n, o, p, q, r, s int32
	var e int32
	h = m.G0
	b = h - 528
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = l2
	f = -1
	c = Fn27923(m, b, 512, l1, l2)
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
	r = Fn14242(m, l0, b, c)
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
	d = Fn15838(m, g, 8975463, 218)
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
	l = Fn27923(m, d, g, l1, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn14242(m, l0, d, l)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15841(m, d, 8975463, 224)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = o
	goto b
}
func Fn14359(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn14342(m, l0, e)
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
func Fn14536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, d, i, j, c, k, l, n, e, o, p, b int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if l1 != 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	switch k {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		b = 0
	}
a:
	return b
c:
	Fn14959(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn14960(m, 8981903, 59, 8892605)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = 0
	Fn14961(m, 46, 181, d, d)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto g
j:
	if l1 != 0 {
		goto k
	}
l:
	e = 1
	if l2 == 0 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	b = e
	goto a
i:
	b = 1
	goto a
h:
	b = 1
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	goto l
}
func Fn14579(m *base.Module, l0 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = Fn14580(m, h, i, 1, o, base.B2i32(e < d))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = Fn14580(m, h, i, 2, r, base.B2i32(0 < g))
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
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8974949, 268, 8542062)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 46, 161, k, k)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
a:
	return 0
}
func Fn14580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, h, e, i, j, k, f, g, l, n, o, b int32
	c = 0
	d = Fn16813(m, l3, l0, -1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d < 0 {
		goto d
	}
	e = Fn16814(m, l3, d)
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
	k = Fn16461(m, j)
	a = m.M
	f = k
g:
	if l1&l2 == 0 {
		goto h
	}
	if l1&32 == 0 {
		goto e
	}
	g = Fn16813(m, l3, l0, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g < 0 {
		goto e
	}
	n = Fn16814(m, l3, g)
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
func Fn14615(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, b, f, k, e, l, n, o, g, h, p, q, i, r, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	if l0 == d {
		c = d
		goto b
	}
	f = Fn27939(m, l0, b+12, 10)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l == 0 {
		goto c
	}
	if e != l0+l1 {
		c = d
		goto b
	}
c:
	if f < 0 {
		goto d
	}
	n = Fn14107(m, l2, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = 1
		goto b
	}
	g = 764
	h = 524301
e:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8979801, g, 8992960)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 13, h, i, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	g = 760
	h = 187
	goto e
}
func Fn14705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, w, x, y, j, z, b, A, k, g, d, B, c, l, n, o int32
	var C, D, h, i, p, q, r, s, t, e, f, E, F, u, G, H int32
	var I, J, K, L, N int32
	_ = A
	v = Fn14808(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = 23344248
	if b == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto g
	}
	d = 1
h:
	B = *(*int32)(unsafe.Add(a, _consts[122]))
	if g != B {
		e = d
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, _consts[123]))
	if l < c {
		e = d
		goto b
	}
	if g != 0 {
		goto i
	}
	n = -1
j:
	if c < l {
		goto d
	}
	if c <= 0 {
		goto k
	}
	o = c<<2 - 4
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, _consts[124]))
	h = o + C
	i = D + o
	p = c + 1
l:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(r) < uint32(q) {
		e = d
		goto b
	}
	if uint32(q) < uint32(r) {
		goto d
	}
	s = 4
	t = p - 1
	if 2 <= t {
		h = h - s
		i = i - s
		p = t
		goto l
	}
	f = 0
c:
	if f != 0 {
		goto m
	}
	if l2 != 0 {
		goto n
	}
o:
	if l3 != 0 {
		goto p
	}
q:
	return 1
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8981122, 326, 8542960)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 16, 106, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
f:
	if b != 0 {
		goto r
	}
	k = 1
s:
	f = k
	goto c
r:
	k = -1
	goto s
g:
	d = -1
	goto h
b:
	f = e
	goto c
i:
	n = 1
	goto j
d:
	e = n
	goto b
k:
	f = 0
	goto c
m:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8981122, 331, 8542960)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 16, 786689, u, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = Fn14344(m, l2, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = 0
		goto o
	}
	return 0
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = Fn14344(m, l3, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3)+12)) = 0
		goto q
	}
	return 0
}
func Fn14722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fl = 23367616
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
	T = *(*int32)(unsafe.Add(a, _consts[125]))
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if fn&4 == 0 {
		goto p
	}
q:
	r = *(*int32)(unsafe.Add(a, _consts[127]))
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
		R = 9602
		goto f
	}
	fw = 23367636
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
	af = *(*int32)(unsafe.Add(a, _consts[128]))
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if fy&4 == 0 {
		goto N
	}
O:
	t = *(*int32)(unsafe.Add(a, _consts[130]))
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
		R = 9603
		goto f
	}
	fH = 23367656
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
	ar = *(*int32)(unsafe.Add(a, _consts[131]))
	fJ = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if fJ&4 == 0 {
		goto al
	}
am:
	v = *(*int32)(unsafe.Add(a, _consts[133]))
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
		R = 9604
		goto f
	}
	fS = 23367676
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
	aD = *(*int32)(unsafe.Add(a, _consts[134]))
	fU = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if fU&4 == 0 {
		goto aJ
	}
aK:
	x = *(*int32)(unsafe.Add(a, _consts[136]))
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
		R = 9605
		goto f
	}
	aO = 0
	f3 = 23367696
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
	aQ = *(*int32)(unsafe.Add(a, _consts[137]))
	f5 = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if f5&4 == 0 {
		goto a7
	}
a8:
	z = *(*int32)(unsafe.Add(a, _consts[139]))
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
	fi = 9606
bt:
	R = fi
f:
	if R != 0 {
		goto bu
	}
	fj = 23370196
bv:
	if l3 == 0 {
		goto bw
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	fk = ge
bx:
	a1 = Fn14785(m, fk, 0, fj)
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
	U = *(*int32)(unsafe.Add(a, _consts[127]))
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
	ag = *(*int32)(unsafe.Add(a, _consts[130]))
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
	as = *(*int32)(unsafe.Add(a, _consts[133]))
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
	aE = *(*int32)(unsafe.Add(a, _consts[136]))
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
	aR = *(*int32)(unsafe.Add(a, _consts[139]))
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
	fj = 23370424
	goto bv
bw:
	fk = 0
	goto bx
g:
	return 0
by:
	gg = Fn14799(m, a1, l0, l1, l2, l3)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto g
	}
	if gg != 0 {
		goto cj
	}
	Fn14786(m, a1)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto g
	}
	goto bz
cj:
	return a1
}
func Fn14755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, b, d, j, k, l, n, o, p, e, q, r, s, t, u int32
	var v, f, w, x, g, y, z, h int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = b + 12
	if d != 0 {
		goto b
	}
c:
	if b != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn14754(m, p, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e != 0 {
		goto f
	}
	g = 0
g:
	Fn14757(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = c
h:
	m.G0 = b + 16
	return h
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	goto c
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	goto e
a:
	return 0
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = z
	goto h
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = Fn14731(m, b+4, b+12, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8985643, 833, 9160463)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 16, 142, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = x
	goto g
}
func Fn14791(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8987316, 806, 8400661)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 16, 101, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
c:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8987316, 799, 8400661)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 16, 786689, d, d)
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
func Fn14817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	Fn14960(m, 8987316, 1403, 8534285)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = 0
	Fn14961(m, 16, 786689, c, c)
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
func Fn15073(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 8764216
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	n = Fn15423(m, k, l, d+-48)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		h = base.B2i32(n != 0)
		goto b
	}
	return 0
}
func Fn15092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, g, h, n, d, o, e, p, i, q, f, r, j, s, k, t int32
	var l, u, v, w, x, c int32
	b = 0
	if l3 == b {
		e = b
		goto c
	}
	g = 58
	h = Fn27947(m, l3, g)
	a = m.M
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if n == g {
		goto d
	}
	d = 0
e:
	if d == 0 {
		goto f
	}
	e = d - l3
c:
	p = *(*int32)(unsafe.Add(a, uint32(l5)))
	i = Fn15787(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if i == 0 {
		c = b
		goto a
	}
	f = Fn15792(m, i, l3, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f == 0 {
		c = b
		goto a
	}
	if 8388607 < uint32(f) {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if uint32(j-256) < 4294967041 {
		c = b
		goto a
	}
	if l0 == 0 {
		goto g
	}
	l = l0
h:
	u = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l5)+36))
	w = Fn16230(m, l, l2, j+f<<8, l4, l1, u, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = w
a:
	return c
d:
	d = h
	goto e
f:
	o = Fn27955(m, l3)
	a = m.M
	e = o
	goto c
b:
	return 0
g:
	s = *(*int32)(unsafe.Add(a, uint32(l5)))
	k = Fn15762(m, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if k == 0 {
		c = b
		goto a
	}
	l = k
	goto h
}
func Fn15107(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, b, h, f, n, e, i, o, p, q, r, j, s, t, k int32
	var c int32
	var l int64
	g = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == g {
		c = g
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if 0 < f {
		c = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if n == 0 {
		c = f
		goto a
	}
	e = d + -48
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d + -52
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = 8685433
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = l
	i = -1
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	q = Fn15422(m, o, p, d+-48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q <= 0 {
		c = i
		goto a
	}
	j = l0 + 84
	s = Fn15907(m, d+-48, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		c = i
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	c = k
a:
	m.G0 = b - -64
	return c
b:
	return 0
}
func Fn15138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, u, v, l, w, x, n, h, o, y, d, e, c, i, f, z int32
	var A, B, b, C, p, D, j, q, E, F, r, g, s, t int32
	k = 0
	if l0 == k {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		goto f
	}
	n = 1
	h = 0
	if l0 == h {
		d = h
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		d = h
		goto c
	}
	y = Fn16461(m, o)
	a = m.M
	d = y
c:
	if 0 < d {
		goto g
	}
	t = n
h:
	return t
e:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8982381, 625, 8530893)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 59, 786690, l, l)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
a:
	return 0
f:
	return 1
g:
	e = n
	c = k
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = 0
	if i == f {
		b = f
		goto b
	}
	if c < 0 {
		b = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if z <= c {
		b = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+c<<2)))
	b = B
b:
	if b == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	p = C
k:
	if b == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = D
m:
	if j == 0 {
		g = e
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if q == 0 {
		g = e
		goto d
	}
	E = m.T0[q].(func(*base.Module, int32, int32) int32)(m, j, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto n
	}
	r = 0
o:
	g = r
d:
	s = c + 1
	if d != s {
		e = g
		c = s
		goto i
	}
	t = g
	goto h
j:
	p = 0
	goto k
l:
	j = 0
	goto m
n:
	r = e
	goto o
}
func Fn15198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, k, l, e, n, b, c, o, f, g, p, d, q, r, s, h int32
	var i int32
	if l2 != 0 {
		goto d
	}
e:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8979845, 122, 8733223)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 13, 219, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		f = b
		goto b
	}
	c = Fn14340(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c != 0 {
		f = c
		goto b
	}
	return 0
d:
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= j {
		goto f
	}
	goto e
a:
	return 0
b:
	g = Fn14349(m, l1, l2, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b|g != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto h
	}
	i = 0
i:
	return i
g:
	return base.B2i32(g != 0)
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+20)))
	if q&1 != 0 {
		goto j
	}
	Fn14339(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	i = h
	goto i
j:
	Fn14337(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, c, i, b, j, f, k, l, n, o, p, q, r, s, t, h int32
	var d, u, g int32
	var v int64
	e = l4
	c = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(j)
	v = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	if 255 < uint32(e) {
		g = c
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(base.B2i32(l2 != 0))
	f = Fn15034(m, l0, 9167800, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		g = c
		goto c
	}
	l = Fn15022(m, l1, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = c
		goto b
	}
	o = Fn15023(m, l1, b+16, 8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		d = c
		goto b
	}
	q = Fn15023(m, l1, b+14, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = c
		goto b
	}
	s = Fn15023(m, l1, l3, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
	h = 0
e:
	d = h
b:
	Fn15012(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = d
c:
	m.G0 = b + 32
	return g
a:
	return 0
d:
	h = -1
	goto e
}
func Fn15396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, c, b, o, p, q, r, f, g, s, t, u, h, i, v int32
	var w, x, j, d, e, y, z, k, A int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Fn15889(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+72))
	q = Fn15898(m, b, 8990353, c+9, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if g != 0 {
		goto f
	}
	h = 2
g:
	i = Fn15899(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l1, h, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = i
	e = w
b:
	Fn15890(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15947(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = e
h:
	A = m.G0
	m.G0 = A + 32
	return k
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	k = 0
	goto h
e:
	f = 0
	d = f
	e = f
	goto b
i:
	j = 0
	d = j
	e = j
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+72))
	t = Fn15898(m, b, 8426733, g, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto i
	}
	h = 3
	goto g
}
func Fn15583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, k, d, l, e, f, n, b, o, p, g, q, r, s, h int32
	var t, u, v, w, x, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	j = Fn15609(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 408 {
		goto c
	}
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8984482, 1829, 8530598)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 224, h, h)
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
	d = Fn15521(m, c)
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
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8984482, 1823, 8530598)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 163, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = b
	w = Fn15523(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
	goto f
}
func Fn15584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, c, i, d, j, k, e, l, n, o, p, q, r, s int32
	var t, u, f, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	g = Fn15609(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 408 {
		goto c
	}
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8984482, 1859, 8850141)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 224, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	return 0
a:
	return 0
c:
	c = Fn15521(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8984482, 1852, 8850141)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 6, 163, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
f:
	n = Fn14801(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = n
	r = Fn15523(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn15620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	g = Fn15617(m, l0, b+32)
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
func Fn15734(m *base.Module, l0 int32) {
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
	Fn15841(m, o, 8982660, 92)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15841(m, l0, 8982660, 93)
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
	Fn15841(m, e, 8982660, 108)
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
func Fn15892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, i, j, k, l, d, n, o int32
	b = Fn15839(m, 40, 8985780, 55)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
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
	Fn14960(m, 8985780, 80, 8690579)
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
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = o
	return 1
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = Fn16457(m, g, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if 0 < h {
		goto d
	}
	Fn15841(m, b, 8985780, 68)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16033(m *base.Module, l0 int32) {
	a := m.M
	var b, k, c, l, d, n, e, o, f, p, g, q, h, r, i, s int32
	var j, t, u int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto q
	}
r:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto s
	}
t:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j != 0 {
		goto u
	}
b:
	Fn15841(m, l0, 8979312, 202)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
e:
	Fn16026(m, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto f
	}
a:
	return
g:
	Fn16026(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto h
i:
	Fn16026(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto j
k:
	Fn16026(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto l
m:
	Fn16026(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto n
o:
	Fn16026(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto p
q:
	Fn16026(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto r
s:
	Fn16026(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto t
u:
	Fn16026(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16052(m *base.Module) {
	a := m.M
	var e, f, j, b, k, l, n, c, g, o, d, p, h, i int32
	e = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = e
	f = Fn16041(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = f
	if f != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[142]))
	c = e
	g = n
c:
	if g != 0 {
		goto d
	}
	Fn16043(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = d
	p = *(*int32)(unsafe.Add(a, _consts[142]))
	h = base.B2i32(p != d)
	i = d
e:
	*(*int32)(unsafe.Add(a, _consts[144])) = base.B2i32(i != 0) & h
	return
a:
	return
b:
	b = Fn15732(m, 10186, 10187)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[142])) = b
	l = *(*int32)(unsafe.Add(a, _consts[143]))
	c = l
	g = b
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10191
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10190
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10188
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10189
	goto g
d:
	h = 1
	i = c
	goto e
}
func Fn16060(m *base.Module, l0 int32) {
	a := m.M
	var d, f, g, h, i, j, e, k, b, l, n, o, c int32
	_ = g
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	if d != 0 {
		goto b
	}
c:
	return
b:
	*(*int32)(unsafe.Add(a, _consts[145])) = l0
	f = *(*int32)(unsafe.Add(a, uint32(d)+48))
	g = 25699248
	h = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[142]))
	Fn15739(m, i, 10197)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[142]))
	if l0 < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = f
	goto c
a:
	return
d:
	Fn15734(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[146]))
	if b != 0 {
		goto e
	}
f:
	Fn16460(m, b, 10199)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[143]))
	Fn16043(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = c
	*(*int32)(unsafe.Add(a, _consts[142])) = c
	*(*int32)(unsafe.Add(a, _consts[143])) = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10198
	goto f
}
func Fn16296(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16043(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn16275(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16275(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15841(m, h, 8987293, 493)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15841(m, j, 8987293, 495)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15841(m, l, 8987293, 496)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15841(m, o, 8987293, 497)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15841(m, q, 8987293, 498)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15841(m, s, 8987293, 499)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn15841(m, u, 8987293, 500)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15841(m, l0, 8987293, 502)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto c
	}
a:
	return
}
func Fn16314(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, W, x, aT, y, X, z, A, aU, Y, aV, Z, i, b, aW int32
	var n, o, aa, B, aX, C, ab, D, E, aY, ac, aZ, ad, j, c, a0 int32
	var a1, a2, ae, af, ag, F, ah, ai, aj, G, ak, H, al, I, am, an int32
	var e, g, p, ao, ap, aq, J, ar, as, K, q, at, L, r, s, N int32
	var au, av, aw, ax, a3, a4, a5, ay, a6, a7, a8, a9, az, aA, aB, O int32
	var aC, aD, aE, P, aF, Q, aG, R, aH, aI, f, h, t, aJ, aK, aL int32
	var S, aM, aN, T, u, aO, U, v, w, V, aP, aQ, aR, aS, k int32
	d = 0
	l = 9112303
	Fn27733(m)
	a = m.M
	W = Fn27947(m, l, 61)
	a = m.M
	if l == W {
		goto j
	}
	x = W - l
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[147]))))
	if aT != 0 {
		i = d
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[148]))
	if y == 0 {
		i = d
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if X == 0 {
		i = d
		goto d
	}
	z = X
	A = y + 4
k:
	aU = Fn27958(m, l, z, x)
	a = m.M
	if aU == 0 {
		goto l
	}
m:
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if Z != 0 {
		z = Z
		A = A + 4
		goto k
	}
	i = d
d:
	b = i
n:
	if b != 0 {
		goto o
	}
p:
	n = 9109123
	o = 0
	Fn27733(m)
	a = m.M
	aa = Fn27947(m, n, 61)
	a = m.M
	if n == aa {
		goto q
	}
	B = aa - n
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[149]))))
	if aX != 0 {
		j = o
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[148]))
	if C == 0 {
		j = o
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if ab == 0 {
		j = o
		goto e
	}
	D = ab
	E = C + 4
r:
	aY = Fn27958(m, n, D, B)
	a = m.M
	if aY == 0 {
		goto s
	}
t:
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if ad != 0 {
		D = ad
		E = E + 4
		goto r
	}
	j = o
e:
	c = j
u:
	if c == 0 {
		k = d
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a0 == 0 {
		k = d
		goto a
	}
	a1 = Fn27955(m, c)
	a = m.M
	if 4096 <= uint32(a1+6) {
		k = d
		goto a
	}
	if (c^l0)&3 != 0 {
		goto v
	}
	if c&3 == 0 {
		e = c
		g = l0
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
	if ae == 0 {
		goto b
	}
	af = 1
	ag = l0 + af
	F = c + af
	if F&3 == 0 {
		goto w
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ah)
	if ah == 0 {
		goto b
	}
	ai = 2
	aj = l0 + ai
	G = c + ai
	if G&3 == 0 {
		goto x
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ak)
	if ak == 0 {
		goto b
	}
	H = 3
	al = l0 + H
	I = c + H
	if I&H == 0 {
		goto y
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(am)
	if am == 0 {
		goto b
	}
	an = 4
	e = c + an
	g = l0 + an
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = -2139062144
	if (16843008-p|p)&ao != ao {
		L = e
		r = p
		s = g
		goto h
	}
	ap = e
	aq = p
	J = g
z:
	*(*int32)(unsafe.Add(a, uint32(J))) = aq
	ar = 4
	as = J + ar
	K = ap + ar
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	at = -2139062144
	if (16843008-q|q)&at == at {
		ap = K
		aq = q
		J = as
		goto z
	}
	L = K
	r = q
	s = as
h:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(r)
	if r&255 == 0 {
		goto b
	}
	N = L + 1
	au = s
A:
	av = 1
	aw = au + av
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(ax)
	if ax != 0 {
		N = N + av
		au = aw
		goto A
	}
b:
	a3 = Fn27955(m, l0)
	a = m.M
	a4 = 47
	*(*uint16)(unsafe.Add(a, uint32(a3+l0))) = uint16(a4)
	a5 = Fn27955(m, l0)
	a = m.M
	ay = a5 + l0
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	*(*uint8)(unsafe.Add(a, uint32(ay)+4)) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7
	return l0
a:
	return k
B:
	a8 = Fn27955(m, b)
	a = m.M
	if 4096 <= uint32(a8+1) {
		k = d
		goto a
	}
	if (b^l0)&3 != 0 {
		goto C
	}
	if b&3 == 0 {
		f = b
		h = l0
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(az)
	if az == 0 {
		goto c
	}
	aA = 1
	aB = l0 + aA
	O = b + aA
	if O&3 == 0 {
		goto D
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aC)
	if aC == 0 {
		goto c
	}
	aD = 2
	aE = l0 + aD
	P = b + aD
	if P&3 == 0 {
		goto E
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(aF)
	if aF == 0 {
		goto c
	}
	Q = 3
	aG = l0 + Q
	R = b + Q
	if R&Q == 0 {
		goto F
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aH)
	if aH == 0 {
		goto c
	}
	aI = 4
	f = b + aI
	h = l0 + aI
g:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = -2139062144
	if (16843008-t|t)&aJ != aJ {
		U = f
		v = t
		w = h
		goto i
	}
	aK = f
	aL = t
	S = h
G:
	*(*int32)(unsafe.Add(a, uint32(S))) = aL
	aM = 4
	aN = S + aM
	T = aK + aM
	u = *(*int32)(unsafe.Add(a, uint32(T)))
	aO = -2139062144
	if (16843008-u|u)&aO == aO {
		aK = T
		aL = u
		S = aN
		goto G
	}
	U = T
	v = u
	w = aN
i:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
	if v&255 == 0 {
		goto c
	}
	V = U + 1
	aP = w
H:
	aQ = 1
	aR = aP + aQ
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(aS)
	if aS != 0 {
		V = V + aQ
		aP = aR
		goto H
	}
c:
	k = l0
	goto a
j:
	b = 0
	goto n
I:
	i = Y + 1
	goto d
l:
	Y = z + x
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aV == 61 {
		goto I
	}
	goto m
o:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aW != 0 {
		goto B
	}
	goto p
q:
	c = 0
	goto u
J:
	j = ac + 1
	goto e
s:
	ac = D + B
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aZ == 61 {
		goto J
	}
	goto t
v:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	L = c
	r = a2
	s = l0
	goto h
w:
	e = F
	g = ag
	goto f
x:
	e = G
	g = aj
	goto f
y:
	e = I
	g = al
	goto f
C:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	U = b
	v = a9
	w = l0
	goto i
D:
	f = O
	h = aB
	goto g
E:
	f = P
	h = aE
	goto g
F:
	f = R
	h = aG
	goto g
}
func Fn16362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	C = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	D = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(d))) = D
c:
	if l0 == 0 {
		e = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn14180(m, s)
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
	g = Fn14180(m, u)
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
	w = Fn14033(m, h)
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
	z = Fn14033(m, l)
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
func Fn16460(m *base.Module, l0 int32, l1 int32) {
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
	Fn15841(m, p, 8981734, 478)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15841(m, l0, 8981734, 479)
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
func Fn16496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8987163, 107, 8453046)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 40, 105, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
c:
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8987163, 103, 8453046)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 40, 786690, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
b:
	b = Fn15839(m, 36, 8987163, 108)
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
func Fn16506(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, i, d, j, k, l, e, f, n, o, g, p, q int32
	b = Fn15838(m, 12, 8977988, 110)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = Fn14432(m)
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
	d = Fn16041(m)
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
	Fn14433(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 524303
	f = 123
e:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8977988, f, 8594053)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 11, e, g, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15841(m, b, 8977988, 130)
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
func Fn16608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, j, d, k, l, h, b, n, g, o, p, i, c int32
	e = 0
	f = Fn16607(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if f == 0 {
		c = e
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d == 0 {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	switch k {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
c:
	b = Fn16444(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if b != 0 {
		goto h
	}
i:
	if b == 0 {
		c = 0
		goto a
	}
	switch l1 - 1 {
	case 0:
		g = 10500
		goto d
	case 1:
		goto j
	default:
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	c = b
a:
	return c
b:
	return 0
g:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h != 0 {
		c = h
		goto a
	}
	goto c
f:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l == 0 {
		goto c
	}
	c = e
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10499
	goto i
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o == g {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p < 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	goto k
j:
	g = 10501
	goto d
}
func Fn16627(m *base.Module, l0 int32, l1 int32) int32 {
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
	P = Fn14088(m, K, L)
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
	H = Fn14088(m, d, E)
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
	v = Fn14088(m, r, s)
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
	B = Fn14088(m, x, y)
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
	o = Fn14088(m, d, e)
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
func Fn16686(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, d, q, k, g, r, l, n, s, t, o, p, u, v, h int32
	var w, i, e, x, y, z, f, b int32
	j = 0
	c = m.G0
	d = c + -64
	m.G0 = d
	if l0 == j {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = q
e:
	g = Fn16077(m, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		b = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + -56
	l = 0
	if g < l {
		b = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	n = Fn16079(m, c+-60, 23558016, 73, 4, 10588)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if n != 0 {
		goto f
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	if p == o {
		b = o
		goto b
	}
	Fn16464(m, p)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[155]))
	h = Fn16455(m, v, c+-56)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[155]))
	e = 0
	if i == e {
		f = e
		goto c
	}
	if h < 0 {
		f = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x <= h {
		f = e
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y+h<<2)))
	f = z
c:
	b = f
b:
	m.G0 = d - -64
	return b
d:
	k = 0
	goto e
a:
	return 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	b = t
	goto b
}
func Fn16687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, d, t, u, h, b, i, v, j, w, f, x, k, y, z int32
	var A, l, n, g, B, o, C, D, E, p, q, r, F, G, H, I int32
	var c int32
	e = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 2 {
		c = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if base.B2i32(h != 48)&base.B2i32(h != 4) != 0 {
		c = e
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn16067(m, 82)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = Fn16067(m, 90)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = f - x
	if k != 0 {
		goto c
	}
	if f == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	A = Fn27942(m, y, z, f)
	a = m.M
	l = A
e:
	n = l
f:
	if n != 0 {
		goto g
	}
h:
	r = 1
	if l1&16 != 0 {
		c = r
		goto b
	}
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8987421, 157, 8671170)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	Fn14961(m, 11, 146, 8671476, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = r
b:
	m.G0 = d + 16
	return c
a:
	return 0
c:
	l = k
	goto e
d:
	n = 0
	goto f
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	o = g - B
	if o != 0 {
		goto i
	}
	if g == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = *(*int32)(unsafe.Add(a, uint32(j)+16))
	E = Fn27942(m, C, D, g)
	a = m.M
	p = E
k:
	q = p
l:
	if q != 0 {
		c = e
		goto b
	}
	goto h
i:
	p = o
	goto k
j:
	q = 0
	goto l
}
func Fn16802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	l := m.M
	var a, b, n, o, p, d, e, f, c, g, h, i, q, r, s, j int32
	var t, k, u int32
	if l4&32768 == 0 {
		goto b
	}
	if uint32(l1) <= uint32(l3) {
		d = l0
		e = l1
		goto a
	}
	a = l0
	b = l1
e:
	n = int32(*(*uint8)(unsafe.Add(l, uint32(a))))
	if n == 0 {
		d = a
		e = b
		goto a
	}
	if base.B2i32(l4&16 != 0)&base.B2i32(n == 46) != 0 {
		d = a
		e = b
		goto a
	}
	o = 1
	p = b - o
	if uint32(l3) < uint32(p) {
		a = a + o
		b = p
		goto e
	}
	f = l0 + (l1 - l3)
	c = l3
c:
	g = 0
	if c == g {
		k = g
		goto d
	}
	h = f
	i = l2
	q = c
f:
	r = int32(*(*uint8)(unsafe.Add(l, uint32(h))))
	s = int32(*(*uint8)(unsafe.Add(l, uint32(i))))
	if r == s {
		goto g
	}
	k = r - s
d:
	u = base.B2i32(k == 0)
h:
	return u
b:
	if l1 != l3 {
		u = 0
		goto h
	}
	f = l0
	c = l1
	goto c
a:
	if l3 != e {
		goto b
	}
	f = d
	c = l3
	goto c
g:
	j = 1
	t = q - j
	if t != 0 {
		h = h + j
		i = i + j
		q = t
		goto f
	}
	k = g
	goto d
}
func Fn16862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, d, i, e, j, k, l, f, n, o, g, p, q, r, c int32
	h = m.G0
	b = h - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto c
	}
d:
	e = 0
	j = Fn16986(m, l1, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 0 {
		c = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 34359738376
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 20
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = Fn15783(m, o, b+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+28)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	c = r
b:
	m.G0 = b + 32
	return c
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		f = d
		goto e
	}
	goto d
a:
	return 0
f:
	c = 0
	goto b
}
func Fn16915(m *base.Module, l0 int32, l1 int32) int32 {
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
	ac = Fn14522(m, b, l0)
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
	aj = Fn27709(m, s)
	a = m.M
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	ab = Fn14515(m, s, b)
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
func Fn17082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, d, h, i, e, j, k, l, n, o, p, q, f, r, c int32
	b = 0
	g = m.G0
	d = g - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	if l1 == b {
		c = b
		goto b
	}
	if l0 == 0 {
		c = b
		goto b
	}
	h = Fn17079(m, l1, l3, d+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		c = b
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = e + 1
	if base.B2i32(0 < e) == 0 {
		c = b
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16378(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if l&61440 == 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8986340, 130, 8474776)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786691, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = b
b:
	m.G0 = d + 16
	return c
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	n = Fn17090(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
	goto b
}
func Fn17416(m *base.Module, l0 int32, l1 int32) {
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
func Fn17460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	u = Fn17466(m, l0, l5)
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
	j = Fn17550(m, l0, l3, l4)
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
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8976684, 54, 8473936)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 105, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	goto h
}
func Fn17717(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7105036623409894663
	*(*int64)(unsafe.Add(a, uint32(l0))) = -3766243637369397544
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = 206158430208
	return 1
}
func Fn17718(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(l0))) = 7640891576956012808
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = 274877906944
	return 1
}
func Fn17773(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn17779(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn17908(m *base.Module, l0 int32) {
	a := m.M
	var d, i, e, j, k, l, b, f, g, n, o, p, q, h, r int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if d != 0 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if e != 0 {
		goto d
	}
e:
	b = l0 + 32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto f
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	return
b:
	Fn15848(m, d, 64, 8980122, 1630)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn15848(m, e, k, 8980122, 1632)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g != 0 {
		goto h
	}
	h = f
i:
	Fn15841(m, h, 8980122, 1642)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Fn15848(m, g, o, 8980122, 1641)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = q
	goto i
}
func Fn18189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, e, i, j, c, k, l, f, n, o, p, g, q, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 != 0 {
		goto c
	}
d:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8972491, 816, 8616905)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 786690, c, c)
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
	f = Fn14139(m, b, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 <= f {
		d = f
		goto b
	}
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8972491, 826, 8616905)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 524301, g, g)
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
func Fn18391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, h, b, c, i, e, j, k, l, n, o, p, q, r, f, s int32
	var t, u, v, g int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = Fn14131(m, 23327772)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+12, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e <= 0 {
		goto b
	}
	k = Fn16067(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = Fn14104(m, c, k, l3, l2, n, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	g = c
c:
	m.G0 = b + 16
	return g
b:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 107, 8636012)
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
	Fn14103(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, u, 8972491, 109)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		g = d
		goto c
	}
a:
	return 0
}
func Fn18392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, h, b, c, i, e, j, k, l, n, o, p, q, r, f, s int32
	var t, u, v, g int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = Fn14131(m, 23565016)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+12, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e <= 0 {
		goto b
	}
	k = Fn16067(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = Fn17010(m, c, k, l3, l2, n, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	g = c
c:
	m.G0 = b + 16
	return g
b:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 171, 8406644)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 524299, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn17002(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, u, 8972491, 173)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		g = d
		goto c
	}
a:
	return 0
}
func Fn18395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	g = Fn14735(m, l2, b+12)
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
	f = Fn17066(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	q = Fn14242(m, f, h, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn14230(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = q
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, u, 8986674, 97)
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
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8986674, 175, 8864470)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		i = e
		goto d
	}
a:
	return 0
}
func Fn18397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	g = Fn14735(m, l2, b+12)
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
	f = Fn17066(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	q = Fn14242(m, f, h, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn14230(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = q
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, u, 8986674, 97)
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
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8986674, 177, 8864485)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		i = e
		goto d
	}
a:
	return 0
}
func Fn18404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, k, f, l, b, d, n, o, p, q, r, g, s, h, t, e int32
	var u, v, w, x, y, z, c, A, i int32
	_ = y
	if l3 != 0 {
		goto c
	}
	b = 0
	if l4&1 != 0 {
		goto d
	}
	i = b
e:
	return i
c:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8977211, 229, 8864255)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 524550, f, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
d:
	d = Fn15594(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		c = b
		goto b
	}
	o = Fn15606(m, d, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		c = b
		goto b
	}
	if l5 != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = s
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn17066(m, t, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Fn18060(m, e, d, v, l0+8, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn14230(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = w
b:
	Fn15598(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = c
	goto e
f:
	q = Fn15952(m, l0+8, l5, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = b
		goto b
	}
	goto g
h:
	h = 0
	goto i
}
func Fn18407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, k, f, l, b, d, n, o, p, q, r, g, s, h, t, e int32
	var u, v, w, x, y, z, c, A, i int32
	_ = y
	if l3 != 0 {
		goto c
	}
	b = 0
	if l4&1 != 0 {
		goto d
	}
	i = b
e:
	return i
c:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8977211, 233, 8864240)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 524550, f, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
d:
	d = Fn15594(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		c = b
		goto b
	}
	o = Fn15518(m, d, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		c = b
		goto b
	}
	if l5 != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = s
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn17066(m, t, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Fn18060(m, e, d, v, l0+8, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn14230(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = w
b:
	Fn15598(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = c
	goto e
f:
	q = Fn15952(m, l0+8, l5, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = b
		goto b
	}
	goto g
h:
	h = 0
	goto i
}
func Fn18643(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var b int64
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15487(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn17071(m, l0+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15843(m, g, h, 8983966, 374)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15843(m, j, k, 8983966, 375)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15843(m, n, o, 8983966, 376)
	a = m.M
	p = m.ExcPending
	if p != 0 {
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
	Fn15841(m, l0, 8983966, 387)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto c
	}
a:
	return
}
func Fn18750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8718060
	d = b + 12
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8659726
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
func Fn18758(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, d, k, f, g, h, l, b, n, i, j, o, p, a int32
	e = 0
	if l0 == e {
		a = e
		goto a
	}
	if l1&7 == 0 {
		goto d
	}
	if l1&2 != 0 {
		goto e
	}
	h = 1
	if l1&h == 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	b = base.B2i32(l != 0)
b:
	n = base.B2i32(l1&4 == 0)
	i = n & b
	if l1&4 == 0 {
		a = i
		goto a
	}
	if b != 0 {
		goto c
	}
	a = i
a:
	return a
d:
	return 1
c:
	j = 0
	o = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if o == j {
		a = j
		goto a
	}
	p = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	a = base.B2i32(p != 0)
	goto a
f:
	if l1&4 == 0 {
		a = h
		goto a
	}
	goto c
e:
	d = 0
	k = base.B2i32(l1&1 == d)
	f = *(*int32)(unsafe.Add(c, uint32(l0)+68))
	g = k & base.B2i32(f != d)
	if l1&1 == d {
		b = g
		goto b
	}
	if f != 0 {
		goto g
	}
	b = g
	goto b
}
func Fn18773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, q, b, r, e, j, f, k, s, l, n, g, t, u, c, v int32
	var w, x, y, z, o, p, A, d, B, C, h int32
	i = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if l0 == i {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = r
g:
	if l1 == 0 {
		goto b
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
h:
	s = Fn27948(m, 8490035, k)
	a = m.M
	if s == 0 {
		goto i
	}
	l = f + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		f = l
		k = n
		goto h
	}
c:
	g = 0
j:
	if g == 0 {
		goto b
	}
	t = Fn15934(m, g, b+12, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == 0 {
		d = c
		goto d
	}
	if c == 0 {
		d = c
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+100))
	w = Fn15755(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn15755(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if w != y {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+80))
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = p + 1
	if base.B2i32(0 < p) == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = A
d:
	if d != 0 {
		h = d
		goto e
	}
b:
	B = Fn15254(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
e:
	m.G0 = b + 16
	return h
f:
	e = 0
	goto g
i:
	g = f
	goto j
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
l:
	h = 0
	goto e
}
func Fn18779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8718060
	d = b + 12
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8659726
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
func Fn18784(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, d, k, f, g, h, l, b, n, i, j, o, p, a int32
	e = 0
	if l0 == e {
		a = e
		goto a
	}
	if l1&7 == 0 {
		goto d
	}
	if l1&2 != 0 {
		goto e
	}
	h = 1
	if l1&h == 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(c, uint32(l0)+68))
	b = base.B2i32(l != 0)
b:
	n = base.B2i32(l1&4 == 0)
	i = n & b
	if l1&4 == 0 {
		a = i
		goto a
	}
	if b != 0 {
		goto c
	}
	a = i
a:
	return a
d:
	return 1
c:
	j = 0
	o = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if o == j {
		a = j
		goto a
	}
	p = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	a = base.B2i32(p != 0)
	goto a
f:
	if l1&4 == 0 {
		a = h
		goto a
	}
	goto c
e:
	d = 0
	k = base.B2i32(l1&1 == d)
	f = *(*int32)(unsafe.Add(c, uint32(l0)+64))
	g = k & base.B2i32(f != d)
	if l1&1 == d {
		b = g
		goto b
	}
	if f != 0 {
		goto g
	}
	b = g
	goto b
}
func Fn18843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, i, c, j, k, l, n, g, o, p, q, f, r, s, t int32
	var u, d, v, e, w int32
	b = 0
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < b {
		goto e
	}
	if l1&3 == 0 {
		e = b
		goto b
	}
	if l0 == 0 {
		e = b
		goto b
	}
	c = Fn15889(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		e = b
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = Fn15902(m, c, 0, 8990353, l0+9, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = b
		goto c
	}
	if l1&1 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if g == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	p = Fn15902(m, c, 0, 8426733, g, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		d = b
		goto c
	}
d:
	f = Fn15899(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		d = b
		goto c
	}
	s = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, f, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15948(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = s
c:
	Fn15890(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = d
b:
	w = m.G0
	m.G0 = w + 32
	return e
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn18881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn15889(m)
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
	f = Fn15899(m, c)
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
	Fn15948(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = u
c:
	Fn15890(m, c)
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
	n = Fn15902(m, c, 0, 8426733, g, l)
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
	p = Fn15108(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn15901(m, c, 0, 8607473, p)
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
func Fn18983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8718060
	d = b + 12
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8659726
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
func Fn19006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, F, r, s, t, g, h, i, u, v, w, j, x, k, G int32
	var H, c, b, d, y, z, I, A, J, B, K, L, l, n, o, C int32
	var N, O, D, E, p, q int32
	e = 0
	if l0 == e {
		q = e
		goto c
	}
	if l1 == 0 {
		q = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if f != F {
		goto a
	}
	if l2&3 == 0 {
		p = 1
		goto d
	}
	if l2&2 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+44))
	g = 0
	if t == g {
		k = g
		goto e
	}
	h = r
	i = s
	u = t
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v == w {
		goto g
	}
	k = v - w
e:
	if k != 0 {
		goto a
	}
h:
	p = 1
d:
	q = p
c:
	return q
a:
	p = 0
	goto d
b:
	if l2&1 == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if G == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if H == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+44))
	b = 0
	if c == b {
		goto i
	}
	if c != 1 {
		goto j
	}
	o = b
	C = b
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	D = C | (N ^ O)
l:
	E = D
m:
	if E == 0 {
		goto h
	}
	goto a
g:
	j = 1
	x = u - j
	if x != 0 {
		h = h + j
		i = i + j
		u = x
		goto f
	}
	k = g
	goto e
i:
	E = 0
	goto m
j:
	d = b
	y = b
n:
	z = l0 + d
	I = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	A = l1 + d
	J = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	B = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(z+B))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(A+B))))
	l = y | (I ^ J) | (K ^ L)
	n = d + 2
	if c&-2 != n {
		d = n
		y = l
		goto n
	}
	if c&1 == 0 {
		D = l
		goto l
	}
	o = n
	C = l
	goto k
}
func Fn19088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, i, j, f, k, l, g, h, b, n, o, p, q, r, s, c int32
	var t, u, d int32
	e = 0
	i = Fn19089(m, l0, l3)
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
	t = Fn15711(m, s, c, c, c)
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
	b = Fn15838(m, h, 8974064, 185)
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
	q = Fn15711(m, o, l1, l2, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15843(m, f, k, 8974064, 183)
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
func Fn19186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, h, i, j, d, k, b, e, f, l, n, o, p, g int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == c {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	f = base.B2i32(b == e)
	if f == e {
		goto c
	}
d:
	if f == 0 {
		goto e
	}
f:
	l = Fn19187(m, l0, 0, l1, l2, l3, l4, l5, l6)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto g
	}
	g = c
h:
	return g
b:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8986566, 131, 8474639)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 150, d, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
c:
	base.MemoryFill(m, l0+16, int32(0), b)
	goto d
e:
	base.MemoryFill(m, l0+80, int32(1), b)
	goto f
g:
	if l2|l4|l6 == 0 {
		goto i
	}
	o = Fn19187(m, l0, 1, l1, l2, l3, l4, l5, l6)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
	goto h
i:
	return 1
}
func Fn19242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, p, q, r, b, d, s, e, t, h, i, u, j, v, w, x int32
	var y, k, f, z, l, A, B, C, D, n, E, o, c int32
	g = 0
	p = Fn19234(m, l0, l2, 13481, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		c = g
		goto b
	}
	if l1 == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if r != 0 {
		goto e
	}
f:
	v = Fn19251(m, l0, l1, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = g
		goto b
	}
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	y = x & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(y)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if k != 0 {
		l = k
		goto d
	}
	f = Fn15015(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = f
	if f != 0 {
		l = f
		goto d
	}
	n = 0
g:
	Fn15016(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = o
	c = o
b:
	return c
a:
	return 0
e:
	b = l0 + 284
	d = l1
h:
	s = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = Fn15801(m, s)
	a = m.M
	t = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	h = Fn15801(m, t)
	a = m.M
	if e != h {
		j = h
		goto i
	}
	i = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if u != 0 {
		b = b + i
		d = d + i
		goto h
	}
	j = e
i:
	if e-j == 0 {
		goto c
	}
	goto f
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	B = Fn15018(m, l, A, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		c = 1
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	n = D
	goto g
}
func Fn19309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, p, q, r, b, d, s, e, t, h, i, u, j, v, w, x int32
	var y, k, f, z, l, A, B, C, D, n, E, o, c int32
	g = 0
	p = Fn19301(m, l0, l2, 13543, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		c = g
		goto b
	}
	if l1 == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if r != 0 {
		goto e
	}
f:
	v = Fn19318(m, l0, l1, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = g
		goto b
	}
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	y = x & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(y)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if k != 0 {
		l = k
		goto d
	}
	f = Fn15015(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = f
	if f != 0 {
		l = f
		goto d
	}
	n = 0
g:
	Fn15016(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = o
	c = o
b:
	return c
a:
	return 0
e:
	b = l0 + 280
	d = l1
h:
	s = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = Fn15801(m, s)
	a = m.M
	t = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	h = Fn15801(m, t)
	a = m.M
	if e != h {
		j = h
		goto i
	}
	i = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if u != 0 {
		b = b + i
		d = d + i
		goto h
	}
	j = e
i:
	if e-j == 0 {
		goto c
	}
	goto f
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	B = Fn15018(m, l, A, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		c = 1
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	n = D
	goto g
}
func Fn19399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, l, d, e, n, c, o, f, p, g, q, r, s, h, i int32
	var t, j int32
	b = Fn15839(m, 16, 8983216, 66)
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
	c = Fn15496(m, d, l2, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	f = Fn15486(m, c)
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
	Fn15498(m, h)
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
	Fn15841(m, q, 8983216, 91)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15841(m, b, 8983216, 92)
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
	e = Fn15852(m, l1, 8983216, 71)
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
func Fn19446(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, b, e, h, i, j, f, k, l, n, o, p, q, r, s int32
	var t, u, d int32
	c = 0
	g = m.G0
	b = g - 80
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
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if h&16 == 0 {
		goto c
	}
	l = Fn15025(m, e, b+16, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		d = c
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	p = o & 199
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = Fn19447(m, l0, q, r, b+16, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = t
a:
	m.G0 = b + 80
	return d
c:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	Fn14960(m, 8983269, 1171, 8717269)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	f = 0
	Fn14961(m, 57, 237, f, f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = c
		goto a
	}
b:
	return 0
}
func Fn19451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, p, q, r, b, d, s, e, t, h, i, u, j, v, w, x int32
	var y, z, k, f, A, l, B, C, D, E, n, F, o, c int32
	g = 0
	p = Fn19439(m, l0, l2, 13671, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		c = g
		goto b
	}
	if l1 == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if r != 0 {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Fn19461(m, l0, l1, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = g
		goto b
	}
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	z = y & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(z)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k != 0 {
		l = k
		goto d
	}
	f = Fn15015(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	if f != 0 {
		l = f
		goto d
	}
	n = 0
g:
	Fn15016(m, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	c = o
b:
	return c
a:
	return 0
e:
	b = l0 + 32
	d = l1
h:
	s = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = Fn15801(m, s)
	a = m.M
	t = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	h = Fn15801(m, t)
	a = m.M
	if e != h {
		j = h
		goto i
	}
	i = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if u != 0 {
		b = b + i
		d = d + i
		goto h
	}
	j = e
i:
	if e-j == 0 {
		goto c
	}
	goto f
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = Fn15018(m, l, B, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		c = 1
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = E
	goto g
}
func Fn19723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn19847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn19765(m, g, e, i, v, l0+32, int32(uint32(w)>>(uint(q)%32))&q, x)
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
func Fn19903(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, l, n, g, h, a, i, j, b, o, k, p, f int32
	if l1 == 0 {
		goto c
	}
	d = 0
	e = 25510496
d:
	l = *(*int32)(unsafe.Add(c, uint32(e)))
	n = Fn27948(m, l1, l)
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
	b = a*12 + 25510508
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
func Fn19966(m *base.Module, l0 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[156]))
	if i != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, _consts[157]))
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
	Fn19966(m, g)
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
	j = *(*int32)(unsafe.Add(a, _consts[158]))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 25702016
	o = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, _consts[159])) = o - k
	p = 25702052
	q = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, _consts[160])) = q - 1
	goto h
}
func Fn20007(m *base.Module, l0 int32) {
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
	Fn19917(m, d, 8397341, 0)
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
func Fn20011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, o, g, p, c, q, d, h, r, e int32
	f = Fn20272(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	switch f {
	case 0:
		goto d
	default:
		e = f
	case 16:
		goto e
	}
b:
	return e
c:
	e = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	g = n + o<<1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	d = *(*int32)(unsafe.Add(a, uint32(k+l&(p<<(uint(c)%32)|q))))
	h = Fn20288(m, l0, int32(uint32((d^base.I32_rotr(d, int32(16)))&-16711936)>>(uint(c)%32))^base.I32_rotr(d, c))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	e = h
	goto b
a:
	return 0
}
func Fn20016(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn19922(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto h
	}
i:
	return 0
b:
	j = Fn19918(m, b, l1, 0)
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
func Fn20049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	i = Fn20060(m, l0, f, l2, l3, l4)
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
func Fn20063(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn20051(m, l0, c, l1, b)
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
	Fn20064(m, d, b, l1)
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
func Fn20122(m *base.Module, l0 int64) int32 {
	u := m.M
	var h, i, j, b, k, l, n, o, c, t, p int32
	var d, q, a, e, r, f, s, g int64
	if 8 <= uint64(l0) {
		goto b
	}
	if uint64(l0) < 2 {
		p = 0
		goto c
	}
	f = l0
	n = 40
d:
	s = f << 1
	o = n - 10
	if uint64(f) < 4 {
		f = s
		n = o
		goto d
	}
	g = s
	c = o
a:
	t = int32(*(*uint16)(unsafe.Add(u, uint32(base.I32_wrap_i64(g)&7<<1)+uint32(_consts[161]))))
	p = c + t - 10
c:
	return base.I32_extend16_s(p)
b:
	h = 40
	if 256 <= uint64(l0) {
		goto e
	}
	a = l0
	b = h
f:
	if uint64(a) < 16 {
		g = a
		c = b
		goto a
	}
	e = a
	k = b
g:
	r = int64(uint64(e) >> 1)
	l = k + 10
	if 31 < uint64(e) {
		e = r
		k = l
		goto g
	}
	g = r
	c = l
	goto a
e:
	d = l0
	i = h
h:
	q = int64(uint64(d) >> 4)
	j = i + 40
	if 4095 < uint64(d) {
		d = q
		i = j
		goto h
	}
	a = q
	b = j
	goto f
}
func Fn20160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, c, f, j, k, l, g int32
	var n, e, h, o, d int64
	i = m.G0
	b = i - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != 36 {
		goto b
	}
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	h = *(*int64)(unsafe.Add(a, uint32(c)))
	if h <= e {
		goto c
	}
	if 0 <= e {
		d = h
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(c)+16))
	d = o
a:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l2))) = d
d:
	g = 0
e:
	m.G0 = b + 16
	return g
b:
	f = 12
	if l1 != f {
		g = f
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	k = Fn19881(m, 9238697, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		goto d
	}
	return 0
c:
	d = e
	goto a
}
func Fn20207(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var i, b, d, j, e, k, l, f, n, g, o, p, q, r, c, h int32
	var s, t, u int32
	var v int64
	i = m.G0
	b = i - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[162]))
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
	h = *(*int32)(unsafe.Add(a, _consts[163]))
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
	Fn19851(m, c, 8573338, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, d, h, i, c, j, k, l int32
	e = m.G0
	b = e - 144
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if g == 0 {
		c = 9355702
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if d == 0 {
		c = 9297691
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + 3
	h = Fn19882(m, 100, b+32, 9297681, b+16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = h
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = base.I32_div_s(l2-l3, int32(20))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn19851(m, l1, 9005159, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 144
		return
	}
b:
	return
}
func Fn20527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, p, q, r, b, f, g, s, h, t, u, v, d, i, w, x int32
	var y, c, j, k, z, l, A, B, C, D, n, E, F, o, G, H int32
	e = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < e {
		goto e
	}
	if l1 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r <= 0 {
		goto a
	}
	b = l1 + 52
	f = e
f:
	g = b - 28
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= s {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = h + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b-31))))
	if t&4 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = *(*int32)(unsafe.Add(a, uint32(v)+24))
	i = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < i {
		goto g
	}
	if d == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y <= 0 {
		goto c
	}
	c = d + 52
	j = i
h:
	k = c - 28
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 <= z {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c-31))))
	if A&4 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	Fn20527(m, l0, D)
	a = m.M
d:
	n = j + 1
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if n < E {
		c = c + 48
		j = n
		goto h
	}
c:
	F = m.G0
	m.G0 = F + 32
b:
	o = f + 1
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o < G {
		b = b + 48
		f = o
		goto f
	}
a:
	H = m.G0
	m.G0 = H + 32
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
func Fn20544(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, l, b, f, g, c, h, i, j, n, o, p, d, k int32
	_ = n
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	if l1 == e {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f <= 0 {
		goto a
	}
	g = f
	c = l1 + 8
	h = e
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14097
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14096
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if i != 0 {
		goto c
	}
	d = g
d:
	k = h + 1
	if k < d {
		g = d
		c = c + 16
		h = k
		goto b
	}
a:
	m.G0 = b + 32
	return
c:
	n = Fn20461(m, b+4, i)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = p
		goto d
	}
	return
}
func Fn20679(m *base.Module, l0 int32) {
	a := m.M
	var g, r, s, h, d, i, b, t, j, u, e, k, v, w, l, f int32
	var n, c, x, o, y, z, p, A, q, B int32
	g = 0
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < g {
		goto c
	}
	if l0 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 0 {
		goto a
	}
	d = g
d:
	i = l0 + 8 + d<<4
e:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t | -2147483648
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j != 173 {
		goto f
	}
	i = b + 12
	goto e
c:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = m.G0
	m.G0 = B + 32
	return
a:
	goto g
f:
	if j == 139 {
		goto h
	}
i:
	q = d + 1
	if q != h {
		d = q
		goto d
	}
	goto a
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(u)+20))
	k = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < k {
		goto j
	}
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l <= 0 {
		goto b
	}
	f = k
k:
	n = e + 8 + f<<4
l:
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x | -2147483648
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if o != 173 {
		goto m
	}
	n = c + 12
	goto l
j:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	A = m.G0
	m.G0 = A + 32
	goto i
b:
	goto n
m:
	if o == 139 {
		goto o
	}
p:
	p = f + 1
	if p != l {
		f = p
		goto k
	}
	goto b
o:
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	Fn20679(m, z)
	a = m.M
	goto p
}
func Fn20693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, g, k, b, h, e, i, l, n, o, p, q, r, c, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f&128 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f | 128
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g <= 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = d + 52
	h = 0
	e = g
c:
	i = *(*int32)(unsafe.Add(a, uint32(b-36)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(i)+29)))
	if l&64 == 0 {
		c = e
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b-31))))
	if n&4 == 0 {
		c = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn20677(m, k, i, p, 64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	c = r
b:
	j = h + 1
	if j < c {
		b = b + 48
		h = j
		e = c
		goto c
	}
a:
	return
d:
	return
}
func Fn20793(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = Fn20042(m, o, c+8, p, q)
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
	Fn19995(m, l0, g, -1, 1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	return
a:
	s = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[164])))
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
func Fn20867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, g, c, b, k, f, d, l, e, h, n, o, p int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i != 118 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if j&128 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(g)+280))
	if c == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == k {
		goto b
	}
	f = c
c:
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != l1 {
		f = d
		goto c
	}
	e = d
	h = f + 12
d:
	if b != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(h))) = n
		o = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 1
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		return 0
	}
a:
	return 0
b:
	e = c
	h = g + 280
	goto d
}
func Fn21100(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, g, w, ab, ac, x, ad, ae, h, af, b, ag, ah, ai, y, z int32
	var A, l, B, aj, C, n, ak, al, am, i, D, o, E, F, G, an int32
	var ao, p, q, r, H, I, ap, e, J, aq, ar, as, K, c, d, s int32
	var L, N, O, t, P, f, Q, j, R, u, S, T, v, k, U, V int32
	var W, X, Y, at, Z, au int32
	var av, aw, ax int64
	aa = m.G0
	g = aa - 16
	m.G0 = g
	w = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if 0 < w {
		goto e
	}
	Fn21088(m, l0, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto f
	}
g:
	m.G0 = g + 16
	return
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	x = w - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = x
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	av = int64(*(*int32)(unsafe.Add(a, uint32(ad+x<<2))))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = av
	ae = m.G0
	h = ae - 16
	m.G0 = h
	af = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if af == 0 {
		goto h
	}
i:
	m.G0 = h + 16
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+68))
	if ar != 1 {
		goto j
	}
	K = J
k:
	c = K + ac
	d = g + 8
	s = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= s {
		goto l
	}
	L = 255
	N = s & L
	O = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	t = O & L
	if 0 <= O {
		goto m
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	f = (P&127 | N<<14) & 2080895
	if 0 <= P {
		goto n
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	j = (t<<14 | Q&127) & 2080895
	if 0 <= Q {
		goto o
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	u = R | f<<14
	S = base.I32_extend8_s(R)
	if 0 <= S {
		goto p
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	v = T&255 | j<<14
	k = j | f<<7
	if 0 <= T {
		goto q
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	V = U&255 | u<<14
	if 0 <= U {
		goto r
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	X = W&255 | v<<14
	Y = V & 2080895
	if 0 <= W {
		goto s
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	Z = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(X<<8&532709120|(at|Y<<(uint(Z)%32))) | base.I64_extend_i32_u(int32(uint32(S)>>3)&Z|k<<4)<<32
a:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	ax = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = aw - ax
	goto g
h:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	if ah == 1 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	i = am + b
	D = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	o = D & 255
	if 0 <= D {
		goto u
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	F = E & 255
	if 0 <= E {
		goto v
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	if 0 <= G {
		goto w
	}
	an = Fn21085(m, i, h+8)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	p = an
	q = ao & 2147483647
c:
	r = q
	H = p + b
x:
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = int32(uint32(r) >> (uint(I) % 32))
	ap = r & I
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(ap)
	e = H
b:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_s(e)
	goto i
t:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if y < A {
		goto y
	}
	l = A
z:
	if l <= b {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(z)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(B+b))))
	if aj != 0 {
		goto B
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(C)
	n = b + C
	if l <= n {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n+B))))
	if ak != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	e = b + 2
	goto b
y:
	l = y
	goto z
A:
	e = b
	goto b
B:
	e = b
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 0
	e = n
	goto b
u:
	r = o
	H = b + 1
	goto x
v:
	p = 2
	q = o<<7&16256 | F
	goto c
w:
	p = 3
	q = F<<7&16256 | o<<14&2080768 | G
	goto c
j:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	K = as + J
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(s) & 255
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(N<<7&16256 | t)
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(f | t<<7&16256)
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(j | f<<7)
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(u|j<<7) | base.I64_extend_i32_u(int32(uint32(f)>>18))<<32
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(v|u<<7&266354560) | base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(V&-266354561|v<<7&266354560) | base.I64_extend_i32_u(int32(uint32(k)>>11))<<32
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(X&-266354561|Y<<7) | base.I64_extend_i32_u(int32(uint32(k)>>4))<<32
	goto a
f:
	return
}
func Fn21214(m *base.Module, l0 int32, l1 int32, l2 int64) {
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
	c = Fn21211(m, l0, 9259476, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = Fn19905(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 100 {
		goto c
	}
	d = Fn19906(m, c, 0)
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
	Fn21212(m, l0, 8885732, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = Fn19911(m, c)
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
func Fn21336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, k, b, c, f, l, g, h, i, j int32
	d = l3
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e)
	if l2 == e {
		goto b
	}
	b = l2
c:
	if uint32(d-16410) < 4294967270 {
		goto a
	}
	if b == 0 {
		goto a
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	if c == 0 {
		goto d
	}
	f = c << 1
e:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(f+(b+84)))))
	if d == l {
		goto a
	}
	g = f - 2
	if g != 0 {
		f = g
		goto e
	}
	if 14 < uint32(c) {
		goto a
	}
	h = c
f:
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(b+h<<(uint(i)%32))+86)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	j = c + i
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(j)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j)
a:
	return
b:
	if l1 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = k
	goto c
d:
	h = e
	goto f
}
func Fn21418(m *base.Module, l0 int32) int32 {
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
	z = Fn22109(m, 1, l0, j+12)
	a = m.M
	m.G0 = j + q
	if 0 < z {
		p = b
		goto a
	}
	c = Fn27955(m, l0)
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
	D = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[165]))))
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
func Fn21422(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, b, f, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, g int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	d = 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0+d<<4)))
	if e != 0 {
		goto e
	}
f:
	g = d + 1
	if g != 63 {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1016)) = 0
	goto c
e:
	c = e
g:
	b = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn21569(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = *(*int32)(unsafe.Add(a, _consts[166]))
	m.T0[j].(func(*base.Module, int32))(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = *(*int32)(unsafe.Add(a, _consts[166]))
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = *(*int32)(unsafe.Add(a, _consts[166]))
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	t = *(*int32)(unsafe.Add(a, _consts[166]))
	m.T0[t].(func(*base.Module, int32))(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[166]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto g
	}
	goto f
a:
	return
}
func Fn21443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, e, c, j, k, l, n, o, p, q, r, d, s int32
	var t, u, v, b, w int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if h&1 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = u
b:
	w = m.G0
	m.G0 = w + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	c = Fn21326(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
	q = Fn21798(m, l1, l2, c, 2, 1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = q
		goto b
	}
a:
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if k == 1 {
		goto g
	}
	o = Fn21798(m, l1, l2, c, 1, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = o
	goto b
g:
	l = Fn21798(m, l1, l2, c, 2, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = l
	goto b
e:
	b = 0
	goto b
}
func Fn21444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, f, j, c, d, k, l, g, e, n, o, p, q, b, r int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto d
	}
	c = 0
e:
	switch l2 - 11 {
	case 0:
		goto f
	default:
	case 4:
		goto g
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+52))
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l1, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto i
	}
	b = p
a:
	r = m.G0
	m.G0 = r + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	c = j
	goto e
g:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	b = g
	goto a
f:
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	b = 0
	goto a
h:
	b = 48
	goto a
i:
	return 0
}
func Fn21509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = Fn13293(m, l1+16408)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[167]))) = l4
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[168]))) = l3
	l = Fn21506(m, l0, l1, l2, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = l
	goto b
}
func Fn21924(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c, f, g, h, l, n, i, o, j, p, q, r int32
	var k int64
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, _consts[166]))
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	return
a:
	b = d
	c = d
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f+b)))
	if g != 0 {
		goto e
	}
f:
	j = c + 1
	if e != j {
		b = b + 4
		c = j
		goto d
	}
	goto b
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto g
	}
	i = f
h:
	*(*int32)(unsafe.Add(a, uint32(i+b))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o - 1
	goto f
g:
	m.T0[h].(func(*base.Module, int32, int32))(m, c, g)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = n
		goto h
	}
c:
	return
}
func Fn22048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn22103(m, b, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		c = d
		goto b
	}
	k = Fn22102(m, b, 9158226, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = d
		goto b
	}
	n = Fn22102(m, b, l3, l4)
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
	f = Fn21866(m, q, r)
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
	Fn21905(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2192))
	v = *(*int32)(unsafe.Add(a, uint32(u+e)))
	Fn21869(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 27
	goto d
}
func Fn22059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, b, c, k, l, d, e, n, h, i, f, o, p, q, r, g int32
	var s int32
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if l == 1 {
		goto c
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+80))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = k
	m.G0 = b + 16
	return g
c:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	e = Fn22058(m, l0, l1, d, d, b+15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if h != 0 {
		goto e
	}
	i = 81
f:
	if e != 0 {
		goto g
	}
	f = i
h:
	if e != 0 {
		g = f
		goto b
	}
	if h == 0 {
		g = f
		goto b
	}
	goto d
a:
	return 0
e:
	i = 0
	goto f
g:
	f = e
	goto h
}
func Fn22094(m *base.Module, l0 int32) int32 {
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
	E = Fn27777(m, c)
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
	J = 25709512
	K = *(*int32)(unsafe.Add(a, _consts[169]))
	if K != J {
		goto l
	}
m:
	L = *(*int32)(unsafe.Add(a, _consts[170]))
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
	Fn21447(m, l0, 8929610, f)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		h = e
		goto a
	}
	return 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = 25709512
	I = *(*int32)(unsafe.Add(a, _consts[169]))
	if I != H {
		goto o
	}
p:
	r = base.B2i32(25709512 == G)
	goto k
o:
	Fn27768(m)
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
	Fn27768(m)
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
	y = 25709512
	if j == 25709584 {
		k = w
		l = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j-4))) = x
	k = w
	l = y
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[171])) = b + 36
	goto u
r:
	A = k
	goto s
}
func Fn22165(m *base.Module, l0 int32, l1 int32) {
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
	d = 8920506
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = *(*int32)(unsafe.Add(a, _consts[172]))
	l = Fn27900(m, e, 8571416, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn27903(m, 10, e)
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
func Fn22401(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+332))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+364))
		f = *(*int32)(unsafe.Add(a, uint32(e)+16))
		m.T0[f].(func(*base.Module, int32))(m, l0)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return
		}
		h = *(*int32)(unsafe.Add(a, uint32(b)+32))
		switch h {
		case 0:
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
			i = *(*int32)(unsafe.Add(a, uint32(l0)+184))
			if i != 0 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(b)+44))
				*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 1
			}
		case 1:
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
		case 2:
			k = *(*int32)(unsafe.Add(a, uint32(l0)+184))
			if k != 0 {
				*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
			} else {
			}
			l = *(*int32)(unsafe.Add(a, uint32(b)+44))
			*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 1
		default:
		}
		n = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 1
		o = m.G0
		m.G0 = o + 32
		return
	}
}
func Fn22432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, j, k, l, n, o, c, d, b, e, h, p, q, r, s, t int32
	var f, i, u, v int32
	g = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < g {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < l {
		goto b
	}
c:
	v = m.G0
	m.G0 = v + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = l1
	d = l3
	b = o
	e = n + 28
	h = g
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(b+12)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[s].(func(*base.Module, int32, int32, int32, int32))(m, l0, b, p+l2<<2, q+r*l4<<2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	f = 4
	i = h + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if i < u {
		c = c + f
		d = d + f
		b = b + 84
		e = e + f
		h = i
		goto d
	}
	goto c
e:
	return
}
func Fn22563(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, b, k, l, c, e, f, n, g, o, h, p, q, r, s int32
	var t, i, u, v, w int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if d < k {
		goto b
	}
c:
	v = Fn22564(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = b + 16
	return v
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	c = l0 + 332
	e = d
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = n << 2
	o = *(*int32)(unsafe.Add(a, uint32(l+136+g)))
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+28))
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, o, h*p, h, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+g))) = s
	i = e + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if i < u {
		c = c + 4
		e = i
		goto d
	}
	goto c
a:
	return 0
}
func Fn22831(m *base.Module, l0 int32, l1 int32) {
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
func Fn23059(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, c, i, j, k, e, d, l, n, o, f, p, q, r int32
	var s, t, u int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23892036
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
	p = Fn23047(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn24872(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = Fn23198(m, l0)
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
func Fn23082(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, d, f, b, i, j, k, l, n, o, g, e, p, q, r int32
	var s, t int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if f == 0 {
		goto e
	}
	Fn23037(m, f, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn23046(m, l0, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	b = Fn25405(m, 20)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	g = 0
i:
	e = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if e != 0 {
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = g
	goto f
a:
	return
g:
	Fn23036(m, b, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k <= 0 {
		g = b
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto h
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32))(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23548(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn23565(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	Fn23539(m, l0)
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
func Fn23670(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, i, j, k, l, b, e, f, d, n, o, p, q int32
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
	q = m.G0
	m.G0 = q + 32
	return l0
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
	return 0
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
func Fn23897(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn23994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, f, g, h, i, c, j, k, l, n int32
	_ = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if b&64 != 0 {
		goto d
	}
	if b&128 != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(g == 0) == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if l2&16 != 0 {
		goto b
	}
	if h&1 == 0 {
		goto b
	}
	Fn23187(m, l1, math.Float64frombits(uint64(0x8000000000000000)))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
d:
	Fn23187(m, l1, math.Float64frombits(uint64(0x7ff8000000000000)))
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
e:
	if b&1 != 0 {
		goto f
	}
	Fn23187(m, l1, math.Float64frombits(uint64(0x7ff0000000000000)))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return
f:
	Fn23187(m, l1, math.Float64frombits(uint64(0xfff0000000000000)))
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
b:
	c = Fn25405(m, 64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
c:
	Fn23195(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
g:
	k = Fn23532(m, c, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24041(m *base.Module, l0 int32) {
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
	g = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23919448
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23919464
	b = c + 16
	l = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == f {
		goto b
	}
	d = Fn26892(m, e)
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
	p = Fn26641(m, l0+4, b, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[173])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+77)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(l0)+73)) = s
	t = Fn26647(m, b)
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
func Fn24124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, i, j, e, k, l, n, o, p, q, r, s, f, t, g int32
	var d, u, v, w, x, c, y int32
	var z, A int64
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
	z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	c = base.B2i32(z == A)
a:
	y = m.G0
	m.G0 = y + 32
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
func Fn24134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, i, j, e, k, l, n, o, p, q, r, s, f, t, g int32
	var d, u, v, w, x, y, z, c, A int32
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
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
func Fn24139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, i, j, e, k, l, n, o, p, q, r, s, f, t, g int32
	var d, u, v, w, x, c, y int32
	var z, A float64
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
	z = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	A = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	c = base.F64_eq(z, A)
a:
	y = m.G0
	m.G0 = y + 32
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
func Fn24252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, e, j, k, l, b, n, d, o, p, q, r, f, s, t int32
	var u, c, v, g int32
	_ = p
	if l1 != 0 {
		goto c
	}
	e = Fn24250(m, l0, l2)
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
	h = Fn24249(m, l0, l1, l2)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return h
	}
a:
	return 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = Fn25405(m, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	p = Fn24240(m, b, l)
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
	Fn25951(m, e)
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
func Fn24427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, r, i, s, t, j, k, l, u, f, g, v, h, c, n, d int32
	var b, w, o, x, y, z, e, A, B, p, C, D, E int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+132))
	i = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	if l1 != 0 {
		goto a
	}
	if i == 256 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if j < 0 {
		goto f
	}
	k = j >> 5
g:
	if k <= 0 {
		goto a
	}
	l = 0
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if f < l {
		goto h
	}
	g = f >> 5
i:
	if uint32(g) <= uint32(l) {
		d = 65535
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if f&2 != 0 {
		goto j
	}
	h = v
k:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(h+0))))
	if c&63488 != 55296 {
		d = c
		goto b
	}
	if c&1024 == 0 {
		goto l
	}
	d = c
b:
	b = d
m:
	if uint32(b) <= 55295 {
		goto n
	}
	if uint32(b) <= 65535 {
		goto o
	}
	if 1114111 < uint32(b) {
		e = 4756
		goto c
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[175]))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+y<<1)+uint32(_consts[176]))))
	e = b&31 + z<<2
c:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[176]))))
	if base.B2i32(A&31 == 2) == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < B {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if p == 0 {
		goto a
	}
	switch i - 258 {
	case 0:
		goto d
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
a:
	return
e:
	return
f:
	k = t
	goto g
h:
	g = u
	goto i
j:
	h = l2 + 6
	goto k
l:
	if 1 == g {
		d = c
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if n&64512 != 56320 {
		d = c
		goto b
	}
	b = c<<10 + n - 56613888
	goto m
n:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[176]))))
	e = b&31 + w<<2
	goto c
o:
	if uint32(b) < 56320 {
		goto r
	}
	o = 0
s:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+o)+uint32(_consts[176]))))
	e = b&31 + x<<2
	goto c
r:
	o = 640
	goto s
d:
	Fn26708(m, l2, p, l0+128, 768)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	goto a
q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+262)))
	if D == 0 {
		goto a
	}
	goto d
p:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+261)))
	if C != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn24478(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, d, j, k, l, n, o, c, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_, _, _ = s, u, w
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23933744
	b = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if b != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if d != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	Fn25407(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if c != 0 {
		goto h
	}
b:
	s = Fn25523(m, l0+232)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26647(m, l0+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26647(m, l0+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn22986(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = m.G0
	m.G0 = A + 32
	return y
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[h].(func(*base.Module, int32))(m, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto e
	}
a:
	return 0
f:
	j = Fn25953(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn24872(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, g, c, n, d, o, h, i, e, p, f, q, j, r, s int32
	var k int32
	b = 0
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l <= b {
		goto c
	}
	k = b
d:
	return k
c:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	c = base.I32_extend16_s(g)
	if g&17 != 0 {
		d = 0
		goto a
	}
	if c&2 != 0 {
		d = l1 + 6
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = n
a:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c < 0 {
		goto e
	}
	h = c >> 5
f:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	e = base.I32_extend16_s(i)
	if i&17 != 0 {
		f = b
		goto b
	}
	if e&2 != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	f = p
b:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e < 0 {
		goto h
	}
	j = e >> 5
i:
	r = Fn24523(m, l0, d, h, f, j, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto j
	}
	k = r
	goto d
e:
	h = o
	goto f
g:
	f = l2 + 6
	goto b
h:
	j = q
	goto i
j:
	return 0
}
func Fn24575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, g, h, i, j, k, l, n, e, f, b, o, c int32
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < g {
		goto a
	}
	Fn26494(m, 25704324)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if i == 0 {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(a, _consts[177]))
	Fn27779(m, k)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < l {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if e == 0 {
		c = d
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f <= 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	b = 1
g:
	if f <= b {
		c = b
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l2+b<<2))) = o
	c = b + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
a:
	return
b:
	return
d:
	Fn24572(m, l0, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto e
f:
	b = 0
	goto g
}
func Fn24642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, D, e, E, b, f, t, n, g, F, c, h, G, o, H, u int32
	var v, p, I, q, i, J, w, x, K, y, L, r, j, z, N, A int32
	var O, P, d, Q, s, k, B, R, C, S, T int32
	_, _, _ = K, Q, S
	l = 0
	D = m.G0
	e = D + -64
	m.G0 = e
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	if l3 <= l {
		goto b
	}
	b = l2
	f = l
	t = -1
	n = l
f:
	g = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if h&17 != 0 {
		o = g
		goto c
	}
	if h&2 != 0 {
		o = l0 + 6
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = G
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < 0 {
		goto g
	}
	u = h >> 5
h:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	p = base.I32_extend16_s(v)
	if v&17 != 0 {
		q = g
		goto d
	}
	if p&2 != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = I
d:
	i = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p < i {
		goto j
	}
	w = p >> 5
k:
	x = 0
	K = Fn26873(m, o+l1<<1, u-l1, q, w, x, c+8, c+4, c+12)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if r < x {
		goto l
	}
	j = r >> 5
m:
	if y != j {
		goto n
	}
o:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = P
a:
	m.G0 = c + 16
	Q = base.B2i32(f < d)
	if f < d {
		goto p
	}
	s = f
q:
	if f < d {
		goto r
	}
	k = t
s:
	B = n + 1
	if l3 != B {
		b = b - -64
		f = s
		t = k
		n = B
		goto f
	}
	if k < 0 {
		goto b
	}
	Fn22825(m, l4, 2, k*3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	C = l1 + s
t:
	S = Fn26647(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	m.G0 = e - -64
	return C
b:
	C = 0 - l1
	goto t
g:
	u = H
	goto h
i:
	q = b + 6
	goto d
j:
	w = J
	goto k
l:
	j = L
	goto m
n:
	if j == 0 {
		d = i
		goto a
	}
	z = j - 1
	if y != z {
		d = i
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r&2 != 0 {
		goto u
	}
	A = N
v:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1+A))))
	if O != 46 {
		d = i
		goto a
	}
	goto o
u:
	A = b + 6
	goto v
p:
	s = d
	goto q
r:
	k = n
	goto s
e:
	return 0
}
func Fn24678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, t, f, n, u, o, g, v, w, h, i, x, j, p, b int32
	var q, r, s, e, k, l, y, z int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if f < 0 {
		goto c
	}
	n = f >> 5
d:
	if uint32(n) <= uint32(d) {
		l = 65535
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f&2 != 0 {
		goto e
	}
	o = u
f:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+o))))
	if g&64512 == 55296 {
		goto g
	}
h:
	if g&63488 != 55296 {
		l = g
		goto b
	}
	return 0
b:
	y = Fn26551(m, l1, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
	return base.B2i32(y != 0)
c:
	n = t
	goto d
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if h < 0 {
		goto k
	}
	i = h >> 5
l:
	if uint32(i) <= uint32(d) {
		e = 65535
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h&2 != 0 {
		goto m
	}
	j = x
n:
	p = j + d<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if b&63488 != 55296 {
		e = b
		goto a
	}
	if b&1024 == 0 {
		goto o
	}
	if d <= 0 {
		e = b
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(p-2))))
	if s&64512 != 55296 {
		e = b
		goto a
	}
	e = b + s<<10 - 56613888
a:
	k = e
p:
	if k != -1 {
		l = k
		goto b
	}
	return 0
e:
	o = c + 6
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d+1 < v {
		goto j
	}
	goto h
k:
	i = w
	goto l
m:
	j = c + 6
	goto n
o:
	q = d + 1
	if q == i {
		e = b
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(j+q<<1))))
	if r&64512 != 56320 {
		e = b
		goto a
	}
	k = b<<10 + r - 56613888
	goto p
i:
	return 0
}
func Fn24696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, f, p, q, r, s, t, g, u, h, v, i, d, w, e int32
	var j, k, x, l, y, z, n, A, b int32
	c = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	p = *(*int32)(unsafe.Add(a, uint32(o-f)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r-f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if q != t {
		b = c
	} else {
		g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
		if g&1 != 0 {
			u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
			b = u
		} else {
			h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
			if h&1 != 0 {
				b = c
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				i = base.I32_extend16_s(g)
				if i < 0 {
					d = v
				} else {
					d = i >> 5
				}
				w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				e = base.I32_extend16_s(h)
				if e < 0 {
					j = w
				} else {
					j = e >> 5
				}
				if d != j {
					b = c
				} else {
					k = l0 + 4
					x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
					if e&2 != 0 {
						l = l1 + 10
					} else {
						l = x
					}
					y = *(*int32)(unsafe.Add(a, uint32(k)+16))
					z = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
					if z&2 != 0 {
						n = l0 + 10
					} else {
						n = y
					}
					A = Fn27942(m, n, l, d<<1)
					a = m.M
					b = base.B2i32(base.B2i32(A == 0) != 0)
				}
			}
		}
	}
	return b & 1
}
func Fn24897(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, ar, J, d, t, as, u, at, au, b, av, aw, ax, ay, az, K int32
	var aA, aB, h, v, aC, aD, aE, w, aF, L, N, aG, aH, O, aI, aJ int32
	var P, x, aK, Q, aL, i, aM, aN, R, e, j, aO, aP, y, S, aQ int32
	var aR, T, U, V, z, W, A, X, Y, aS, aT, aU, aV, Z, aW, aX int32
	var k, c, aa, aY, aZ, l, B, a0, a1, a2, C, a3, ab, ac, a4, a5 int32
	var ad, a6, a7, ae, D, a8, af, a9, n, ba, bb, ag, f, o, bc, bd int32
	var E, ah, be, bf, ai, aj, ak, F, al, G, am, an, bg, bh, bi, bj int32
	var ao, bk, bl, p, q int32
	var H, r, ap, bm, bn, I, s, aq, bo, bp float64
	var bq, br, bs, bt, bu, bv, bw, bx int64
	g = 0
	ar = m.G0
	J = 16
	d = ar - J
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	t = d + 12
	as = m.G0
	u = as - J
	m.G0 = u
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if g < at {
		b = g
		goto f
	}
	H = base.F64_floor(base.F64_div(l1, float64(8.64e+07)))
	if base.F64_gt(H, float64(2.147483647e+09))|base.F64_lt(H, float64(-2.147483648e+09)) != 0 {
		goto l
	}
	au = Fn23282(m, base.I32_trunc_sat_f64_s(H), u+14, t)
	a = m.M
	b = au
f:
	m.G0 = u + 16
	av = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if b < av {
		goto m
	}
	K = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if b < aA {
		k = K
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aB < b {
		k = K
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	v = *(*int32)(unsafe.Add(a, uint32(h)+24))
	switch v {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if v != 3 {
		e = i
		goto a
	}
	if Q != 1 {
		e = i
		goto a
	}
	if i != 29 {
		e = i
		goto a
	}
	if b&3 != 0 {
		goto p
	}
	aM = base.I32_rem_s(b, int32(100))
	if aM != 0 {
		goto q
	}
	aN = base.I32_rem_s(b, int32(400))
	if aN != 0 {
		goto r
	}
	R = 29
s:
	e = R
a:
	bt = Fn23280(m, b, Q, e)
	a = m.M
	j = base.B2i32(v == 3)
	r = base.F64_convert_i64_s(bt)
g:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	y = base.I32_trunc_sat_f64_s(r)
	S = y + 5
	if -5 <= y {
		goto t
	}
	aR = base.I32_div_u_s(-6-y, int32(7))
	T = aR ^ -1
u:
	U = S + T*-7
	if U != 0 {
		goto v
	}
	V = 7
w:
	z = aP - V
	if j != 0 {
		goto x
	}
	W = 7
y:
	A = 0
	if j != 0 {
		goto z
	}
	X = base.B2i32(z < A)
A:
	if X != 0 {
		goto B
	}
	Y = A
C:
	ap = base.F64_add(r, base.F64_convert_i32_s(z+Y))
D:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_add(base.F64_mul(ap, float64(8.64e+07)), base.F64_convert_i32_s(aT))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	if aV != 2 {
		goto E
	}
F:
	Z = 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	if aX != 0 {
		k = Z
		goto c
	}
	bn = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_sub(bn, base.F64_convert_i32_s(l3))
	k = Z
c:
	if k == 0 {
		q = g
		goto d
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(I, l1) == 0 {
		goto G
	}
H:
	c = b + 1
	aa = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c < aY {
		p = aa
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aZ < c {
		p = aa
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	B = *(*int32)(unsafe.Add(a, uint32(l)+24))
	switch B {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if B != 3 {
		f = n
		goto b
	}
	if af != 1 {
		f = n
		goto b
	}
	if n != 29 {
		f = n
		goto b
	}
	if c&3 != 0 {
		goto K
	}
	ba = base.I32_rem_s(c, int32(100))
	if ba != 0 {
		goto L
	}
	bb = base.I32_rem_s(c, int32(400))
	if bb != 0 {
		goto M
	}
	ag = 29
N:
	f = ag
b:
	bx = Fn23280(m, c, af, f)
	a = m.M
	o = base.B2i32(B == 3)
	s = base.F64_convert_i64_s(bx)
h:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	E = base.I32_trunc_sat_f64_s(s)
	ah = E + 5
	if -5 <= E {
		goto O
	}
	bf = base.I32_div_u_s(-6-E, int32(7))
	ai = bf ^ -1
P:
	aj = ah + ai*-7
	if aj != 0 {
		goto Q
	}
	ak = 7
R:
	F = bd - ak
	if o != 0 {
		goto S
	}
	al = 7
T:
	G = 0
	if o != 0 {
		goto U
	}
	am = base.B2i32(F < G)
V:
	if am != 0 {
		goto W
	}
	an = G
X:
	aq = base.F64_add(s, base.F64_convert_i32_s(F+an))
Y:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_add(base.F64_mul(aq, float64(8.64e+07)), base.F64_convert_i32_s(bh))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	if bj != 2 {
		goto Z
	}
aa:
	ao = 1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	if bl != 0 {
		p = ao
		goto e
	}
	bp = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_sub(bp, base.F64_convert_i32_s(l3))
	p = ao
e:
	q = p
d:
	m.G0 = d + 16
	return q
l:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	b = g
	goto f
m:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, l5)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		q = ay
		goto d
	}
	return 0
o:
	w = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	L = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if 0 < w {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	O = 7
	if b&3 != 0 {
		x = 0
		goto i
	}
	aI = base.I32_rem_s(b, int32(100))
	if aI != 0 {
		x = 12
		goto i
	}
	aJ = base.I32_rem_s(b, int32(400))
	if aJ != 0 {
		goto ac
	}
	P = 12
ad:
	x = P
i:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(x+(aH+23896832)))))
	bs = Fn23280(m, b, L, aK)
	a = m.M
	j = 1
	r = base.F64_add(base.F64_convert_i32_s(w*O+O), base.F64_convert_i64_s(bs))
	goto g
n:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	bq = Fn23280(m, b, aC, aE)
	a = m.M
	ap = base.F64_convert_i64_s(bq)
	goto D
ab:
	N = 7
	br = Fn23280(m, b, L, 1)
	a = m.M
	j = 0
	r = base.F64_add(base.F64_convert_i32_u(w*N-N), base.F64_convert_i64_s(br))
	goto g
ac:
	P = 0
	goto ad
p:
	e = 28
	goto a
q:
	e = 29
	goto a
r:
	R = 28
	goto s
t:
	aQ = base.I32_div_u_s(S, int32(7))
	T = aQ
	goto u
v:
	V = U
	goto w
x:
	W = -7
	goto y
z:
	X = base.B2i32(A < z)
	goto A
B:
	Y = W
	goto C
E:
	bm = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_sub(bm, base.F64_convert_i32_s(l2))
	goto F
j:
	*(*float64)(unsafe.Add(a, uint32(l5))) = I
	q = 1
	goto d
G:
	if l4 != 0 {
		goto j
	}
	if base.F64_ne(l1, I) != 0 {
		goto j
	}
	goto H
J:
	C = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if 0 < C {
		goto ae
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ad = 7
	if c&3 != 0 {
		D = 0
		goto k
	}
	a6 = base.I32_rem_s(c, int32(100))
	if a6 != 0 {
		D = 12
		goto k
	}
	a7 = base.I32_rem_s(c, int32(400))
	if a7 != 0 {
		goto af
	}
	ae = 12
ag:
	D = ae
k:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(D+(a5+23896832)))))
	bw = Fn23280(m, c, ab, a8)
	a = m.M
	o = 1
	s = base.F64_add(base.F64_convert_i32_s(C*ad+ad), base.F64_convert_i64_s(bw))
	goto h
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	bu = Fn23280(m, c, a0, a2)
	a = m.M
	aq = base.F64_convert_i64_s(bu)
	goto Y
ae:
	ac = 7
	bv = Fn23280(m, c, ab, 1)
	a = m.M
	o = 0
	s = base.F64_add(base.F64_convert_i32_u(C*ac-ac), base.F64_convert_i64_s(bv))
	goto h
af:
	ae = 0
	goto ag
K:
	f = 28
	goto b
L:
	f = 29
	goto b
M:
	ag = 28
	goto N
O:
	be = base.I32_div_u_s(ah, int32(7))
	ai = be
	goto P
Q:
	ak = aj
	goto R
S:
	al = -7
	goto T
U:
	am = base.B2i32(G < F)
	goto V
W:
	an = al
	goto X
Z:
	bo = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_sub(bo, base.F64_convert_i32_s(l2))
	goto aa
}
func Fn24898(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, ar, J, d, t, as, u, at, au, b, av, aw, ax, ay, az, K int32
	var aA, aB, h, v, aC, aD, aE, w, aF, L, N, aG, aH, O, aI, aJ int32
	var P, x, aK, Q, aL, i, aM, aN, R, e, j, aO, aP, y, S, aQ int32
	var aR, T, U, V, z, W, A, X, Y, aS, aT, aU, aV, Z, aW, aX int32
	var k, c, aa, aY, aZ, l, B, a0, a1, a2, C, a3, ab, ac, a4, a5 int32
	var ad, a6, a7, ae, D, a8, af, a9, n, ba, bb, ag, f, o, bc, bd int32
	var E, ah, be, bf, ai, aj, ak, F, al, G, am, an, bg, bh, bi, bj int32
	var ao, bk, bl, p, q int32
	var H, r, ap, bm, bn, I, s, aq, bo, bp float64
	var bq, br, bs, bt, bu, bv, bw, bx int64
	g = 0
	ar = m.G0
	J = 16
	d = ar - J
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	t = d + 12
	as = m.G0
	u = as - J
	m.G0 = u
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if g < at {
		b = g
		goto f
	}
	H = base.F64_floor(base.F64_div(l1, float64(8.64e+07)))
	if base.F64_gt(H, float64(2.147483647e+09))|base.F64_lt(H, float64(-2.147483648e+09)) != 0 {
		goto l
	}
	au = Fn23282(m, base.I32_trunc_sat_f64_s(H), u+14, t)
	a = m.M
	b = au
f:
	m.G0 = u + 16
	av = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if av < b {
		goto m
	}
	K = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if b < aA {
		k = K
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aB < b {
		k = K
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	v = *(*int32)(unsafe.Add(a, uint32(h)+24))
	switch v {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if v != 3 {
		e = i
		goto a
	}
	if Q != 1 {
		e = i
		goto a
	}
	if i != 29 {
		e = i
		goto a
	}
	if b&3 != 0 {
		goto p
	}
	aM = base.I32_rem_s(b, int32(100))
	if aM != 0 {
		goto q
	}
	aN = base.I32_rem_s(b, int32(400))
	if aN != 0 {
		goto r
	}
	R = 29
s:
	e = R
a:
	bt = Fn23280(m, b, Q, e)
	a = m.M
	j = base.B2i32(v == 3)
	r = base.F64_convert_i64_s(bt)
g:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	y = base.I32_trunc_sat_f64_s(r)
	S = y + 5
	if -5 <= y {
		goto t
	}
	aR = base.I32_div_u_s(-6-y, int32(7))
	T = aR ^ -1
u:
	U = S + T*-7
	if U != 0 {
		goto v
	}
	V = 7
w:
	z = aP - V
	if j != 0 {
		goto x
	}
	W = 7
y:
	A = 0
	if j != 0 {
		goto z
	}
	X = base.B2i32(z < A)
A:
	if X != 0 {
		goto B
	}
	Y = A
C:
	ap = base.F64_add(r, base.F64_convert_i32_s(z+Y))
D:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_add(base.F64_mul(ap, float64(8.64e+07)), base.F64_convert_i32_s(aT))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	if aV != 2 {
		goto E
	}
F:
	Z = 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	if aX != 0 {
		k = Z
		goto c
	}
	bn = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_sub(bn, base.F64_convert_i32_s(l3))
	k = Z
c:
	if k == 0 {
		q = g
		goto d
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_gt(I, l1) == 0 {
		goto G
	}
H:
	c = b - 1
	aa = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c < aY {
		p = aa
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aZ < c {
		p = aa
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	B = *(*int32)(unsafe.Add(a, uint32(l)+24))
	switch B {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if B != 3 {
		f = n
		goto b
	}
	if af != 1 {
		f = n
		goto b
	}
	if n != 29 {
		f = n
		goto b
	}
	if c&3 != 0 {
		goto K
	}
	ba = base.I32_rem_s(c, int32(100))
	if ba != 0 {
		goto L
	}
	bb = base.I32_rem_s(c, int32(400))
	if bb != 0 {
		goto M
	}
	ag = 29
N:
	f = ag
b:
	bx = Fn23280(m, c, af, f)
	a = m.M
	o = base.B2i32(B == 3)
	s = base.F64_convert_i64_s(bx)
h:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	E = base.I32_trunc_sat_f64_s(s)
	ah = E + 5
	if -5 <= E {
		goto O
	}
	bf = base.I32_div_u_s(-6-E, int32(7))
	ai = bf ^ -1
P:
	aj = ah + ai*-7
	if aj != 0 {
		goto Q
	}
	ak = 7
R:
	F = bd - ak
	if o != 0 {
		goto S
	}
	al = 7
T:
	G = 0
	if o != 0 {
		goto U
	}
	am = base.B2i32(F < G)
V:
	if am != 0 {
		goto W
	}
	an = G
X:
	aq = base.F64_add(s, base.F64_convert_i32_s(F+an))
Y:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_add(base.F64_mul(aq, float64(8.64e+07)), base.F64_convert_i32_s(bh))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	if bj != 2 {
		goto Z
	}
aa:
	ao = 1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	if bl != 0 {
		p = ao
		goto e
	}
	bp = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_sub(bp, base.F64_convert_i32_s(l3))
	p = ao
e:
	q = p
d:
	m.G0 = d + 16
	return q
l:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	b = g
	goto f
m:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, l5)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		q = ay
		goto d
	}
	return 0
o:
	w = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	L = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if 0 < w {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	O = 7
	if b&3 != 0 {
		x = 0
		goto i
	}
	aI = base.I32_rem_s(b, int32(100))
	if aI != 0 {
		x = 12
		goto i
	}
	aJ = base.I32_rem_s(b, int32(400))
	if aJ != 0 {
		goto ac
	}
	P = 12
ad:
	x = P
i:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(x+(aH+23896832)))))
	bs = Fn23280(m, b, L, aK)
	a = m.M
	j = 1
	r = base.F64_add(base.F64_convert_i32_s(w*O+O), base.F64_convert_i64_s(bs))
	goto g
n:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	bq = Fn23280(m, b, aC, aE)
	a = m.M
	ap = base.F64_convert_i64_s(bq)
	goto D
ab:
	N = 7
	br = Fn23280(m, b, L, 1)
	a = m.M
	j = 0
	r = base.F64_add(base.F64_convert_i32_u(w*N-N), base.F64_convert_i64_s(br))
	goto g
ac:
	P = 0
	goto ad
p:
	e = 28
	goto a
q:
	e = 29
	goto a
r:
	R = 28
	goto s
t:
	aQ = base.I32_div_u_s(S, int32(7))
	T = aQ
	goto u
v:
	V = U
	goto w
x:
	W = -7
	goto y
z:
	X = base.B2i32(A < z)
	goto A
B:
	Y = W
	goto C
E:
	bm = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_sub(bm, base.F64_convert_i32_s(l2))
	goto F
j:
	*(*float64)(unsafe.Add(a, uint32(l5))) = I
	q = 1
	goto d
G:
	if l4 != 0 {
		goto j
	}
	if base.F64_ne(l1, I) != 0 {
		goto j
	}
	goto H
J:
	C = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if 0 < C {
		goto ae
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ad = 7
	if c&3 != 0 {
		D = 0
		goto k
	}
	a6 = base.I32_rem_s(c, int32(100))
	if a6 != 0 {
		D = 12
		goto k
	}
	a7 = base.I32_rem_s(c, int32(400))
	if a7 != 0 {
		goto af
	}
	ae = 12
ag:
	D = ae
k:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(D+(a5+23896832)))))
	bw = Fn23280(m, c, ab, a8)
	a = m.M
	o = 1
	s = base.F64_add(base.F64_convert_i32_s(C*ad+ad), base.F64_convert_i64_s(bw))
	goto h
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	bu = Fn23280(m, c, a0, a2)
	a = m.M
	aq = base.F64_convert_i64_s(bu)
	goto Y
ae:
	ac = 7
	bv = Fn23280(m, c, ab, 1)
	a = m.M
	o = 0
	s = base.F64_add(base.F64_convert_i32_u(C*ac-ac), base.F64_convert_i64_s(bv))
	goto h
af:
	ae = 0
	goto ag
K:
	f = 28
	goto b
L:
	f = 29
	goto b
M:
	ag = 28
	goto N
O:
	be = base.I32_div_u_s(ah, int32(7))
	ai = be
	goto P
Q:
	ak = aj
	goto R
S:
	al = -7
	goto T
U:
	am = base.B2i32(G < F)
	goto V
W:
	an = al
	goto X
Z:
	bo = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_sub(bo, base.F64_convert_i32_s(l2))
	goto aa
}
func Fn24911(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, j, f, g, d, h int32
	var i, e, b float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c <= 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = c + 1
	d = j + c<<3 - 8
c:
	i = *(*float64)(unsafe.Add(a, uint32(d)))
	if f == 2 {
		goto d
	}
	e = base.F64_sub(i, base.F64_convert_i32_s(l2))
e:
	if f != 0 {
		goto f
	}
	b = base.F64_sub(e, base.F64_convert_i32_s(l3))
g:
	if base.F64_lt(b, l1) != 0 {
		goto a
	}
	if base.B2i32(l4 != 0)&base.F64_eq(l1, b) != 0 {
		goto a
	}
	h = g - 1
	if 2 <= h {
		g = h
		d = d - 8
		goto c
	}
	return 0
b:
	return 0
a:
	*(*float64)(unsafe.Add(a, uint32(l5))) = b
	return 1
d:
	e = i
	goto e
f:
	b = e
	goto g
}
func Fn24930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if n != 23934216 {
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
		h = 9355702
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
	i = 8454269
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
	g = 9355702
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
func Fn24996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, r, c, s, l, i, t, u, v, w, x, n, j, o, y, g int32
	var b, z, d, A, k, B, h, C, p, q, D, f int32
	e = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	if l4 == e {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < s {
		f = e
		goto a
	}
	if uint32(l1) < 29 {
		goto g
	}
	l = 0
h:
	if l == 0 {
		goto i
	}
	i = Fn12103(m, l0, 23915624, 23892336, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if i == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+156))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	n = w + l1<<6
	j = n + 4
	o = c + 12
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if g < 0 {
		goto k
	}
	b = g >> 5
l:
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if z <= 0 {
		goto m
	}
	p = b
n:
	q = p
o:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	f = q
a:
	m.G0 = c + 16
	return f
f:
	f = e
	goto a
g:
	l = l0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	f = e
	goto a
c:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	f = e
	goto a
k:
	b = y
	goto l
m:
	if l3 < 0 {
		goto d
	}
	if g&1 != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if l3 == 0 {
		goto e
	}
	if d != 0 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	q = b
	goto o
e:
	if b <= 0 {
		h = d
		goto b
	}
	if l3 < b {
		h = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if g&2 != 0 {
		goto p
	}
	k = A
q:
	if k == d {
		h = d
		goto b
	}
	Fn26902(m, d, k, b)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	h = B
b:
	C = Fn26906(m, h, l3, b, l4)
	a = m.M
	p = C
	goto n
p:
	k = n + 10
	goto q
}
func Fn24997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+260)) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+96))
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, 5, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = g
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+96))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+281)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(l0)+280)) = uint8(base.B2i32(k == 20))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+120))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, b+12)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+284)) = q
		m.G0 = b + 16
		return l0
	}
a:
	return 0
}
func Fn25000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, l, c, n, o, b, i, p, f, q, r, s, t, u, d, g int32
	var j, v, k, w, x, y, h int32
	_ = x
	e = 0
	l = m.G0
	c = l - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < n {
		h = e
		goto a
	}
	if l0 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	h = e
a:
	m.G0 = c + 80
	return h
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 23934216 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	b = c + 16
	i = int32(uint32(l2) >> 31)
	p = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f == 0 {
		goto k
	}
	if l2 < -1 {
		goto b
	}
	if base.B2i32(i == 0)&base.B2i32(l2 == -1) != 0 {
		goto b
	}
	if i == 0 {
		goto d
	}
	if l2 == -1 {
		goto d
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f+l2<<1))))
	if r != 0 {
		goto b
	}
	d = l2
	g = 8
e:
	if d <= 1023 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	j = g | -32
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + base.B2i32(i != 0)
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	k = Fn24544(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	if k == 0 {
		goto n
	}
o:
	x = Fn26647(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	h = k
	goto a
h:
	if l1 != 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	h = e
	goto a
k:
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(q)
	goto f
d:
	if l2 != -1 {
		d = l2
		g = 8
		goto e
	}
	t = Fn26892(m, f)
	a = m.M
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	d = t
	g = u
	goto e
b:
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto f
l:
	j = g&31 | d<<5
	goto m
g:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto o
}
func Fn25054(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, e, b, f, g, c, l, h, d, i, j int32
	if l1 <= 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	b = k
	f = l1 + 1
d:
	if b == e {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if e != 0 {
		goto c
	}
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = b
	return
a:
	return
c:
	c = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = c
	if g&64512 != 55296 {
		d = c
		goto b
	}
	if c == e {
		d = c
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if l&64512 != 56320 {
		d = c
		goto b
	}
	h = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = h
	d = h
b:
	i = 1
	j = f - i
	if uint32(i) < uint32(j) {
		b = d
		f = j
		goto d
	}
	goto a
	goto a
}
func Fn25101(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23943312
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 0
	v = Fn25294(m, l0)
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
	Fn25407(m, k)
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
func Fn25109(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23943468
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn25407(m, h)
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
	w = Fn26647(m, l0+20)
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
func Fn25110(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, i, b, j, k, l, c, n, o, p, d, q, r, s int32
	var e, t, u, v, w, x, y, z int32
	_ = w
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23943468
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn25407(m, h)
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
	w = Fn26647(m, l0+20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn24872(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = m.G0
	m.G0 = z + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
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
func Fn25267(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn25295(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23946460
	e = 76
	k = Fn26640(m, b+e, l1+e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 140
	n = Fn26640(m, b+f, l1+f)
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
	g = Fn25405(m, 220)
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
	t = Fn25267(m, g, s)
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
func Fn25355(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn25357(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, f, Z, x, l, aa, g, y, z, b, n, A, o, B, C, c int32
	var ab, D, E, F, p, G, H, I, q, J, r, K, s, L, N, d int32
	var e, h, O, P, Q, t, R, S, u, i, T, v, j, k, w, U int32
	var V, W, X int32
	Y = m.G0
	f = Y - 32
	m.G0 = f
	if 0 <= l1 {
		goto d
	}
	Z = 45
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Z)
	x = 0 - l1
	l = 1
e:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+29)) = uint8(aa)
	g = x
	y = f + 29
	z = l
f:
	b = y - 1
	n = 10
	A = base.I32_div_u_s(g, n)
	o = g - A*n
	if uint32(o&254) < uint32(n) {
		goto g
	}
	B = o + 55
h:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(B)
	C = z + 1
	if 10 <= uint32(g) {
		g = A
		y = b
		z = C
		goto f
	}
	c = l0 + l
	if (b^c)&3 != 0 {
		goto i
	}
	if b&3 == 0 {
		d = b
		e = c
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
	if D == 0 {
		goto a
	}
	E = 1
	F = c + E
	p = b + E
	if p&3 == 0 {
		goto j
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
	if G == 0 {
		goto a
	}
	H = 2
	I = c + H
	q = b + H
	if q&3 == 0 {
		goto k
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(J)
	if J == 0 {
		goto a
	}
	r = 3
	K = c + r
	s = b + r
	if s&r == 0 {
		goto l
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(L)
	if L == 0 {
		goto a
	}
	N = 4
	d = b + N
	e = c + N
b:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	O = -2139062144
	if (16843008-h|h)&O != O {
		v = d
		j = h
		k = e
		goto c
	}
	P = d
	Q = h
	t = e
m:
	*(*int32)(unsafe.Add(a, uint32(t))) = Q
	R = 4
	S = t + R
	u = P + R
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	T = -2139062144
	if (16843008-i|i)&T == T {
		P = u
		Q = i
		t = S
		goto m
	}
	v = u
	j = i
	k = S
c:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(j)
	if j&255 == 0 {
		goto a
	}
	w = v + 1
	U = k
n:
	V = 1
	W = U + V
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(X)
	if X != 0 {
		w = w + V
		U = W
		goto n
	}
a:
	m.G0 = f + 32
	return C
d:
	x = l1
	l = 0
	goto e
g:
	B = o | 48
	goto h
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	v = b
	j = ab
	k = c
	goto c
j:
	d = p
	e = F
	goto b
k:
	d = q
	e = I
	goto b
l:
	d = s
	e = K
	goto b
}
func Fn25436(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn25430(m, l0, l1)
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
	Fn26927(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25461(m *base.Module) int32 {
	a := m.M
	var b, h, i, j, c, d, k, l, n, e, f, o, p, q, g, r int32
	var s int32
	b = *(*int32)(unsafe.Add(a, _consts[178]))
	if b != 0 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(a, _consts[179])) = c
	*(*int32)(unsafe.Add(a, _consts[178])) = c
	d = *(*int32)(unsafe.Add(a, _consts[180]))
	if d != 0 {
		goto e
	}
f:
	e = 0
	*(*int32)(unsafe.Add(a, _consts[181])) = e
	*(*int32)(unsafe.Add(a, _consts[180])) = e
	f = *(*int32)(unsafe.Add(a, _consts[182]))
	if f != 0 {
		goto g
	}
b:
	g = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = g
	*(*int32)(unsafe.Add(a, _consts[182])) = g
	r = *(*int32)(unsafe.Add(a, _consts[184]))
	Fn26371(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[184])) = 0
	return 1
c:
	h = Fn25619(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24872(m, h)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto d
	}
a:
	return 0
e:
	k = Fn25619(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn24872(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto f
g:
	o = Fn25619(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn24872(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25583(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, z, A, L, N, n, o, B, p, C, D, O, d, q, r, s int32
	var an, P, Q, R, S, e, T, E, U, V, ao, W, h, i, F, X int32
	var t, u, G, v, H, I, Y, f, w, x, y, ap, Z, aa, ab, ac int32
	var g, ad, J, ae, af, aq, ag, j, k, ah, ai, b, ar, c, as, at int32
	var au, aj, ak, al, av, l, am int32
	K = int32(*(*uint8)(unsafe.Add(a, _consts[185])))
	if K != 0 {
		goto k
	}
	F = 42
l:
	X = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == X {
		goto m
	}
	u = t + 1
	G = int32(uint32(F)>>23)&256 + F
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= H {
		goto n
	}
	if 16 <= uint32(v) {
		goto o
	}
	ae = v
	af = u
p:
	aq = Fn25358(m, l0, af, ae, G)
	a = m.M
	k = aq
c:
	switch k - 1 {
	case 0:
		am = X
		goto j
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
s:
	return -1
k:
	z = 9355703
	A = K
t:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if L == 0 {
		F = (A | 128) & 255
		goto l
	}
	N = A & 255
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto u
	}
	o = n + 1
	B = int32(uint32(N)>>23)&256 + N
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= C {
		goto v
	}
	if 16 <= uint32(p) {
		goto w
	}
	U = p
	V = o
x:
	ao = Fn25358(m, l0, V, U, B)
	a = m.M
	i = ao
d:
	if i&1 != 0 {
		z = z + 1
		A = L
		goto t
	}
	goto s
u:
	i = 0
	goto d
a:
	i = h
	goto d
f:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	h = W
	goto a
v:
	if p != B {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C - D
	if C != 0 {
		h = D
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(O) < 32 {
		h = D
		goto a
	}
	i = O&1 ^ 3
	goto d
w:
	d = p
	q = n
	r = o
y:
	s = d & 255
	if uint32(s) <= 31 {
		goto z
	}
	if d&1 != 0 {
		goto f
	}
	if uint32(s) < 162 {
		e = r
		goto g
	}
	if uint32(s) <= 215 {
		e = q + 2
		goto g
	}
	if uint32(s) <= 251 {
		e = q + 3
		goto g
	}
	S = 1
	e = r + int32(uint32(d)>>(uint(S)%32))&S + 3
g:
	T = e + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 16 <= uint32(E) {
		d = E
		q = e
		r = T
		goto y
	}
	U = E
	V = T
	goto x
z:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if B != an {
		goto f
	}
	P = q + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - 17
	Q = 1
	if d&255 != 16 {
		h = Q
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32(R) < 32 {
		h = Q
		goto a
	}
	i = R&1 ^ 3
	goto d
j:
	return am
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = 1
	b = ah + ai
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	c = int32(uint32(ar) >> (uint(ai) % 32))
	if c <= 80 {
		goto A
	}
	if uint32(c) <= 107 {
		goto B
	}
	if uint32(c) <= 125 {
		goto C
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == 126 {
		goto D
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	l = av | (ak<<16 | al<<24 | aj<<8)
e:
	am = l
	goto j
r:
	return 1
m:
	k = 0
	goto c
b:
	k = j
	goto c
h:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	j = ag
	goto b
n:
	if v != G {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H - I
	if H != 0 {
		j = I
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32(Y) < 32 {
		j = I
		goto b
	}
	k = Y&1 ^ 3
	goto c
o:
	f = v
	w = t
	x = u
E:
	y = f & 255
	if uint32(y) <= 31 {
		goto F
	}
	if f&1 != 0 {
		goto h
	}
	if uint32(y) < 162 {
		g = x
		goto i
	}
	if uint32(y) <= 215 {
		g = w + 2
		goto i
	}
	if uint32(y) <= 251 {
		g = w + 3
		goto i
	}
	ac = 1
	g = x + int32(uint32(f)>>(uint(ac)%32))&ac + 3
i:
	ad = g + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 16 <= uint32(J) {
		f = J
		w = g
		x = ad
		goto E
	}
	ae = J
	af = ad
	goto p
F:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if G != ap {
		goto h
	}
	Z = w + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - 17
	aa = 1
	if f&255 != 16 {
		j = aa
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32(ab) < 32 {
		j = aa
		goto b
	}
	k = ab&1 ^ 3
	goto c
A:
	l = c - 16
	goto e
B:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = as | c<<8 - 20736
	goto e
C:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = at | (c<<16 | au<<8) - 7077888
	goto e
D:
	l = ak<<8 | al<<16 | aj
	goto e
}
func Fn25598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, g, b, h, e int32
	var d int64
	c = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = d
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(f)
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+95)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23951760
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= c {
		goto a
	}
b:
	return l0
a:
	b = Fn25405(m, 524)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	base.MemoryFill(m, b+8, int32(0), int32(516))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 32
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	goto b
c:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 0
	return l0
}
func Fn25616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn26649(m, b+80, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24307284
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+80, b+8, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn26673(m, b+8, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26647(m, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26647(m, b+80)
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
func Fn25633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, c, j, k, l, d, n, e, f, o, p, q, r, s int32
	var g int32
	_ = o
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn25692(m, i, l1, b+24, b+20)
	a = m.M
	if c != 0 {
		goto b
	}
	g = 0
c:
	m.G0 = b + 32
	return g
b:
	if b+24 == c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn26639(m, l2, 0, b+16, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
e:
	g = 1
	goto c
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if k&1 != 0 {
		goto f
	}
g:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if e < d {
		goto h
	}
	f = e >> 5
i:
	o = Fn26644(m, l2, d, f, b+24, 0, j)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto e
f:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(l)
	goto g
h:
	f = n
	goto i
a:
	return 0
}
func Fn25744(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, d, n, o, p, q, r int32
	var s, t, u, v, w int32
	_, _, _, _ = o, q, s, u
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24037080
	b = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	if d != 0 {
		goto h
	}
b:
	o = Fn26540(m, l0+460)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26540(m, l0+308)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn26540(m, l0+156)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24036404
	u = Fn26540(m, l0+4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = m.G0
	m.G0 = w + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[h].(func(*base.Module, int32))(m, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto e
	}
a:
	return 0
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	Fn26371(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25797(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn27942(m, j, i, c<<1)
	a = m.M
	if base.B2i32(s == 0) == 0 {
		goto a
	}
l:
	t = Fn26653(m, l3, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return l3
a:
	Fn26629(m, l3)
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
func Fn26015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn26014(m, l0)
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
func Fn26088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn26084(m, l0, c+10, g)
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
func Fn26089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, c, h, i, j, k, d, e, l, n, o, f int32
	b = l2
	g = m.G0
	c = g - 16
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	if 16646144 <= uint32(b) {
		goto c
	}
	if uint32(b) <= 255 {
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(b)
	d = int32(uint32(b)>>10)&16320 + 16448
	e = 2
a:
	l = d | l3
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(l)
	n = Fn26084(m, l0, c+10, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	f = n
f:
	m.G0 = c + 16
	return f
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+60))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		f = j
		goto f
	}
e:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(b, int32(16))
	d = 32704
	e = 3
	goto a
d:
	d = b<<6 - -64
	e = 1
	goto a
}
func Fn26090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, c, k, l, n, o, d, e, f, g, p, q, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = j - l1
	if c <= 64511 {
		goto a
	}
	d = int32(uint32(c) >> 16)
	if uint32(c) <= 67043327 {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d)
	e = b + 14
	f = 3
	g = 65535
c:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(g)
	p = Fn26084(m, l0, b+10, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	h = p
e:
	m.G0 = b + 16
	return h
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+60))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		h = n
		goto e
	}
d:
	return 0
b:
	e = b + 12
	f = 2
	g = d | -1024
	goto c
}
func Fn26444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, o, b, p, q, f, r, c, g, i, s, t, u, d, v, w int32
	var j, x, k, l, h, n int32
	var y int64
	e = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	if l0 == e {
		goto c
	}
	f = l0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r <= 0 {
		goto e
	}
	n = e
f:
	m.G0 = b + 48
	return n
c:
	p = Fn25518(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		f = p
		goto d
	}
g:
	return 0
e:
	c = b + 16
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23948636
	if g < l2 {
		goto h
	}
	i = g
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	s = Fn27955(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn26440(m, b+8, c, 1, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < u {
		h = e
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if v != 0 {
		goto j
	}
	if l3 == 0 {
		goto a
	}
	if d < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < w {
		goto a
	}
	if d < l2 {
		goto k
	}
	if l2 == d {
		goto l
	}
	k = 15
m:
	l = k
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
a:
	h = d
b:
	n = h
	goto f
h:
	i = l2
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	h = d
	goto b
k:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+d))) = uint8(j)
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x == -124 {
		l = j
		goto n
	}
	goto a
l:
	k = -124
	goto m
}
func Fn26468(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, r, e, b, f, k, s, l, t, u, g, n, o, v, h int32
	var c, p, w, x, y, q, d int32
	i = 45
	j = Fn27947(m, l0, i)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == i {
		goto c
	}
	e = 0
d:
	if e != 0 {
		goto e
	}
	c = l0
f:
	p = 0
	w = Fn27955(m, c)
	a = m.M
	if w != 2 {
		d = p
		goto a
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(uint32((x&223-65)&255) < 26) == 0 {
		d = p
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((y-48)&255) < 10 {
		goto g
	}
	q = 0
h:
	d = q
a:
	return d
c:
	e = j
	goto d
e:
	b = l0
	f = e
i:
	k = f - b
	if k < 0 {
		goto j
	}
	l = k
k:
	if l != 2 {
		goto b
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if base.B2i32(uint32((t&223-65)&255) < 26) == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((u-48)&255) < 10 {
		d = b
		goto a
	}
b:
	g = f + 1
	n = 45
	o = Fn27947(m, g, n)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if v == n {
		goto l
	}
	h = 0
m:
	if h != 0 {
		b = g
		f = h
		goto i
	}
	c = g
	goto f
j:
	s = Fn27955(m, b)
	a = m.M
	l = s
	goto k
l:
	h = o
	goto m
g:
	q = c
	goto h
}
func Fn26554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, h, b, r, k, e, l, n, i, s, f, g, o, c, t int32
	var p, q int32
	_ = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j <= l1 {
		goto b
	}
	p = j
c:
	q = base.B2i32(l2 < p)
d:
	return q
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = h - 1
	if h < 2 {
		c = b
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+h<<2-8)))
	if r <= l1 {
		c = b
		goto a
	}
	k = int32(uint32(b) >> 1)
	if k == 0 {
		c = b
		goto a
	}
	e = k
	l = 0
	n = b
e:
	i = *(*int32)(unsafe.Add(a, uint32(d+e<<2)))
	s = base.B2i32(l1 < i)
	if l1 < i {
		goto f
	}
	f = e
g:
	if l1 < i {
		goto h
	}
	g = n
i:
	o = int32(uint32(f+g) >> 1)
	if f != o {
		e = o
		l = f
		n = g
		goto e
	}
	c = g
a:
	if c&1 != 0 {
		q = 0
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+c<<2)))
	p = t
	goto c
f:
	f = l
	goto g
h:
	g = e
	goto i
}
func Fn26596(m *base.Module) int32 {
	a := m.M
	var b, e, j, k, l, f, c, g, n, o, p, h, d, q, r, i int32
	b = -564
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	if e != 0 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = 0
	f = b + 12
	if f != 0 {
		b = f
		goto c
	}
	c = -304
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	if g != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187]))) = 0
	h = c + 4
	if h != 0 {
		c = h
		goto f
	}
	d = -108
h:
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	Fn25407(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188]))) = 0
	i = d + 4
	if i != 0 {
		d = i
		goto h
	}
	return 1
d:
	j = Fn26540(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn24872(m, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	return 0
g:
	n = Fn26540(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn24872(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var l, d, a, n, c, o, f, g, p, e, h, i, j, k int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	if d < 0 {
		goto f
	}
	a = d >> 5
g:
	n = *(*int32)(unsafe.Add(b, uint32(l3)))
	if n <= 0 {
		goto h
	}
i:
	return a
f:
	a = l
	goto g
h:
	if l2 < 0 {
		goto c
	}
	if d&1 != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l2 == 0 {
		goto d
	}
	if c != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1
	return a
d:
	if a <= 0 {
		e = c
		goto b
	}
	if l2 < a {
		e = c
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d&2 != 0 {
		goto j
	}
	f = o
k:
	if f == c {
		e = c
		goto b
	}
	if a <= 0 {
		goto e
	}
	g = a << 1
	if g == 0 {
		goto e
	}
	base.MemoryCopy(m, c, f, g)
e:
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = p
b:
	if l3 == 0 {
		goto a
	}
	if a < 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < h {
		goto a
	}
	if a < l2 {
		goto l
	}
	if l2 == a {
		goto m
	}
	j = 15
n:
	k = j
o:
	*(*int32)(unsafe.Add(b, uint32(l3))) = k
a:
	goto i
j:
	f = l0 + 6
	goto k
l:
	i = 0
	*(*uint16)(unsafe.Add(b, uint32(e+a<<1))) = uint16(i)
	if h == -124 {
		k = i
		goto o
	}
	goto a
m:
	j = -124
	goto n
}
func Fn26767(m *base.Module, l0 int32) {
	a := m.M
	var d, h, b, i, e, j, f, k, c, l, g, n, o, p int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto g
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto d
	}
	if c == l0+20 {
		goto d
	}
	Fn25407(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if n != 19700503 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if o != 19641227 {
		goto b
	}
	Fn25407(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	return
e:
	Fn26494(m, 25708868)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = d
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i - 1
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		b = e
		goto h
	}
	j = *(*int32)(unsafe.Add(a, _consts[189]))
	Fn27779(m, j)
	a = m.M
	goto f
a:
	return
g:
	Fn25407(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26798(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, j, f, k, l, n, g, o, e, h, p, i, b int32
	c = -1
	if l2 < 0 {
		b = c
		goto a
	}
	d = l1 & 268435455
	switch int32(uint32(l1)>>28) - 8 {
	case 0:
		goto b
	case 1:
		goto c
	default:
		b = c
	}
a:
	return b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = n + d<<1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(o) <= uint32(l2) {
		b = c
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(g+l2<<1)+2)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h <= e {
		goto d
	}
	i = e
e:
	b = i | 1610612736
	goto a
b:
	if d == 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = j + d<<2
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k <= l2 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+l2<<2)+4))
	return l
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = p + (e - h)
	goto e
}
func Fn26880(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn26651(m, e, b+1)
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
	T = Fn27955(m, i)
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
func Fn26922(m *base.Module, l0 int32, l1 int64) int32 {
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
	Fn26919(m, l0, l1)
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
	o = Fn26921(m, l0)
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
func Fn26927(m *base.Module, l0 int32) {
	a := m.M
	var j, c, k, d, l, n, b, e, o, p, f, q, g, h, i, r int32
	if l0 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 878368812 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c&4 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if d != 0 {
		goto e
	}
	b = c
f:
	e = b & -5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	if b&2 != 0 {
		goto g
	}
	h = e
h:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	if h&1 == i {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Fn25407(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
b:
	return
c:
	return
d:
	return
e:
	m.T0[d].(func(*base.Module, int32))(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		b = n
		goto f
	}
a:
	return
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn25407(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = q & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	h = g
	goto h
i:
	return
}
func Fn27140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, i, j, k, l, d, n, o, f, p, q, g, h int32
	var e int64
	c = m.G0
	b = c + -64
	m.G0 = b
	i = Fn27136(m, l0)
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
	d = Fn27109(m, l0, l, c+-52, c+-56, c+-48, 3)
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
	Fn27076(m, d)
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
func Fn27199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = *(*int32)(unsafe.Add(a, _consts[190]))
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
	am = Fn27955(m, s)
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
	at = Fn27955(m, l0)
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
	an = *(*int32)(unsafe.Add(a, _consts[172]))
	ao = Fn27316(m, an, 9323376, 0)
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
func Fn27263(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, e, g, h, i, f, j, d, a int32
	b = -1
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch e - 142 {
	case 0:
		goto c
	case 1:
		a = b
		goto a
	default:
	}
	if 0 <= base.I32_extend8_s(e) {
		goto d
	}
	f = 2
	if l1 < f {
		a = b
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if 93 < uint32((j+95)&255) {
		a = b
		goto a
	}
	d = f
b:
	a = d
a:
	return a
c:
	if l1 < 4 {
		a = b
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if uint32((g+88)&255) < 249 {
		a = b
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if 93 < uint32((h+95)&255) {
		a = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if 94 <= uint32((i+95)&255) {
		a = b
		goto a
	}
	d = 4
	goto b
d:
	d = 1
	goto b
}
func Fn27358(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, f, g, G, h, r, s, t, i, u, v int32
	var w, H, I, J, K, L, N, O, P, c, j, k, l, n, o, p int64
	var q, d, e, x, y, z, A, B, C, D int64
	E = m.G0
	b = E - 208
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	H = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, _consts[192]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, _consts[193]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, _consts[194]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, _consts[195]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, _consts[196]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, _consts[197]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, _consts[198]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn27355(m, b, l1, 32)
	a = m.M
	F = m.G0
	f = F - 704
	m.G0 = f
	g = b + 80
	G = *(*int32)(unsafe.Add(a, uint32(b+72)))
	h = int32(uint32(G)>>3) & 127
	r = g + h
	if 112 <= uint32(h) {
		s = 128 - h
		if s != 0 {
			base.MemoryCopy(m, r, int32(24422448), s)
		} else {
		}
		Fn27356(m, b, g, f, f+640)
		a = m.M
		base.MemoryFill(m, g, int32(0), int32(112))
	} else {
		t = 112 - h
		if t == 0 {
		} else {
			base.MemoryCopy(m, r, int32(24422448), t)
		}
	}
	c = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	*(*int64)(unsafe.Add(a, uint32(b+192))) = c<<(uint(j)%64) | c&k<<(uint(l)%64) | (c&n<<(uint(o)%64) | c&p<<(uint(q)%64)) | (int64(uint64(c)>>(uint(q)%64))&p | int64(uint64(c)>>(uint(o)%64))&n | (int64(uint64(c)>>(uint(l)%64))&k | int64(uint64(c)>>(uint(j)%64))))
	d = *(*int64)(unsafe.Add(a, uint32(b+72)))
	*(*int64)(unsafe.Add(a, uint32(b+200))) = d<<(uint(j)%64) | d&k<<(uint(l)%64) | (d&n<<(uint(o)%64) | d&p<<(uint(q)%64)) | (int64(uint64(d)>>(uint(q)%64))&p | int64(uint64(d)>>(uint(o)%64))&n | (int64(uint64(d)>>(uint(l)%64))&k | int64(uint64(d)>>(uint(j)%64))))
	Fn27356(m, b, g, f, f+640)
	a = m.M
	i = 0
	for {
		e = *(*int64)(unsafe.Add(a, uint32(b+i)))
		x = 56
		y = 65280
		z = 40
		A = 16711680
		B = 24
		C = 4278190080
		D = 8
		*(*int64)(unsafe.Add(a, uint32(l0+i))) = e<<(uint(x)%64) | e&y<<(uint(z)%64) | (e&A<<(uint(B)%64) | e&C<<(uint(D)%64)) | (int64(uint64(e)>>(uint(D)%64))&C | int64(uint64(e)>>(uint(B)%64))&A | (int64(uint64(e)>>(uint(z)%64))&y | int64(uint64(e)>>(uint(x)%64))))
		u = i + 8
		if u != 64 {
			i = u
			continue
		}
		break
		break
	}
	v = 704
	Fn27483(m, f, v)
	a = m.M
	Fn27483(m, b, 208)
	a = m.M
	m.G0 = f + v
	m.G0 = b + 208
	return
}
func Fn27404(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27408(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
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
	Fn27474(m, a, 16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	i = Fn27405(m, base.I32_wrap_i64(l3), int32(uint32(l4)>>10), 1, l1, base.I32_wrap_i64(l2), a, 16, e, 32, l0, 128, 2)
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
	*(*int32)(unsafe.Add(b, _consts[58])) = 22
	c = -1
	goto b
d:
	*(*int32)(unsafe.Add(b, _consts[58])) = 28
	c = -1
	goto b
a:
	return 0
e:
	f = -1
	goto f
}
func Fn27487(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, g, d, r, h, s, i, j, k, t, u, l, n, o, e int32
	var f, p, q, v, w, x int32
	b = 0
	if l2 == b {
		goto a
	}
	if l2 != 1 {
		goto b
	}
	f = b
	p = b
c:
	q = l0 + f
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	x = v + (w + p)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(x)
a:
	return
b:
	c = b
	g = b
d:
	d = l0 + c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h = l1 + c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = g + r + s
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i)
	j = 1
	k = d + j
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h+j))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = 8
	n = t + (u + int32(uint32(i)>>(uint(l)%32)))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(n)
	o = int32(uint32(n) >> (uint(l) % 32))
	e = c + 2
	if l2&-2 != e {
		c = e
		g = o
		goto d
	}
	if l2&1 == 0 {
		goto a
	}
	f = e
	p = o
	goto c
}
func Fn27618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f int64
	var g, h, j, k, l, n, o, p, b, q, r, c, i int32
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	d = 4294967295
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(d) <= uint64(e) {
		goto a
	}
	f = e
b:
	g = base.I32_wrap_i64(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	h = l0 + 20
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if j == 1 {
		goto c
	}
	o = Fn13291(m, h, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	b = o
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(g - q)
	switch b + 5 {
	case 0:
		goto f
	default:
	case 5, 6:
		i = b
		goto g
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto i
	}
j:
	i = 2
g:
	return i
a:
	f = d
	goto b
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = Fn13281(m, h, k<<2&4)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto e
	}
d:
	return 0
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r != 0 {
		goto h
	}
	return 3
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = 13
	goto j
}
func Fn27656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, p, d, q, e, g, r, s, b, h, i, t, u, j, v int32
	var k, f, w int32
	var l, c, x int64
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if p != 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if q == 3 {
		goto g
	}
h:
	l = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto a
	}
	r = Fn27656(m, g, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	if 0 <= r {
		goto a
	}
	b = l0 + 12
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto j
	}
	i = Fn27625(m, h)
	a = m.M
	if b == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = u
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
b:
	f = -1
c:
	w = m.G0
	m.G0 = w + 32
	return f
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = -1
l:
	f = k
	goto c
f:
	d = l0 + 12
	if d != 0 {
		goto m
	}
n:
	f = -1
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 18
	goto n
g:
	e = l0 + 12
	if e != 0 {
		goto o
	}
p:
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	goto p
a:
	x = Fn27609(m, l0, l1, 64, 3)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = base.I32_wrap_i64(x >> 63)
		goto l
	}
i:
	return 0
j:
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 18
	j = 0
	goto k
}
func Fn27772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, h, d, i, j, e, k, l int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = -100
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = c + 2
	if d != 0 {
		c = d
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == i {
		goto c
	}
a:
	m.G0 = b + 16
	return
c:
	j = m.G0
	e = j - 16
	m.G0 = e
	if 0|l0&3 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != k {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == l1 {
		goto c
	}
	goto e
b:
	m.G0 = e + 16
	goto f
	goto b
}
func Fn27812(m *base.Module, l0 int32) int32 {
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
	g = int32(*(*uint16)(unsafe.Add(q, uint32(o<<(uint(f)%32))+uint32(_consts[199]))))
	p = int32(*(*uint16)(unsafe.Add(q, uint32(int32(uint32(g)>>8)*188+g&255<<(uint(f)%32))+uint32(_consts[200]))))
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
func Fn27829(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var a, c, b float64
	a = base.F64_mul(l0, l0)
	c = base.F64_add(base.F64_mul(base.F64_mul(a, base.F64_mul(a, a)), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))
	b = base.F64_mul(l0, a)
	if l2 == 0 {
		return base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(a, c), float64(-0.16666666666666632))), l0)
	}
	return base.F64_sub(l0, base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(l1, float64(0.5)), base.F64_mul(b, c))), l1), base.F64_mul(b, float64(0.16666666666666632))))
}
func Fn27853(m *base.Module, l0 float64) float64 {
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
	F = Fn27836(m, base.F64_add(a, float64(-1416.0996898839683)))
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
func Fn27902(m *base.Module, l0 int32, l1 int32) int32 {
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
