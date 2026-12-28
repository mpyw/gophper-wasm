//go:build !arm64 && !amd64

package p186

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p185"
	"math"
	"unsafe"
)

func Fn105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, i, f, j, k, l, n, o, p, q, b, c, r, s, t, g int32
	var u, v, w, x, h, y, e int32
	var z, A, B, C, D, E, F, G int64
	d = 0
	i = m.G0
	f = i - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch j - 3 {
	case 0:
		goto e
	default:
		b = d
	case 2:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 8:
		goto i
	case 13:
		goto j
	case 15:
		goto k
	}
a:
	c = b
b:
	if c == 0 {
		goto l
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0-8))))
	if t == 0 {
		goto m
	}
	if l2 == 2 {
		e = 1
		goto c
	}
	g = Fn109(m, l0, l1, 3, l3, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	if l2 == 1 {
		goto n
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	h = base.B2i32(x != 1)
o:
	Fn11796(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	e = h
c:
	m.G0 = f + 16
	return e
j:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	G = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	b = base.B2i32(F^6874010861743337065|(G^7310575178854198885) == 0)
	goto a
k:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	E = int64(*(*uint16)(unsafe.Add(a, uint32(l1+32))))
	c = base.B2i32(C^6874010861743337065|(D^7017839073089909875)|(E^25972) == 0)
	goto b
i:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	B = *(*int64)(unsafe.Add(a, uint32(l1+19)))
	if A^7954890152741135730|(B^8315161612809040501) != 0 {
		b = d
		goto a
	}
	c = 1
	goto b
h:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if z != 7809653462537629289 {
		b = d
		goto a
	}
	c = 1
	goto b
e:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+18))))
	if p^28261|(q^100) != 0 {
		b = d
		goto a
	}
	c = 1
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1+19)))
	if n^1920103779|(o^1953391986) != 0 {
		b = d
		goto a
	}
	c = 1
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if k^1918989427|(l^116) != 0 {
		b = d
		goto a
	}
	c = 1
	goto b
l:
	r = Fn11584(m, l0, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		e = r
		goto c
	}
d:
	return 0
m:
	e = base.B2i32(l2 == 2)
	goto c
n:
	v = Fn11659(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	h = v
	goto o
}
func Fn107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, h, b, i, j, k, l, n, o, e, p, q, r, c int32
	f = m.G0
	d = f - 16
	m.G0 = d
	if l1 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+228))
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	b = Fn11539(m, l0, d+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if b == 0 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		c = b
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if k&64 != 0 {
		c = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
	c = b
a:
	m.G0 = d + 16
	return c
c:
	n = Fn11536(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = Fn11278(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0-8))))
	if q != 1 {
		c = e
		goto a
	}
	Fn241(m, l0-32, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = e
		goto a
	}
b:
	return 0
}
func Fn233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, d, i, e, b, c, j, f, k int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	d = Fn117(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
d:
	return
b:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	b = Fn27955(m, e)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(k)
	goto d
e:
	base.MemoryCopy(m, f, e, b)
	goto f
}
func Fn247(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, j, k, l, c int32
	var f, g, h, i int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(b-20)))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b-24)))
		f = *(*int64)(unsafe.Add(a, uint32(e)+176))
		g = *(*int64)(unsafe.Add(a, uint32(d)+176))
		if f == g {
			h = *(*int64)(unsafe.Add(a, uint32(d)+48))
			i = *(*int64)(unsafe.Add(a, uint32(e)+48))
			j = int32(*(*uint8)(unsafe.Add(a, uint32(b-6))))
			if j == 1 {
				c = base.B2i32(h < i)
			} else {
				c = base.B2i32(h <= i)
			}
		} else {
			c = base.B2i32(g <= f)
		}
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		l = *(*int32)(unsafe.Add(a, uint32(b-12)))
		c = base.B2i32(l <= k)
	}
	return 0 - c
}
func Fn299(m *base.Module, l0 int32) {
	b := m.M
	var g, a, c, e, h, i, j, d, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = g
c:
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if uint32(c) <= 193 {
		goto d
	}
	if c != 194 {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if j != 160 {
		goto a
	}
	d = 2
b:
	f = a + d
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	a = f
	goto c
f:
	return
a:
	goto f
d:
	e = 1
	if c == 9 {
		d = e
		goto b
	}
	if c == 32 {
		d = e
		goto b
	}
	goto a
e:
	if c != 226 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if h != 128 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if i != 175 {
		goto a
	}
	d = 3
	goto b
}
func Fn333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, h, l, i, n, j, g, k int32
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
	if d == 0 {
		goto a
	}
	e = l0
	f = l1
	h = d
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[0]))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[0]))))
	if i == j {
		goto f
	}
	return i - j
b:
	return 0
a:
	return b - c
c:
	d = b
	goto d
f:
	g = 1
	k = h - g
	if k != 0 {
		e = e + g
		f = f + g
		h = k
		goto e
	}
	goto a
	goto a
}
func Fn390(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i, j, k, l, n int32
	_ = g
	d = m.G0
	b = d - 16
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if e == 0 {
		goto b
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	l = Fn11283(m, 25526288, k, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
	}
d:
	m.G0 = b + 16
	return
b:
	Fn12395(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = 25496404
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[3])) = h
	*(*int32)(unsafe.Add(a, _consts[2])) = 171
	c = 0
	Fn11252(m, 25526288, c, c, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 1
		*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(j)
		goto c
	}
a:
	return
	goto d
}
func Fn470(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, c, d, e, l, n, o, p, f, q int32
	_ = o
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
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = 1
	d = 0
	e = Fn526(m, k, c, d, d, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = Fn9569(m, l1, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(f-4))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(f-8))) = e
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn501(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, d, q, b, c, r, s, t, u, v, w, x, y, h, e int32
	var f, i, z, A, j, B, C, g, k, D, l, E, F, n, G int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	d = Fn9485(m, 656)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	b = 0
	c = d
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = r
	s = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	h = b - -64
	if 1280 != h {
		b = h
		c = c + 32
		goto e
	}
	e = 23351792
	f = d + 640
	i = 2
f:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	A = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = A
	j = i - 1
	if j != 0 {
		e = e + 16
		f = f + 8
		i = j
		goto f
	}
d:
	B = Fn11253(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	g = d
	k = 82
g:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	l = Fn16069(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		goto h
	}
b:
	n = k - 1
	if n != 0 {
		g = g + 8
		k = n
		goto g
	}
	Fn9438(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
c:
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
a:
	return
h:
	Fn9592(m, l1, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, h, n, o, i, p, q, r, c, s, t, u, j int32
	var k, l, v, w, d int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	if e == b {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f == 0 {
		d = b
		goto a
	}
	g = 8702339
	h = 8800093
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = Fn27955(m, g)
	a = m.M
	i = Fn11250(m, n, g, o)
	a = m.M
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = Fn27955(m, h)
	a = m.M
	r = Fn11250(m, p, h, q)
	a = m.M
	c = r
c:
	if c == 0 {
		d = b
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 6 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(l1-1) <= uint32(k) {
		d = b
		goto a
	}
	l = k + 1
	if l != 0 {
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d = w
a:
	return d
b:
	c = 0
	goto c
d:
	t = Fn11640(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto h
	}
	if t == 0 {
		d = b
		goto a
	}
	goto e
h:
	return 0
f:
	base.MemoryCopy(m, l0, j+16, l)
	goto g
}
func Fn818(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, c, h, i, d, j, k, l, n int32
	_ = f
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	if e == 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if h == 1 {
		goto e
	}
	Fn9438(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if j == 1 {
		goto g
	}
	Fn9438(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if l == 1 {
		goto i
	}
	Fn9438(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
c:
	f = Fn13293(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	return
e:
	Fn27978(m, c)
	a = m.M
	goto f
g:
	Fn27978(m, d)
	a = m.M
	goto h
i:
	Fn27978(m, b)
	a = m.M
	return
}
func Fn931(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, d, i, j, k, l int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if e == 1 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if g == 1 {
		goto e
	}
	Fn9438(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if i == 1 {
		goto g
	}
	Fn9438(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
h:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if k == 1 {
		goto i
	}
	Fn9438(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return
c:
	Fn12127(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
a:
	return
e:
	Fn27978(m, c)
	a = m.M
	goto f
g:
	Fn27978(m, d)
	a = m.M
	goto h
i:
	Fn27978(m, b)
	a = m.M
	return
}
func Fn967(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, c, h int32
	d = m.G0
	a = d - 32
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a + 28
	f = Fn9560(m, e, 8719175, a+16)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+28))
	if uint32(c-2465444) <= 4294942439 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = c*86400 - 413405696
a:
	m.G0 = a + 32
	return
b:
	return
c:
	*(*int32)(unsafe.Add(b, uint32(a))) = 2465443
	Fn9533(m, 1, 8957699, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1037(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, c, v, w, i, x, d, e, f, j, k, y, z, A, l, B int32
	var g, n, o, p, q, C, h, r, D, E, F, G, s, b, t int32
	_ = F
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto e
	}
	i = Fn21630(m, 128, 911, 97, 71, 25)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	F = Fn9569(m, l1, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(s-56))) = i
	b = s - 52
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 689
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
b:
	m.G0 = c + 16
	return
e:
	Fn9523(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	return
f:
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	if e == d {
		h = d
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if j == 1 {
		q = f
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if y&252 == 204 {
		goto g
	}
	g = f
	n = j
h:
	switch n - 1 {
	case 0:
		q = g
		goto d
	case 1:
		goto i
	default:
		h = d
	}
c:
	r = h
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	Fn11869(m, 0, 8834523, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	C = *(*int32)(unsafe.Add(a, uint32(q)+8))
	h = C + 16
	goto c
i:
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if o != 0 {
		goto k
	}
	p = 8675452
l:
	r = p
	goto j
g:
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	l = *(*int32)(unsafe.Add(a, uint32(z+A<<2)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	g = l
	n = B
	goto h
k:
	p = o + 16
	goto l
}
func Fn1072(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, n, e, o, b, p, q, f, g, r, h, i, j, k, s int32
	var l, t, u, v int32
	c = 0
	d = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != d {
		goto c
	}
	b = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 6 {
		goto d
	}
	f = 1
	g = Fn9542(m, b, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		l = g
		goto b
	}
	h = 9
	i = b
	j = f
	k = 4
e:
	Fn9525(m, h, j, 0, k, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9650(m, t, u, 8820839, 4, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		h = d
		i = c
		j = c
		k = 0
		goto e
	}
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	l = q
	goto b
}
func Fn1073(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, n, e, o, b, p, q, f, g, r, h, i, j, k, s int32
	var l, t, u, v int32
	c = 0
	d = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != d {
		goto c
	}
	b = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 6 {
		goto d
	}
	f = 1
	g = Fn9542(m, b, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		l = g
		goto b
	}
	h = 9
	i = b
	j = f
	k = 4
e:
	Fn9525(m, h, j, 0, k, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9650(m, t, u, 8822391, 8, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		h = d
		i = c
		j = c
		k = 0
		goto e
	}
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	l = q
	goto b
}
func Fn1186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, u, c, v, d, b, w, x, k, y, h, i, l, n, o int32
	var e, p, f, q, r, z, s, A, B, C, D, t, E int32
	_ = A
	g = 0
	if l0 == g {
		c = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		c = g
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	c = u
b:
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b = *(*int32)(unsafe.Add(a, _consts[17]))
	if d == b {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if x&1 != 0 {
		goto f
	}
	o = d
g:
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = base.B2i32(e == b)
	if e == b {
		f = p
		goto a
	}
	if e != 0 {
		o = e
		goto g
	}
	f = p
a:
	q = f
h:
	if q&1 != 0 {
		goto i
	}
	r = 25534052
j:
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	s = z
k:
	A = Fn9569(m, l1, s)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+48))
	t = 0
	Fn1444(m, l0, C-16, D, t, t, 9906536)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	return 0
d:
	Fn1201(m, 11, 1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return -1
	}
c:
	return 0
e:
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	s = w
	goto k
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if k == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+288))
	h = y
	i = k - 1
m:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(l == b)
	if l == b {
		f = n
		goto a
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto m
	}
	f = n
	goto a
l:
	q = 0
	goto h
i:
	r = 25534104
	goto j
}
func Fn1187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, u, c, v, d, b, w, x, k, y, h, i, l, n, o int32
	var e, p, f, q, r, z, s, A, B, C, D, t, E int32
	_ = A
	g = 0
	if l0 == g {
		c = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		c = g
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	c = u
b:
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b = *(*int32)(unsafe.Add(a, _consts[17]))
	if d == b {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if x&1 != 0 {
		goto f
	}
	o = d
g:
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = base.B2i32(e == b)
	if e == b {
		f = p
		goto a
	}
	if e != 0 {
		o = e
		goto g
	}
	f = p
a:
	q = f
h:
	if q&1 != 0 {
		goto i
	}
	r = 25534052
j:
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	s = z
k:
	A = Fn9569(m, l1, s)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	t = 0
	Fn1444(m, l0, C-16, D, t, t, 9906560)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	return 0
d:
	Fn1201(m, 11, 1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return -1
	}
c:
	return 0
e:
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	s = w
	goto k
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if k == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+288))
	h = y
	i = k - 1
m:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(l == b)
	if l == b {
		f = n
		goto a
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto m
	}
	f = n
	goto a
l:
	q = 0
	goto h
i:
	r = 25534104
	goto j
}
func Fn1253(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, i, d, j, e, f, k, l, n, o, g, p int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if i&8 != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 16
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto d
	}
	if c != 0 {
		goto e
	}
	g = 0
f:
	Fn1491(m, f, g, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	d = 0
	Fn9525(m, 10, c, d, d, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn11869(m, 0, 9034556, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	g = l0 + 48
	goto f
}
func Fn1256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, i, d, j, e, f, k, l, n, o, g, p int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if i&8 != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 16
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto d
	}
	if c != 0 {
		goto e
	}
	g = 0
f:
	Fn1493(m, f, g, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	d = 0
	Fn9525(m, 10, c, d, d, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn11869(m, 0, 9034556, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	g = l0 + 48
	goto f
}
func Fn1376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, i, b, j, k, f, l, n, g, o, h, p, q, r, d int32
	var s int32
	_ = p
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	b = i
a:
	if b == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
c:
	Fn1201(m, 11, 1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return -1
	}
b:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if n&65535 == 2 {
		goto f
	}
	g = 25534052
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	h = o
h:
	p = Fn9569(m, l1, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 0
	Fn1444(m, l0, r-16, d, d, d, 9906416)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return 0
e:
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	h = l
	goto h
f:
	g = 25534100
	goto g
}
func Fn1403(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, c, d, j, k, l, e, f, n, o, p int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if d == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c-12)))
	if f == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if n != 2 {
		goto c
	}
	Fn1545(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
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
b:
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn11869(m, 0, 9034556, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
c:
	Fn1544(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1404(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, c, d, k, l, n, e, o, p, f, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o == 1 {
		goto d
	}
	g = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
a:
	m.G0 = b + 16
	return
b:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
f:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn11869(m, 0, 9034556, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if p != 0 {
		goto g
	}
	f = 2
h:
	g = f
	goto e
g:
	f = 3
	goto h
}
func Fn1431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, i, j, k, l, s, A, t, b, u, B, e, v, C, f, n int32
	var o, w, D, x, c, g, E, h, F, p, q, y, G, z, d, H int32
	var I, J, K int32
	r = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == j {
		goto e
	}
	if i == 0 {
		goto f
	}
	if j == 0 {
		goto g
	}
	k = i
	l = j
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if s != A {
		goto i
	}
	t = 1
	if s != 0 {
		k = k + t
		l = l + t
		goto h
	}
	b = 1
a:
	if b == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if u != 0 {
		goto k
	}
	e = r
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v != 0 {
		goto m
	}
	f = r
n:
	if e == f {
		goto o
	}
	if e == 0 {
		goto p
	}
	if f == 0 {
		goto q
	}
	n = e
	o = f
r:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if w != D {
		goto s
	}
	x = 1
	if w != 0 {
		n = n + x
		o = o + x
		goto r
	}
	c = 1
b:
	if c == 0 {
		goto t
	}
	g = Fn12456(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	h = Fn12456(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if g == h {
		goto u
	}
	if g == 0 {
		goto v
	}
	if h == 0 {
		goto w
	}
	p = g
	q = h
x:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if y != G {
		goto y
	}
	z = 1
	if y != 0 {
		p = p + z
		q = q + z
		goto x
	}
	d = 1
d:
	H = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[H].(func(*base.Module, int32))(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[J].(func(*base.Module, int32))(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	return base.B2i32(d != 0)
e:
	b = 1
	goto a
f:
	b = 0
	goto a
g:
	b = 0
	goto a
i:
	b = 0
	goto a
j:
	return 0
k:
	B = *(*int32)(unsafe.Add(a, uint32(u)+8))
	e = B
	goto l
m:
	C = *(*int32)(unsafe.Add(a, uint32(v)+8))
	f = C
	goto n
o:
	c = 1
	goto b
p:
	c = 0
	goto b
q:
	c = 0
	goto b
s:
	c = 0
	goto b
t:
	return 0
c:
	return 0
u:
	d = 1
	goto d
v:
	d = 0
	goto d
w:
	d = 0
	goto d
y:
	d = 0
	goto d
}
func Fn1441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, g, d, h, i, j, k, l, n, o, p, q, c int32
	e = m.G0
	b = e - 16
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	Fn1440(m, b+8, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(j) <= 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1445(m, o, p, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = l3
b:
	m.G0 = b + 16
	return c
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	d = 0
	Fn11869(m, d, 9033727, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = d
		goto b
	}
a:
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn11870(m, l, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn1450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, i, b, d, j, k, l, h, n, o, p, q, r, s int32
	var e int32
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == c {
		b = c
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		b = c
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	b = i
c:
	if b == 0 {
		e = c
		goto a
	}
	if l2 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if h == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if n != 2 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = Fn1562(m, b, l1+16, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return base.B2i32(p != 0)
a:
	return base.B2i32(e != 0)
e:
	d = Fn12483(m, b, l1+16, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if d == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 16 {
		e = c
		goto a
	}
	return base.B2i32(d != 0)
b:
	return 0
f:
	return base.B2i32(d != 0)
d:
	r = Fn12482(m, b, l1+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = r
	goto a
}
func Fn1451(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, n, c, f, g, o, b, p, h, e, q, i, j, r, k, s int32
	var t, u, v, w, x, l int32
	_ = v
	d = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == d {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		b = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	b = o
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if b != 0 {
		goto c
	}
	l = d
d:
	m.G0 = c + 16
	return l
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch p - 9 {
	case 0, 4:
		goto e
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = r
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = Fn1543(m, b, k, s, t, u, c+12, 2147483646)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = x
	goto d
e:
	if b == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto b
	}
	e = h
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q == 1 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if i != 0 {
		e = i
		goto h
	}
b:
	j = 0
j:
	k = j
	goto f
i:
	j = e
	goto j
g:
	return 0
}
func Fn1488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, c, b, d, k, l, n, o, p, q int32
	if l1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	f = Fn1487(m, l0, l2, l1, l3, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 11 {
		goto e
	}
	Fn12410(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	return 0
a:
	return 0
d:
	Fn1489(m, l0, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 1
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[o].(func(*base.Module, int32))(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
f:
	b = c
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn12449(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == 0 {
		goto i
	}
c:
	if d != 0 {
		b = d
		goto h
	}
	goto g
i:
	Fn12410(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, h, b, p, q, i, j, d, e, f, g, k, r, l, c, n int32
	if l0 == 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
		goto a
	}
	b = h
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto c
	}
	return b
a:
	return 0
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j == 0 {
		goto a
	}
	d = j
i:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto d
	}
	if l1 == e {
		goto j
	}
	if l1 == 0 {
		goto k
	}
	if e == 0 {
		goto l
	}
	f = l1
	g = e
m:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k != r {
		goto n
	}
	l = 1
	if k != 0 {
		f = f + l
		g = g + l
		goto m
	}
	c = 1
b:
	if c == 0 {
		goto d
	}
	return d
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o != 0 {
		goto h
	}
	goto f
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		b = i
		goto g
	}
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != 0 {
		d = n
		goto i
	}
	goto a
j:
	c = 1
	goto b
k:
	c = 0
	goto b
l:
	c = 0
	goto b
n:
	c = 0
	goto b
}
func Fn1573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, j, d, k, g, b, c, l, h, i int32
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	d = j
a:
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = Fn27955(m, g)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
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
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(i)
	return i
b:
	Fn1201(m, 11, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return -1
	}
c:
	return 0
d:
	base.MemoryCopy(m, h, g, b)
	goto e
}
func Fn1611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, l, b, n, o, p, h, e, q, c, i, r, d, s, t, j int32
	var u, v, w, x, y, z, f, A, B, C, k int32
	_ = B
	g = Fn12180(m, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = Fn12604(m, l0, g, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn12704(m, p, h, l4, 32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	f = -1
e:
	A = *(*int32)(unsafe.Add(a, uint32(h)+104))
	B = Fn12596(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f < 0 {
		goto f
	}
	k = A
g:
	return k
a:
	return 0
c:
	Fn12184(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return -1
d:
	c = 0
	if l2 == c {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i == 0 {
		d = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = r
b:
	if d != 0 {
		goto h
	}
	j = 0
i:
	u = Fn1616(m, e, b, l2, l3, c, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn12597(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn12719(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = u | w | y
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = t
	goto i
f:
	k = f
	goto g
}
func Fn1655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, i, w, e, j, x, b, k, y, l, z, A, B, n, o, C int32
	var f, p, D, E, c, q, F, r, s, g, h, G, t, u, v, H int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l2-16)))
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if j == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = x
	k = j << 4
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if y != 0 {
		goto g
	}
h:
	t = 16
	u = k - t
	if u != 0 {
		b = b + t
		k = u
		goto f
	}
b:
	v = l2
i:
	Fn1506(m, l0, l1, v)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto j
	}
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == d {
		goto b
	}
	goto e
g:
	l = 0
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < l {
		goto k
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch B - 7 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		g = l
	}
c:
	h = g
n:
	G = m.G0
	m.G0 = G + 32
	if h != 0 {
		v = h
		goto i
	}
	goto h
k:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = 0
	goto c
l:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if p == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = E
	q = p
o:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if F != 0 {
		goto p
	}
q:
	s = q - 1
	if s != 0 {
		c = c + (D<<1&8 ^ 24)
		q = s
		goto o
	}
	goto a
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if o == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C != d {
		goto a
	}
	h = n - 16
	goto n
p:
	r = Fn1646(m, c, d)
	a = m.M
	if r != 0 {
		g = r
		goto c
	}
	goto q
j:
	return
}
func Fn1677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var g, a, c, d, h, i, j, k, e, l, f int32
	g = m.G0
	a = g - 16
	m.G0 = a
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c == 0 {
		goto a
	}
	d = l1 + 16
	h = Fn11530(m, d, c, a+12, a+8)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+12))
	Fn9438(m, j)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	if l1 != 0 {
		goto d
	}
	e = 0
e:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = e
	f = 0
f:
	m.G0 = a + 16
	return f
c:
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	Fn8924(m, 0, 2, 9264914, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		f = -1
		goto f
	}
b:
	return 0
d:
	e = l1 + 16
	goto e
}
func Fn2022(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.M
	var b, w, k, l, x, y, z, A, c, u, v, f, B, n, o, C float64
	var D, E, F, d, g, G, p, q, H, I, J, K, e float64
	var L, h, r, N, O, i, s, P, Q, j, t, R int32
	if base.F64_ne(l0, float64(0)) != 0 {
		b = base.F64_mul(l0, float64(3.141592653589793))
		L = m.G0
		h = L - 16
		m.G0 = h
		r = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
		if uint32(r) <= 1072243195 {
			if uint32(r) < 1045430272 {
				c = b
			} else {
				w = Fn27829(m, b, float64(0), 0)
				a = m.M
				c = w
			}
		} else {
			if 2146435072 <= uint32(r) {
				c = base.F64_sub(b, b)
			} else {
				N = Fn27828(m, b, h)
				a = m.M
				k = *(*float64)(unsafe.Add(a, uint32(h)+8))
				l = *(*float64)(unsafe.Add(a, uint32(h)))
				switch N&3 - 1 {
				case 0:
					y = Fn27827(m, l, k)
					a = m.M
					c = y
				case 1:
					z = Fn27829(m, l, k, 1)
					a = m.M
					c = base.F64_neg(z)
				case 2:
					A = Fn27827(m, l, k)
					a = m.M
					c = base.F64_neg(A)
				default:
					x = Fn27829(m, l, k, 1)
					a = m.M
					c = x
				}
			}
		}
		m.G0 = h + 16
		u = base.F64_div(c, b)
	} else {
		u = float64(1)
	}
	v = base.F64_div(l0, l1)
	f = base.F64_mul(v, float64(6.283185307179586))
	O = m.G0
	i = O - 16
	m.G0 = i
	s = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if uint32(s) <= 1072243195 {
		if uint32(s) < 1044816030 {
			d = float64(1)
		} else {
			B = Fn27827(m, f, float64(0))
			a = m.M
			d = B
		}
	} else {
		if 2146435072 <= uint32(s) {
			d = base.F64_sub(f, f)
		} else {
			P = Fn27828(m, f, i)
			a = m.M
			n = *(*float64)(unsafe.Add(a, uint32(i)+8))
			o = *(*float64)(unsafe.Add(a, uint32(i)))
			switch P&3 - 1 {
			case 0:
				D = Fn27829(m, o, n, 1)
				a = m.M
				d = base.F64_neg(D)
			case 1:
				E = Fn27827(m, o, n)
				a = m.M
				d = base.F64_neg(E)
			case 2:
				F = Fn27829(m, o, n, 1)
				a = m.M
				d = F
			default:
				C = Fn27827(m, o, n)
				a = m.M
				d = C
			}
		}
	}
	m.G0 = i + 16
	g = base.F64_mul(v, float64(3.141592653589793))
	Q = m.G0
	j = Q - 16
	m.G0 = j
	t = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if uint32(t) <= 1072243195 {
		if uint32(t) < 1044816030 {
			e = float64(1)
		} else {
			G = Fn27827(m, g, float64(0))
			a = m.M
			e = G
		}
	} else {
		if 2146435072 <= uint32(t) {
			e = base.F64_sub(g, g)
		} else {
			R = Fn27828(m, g, j)
			a = m.M
			p = *(*float64)(unsafe.Add(a, uint32(j)+8))
			q = *(*float64)(unsafe.Add(a, uint32(j)))
			switch R&3 - 1 {
			case 0:
				I = Fn27829(m, q, p, 1)
				a = m.M
				e = base.F64_neg(I)
			case 1:
				J = Fn27827(m, q, p)
				a = m.M
				e = base.F64_neg(J)
			case 2:
				K = Fn27829(m, q, p, 1)
				a = m.M
				e = K
			default:
				H = Fn27827(m, q, p)
				a = m.M
				e = H
			}
		}
	}
	m.G0 = j + 16
	return base.F64_mul(base.F64_add(base.F64_mul(d, float64(0.07999999821186066)), base.F64_add(base.F64_mul(e, float64(0.5)), float64(0.41999998688697815))), u)
}
func Fn2034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, g, j, h, i, d, k, l, f int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c < e {
		f = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g <= c {
		f = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = j - c
	if h < l2 {
		goto b
	}
	i = l2
c:
	if g < c+i {
		goto d
	}
	d = i
e:
	if d < 0 {
		f = e
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + d
	f = d
a:
	return f
b:
	if h <= 0 {
		f = e
		goto a
	}
	i = h
	goto c
d:
	d = g - c
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, l1, k+c, d)
	goto g
}
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, d, q, b, i, j, e, r, c, k, l, f, n, o, g, p int32
	h = 0
	if h < l4 {
		d = l4
	} else {
		d = h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = q - 1
	if d < b {
		i = d
	} else {
		i = b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = i
	j = 0
	if j < l3 {
		e = l3
	} else {
		e = j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = r - 1
	if e < c {
		k = e
	} else {
		k = c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))) = k
	l = 0
	if l < l2 {
		f = l2
	} else {
		f = l
	}
	if f < b {
		n = f
	} else {
		n = b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23]))) = n
	o = 0
	if o < l1 {
		g = l1
	} else {
		g = o
	}
	if g < c {
		p = g
	} else {
		p = c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24]))) = p
	return
}
func Fn2361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, b, i, p, q, f, g, r, j, h, s, k, e, c, t int32
	var u, v, l, n int32
	o = m.G0
	d = o - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	i = -1
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = Fn27810(m, p)
	a = m.M
	if f == i {
		goto b
	}
	g = Fn27810(m, q)
	a = m.M
	if g == -1 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))))
	if uint32(r) < 216 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	c = -1
a:
	if c == -1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l&1 == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	n = 0
g:
	m.G0 = d + 16
	return n
c:
	j = 1
	h = f<<(uint(j)%32) | g<<16 | j
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))))
	k = s - 202
	if 8 < uint32(k) {
		goto h
	}
	if int32(1)<<(uint(k)%32)&263 == 0 {
		goto i
	}
	e = Fn27977(m, 8)
	a = m.M
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	c = e
	goto a
h:
	c = h
	goto a
i:
	c = h
	goto a
j:
	c = -1
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	Fn8924(m, 0, 2, 8788814, d)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		n = i
		goto g
	}
	return 0
e:
	Fn27978(m, l)
	a = m.M
	goto f
}
func Fn2366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, e, f, c, i, g, j, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < 0 {
		d = e
	} else {
		if uint32(l1) < uint32(f) {
			d = e
		} else {
			c = 0
			*(*int32)(unsafe.Add(a, uint32(l3))) = c
			i = *(*int32)(unsafe.Add(a, uint32(l2)))
			Fn26910(m, c, c, b+12, l0, i, -1, l3)
			a = m.M
			g = *(*int32)(unsafe.Add(a, uint32(l3)))
			if base.B2i32(g != 15)&base.B2i32(0 < g) != 0 {
				d = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = 0
				j = *(*int32)(unsafe.Add(a, uint32(b)+12))
				*(*int32)(unsafe.Add(a, uint32(l2))) = j
				d = 1
			}
		}
	}
	m.G0 = b + 16
	return d
}
func Fn2430(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, k, c, d, l, b, e, n, o, f, p, q, r int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	Fn2371(m, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = c - 16
	Fn2371(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if b == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if f != 0 {
		goto f
	}
	Fn2377(m, d, 16, 8901527)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = m.G0
	m.G0 = r + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
e:
	e = 0
	Fn11869(m, e, 8585756, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
f:
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, l, g, n, h, c, o, d, i, p, j, q, r, k, s int32
	var b int32
	e = 0
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if f&1 != 0 {
		l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
		b = l
	} else {
		g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
		if g&1 != 0 {
			b = e
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			h = base.I32_extend16_s(f)
			if h < 0 {
				c = n
			} else {
				c = h >> 5
			}
			o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			d = base.I32_extend16_s(g)
			if d < 0 {
				i = o
			} else {
				i = d >> 5
			}
			if c != i {
				b = e
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				if d&2 != 0 {
					j = l1 + 6
				} else {
					j = p
				}
				q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
				if r&2 != 0 {
					k = l0 + 6
				} else {
					k = q
				}
				s = Fn27942(m, k, j, c<<1)
				a = m.M
				b = base.B2i32(base.B2i32(s == 0) != 0)
			}
		}
	}
	return b & 1
}
func Fn2691(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, d, b, g, h, i, e, j, k, l, n, o int32
	c = 0
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if h == 8 {
		e = l0 + d
	} else {
		e = c
	}
	j = Fn9561(m, g, e, 9067766, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	if j != -1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		o = *(*int32)(unsafe.Add(a, uint32(n-28)))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = o
	} else {
	}
	m.G0 = b + 16
	return
}
func Fn2869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, k, b, d, l, f, n, o, p, e, q, r, g int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	h = m.G0
	c = h - 16
	m.G0 = c
	Fn2371(m, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn2847(m, l0, c+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = c + 8
	if d != 0 {
		goto d
	}
e:
	u = Fn11253(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	Fn9586(m, l1, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	Fn9586(m, l1, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	Fn9586(m, l1, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	Fn9586(m, l1, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto f
d:
	if uint32(b) <= 55295 {
		goto g
	}
	if uint32(b) <= 65535 {
		goto h
	}
	if 1114111 < uint32(b) {
		e = 6052
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[28]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+o<<1)+uint32(_consts[29]))))
	e = b&31 + p<<2
b:
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(q)
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[29]))))
	g = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[30])))
	s = int32(uint32(g) >> 26)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(s)
	t = int32(uint32(g)>>24) & 3
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(t)
	goto e
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[29]))))
	e = b&31 + l<<2
	goto b
h:
	if uint32(b) < 56320 {
		goto i
	}
	f = 0
j:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+f)+uint32(_consts[29]))))
	e = b&31 + n<<2
	goto b
i:
	f = 640
	goto j
}
func Fn2947(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, i, j, k, g, l, c, n, o, d, h, p, e int32
	f = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b) < uint32(i) {
		goto b
	}
	if 4294967167 < uint32(b) {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = b + 128
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn3530(m, k, g*l<<2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if c == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = o
	h = c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = h + p*d
a:
	return e
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = b
	h = j
	goto d
c:
	return 0
}
func Fn2951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, j, f, k, g, c, l, n, d, h, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b) < uint32(i) {
		goto b
	}
	f = 2
	if 4294967167 < uint32(b) {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = b + 128
	c = Fn3530(m, k, g<<2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if c == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = n
	h = c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(h+d<<2))) = l1
	e = 0
a:
	return e
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = b
	h = j
	goto d
c:
	return 0
}
func Fn2959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var e, f, g, a, h, b, c, k, i, l, j int32
	if l0 != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	l = 48
	*(*uint8)(unsafe.Add(d, uint32(l1))) = uint8(l)
	j = 1
c:
	return j
a:
	if l3 != 0 {
		goto d
	}
	e = 20849472
e:
	f = 0
	g = l0
f:
	a = f + 1
	h = int32(uint32(g) >> 4)
	if h != 0 {
		f = a
		g = h
		goto f
	}
	b = l0
	c = l1 + a - 1
g:
	k = int32(*(*uint8)(unsafe.Add(d, uint32(e+b&15))))
	*(*uint8)(unsafe.Add(d, uint32(c))) = uint8(k)
	i = int32(uint32(b) >> 4)
	if i != 0 {
		b = i
		c = c - 1
		goto g
	}
	j = a
	goto c
d:
	e = 20849504
	goto e
b:
	return 0
}
func Fn2970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, k, f, g, l, h, n, i, o, p, j, q, c int32
	if l0 == 0 {
		goto c
	}
	d = 32
	if uint32(l1) <= uint32(d) {
		goto d
	}
	b = l1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	e = Fn2942(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	f = int32(uint32(b) >> 1)
	g = Fn2960(m, e, f, 40)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto b
	}
	h = Fn2949(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	i = Fn2978(m, h, f*12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = Fn3531(m, p, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 40
	c = 0
b:
	return c
c:
	return 3
d:
	b = d
	goto e
a:
	return 0
f:
	return 2
}
func Fn2998(m *base.Module, l0 int32) {
	a := m.M
	var e, h, i, b, f, g, j, k, n, c, d, l int32
	e = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == e {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
		return
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = e
	f = e
	g = h
	for {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
		k = j - 9
		if 23 < uint32(k) {
			c = b
			d = g
		} else {
			if int32(1)<<(uint(k)%32)&8388635 == 0 {
				c = b
				d = g
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b+i))) = uint8(j)
				n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				c = b + 1
				d = n
			}
		}
		l = f + 1
		if uint32(l) < uint32(d) {
			b = c
			f = l
			g = d
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	return
}
func Fn3002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, p, g, h, i, c, d, j, k, q, l, n, o, b int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[31]))))
	h = base.B2i32(f == g)
	if e == 0 {
		b = h
		goto a
	}
	if f != g {
		b = h
		goto a
	}
	i = 1
	c = l0 + i
	d = l1 + i
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[31]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[31]))))
	n = base.B2i32(k == l)
	if j == 0 {
		b = n
		goto a
	}
	o = 1
	if k == l {
		c = c + o
		d = d + o
		goto b
	}
	b = n
a:
	return b
}
func Fn3111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = f + 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(b) <= uint32(g) {
		d = e
		goto a
	}
	if e == 0 {
		goto c
	}
	i = Fn2993(m, l1, l2, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = k
a:
	if b != 0 {
		goto e
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	return 0
c:
	c = Fn2981(m, l2, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	d = c
	goto a
b:
	return 0
g:
	return 2
d:
	return 2
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, d, l, b)
	goto f
}
func Fn3474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, c, k, l, d, n, o, p, q, r, e int32
	_ = k
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+88))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = i - j
	k = Fn2990(m, b+8, h, c+1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto b
	}
	e = 2
c:
	m.G0 = b + 16
	return e
a:
	return 0
b:
	if c != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(o+c))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	q = Fn3475(m, l0, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	base.MemoryCopy(m, d, n, c)
	goto e
}
func Fn3481(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, n, c, g, d, e, h, o, i, p, j, k, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	c = n + b<<2 - 4
	g = b
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = e - 179
	if 7 < uint32(h) {
		goto b
	}
	if int32(1)<<(uint(h)%32)&161 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o == 2 {
		l = d
		goto d
	}
b:
	i = 64
	if 197 < uint32(e) {
		j = i
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(e<<5)+uint32(_consts[32])))
	j = base.B2i32(p&i != 0)
e:
	if j&1 != 0 {
		goto a
	}
	k = g - 1
	if k != 0 {
		c = c - 4
		g = k
		goto c
	}
a:
	l = 0
d:
	return l
}
func Fn3490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, n, d, e, o, h, i, j, b, k, l, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	d = n + c<<2 - 4
	e = 1 - c
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 != o {
		goto d
	}
	j = 1
	if l2 == 0 {
		f = j
		goto b
	}
	k = j
	l = 0 - e
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	f = k
b:
	return f
a:
	b = 0
	if l2 == b {
		f = b
		goto b
	}
	k = b
	l = b
	goto e
d:
	h = 1
	i = e + h
	if i != h {
		d = d - 4
		e = i
		goto c
	}
	goto a
	goto a
}
func Fn3525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, n, d, e, o, h, i, j, b, k, l, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	d = n + c<<2 - 4
	e = 1 - c
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 != o {
		goto d
	}
	j = 1
	if l2 == 0 {
		f = j
		goto b
	}
	k = j
	l = 0 - e
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	f = k
b:
	return f
a:
	b = 0
	if l2 == b {
		f = b
		goto b
	}
	k = b
	l = b
	goto e
d:
	h = 1
	i = e + h
	if i != h {
		d = d - 4
		e = i
		goto c
	}
	goto a
	goto a
}
func Fn3574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, i, j, d, e, f, k, l, n, o, p, b int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch g {
	case 0, 5:
		b = c
		goto a
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 7 {
		b = c
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	e = l0 + 32
	if l2 != 0 {
		goto e
	}
	f = d
f:
	if f == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	o = Fn3561(m, l1, l1+l2, e, n, 21948592, 32, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	b = o
a:
	return b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		b = c
		goto a
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto b
	}
	b = c
	goto a
e:
	f = l1
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2992(m, e, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
h:
	return 0
}
func Fn3575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, i, j, d, e, f, k, l, n, o, p, b int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch g {
	case 0, 5:
		b = c
		goto a
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 7 {
		b = c
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	e = l0 + 40
	if l2 != 0 {
		goto e
	}
	f = d
f:
	if f == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	o = Fn3561(m, l1, l1+l2, e, n, 21948592, 32, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	b = o
a:
	return b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		b = c
		goto a
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto b
	}
	b = c
	goto a
e:
	f = l1
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2992(m, e, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
h:
	return 0
}
func Fn3798(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, k, l, d, n, o, p, q, e, r, s int32
	var t, b, u int32
	_ = j
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c&15 != 0 {
		goto e
	}
	d = c
f:
	if d&16 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 15, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if 0 <= p {
		goto a
	}
	b = -1
c:
	u = m.G0
	m.G0 = u + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = m.T0[e].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = s
	goto c
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, -1, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		d = l
		goto f
	}
b:
	return 0
g:
	b = 0
	goto c
}
func Fn3811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, c, f int32
	var g, h, i, j, k, l, n, o, p int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = d
	g = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = n
	b = Fn9459(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(f)
	return
}
func Fn3819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, g, h, k, d, e, f, b int32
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
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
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
}
func Fn3941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, g, b, l, c, h, n, i, d, o, p, e, j, f int32
	k = l0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(g) < uint32(b) {
		goto b
	}
	c = -1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(h^c) < uint32(b) {
		f = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = b + h
	d = Fn9502(m, n, 1, i, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if d == 0 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = p
	j = d
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e + 1
	*(*uint8)(unsafe.Add(a, uint32(e+j))) = uint8(k)
	f = 0
a:
	return f
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = g
	j = l
	goto d
c:
	return 0
}
func Fn4036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, b, c, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[33]))
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
c:
	return
b:
	b = Fn27955(m, d)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(i)
	return
d:
	base.MemoryCopy(m, e, d, b)
	goto e
}
func Fn4162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, y, z, A, B, c, b, e, h, i, j, C, k, l, n, o int32
	var p, f, q, r, s, t, D, u, g, d, E, v, w int32
	x = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if x == 1 {
		goto d
	}
	c = l1 + 16
a:
	b = c + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	h = e & 255
	if h == 32 {
		c = b
		goto a
	}
	if 4294967290 < uint32(e-14) {
		c = b
		goto a
	}
	i = 1
	switch h - 43 {
	case 0:
		j = i
		goto b
	default:
	case 2:
		goto e
	}
	k = b - 1
	l = e
	n = i
f:
	o = 0
	p = l - 48
	if uint32(p) <= 9 {
		goto g
	}
	g = o
h:
	if n != 0 {
		goto i
	}
	d = g
j:
	if d <= 7 {
		goto k
	}
	v = 2047
	if uint32(v) <= uint32(d) {
		goto l
	}
	w = d
m:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = w << 20
	return 0
d:
	y = *(*int32)(unsafe.Add(a, _consts[35]))
	z = Fn27948(m, y, 8729580)
	a = m.M
	if z == 0 {
		goto n
	}
	Fn4139(m, 2, 9340031, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	return -1
n:
	Fn4139(m, 2, 9328354, 0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return -1
	}
c:
	return 0
b:
	C = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = b
	l = C
	n = j
	goto f
e:
	j = 0
	goto b
g:
	f = k + 1
	q = p
	r = o
o:
	s = 10
	t = r*s - q
	D = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	u = D - 48
	if uint32(u) < uint32(s) {
		f = f + 1
		q = u
		r = t
		goto o
	}
	g = t
	goto h
i:
	d = 0 - g
	goto j
k:
	Fn4139(m, 2, 9342004, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	return -1
l:
	w = v
	goto m
}
func Fn4228(m *base.Module) {
	a := m.M
	var i, c, b, j, k, l, d, e, f, g, h, n, o, p, q, r int32
	i = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -32
	j = *(*int32)(unsafe.Add(a, _consts[37]))
	k = Fn12022(m, j, 8, c+-48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	m.G0 = b - -64
	return
a:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[25]))
	e = *(*int32)(unsafe.Add(a, _consts[38]))
	if e == 0 {
		goto c
	}
	g = e
d:
	if uint32(d) <= 76 {
		goto e
	}
	h = 0
f:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[39]))))
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	p = Fn27816(m, n+24457136, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	Fn4141(m, 1, 9241700, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 25709480
	*(*int32)(unsafe.Add(a, _consts[38])) = f
	g = f
	goto d
e:
	h = d
	goto f
}
func Fn4244(m *base.Module) int32 {
	a := m.M
	var d, c, b, l, n, o, e, f, g, h, i, p, q, r, s, t int32
	var j int32
	var k int64
	d = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -32
	l = *(*int32)(unsafe.Add(a, _consts[37]))
	n = Fn12022(m, l, 8, c+-48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	j = d
c:
	m.G0 = b - -64
	return j
a:
	return 0
b:
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	f = *(*int32)(unsafe.Add(a, _consts[38]))
	if f == 0 {
		goto d
	}
	h = f
e:
	if uint32(e) <= 76 {
		goto f
	}
	i = 0
g:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[39]))))
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	r = Fn27816(m, p+24457136, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	Fn4139(m, 4, 9241902, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = -1
	goto c
d:
	g = 25709480
	*(*int32)(unsafe.Add(a, _consts[38])) = g
	h = g
	goto e
f:
	i = e
	goto g
}
func Fn4338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var k, c, l, n, o, p, e, q, r, s, f, g, t, h, i, u int32
	var v, w, j, a, x, d int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	switch l - 2 {
	case 0, 1:
		goto e
	case 2:
		goto f
	default:
	case 4:
		goto g
	}
h:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if f == 10 {
		goto i
	}
	h = l1
	i = f
j:
	switch i&255 - 2 {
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
		j = 8710061
	}
z:
	a = j
a:
	*(*int32)(unsafe.Add(b, uint32(c))) = a
	Fn11871(m, 8680894, c)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = 0
c:
	m.G0 = c + 16
	return d
g:
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = Fn11694(m, q, l0, 0)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 4 {
		d = 1
		goto c
	}
	goto h
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	d = 1
	goto c
e:
	o = Fn11633(m, l1, 0)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = o
	goto d
f:
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = n
	goto d
b:
	return 0
x:
	j = 8704188
	goto z
l:
	a = 8779819
	goto a
k:
	a = 8799752
	goto a
s:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a = 8493834
	goto a
w:
	a = 8894789
	goto a
v:
	a = 8890053
	goto a
p:
	a = 8414624
	goto a
u:
	a = 8837936
	goto a
t:
	a = 8838188
	goto a
r:
	a = 8868385
	goto a
o:
	a = 8757634
	goto a
n:
	a = 8493975
	goto a
m:
	a = 8459706
	goto a
q:
	u = *(*int32)(unsafe.Add(b, uint32(h)))
	v = *(*int32)(unsafe.Add(b, uint32(u)+16))
	w = *(*int32)(unsafe.Add(b, uint32(v)+4))
	a = w + 16
	goto a
i:
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	h = g + 8
	i = t
	goto j
}
func Fn4351(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, d, S, g, T, o, h, l, U, p, V, W, q, i, r int32
	var X, e, f, s, Y, n, t, u, Z, v, aa, w, x, y, j, z int32
	var k, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, ab, ac, ad, ae, af, ag, P, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as int64
	_, _ = ac, af
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9485(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+56)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	g = d + 8
	Fn11593(m, g, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == o {
		goto b
	}
	l = d + 40
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if U&2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if p == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[40]))
	W = *(*int32)(unsafe.Add(a, uint32(V+p)))
	q = W
e:
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	r = i + h<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X != 1 {
		goto f
	}
	y = h & 3
	if y != 0 {
		goto g
	}
	E = l
	F = i
h:
	if uint32((h-1)&268435455) < 3 {
		goto b
	}
	b = E
	c = F
i:
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	G = 24
	an = *(*int64)(unsafe.Add(a, uint32(c+G)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = an
	H = 16
	ao = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = ao
	I = 40
	ap = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ap
	J = 32
	aq = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = aq
	K = 48
	ar = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = ar
	L = 56
	as = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = as
	N = -64
	O = c - N
	if O != r {
		b = b - N
		c = O
		goto i
	}
b:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 1073741824 <= uint32(ab) {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ae != 0 {
		goto c
	}
	af = Fn11534(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	P = Fn9493(m, 1, 96)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = P
		ai = *(*int32)(unsafe.Add(a, _consts[41]))
		*(*int32)(unsafe.Add(a, uint32(P)+64)) = ai
		return g
	}
a:
	return 0
d:
	q = l0 + 32
	goto e
f:
	e = l
	f = i
k:
	s = 4
	Y = *(*int32)(unsafe.Add(a, uint32(f+s)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(f+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = u
	*(*int32)(unsafe.Add(a, uint32(e+s))) = Y
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if u&65280 != 0 {
		goto l
	}
m:
	v = 12
	aa = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = aa
	w = 16
	x = f + w
	if x != r {
		e = e + w
		f = x
		goto k
	}
	goto b
l:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	goto m
g:
	j = l
	z = y
	k = i
n:
	aj = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ak
	A = 16
	B = j + A
	C = k + A
	D = z - 1
	if D != 0 {
		j = B
		z = D
		k = C
		goto n
	}
	E = B
	F = C
	goto h
j:
	ac = Fn11495(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4412(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g, b, h, i, j, k, l, n int32
	d = l0 + 80
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = c - 88
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if f != 0 {
		goto c
	}
d:
	b = 0
	h = Fn4366(m, e, d, b, b, b, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = n + 1
	return
c:
	Fn11796(m, d)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
		goto d
	}
a:
	return
e:
	j = Fn27948(m, c-80, 9209722)
	a = m.M
	if j != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = -1
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(c-24)))
	Fn4327(m, k, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4417(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, c, d, i, j, k, l, n, o, e, p, q, r int32
	var s int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if i == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+856))
	q = *(*int32)(unsafe.Add(a, uint32(p)+128))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
a:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4453(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, i, d, c, j, k, e, l, n int32
	_ = j
	f = m.G0
	b = f - 48
	m.G0 = b
	Fn7596(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9079325
	Fn7598(m, 2, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = m.G0
	d = 32
	c = i - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 18
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 6
	j = Fn9111(m, b+d, 16, 8952467, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 32
	m.G0 = c + e
	*(*int32)(unsafe.Add(a, uint32(b))) = 8671031
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + e
	Fn7598(m, 2, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn4522(m *base.Module, l0 int32) {
	a := m.M
	var b, e, d, f, c, g, h, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
c:
	return
b:
	Fn4523(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c != 0 {
		goto f
	}
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if i&1 != 0 {
		goto h
	}
	Fn9438(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto c
a:
	return
d:
	Fn20092(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto e
f:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if g&1 != 0 {
		goto j
	}
	Fn9438(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto g
j:
	Fn27978(m, c)
	a = m.M
	goto k
h:
	Fn27978(m, b)
	a = m.M
	goto i
}
func Fn4696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, b, Q, C, j, h, R, S, k, l, T, D, U, n, o, V int32
	var E, p, i, F, G, c, e, W, H, q, X, r, s, Y, I, t int32
	var Z, u, v, aa, J, d, K, L, ab, ac, w, x, ad, N, y, z int32
	var ae, O, f, g, af, P, A int32
	B = -1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		A = B
		goto d
	}
	switch l2 {
	case 0:
		C = l1
		goto e
	default:
		i = l1
	case 2:
		goto j
	}
k:
	if i < 0 {
		A = B
		goto d
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	if i == F {
		goto f
	}
	G = b + 32
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = W & 4
	if H != 0 {
		goto m
	}
	t = -1
	if uint32(c) <= uint32(e) {
		g = t
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = e
	v = Z + e*24 + 8
n:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aa != 0 {
		d = u
		K = t
		goto g
	}
	J = u + 1
	if c != J {
		u = J
		v = v + 24
		goto n
	}
	g = t
a:
	if g != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	P = af + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = P
	if P < i {
		goto l
	}
f:
	A = 0
d:
	return A
e:
	j = b + 32
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if R&4 != 0 {
		goto o
	}
	if h != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
h:
	i = C
	goto k
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = Q + l1
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	goto h
i:
	p = h
	goto c
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = 0
	o = U + 8
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if V != 0 {
		p = n
		goto c
	}
	E = n + 1
	if h != E {
		n = E
		o = o + 24
		goto q
	}
	goto i
r:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = 0
	l = S + 8
s:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if T != 0 {
		p = k
		goto c
	}
	D = k + 1
	if h != D {
		k = D
		l = l + 16
		goto s
	}
	goto i
o:
	if h != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto h
g:
	if uint32(c) <= uint32(d) {
		g = K
		goto a
	}
	L = c - 1
	if H != 0 {
		goto t
	}
	if d == L {
		f = c
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = ac + d*24 + 32
	z = d + 1
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ae == 0 {
		goto v
	}
	f = z
b:
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	g = 0
	goto a
m:
	q = -1
	if uint32(c) <= uint32(e) {
		g = q
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = e
	s = X + e<<4 + 8
w:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Y != 0 {
		d = r
		K = q
		goto g
	}
	I = r + 1
	if c != I {
		r = I
		s = s + 16
		goto w
	}
	g = q
	goto a
x:
	w = ab + d<<4 + 24
	x = d + 1
y:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ad == 0 {
		goto z
	}
	f = x
	goto b
t:
	if d == L {
		f = c
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto x
z:
	N = x + 1
	if N != c {
		w = w + 16
		x = N
		goto y
	}
	f = c
	goto b
v:
	O = z + 1
	if O != c {
		y = y + 24
		z = O
		goto u
	}
	f = c
	goto b
}
func Fn4702(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn4703(m, j, k, 0, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[43]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4704(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4703(m, j, k, 1, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4705(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn4703(m, j, k, 2, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn4703(m, j, k, 3, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[46]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4707(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn4703(m, j, k, 4, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[47]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4708(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn4703(m, j, k, 5, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4709(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn4703(m, j, k, 6, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4703(m, j, k, 7, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4703(m, j, k, 8, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4712(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn4703(m, j, k, 9, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[52]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn4703(m, j, k, 10, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4714(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[54]))
	Fn4703(m, j, k, 11, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn4703(m, j, k, 15, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4703(m, j, k, 13, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4703(m, j, k, 16, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[57]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4720(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8631466, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn4703(m, j, k, 17, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	return
}
func Fn4734(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, i, c, j, k, l, n, o, d int32
	e = m.G0
	a = e - 32
	m.G0 = a
	f = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+15)) = uint8(f)
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 15
	h = Fn9560(m, g, 8989352, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != -1 {
		goto b
	}
c:
	m.G0 = a + 32
	return
a:
	return
b:
	c = 2
	j = *(*int32)(unsafe.Add(b, uint32(a)+28))
	k = *(*int32)(unsafe.Add(b, uint32(a)+20))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+15)))
	n = Fn4826(m, j, k, a+24, a+16, l, c, 1)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	d = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = d
	goto c
d:
	d = c
	goto e
}
func Fn4743(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, d, l, e, n, o, p int32
	_ = n
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8701689, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	d = *(*int32)(unsafe.Add(a, uint32(c-k)))
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
a:
	m.G0 = b + 16
	return
b:
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	e = 0
	n = Fn10001(m, l, e, 8490495, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, c, j, d, k, l, e int32
	_ = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(b-i)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if e&1048576 != 0 {
		goto c
	}
	if e&2097152 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
b:
	j = *(*int32)(unsafe.Add(a, _consts[59]))
	d = 0
	k = Fn10001(m, j, d, 8490495, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 4096
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 8192
	return
}
func Fn4809(m *base.Module, l0 int32) {
	a := m.M
	var b, g, h, c, i, e, j, f, d, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if g == 1 {
		goto d
	}
	Fn11318(m, 25545380, 3682, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f - 1
	if 0 < f {
		goto b
	}
	d = b
c:
	Fn4811(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return
d:
	Fn11317(m, b+36, 3681)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, _consts[61]))
	if i != 0 {
		d = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = e - 1
	if e <= 0 {
		d = c
		goto c
	}
	goto b
a:
	return
}
func Fn4862(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, b, d, k, l, n, c, o, p, q, g, r, h, s, t int32
	var u, e int32
	var i, v, w int64
	_ = o
	f = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+106)))
	if l&2 == f {
		e = f
		goto b
	}
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	i = 1000000000
	o = Fn27713(m, 0, i, c+8)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(c)+8))
	w = base.I64_div_u_s(v, i)
	m.G0 = c + 16
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint32)(unsafe.Add(a, uint32(p)+4)) = uint32(w)
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	g = Fn4818(m, q, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn9216(m, l0, 0, 2, 1, 7, 8580213, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = g
b:
	m.G0 = b + 16
	return e
a:
	return 0
}
func Fn4885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, e, h, i, d, j, k, l, n, o int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if f&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if e != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if j&64 == 0 {
		goto d
	}
e:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	n = l & 65279
	*(*uint16)(unsafe.Add(a, uint32(b)+106)) = uint16(n)
	Fn4823(m, b+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	return 0
b:
	h = Fn9494(m, e)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
		goto c
	}
f:
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	goto e
}
func Fn4996(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c, g, h, i, j, k, l, n, o, p int32
	var q, r int64
	_ = o
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(c-12)))
	h = *(*int32)(unsafe.Add(a, uint32(c-16)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.T0[i].(func(*base.Module, int32, int32))(m, b, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[61]))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 5 <= uint32(l) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	r = int64(uint64(q) >> 1)
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(r)
a:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
b:
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[62]))
	o = Fn9980(m, n, 8459517, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5007(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, R, S, f, T, k, U, p, g, l, V, q, W, X, r, h int32
	var s, Y, d, e, t, Z, n, u, v, aa, w, ab, x, y, z, i int32
	var A, j, B, C, D, E, F, G, b, c, H, I, J, K, L, N int32
	var O, P, Q int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	o = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9493(m, o, (R-int32(uint32(S^-1)>>30)&o)<<4+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	k = f + 8
	Fn11593(m, k, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == p {
		goto a
	}
	l = f + 40
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if V&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[40]))
	X = *(*int32)(unsafe.Add(a, uint32(W+q)))
	r = X
d:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = h + g<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 1 {
		goto e
	}
	z = g & 3
	if z != 0 {
		goto f
	}
	F = l
	G = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto a
	}
	b = F
	c = G
h:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	H = 24
	ag = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = ag
	I = 16
	ah = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ah
	J = 40
	ai = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ai
	K = 32
	aj = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = aj
	L = 48
	ak = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = ak
	N = 56
	al = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = al
	O = -64
	P = c - O
	if P != s {
		b = b - O
		c = P
		goto h
	}
a:
	Q = 25548880
	base.MemoryCopy(m, Q, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[63])) = 3817
	*(*int32)(unsafe.Add(a, _consts[64])) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Q
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	return k
b:
	return 0
c:
	r = l0 + 32
	goto d
e:
	d = l
	e = h
i:
	t = 4
	Z = *(*int32)(unsafe.Add(a, uint32(e+t)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(e+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = v
	*(*int32)(unsafe.Add(a, uint32(d+t))) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if v&65280 != 0 {
		goto j
	}
k:
	w = 12
	ab = *(*int32)(unsafe.Add(a, uint32(e+w)))
	*(*int32)(unsafe.Add(a, uint32(d+w))) = ab
	x = 16
	y = e + x
	if y != s {
		d = d + x
		e = y
		goto i
	}
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	goto k
f:
	i = l
	A = z
	j = h
l:
	ac = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ad
	B = 16
	C = i + B
	D = j + B
	E = A - 1
	if E != 0 {
		i = C
		A = E
		j = D
		goto l
	}
	F = C
	G = D
	goto g
}
func Fn5419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, j, k, c int32
	d = m.G0
	a = d - 32
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a + 28
	f = Fn9560(m, e, 9051863, a+16)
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
	m.G0 = a + 32
	return c
a:
	return 0
b:
	h = Fn27955(m, l3)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(a))) = l3
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	i = *(*int32)(unsafe.Add(b, uint32(a)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = i
	j = Fn5471(m, l2, l6, l4, 9082518, 9030143, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = j
	c = 0
	goto c
}
func Fn5483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, h, i, j, k, l, n, d int32
	var e float64
	f = m.G0
	b = f - 16
	m.G0 = b
	c = Fn5458(m, l2, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	e = Fn27926(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if l == 0 {
		goto d
	}
	Fn9590(m, l3, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	d = 0
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if h == 0 {
		goto f
	}
	Fn9588(m, l3, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = -1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	d = -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = e
	goto e
}
func Fn5490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, d, j, k, l, n, o int32
	var p int64
	_ = n
	e = m.G0
	b = e - 32
	m.G0 = b
	c = Fn5458(m, l2, b+28)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5459(m, l2, c, g, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
c:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if j == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = Fn11301(m, l, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return d
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	d = -1
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = p
	goto e
}
func Fn5504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, d, i, e, j, f, k, b, l, g, n int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = Fn5458(m, l1, c+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Fn9438(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = base.B2i32(e == 43)
	if l3 == 0 {
		b = f
		goto b
	}
	if e != 43 {
		b = f
		goto b
	}
	m.T0[l3].(func(*base.Module, int32))(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 1
b:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+120)))
	if l == 0 {
		goto d
	}
	Fn9588(m, l2, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	return b - 1
a:
	return 0
c:
	b = 0
	goto b
d:
	if b != 0 {
		goto f
	}
	g = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	goto e
f:
	g = 3
	goto g
}
func Fn5512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n int32
	var c, o, p int64
	_, _ = g, l
	d = m.G0
	b = d - 32
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	e = Fn5456(m, l2, b+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if 0 <= e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
c:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if i == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = Fn11301(m, k, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return 0
a:
	return 0
b:
	o = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	g = Fn5508(m, b+16, l2, o, base.B2i32(l4 != 0))
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = p
	goto e
}
func Fn5549(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, c, i, e, j, k, d, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if b != g {
		goto b
	}
	if b == 0 {
		c = 8
		goto a
	}
	if uint32(b) <= 32767 {
		c = b << 1
		goto a
	}
	c = b + 4096
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	e = Fn9486(m, i, c*12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = k
	f = e
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = d + 1
	return f + d*12
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	d = b
	f = h
	goto d
c:
	return 0
}
func Fn5585(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, R, S, f, T, k, U, p, g, l, V, q, W, X, r, h int32
	var s, Y, d, e, t, Z, n, u, v, aa, w, ab, x, y, z, i int32
	var A, j, B, C, D, E, F, G, b, c, H, I, J, K, L, N int32
	var O, P, Q int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	o = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9493(m, o, (R-int32(uint32(S^-1)>>30)&o)<<4+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	k = f + 8
	Fn11593(m, k, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == p {
		goto a
	}
	l = f + 40
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if V&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[40]))
	X = *(*int32)(unsafe.Add(a, uint32(W+q)))
	r = X
d:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = h + g<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 1 {
		goto e
	}
	z = g & 3
	if z != 0 {
		goto f
	}
	F = l
	G = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto a
	}
	b = F
	c = G
h:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	H = 24
	ag = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = ag
	I = 16
	ah = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ah
	J = 40
	ai = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ai
	K = 32
	aj = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = aj
	L = 48
	ak = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = ak
	N = 56
	al = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = al
	O = -64
	P = c - O
	if P != s {
		b = b - O
		c = P
		goto h
	}
a:
	Q = 25549004
	base.MemoryCopy(m, Q, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[66])) = 4183
	*(*int32)(unsafe.Add(a, _consts[67])) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Q
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	return k
b:
	return 0
c:
	r = l0 + 32
	goto d
e:
	d = l
	e = h
i:
	t = 4
	Z = *(*int32)(unsafe.Add(a, uint32(e+t)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(e+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = v
	*(*int32)(unsafe.Add(a, uint32(d+t))) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if v&65280 != 0 {
		goto j
	}
k:
	w = 12
	ab = *(*int32)(unsafe.Add(a, uint32(e+w)))
	*(*int32)(unsafe.Add(a, uint32(d+w))) = ab
	x = 16
	y = e + x
	if y != s {
		d = d + x
		e = y
		goto i
	}
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	goto k
f:
	i = l
	A = z
	j = h
l:
	ac = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ad
	B = 16
	C = i + B
	D = j + B
	E = A - 1
	if E != 0 {
		i = C
		A = E
		j = D
		goto l
	}
	F = C
	G = D
	goto g
}
func Fn5627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, t, b, c, n, d, e, u, f, g, h, o, p, q, i int32
	var r, j, v, s int32
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k < l {
		goto c
	}
d:
	return 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = t
	c = k
	n = l
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != l1 {
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return v - c
a:
	s = n - 1
	if s != 0 {
		b = b + 4
		c = c - 16
		n = s
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != u {
		goto a
	}
	f = 0
	if e == f {
		j = f
		goto b
	}
	g = l1 + 16
	h = d + 16
	o = e
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == q {
		goto i
	}
	j = p - q
b:
	if j != 0 {
		goto a
	}
	goto g
i:
	i = 1
	r = o - i
	if r != 0 {
		g = g + i
		h = h + i
		o = r
		goto h
	}
	j = f
	goto b
}
func Fn5652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, f, av, N, aw, t, u, ax, O, ay, v, w, az, P, l int32
	var Q, g, h, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, e, b int32
	var x, n, aL, R, i, S, c, aM, T, U, o, V, y, z, aN, aO int32
	var W, p, X, aP, A, Y, Z, aa, ab, B, aQ, ac, aR, ad, q, ae int32
	var C, D, aS, aT, af, r, ag, aU, E, ah, ai, aj, ak, F, aV, al int32
	var aW, am, an, G, ao, H, I, aX, ap, s, aq, ar, J, aY, aZ, K int32
	var as, at, L, a0, au, a1, d, a2 int32
	_ = aB
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = av & 4
	if N != 0 {
		goto g
	}
	if uint32(k) <= uint32(f) {
		g = j
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = f
	w = ay + f*24 + 8
h:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if az != 0 {
		l = v
		goto d
	}
	P = v + 1
	if k != P {
		v = P
		w = w + 24
		goto h
	}
	g = j
b:
	h = g
i:
	if h == 0 {
		goto j
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aD != 6 {
		goto k
	}
l:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aF + 16
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = Fn5473(m, aI, l3+24, l3+28)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = aJ
	e = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	b = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	x = 0
	if b <= x {
		i = x
		goto f
	}
	n = x
m:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e+n))))
	if aL == 123 {
		i = n
		goto f
	}
	R = n + 1
	if b != R {
		n = R
		goto m
	}
n:
	if b <= 0 {
		goto o
	}
	U = 0
	if b != 1 {
		goto p
	}
	ab = e
	B = U
q:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ac = 8
	aR = int32(*(*uint16)(unsafe.Add(a, uint32((aQ^int32(uint32(B&65280)>>(uint(ac)%32)))<<1)+uint32(_consts[69]))))
	d = aR ^ B<<(uint(ac)%32)
a:
	a2 = d & 16383
	*(*uint16)(unsafe.Add(a, uint32(l3)+36)) = uint16(a2)
	return 0
d:
	if uint32(k) <= uint32(l) {
		g = j
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if N != 0 {
		goto r
	}
	g = Q + l*24
	goto b
g:
	if uint32(k) <= uint32(f) {
		g = j
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = f
	u = aw + f<<4 + 8
s:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ax != 0 {
		l = t
		goto d
	}
	O = t + 1
	if k != O {
		t = O
		u = u + 16
		goto s
	}
	g = j
	goto b
r:
	h = Q + l<<4
	goto i
j:
	aA = *(*int32)(unsafe.Add(a, _consts[70]))
	aB = Fn9980(m, aA, 8591496, 0)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		return -1
	}
e:
	return 0
k:
	Fn11638(m, h)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	goto l
t:
	if c <= 0 {
		goto u
	}
	am = e + i
	an = 0
	if c != 1 {
		goto v
	}
	at = am
	L = an
w:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	au = 8
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32((a0^int32(uint32(L&65280)>>(uint(au)%32)))<<1)+uint32(_consts[69]))))
	d = a1 ^ L<<(uint(au)%32)
	goto a
c:
	if b <= 0 {
		goto x
	}
	ad = 0
	if b != 1 {
		goto y
	}
	ak = e
	F = ad
z:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = 8
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((aV^int32(uint32(F&65280)>>(uint(al)%32)))<<1)+uint32(_consts[69]))))
	d = aW ^ F<<(uint(al)%32)
	goto a
A:
	if i^-1+b == c {
		goto c
	}
	if c != 0 {
		goto t
	}
	goto c
f:
	if b == i {
		goto n
	}
	S = i + 1
	if b <= S {
		goto c
	}
	c = 0
B:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c+(e+S)))))
	if aM == 125 {
		goto A
	}
	T = c + 1
	if i^-1+b != T {
		c = T
		goto B
	}
	goto c
o:
	d = 0
	goto a
p:
	o = e
	V = b & 2147483646
	y = U
C:
	z = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(o+z))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	W = 65280
	p = 8
	X = int32(*(*uint16)(unsafe.Add(a, uint32((aO^int32(uint32(y&W)>>(uint(p)%32)))<<(uint(z)%32))+uint32(_consts[69]))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32((aN^int32(uint32((X^y<<(uint(p)%32))&W)>>(uint(p)%32)))<<(uint(z)%32))+uint32(_consts[69]))))
	A = aP ^ X<<(uint(p)%32)
	Y = 2
	Z = o + Y
	aa = V - Y
	if aa != 0 {
		o = Z
		V = aa
		y = A
		goto C
	}
	if b&1 == 0 {
		d = A
		goto a
	}
	ab = Z
	B = A
	goto q
x:
	d = 0
	goto a
y:
	q = e
	ae = b & 2147483646
	C = ad
D:
	D = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(q+D))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	af = 65280
	r = 8
	ag = int32(*(*uint16)(unsafe.Add(a, uint32((aT^int32(uint32(C&af)>>(uint(r)%32)))<<(uint(D)%32))+uint32(_consts[69]))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32((aS^int32(uint32((ag^C<<(uint(r)%32))&af)>>(uint(r)%32)))<<(uint(D)%32))+uint32(_consts[69]))))
	E = aU ^ ag<<(uint(r)%32)
	ah = 2
	ai = q + ah
	aj = ae - ah
	if aj != 0 {
		q = ai
		ae = aj
		C = E
		goto D
	}
	if b&1 == 0 {
		d = E
		goto a
	}
	ak = ai
	F = E
	goto z
u:
	d = 0
	goto a
v:
	G = am
	ao = c & 2147483646
	H = an
E:
	I = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(G+I))))
	ap = 65280
	s = 8
	aq = int32(*(*uint16)(unsafe.Add(a, uint32((aX^int32(uint32(H&ap)>>(uint(s)%32)))<<(uint(I)%32))+uint32(_consts[69]))))
	ar = 2
	J = G + ar
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((aq^H<<(uint(s)%32))&ap)>>(uint(s)%32))^aY)<<(uint(I)%32))+uint32(_consts[69]))))
	K = aZ ^ aq<<(uint(s)%32)
	as = ao - ar
	if as != 0 {
		G = J
		ao = as
		H = K
		goto E
	}
	if c&1 == 0 {
		d = K
		goto a
	}
	at = J
	L = K
	goto w
}
func Fn5816(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, b, c, g, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(f-1328)))
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		return
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = Fn9485(m, b&-8+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if b != 0 {
		base.MemoryCopy(m, e, d+16, b)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	return
}
func Fn5913(m *base.Module, l0 int32) {
	a := m.M
	var b, j, c, d, e, f, k, l, n, o, g, h, p, q, r, i int32
	var s, t, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 0 {
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
c:
	c = 0
	d = 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = e + c
	k = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if k != 0 {
		goto f
	}
	g = e
g:
	h = g + c
	p = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if p != 0 {
		goto h
	}
b:
	i = d + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(i) < uint32(s) {
		c = c + 24
		d = i
		goto e
	}
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9438(m, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		g = o
		goto g
	}
a:
	return
h:
	q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Fn9438(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, i, j, k, l, n, o, p int32
	var c float64
	d = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[71])))
	if d == 36 {
		goto b
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	if i != 1 {
		goto d
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
e:
	c = Fn27926(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n)+120)))
	if o != 1 {
		goto f
	}
	Fn9590(m, l2+81952, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[72])))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73])))
	b = Fn5452(m, e, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	goto c
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = c
	return
}
func Fn5932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	var k int64
	b = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[71])))
	if b != 43 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[73])))
	if k != 2 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[74]))))
	if c != 79 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[75]))))
	if d == 75 {
		goto c
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e)+120)))
	if f != 1 {
		goto d
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	if i != 1 {
		goto e
	}
	Fn9588(m, l2+81952, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn6010(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, c, d, i, j, e, k, b, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if l&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[61]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	Fn11869(m, e, 8491073, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	if i == j {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6012(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, h, d, i, j, e, k, l, n, b, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if h == 0 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c-32)))
	b = *(*int32)(unsafe.Add(a, uint32(n)+204))
	if b == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
a:
	return
c:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
d:
	d = *(*int32)(unsafe.Add(a, _consts[61]))
	if d != 0 {
		goto f
	}
b:
	e = 0
	Fn11869(m, e, 8491073, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	if i == j {
		goto a
	}
	goto b
	goto b
}
func Fn6048(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[61]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	Fn11869(m, e, 8491073, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	if i == j {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6055(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, b, c, j, k, d, l, n, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e&2097152 != 0 {
		goto c
	}
	if e&262141 == 128 {
		goto d
	}
	f = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
f:
	return
a:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
g:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[61]))
	if c != 0 {
		goto h
	}
i:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	return
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, _consts[76]))
	if j == k {
		goto f
	}
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	f = 3
	goto e
}
func Fn6060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, h, c, e, i, j, f, k, l, b, n, o, p, q, g, r int32
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == d {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if p == 2 {
		goto c
	}
	g = d
d:
	Fn6026(m, l0, l1, o, l+1, n, 32, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[61]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	Fn11869(m, f, 8491073, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	if i == j {
		goto e
	}
	goto g
a:
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = q
	goto d
}
func Fn6099(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, u, f, g, v, w, h, x, i, y, j, k, b, c, l int32
	var z, n, A, o, d, p, e, q, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if y == 10 {
		goto d
	}
	r = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
f:
	return
b:
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
g:
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[61]))
	if g != 0 {
		goto h
	}
i:
	h = 0
	Fn11869(m, h, 8491073, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	return
h:
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = *(*int32)(unsafe.Add(a, _consts[76]))
	if v == w {
		goto f
	}
	goto i
d:
	j = i + 16
	k = 8487840
	if j == k {
		goto j
	}
	b = j
	c = k
	l = 10
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[77]))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[77]))))
	if n == o {
		goto l
	}
	e = n - o
a:
	if e != 0 {
		goto m
	}
	q = 3
n:
	r = q
	goto e
j:
	e = 0
	goto a
o:
	e = 0
	goto a
l:
	d = 1
	p = l - d
	if p != 0 {
		b = b + d
		c = c + d
		l = p
		goto k
	}
	goto o
m:
	q = 2
	goto n
}
func Fn6127(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, h, i, d, j, k, l, n, o, p, q int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if b == 0 {
		goto e
	}
	k = Fn11253(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	n = Fn9565(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	Fn6128(m, b, 1, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn6128(m, b, 0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	return
d:
	Fn9523(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
e:
	c = *(*int32)(unsafe.Add(a, _consts[61]))
	if c != 0 {
		goto f
	}
c:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, _consts[76]))
	if h == i {
		goto b
	}
	goto c
	goto c
}
func Fn6132(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, c, d, i, j, e, k, b, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if l&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[61]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	Fn11869(m, e, 8491073, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	if i == j {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6255(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[61]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	Fn11869(m, e, 8491073, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	if i == j {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6269(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, d, c, e, i, j, k, l, n, o, p, q int32
	_ = p
	f = m.G0
	b = f - 16
	m.G0 = b
	Fn6105(m, l0, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[61]))
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if c == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if j&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	o = *(*int32)(unsafe.Add(a, _consts[76]))
	p = Fn10001(m, o, 0, 8800962, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
c:
	e = 0
	Fn11869(m, e, 8491073, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, b, i, d, j, c, k, e, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(h-32)))
	if b != 0 {
		goto b
	}
c:
	d = 0
	Fn11869(m, d, 8907654, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
d:
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	k = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if e&65280 != 0 {
		goto f
	}
g:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i != 3 {
		goto e
	}
	goto c
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	goto g
}
func Fn6279(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, c, d, i, j, e, k, b, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if l&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[61]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	Fn11869(m, e, 8491073, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	if i == j {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, b, h, i, j, k, l, n, o, c, p int32
	_ = n
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	b = 2
	h = *(*int32)(unsafe.Add(a, _consts[78]))
	if h == b {
		goto d
	}
	c = b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
f:
	p = m.G0
	m.G0 = p + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto f
	}
g:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[79]))
	if i == 0 {
		goto h
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[81]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
i:
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	c = 3
	goto e
h:
	j = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if j&1 == 0 {
		goto i
	}
	goto a
	goto a
}
func Fn6425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, c, j, d, k, e, f, g, l, n, o, p, q, r int32
	_ = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = b - 32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j != 0 {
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
	d = b - 40
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(k-72)))
	if e != 0 {
		goto f
	}
b:
	g = 0
	Fn11869(m, g, 8893834, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn11796(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	return
g:
	Fn11796(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	q = Fn6401(m, b-72, p, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto e
f:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn6428(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, x, aj, d, y, ak, al, o, p, am, z, q, A, g, h, an int32
	var B, ao, ap, C, r, D, s, t, E, aq, ar, F, as, at, i, au int32
	var G, u, av, H, j, v, aw, I, ax, ay, J, k, K, az, e, f int32
	var L, aA, w, N, O, aB, P, aC, Q, R, S, l, T, n, U, V int32
	var W, X, Y, Z, b, c, aa, ab, ac, ad, ae, af, ag, ah int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	_ = ak
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ai == 2 {
		goto g
	}
h:
	F = 0
i:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = Fn9485(m, (as-int32(uint32(at^-1)>>30)&1)<<4+120)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	G = 72
	base.MemoryFill(m, i, int32(0), G)
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = F
	u = i + G
	Fn11593(m, u, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = H
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == H {
		goto a
	}
	v = i + 104
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aw&2 == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if I == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, _consts[40]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+I)))
	J = ay
j:
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	K = k + j<<4
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if az != 1 {
		goto k
	}
	S = j & 3
	if S != 0 {
		goto l
	}
	Y = v
	Z = k
m:
	if uint32((j-1)&268435455) < 3 {
		goto a
	}
	b = Y
	c = Z
n:
	aF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aa = 24
	aH = *(*int64)(unsafe.Add(a, uint32(c+aa)))
	*(*int64)(unsafe.Add(a, uint32(b+aa))) = aH
	ab = 16
	aI = *(*int64)(unsafe.Add(a, uint32(c+ab)))
	*(*int64)(unsafe.Add(a, uint32(b+ab))) = aI
	ac = 40
	aJ = *(*int64)(unsafe.Add(a, uint32(c+ac)))
	*(*int64)(unsafe.Add(a, uint32(b+ac))) = aJ
	ad = 32
	aK = *(*int64)(unsafe.Add(a, uint32(c+ad)))
	*(*int64)(unsafe.Add(a, uint32(b+ad))) = aK
	ae = 48
	aL = *(*int64)(unsafe.Add(a, uint32(c+ae)))
	*(*int64)(unsafe.Add(a, uint32(b+ae))) = aL
	af = 56
	aM = *(*int64)(unsafe.Add(a, uint32(c+af)))
	*(*int64)(unsafe.Add(a, uint32(b+af))) = aM
	ag = -64
	ah = c - ag
	if ah != K {
		b = b - ag
		c = ah
		goto n
	}
a:
	return u
g:
	x = l0 + 44
	aj = *(*int32)(unsafe.Add(a, _consts[82]))
	d = *(*int32)(unsafe.Add(a, uint32(aj)+304))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == 0 {
		goto o
	}
	o = y
p:
	p = *(*int32)(unsafe.Add(a, uint32(x)+16))
	am = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = *(*int32)(unsafe.Add(a, uint32(p+(am|o)<<2)))
	if z == -1 {
		goto q
	}
	q = z + p
	A = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if A == d {
		s = q
		goto e
	}
	g = q
	h = A
r:
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if an != o {
		goto b
	}
	if h == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B != ao {
		goto b
	}
	ap = Fn27942(m, h+16, d+16, B)
	a = m.M
	if ap == 0 {
		s = g
		goto e
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if C == -1 {
		goto s
	}
	r = C + p
	D = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if D != d {
		g = r
		h = D
		goto r
	}
	s = r
e:
	t = s
f:
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	aq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ar = *(*int32)(unsafe.Add(a, _consts[83]))
	if aq != ar {
		F = E
		goto i
	}
	goto h
o:
	ak = Fn11765(m, d)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = al
	goto p
q:
	t = 0
	goto f
s:
	t = 0
	goto f
c:
	return 0
d:
	J = l0 + 32
	goto j
k:
	e = v
	f = k
t:
	L = 4
	aA = *(*int32)(unsafe.Add(a, uint32(f+L)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	N = 8
	O = *(*int32)(unsafe.Add(a, uint32(f+N)))
	*(*int32)(unsafe.Add(a, uint32(e+N))) = O
	*(*int32)(unsafe.Add(a, uint32(e+L))) = aA
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if O&65280 != 0 {
		goto u
	}
v:
	P = 12
	aC = *(*int32)(unsafe.Add(a, uint32(f+P)))
	*(*int32)(unsafe.Add(a, uint32(e+P))) = aC
	Q = 16
	R = f + Q
	if R != K {
		e = e + Q
		f = R
		goto t
	}
	goto a
u:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aB + 1
	goto v
l:
	l = v
	T = S
	n = k
w:
	aD = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aE
	U = 16
	V = l + U
	W = n + U
	X = T - 1
	if X != 0 {
		l = V
		T = X
		n = W
		goto w
	}
	Y = V
	Z = W
	goto m
}
func Fn6538(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, p, q, d int32
	_ = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	b = Fn9466(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	c = b + 16
	Fn27474(m, c, 32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn27443(m, b+48, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q&64 != 0 {
		goto d
	}
	d = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	return
b:
	Fn9523(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
c:
	Fn9438(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[84]))
	n = Fn9980(m, l, 8590594, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
d:
	d = 6
	goto e
}
func Fn6567(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, A, c, B, h, C, l, D, E, d, i, n, o, j, p, q int32
	var r, e, f, s, t, u, v, w, x, F, b, k, g, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, y, T, U int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 0 {
		goto c
	}
	c = Fn9463(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
b:
	Fn27474(m, h, 32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = c + 47
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	E = D & 31
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(E)
	d = 32
	i = 1
	n = 0
d:
	o = h + d
	j = 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o-j))))
	q = d + 24424176
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q-j))))
	e = 8
	f = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(q-f))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(o-f))))
	u = (s ^ t - f) >> (uint(e) % 32) & i
	v = (p-r)>>(uint(e)%32)&u | ((t-s)>>(uint(e)%32)&i | n)
	w = d - j
	if w != 0 {
		d = w
		i = (p ^ r - f) >> (uint(e) % 32) & u
		n = v
		goto d
	}
	if base.B2i32(v != 0) == 0 {
		goto b
	}
	x = 0
	F = m.G0
	b = F - 16
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(x)
	k = x
e:
	g = h + k
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	I = G | H
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	L = J | K
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	P = N | O
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	S = Q | R
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(S)
	y = k + 4
	if 32 != y {
		k = y
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if int32(uint32(T-1)>>31) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(U)
	return
c:
	Fn9523(m)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
}
func Fn6651(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, c, l, d, n, e, o, p, f, g, h, q, r int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != c {
		goto b
	}
	e = l0 + 48
	o = Fn9541(m, e, b+12, 1, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	f = e
	g = c
d:
	h = 0
	Fn9525(m, 1, g, h, h, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(j-4))) = r
	goto e
b:
	d = 1
	Fn9524(m, d, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		f = 0
		g = 0
		goto d
	}
a:
	return
}
func Fn6802(m *base.Module, l0 int32) {
	a := m.M
	var h, i, c, d, j, k, e, b, l, f, n, o, g int32
	_, _ = j, n
	Fn11596(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0-4148)))
	switch i - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	return
a:
	return
d:
	e = l0 - 4128
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	if l&1 != 0 {
		goto e
	}
	f = 3
f:
	n = Fn9230(m, b, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0-4072))) = g
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	goto b
c:
	c = l0 - 4128
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto b
	}
	j = Fn9230(m, d, 3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	return
e:
	f = 19
	goto f
}
func Fn6891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, c, i, d, e, f, j, k, l, n, o, p, q, r int32
	_, _ = k, q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	b = 16
	c = l0 + b
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(i-b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if e&1 != 0 {
		goto d
	}
	if e&2 == 0 {
		goto e
	}
	f = 9223333
f:
	j = *(*int32)(unsafe.Add(a, _consts[86]))
	k = Fn9980(m, j, f, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
c:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
e:
	n = Fn6892(m, d, l1, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto g
	}
b:
	return
d:
	f = 9222753
	goto f
g:
	p = *(*int32)(unsafe.Add(a, _consts[86]))
	q = Fn9980(m, p, 8630738, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6901(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i, j, k, l int32
	_ = j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f = Fn9560(m, e, 8719175, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == -1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = h & 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l-12))) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
a:
	m.G0 = b + 16
	return
b:
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[86]))
	j = Fn9980(m, i, 8766906, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6947(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, b, c, d, k, l, e, n, f, o, p int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(b-88)))
	if c == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b-84)))
	e = *(*int32)(unsafe.Add(a, uint32(c+l*40)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+64))
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if f != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	p = m.G0
	m.G0 = p + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	return
e:
	d = 0
	Fn11869(m, d, 8922423, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
f:
	m.T0[f].(func(*base.Module, int32, int32))(m, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6953(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, e, h, b, i, j, k, c, l, n, o int32
	_ = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-88)))
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d-84)))
	b = e + h*40
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = 0
	l = Fn11432(m, j, k, b+32, 8684355, 11, l1, c, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o == 0 {
		goto e
	}
f:
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
d:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
}
func Fn6954(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, d, e, f, i, j, b, k, l, n, c, o, p, q int32
	_ = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-88)))
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d-84)))
	b = e + j*40
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = 0
	o = Fn11432(m, l, n, b+36, 8684339, 11, l1, c, c, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 0 {
		goto e
	}
f:
	return
b:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
c:
	f = 0
	Fn11869(m, f, 8922423, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto f
}
func Fn6990(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, c, j, d, k, e, l int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8719175, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 5 <= uint32(c) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if k == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d-24))) = c
a:
	m.G0 = b + 16
	return
b:
	return
c:
	Fn9533(m, 1, 9116821, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
d:
	e = 0
	Fn11869(m, e, 8922423, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, d, j, k, l, n int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9560(m, f, 8719175, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if i == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn7000(m, c-120, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c-56)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
b:
	m.G0 = b + 16
	return
a:
	return
c:
	d = 0
	Fn11869(m, d, 8922423, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, B, l, C, n, D, o, p, E, F, b, q, r, G, H, s int32
	var I, t, d, c, J, u, K, g, h, L, v, w, N, i, j, O int32
	var x, y, f, P, z, e, Q, R, S, k int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l-48)))
	if C == -1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l-40)))
	p = o - 56
	E = Fn6635(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	q = o - 36
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto g
	}
	s = r
h:
	I = *(*int32)(unsafe.Add(a, _consts[87]))
	t = 4
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(I+s*12+t)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = J & t
	if u != 0 {
		goto i
	}
	if uint32(c) < uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	return
e:
	Fn9523(m)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return
	}
b:
	return
f:
	n = 0
	Fn11869(m, n, 8922423, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return
g:
	Fn6646(m, b, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	s = H
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto a
d:
	if uint32(d) <= uint32(f) {
		goto k
	}
	if u != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = P + f*24
	e = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if e != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
n:
	k = 4
	goto c
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = c
	j = N + c*24 + 8
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if O != 0 {
		f = i
		goto d
	}
	x = 1
	y = i + x
	if d != y {
		i = y
		j = j + 24
		goto o
	}
	k = x
	goto c
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = c
	h = K + c<<4 + 8
q:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if L != 0 {
		f = g
		goto d
	}
	v = 1
	w = g + v
	if d != w {
		g = w
		h = h + 16
		goto q
	}
	k = v
	goto c
i:
	if uint32(c) < uint32(d) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto n
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&64 == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
}
func Fn7072(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, h, i, d, j, k, l, n, o int32
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, f, 9067766, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = -64
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = Fn7073(m, c+d, k+d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c-40)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn7077(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, h, i, j, d, k, l, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9560(m, g, 8701689, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c-40)))
	e = l
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
a:
	m.G0 = b + 16
	return
b:
	return
c:
	d = Fn7116(m, c+-64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if 0 <= d {
		e = d
		goto d
	}
	goto a
	goto a
}
func Fn7094(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, e, q, r, s, c, t, u, v, w, x, f, d, y int32
	var z, g, h, A, l, B, i, j, C, n, k int32
	_ = v
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	r = Fn9560(m, p, 9067766, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto c
	}
	c = e + -64
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = Fn7069(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[61]))
	if x != 0 {
		goto c
	}
	f = e - 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y&4 != 0 {
		goto f
	}
	if d != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(e-20))) = 0
c:
	m.G0 = b + 16
	return
b:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	goto d
e:
	k = d
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = 0
	j = B + 8
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if C != 0 {
		k = i
		goto a
	}
	n = i + 1
	if d != n {
		i = n
		j = j + 24
		goto h
	}
	goto e
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = 0
	h = z + 8
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if A != 0 {
		k = g
		goto a
	}
	l = g + 1
	if d != l {
		g = l
		h = h + 16
		goto j
	}
	goto e
f:
	if d != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto d
}
func Fn7104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, n, o, p, e, f, q, r, g, s int32
	var t, d int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h != 8 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i != 8 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+96))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if k == n {
		goto d
	}
a:
	o = Fn11582(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	return o
d:
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, _consts[88]))
	if f != q {
		d = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r != f {
		d = e
		goto c
	}
	g = -64
	s = Fn11340(m, b+g, c+g, 5571, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = s
c:
	return d
b:
	return 0
}
func Fn7112(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, c, j, d, k, l, n, o int32
	_ = n
	e = *(*int32)(unsafe.Add(a, _consts[90]))
	if e != 0 {
		goto d
	}
	if l1 == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g != 8 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0-12))))
	if h&2 == 0 {
		goto e
	}
b:
	Fn11562(m, l0, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
d:
	b = 0
	Fn11869(m, b, 8904367, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j)+244))
	if d != 0 {
		goto f
	}
c:
	Fn11871(m, 8874751, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
g:
	n = Fn7065(m, l0+-64, c, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k != 0 {
		goto g
	}
	goto c
	goto c
}
func Fn7287(m *base.Module, l0 int32) {
	a := m.M
	var c, b, n, o, u, v, w, x, d, p, j, y, h, q, e, f int32
	var k, z, A, i, l, r, B, g, s, C, t, D, E, F int32
	_, _ = v, w
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = x + 16
	p = Fn27947(m, d, 61)
	a = m.M
	if d != p {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
b:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn27978(m, B)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s&64 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	t = C - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto c
	}
	if s&128 != 0 {
		goto i
	}
	Fn9438(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
c:
	Fn9438(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	return
f:
	n = Fn27947(m, b, 61)
	a = m.M
	if b != n {
		goto j
	}
k:
	v = Fn27758(m, b)
	a = m.M
l:
	goto b
m:
	w = Fn27754(m, b, o, 0)
	a = m.M
	goto l
j:
	o = n - b
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+o))))
	if u != 0 {
		goto m
	}
	goto k
n:
	Fn27733(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[91]))
	if h == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q == 0 {
		goto a
	}
	e = h
	f = q
	k = h
o:
	z = Fn27958(m, d, f, j)
	a = m.M
	if z != 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+j))))
	if A != 61 {
		goto e
	}
	Fn27756(m, f, 0)
	a = m.M
	i = e
p:
	l = k + 4
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if r != 0 {
		e = i
		f = r
		k = l
		goto o
	}
	if i == l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
a:
	goto b
g:
	j = p - d
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+j))))
	if y == 0 {
		goto n
	}
	goto h
e:
	if e != k {
		goto q
	}
r:
	i = e + 4
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	goto r
i:
	Fn27978(m, g)
	a = m.M
	Fn9438(m, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return
	}
d:
	return
}
func Fn7614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, b, c, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[35]))
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
c:
	return
b:
	b = Fn27955(m, d)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(i)
	return
d:
	base.MemoryCopy(m, e, d, b)
	goto e
}
func Fn7616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, b, c, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[92]))
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
c:
	return
b:
	b = Fn27955(m, d)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(i)
	return
d:
	base.MemoryCopy(m, e, d, b)
	goto e
}
func Fn7617(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, b, c, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[93]))
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
c:
	return
b:
	b = Fn27955(m, d)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(i)
	return
d:
	base.MemoryCopy(m, e, d, b)
	goto e
}
func Fn7642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, d, j, e, f, k, b, l, n, g, c, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	d = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if e == 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	b = k
a:
	l = *(*int32)(unsafe.Add(a, _consts[94]))
	if uint32(b) <= 4 {
		goto c
	}
	g = 8631767
d:
	c = Fn9970(m, l, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return
b:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
e:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[95])))
	g = n
	goto d
}
func Fn7681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, s, k, t, l, g, u, n, v, o, p, q, r, w, x, d int32
	var h, y int32
	var z, i, b, A, e, f, B, C, D, E, c float64
	j = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != j {
		goto d
	}
	g = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 5 {
		goto e
	}
	n = 1
	i = Fn9551(m, g, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if base.F64_eq(i, i) != 0 {
		b = i
		goto c
	}
	o = n
	p = g
	q = 9
	r = 20
f:
	Fn9525(m, q, o, 0, r, p)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	x = m.G0
	d = x - 16
	m.G0 = d
	h = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(h) <= 1072243195 {
		goto g
	}
	if 2146435072 <= uint32(h) {
		goto h
	}
	y = Fn27828(m, b, d)
	a = m.M
	e = *(*float64)(unsafe.Add(a, uint32(d)+8))
	f = *(*float64)(unsafe.Add(a, uint32(d)))
	switch y&3 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	B = Fn27829(m, f, e, 1)
	a = m.M
	c = B
a:
	m.G0 = d + 16
	*(*float64)(unsafe.Add(a, uint32(l1))) = c
	return
d:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		l = 0
		o = l
		p = 0
		q = j
		r = l
		goto f
	}
b:
	return
e:
	z = *(*float64)(unsafe.Add(a, uint32(g)))
	b = z
	goto c
g:
	if uint32(h) < 1045430272 {
		c = b
		goto a
	}
	A = Fn27829(m, b, float64(0), 0)
	a = m.M
	c = A
	goto a
h:
	c = base.F64_sub(b, b)
	goto a
k:
	E = Fn27827(m, f, e)
	a = m.M
	c = base.F64_neg(E)
	goto a
j:
	D = Fn27829(m, f, e, 1)
	a = m.M
	c = base.F64_neg(D)
	goto a
i:
	C = Fn27827(m, f, e)
	a = m.M
	c = C
	goto a
}
func Fn7682(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, s, k, t, l, g, u, n, v, o, p, q, r, w, x, d int32
	var h, y int32
	var z, i, c, A, e, f, B, C, D, E, b float64
	j = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != j {
		goto d
	}
	g = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 5 {
		goto e
	}
	n = 1
	i = Fn9551(m, g, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if base.F64_eq(i, i) != 0 {
		c = i
		goto c
	}
	o = n
	p = g
	q = 9
	r = 20
f:
	Fn9525(m, q, o, 0, r, p)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	x = m.G0
	d = x - 16
	m.G0 = d
	h = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(h) <= 1072243195 {
		goto g
	}
	if 2146435072 <= uint32(h) {
		b = base.F64_sub(c, c)
		goto a
	}
	y = Fn27828(m, c, d)
	a = m.M
	e = *(*float64)(unsafe.Add(a, uint32(d)+8))
	f = *(*float64)(unsafe.Add(a, uint32(d)))
	switch y&3 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	B = Fn27827(m, f, e)
	a = m.M
	b = B
a:
	m.G0 = d + 16
	*(*float64)(unsafe.Add(a, uint32(l1))) = b
	return
d:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		l = 0
		o = l
		p = 0
		q = j
		r = l
		goto f
	}
b:
	return
e:
	z = *(*float64)(unsafe.Add(a, uint32(g)))
	c = z
	goto c
g:
	if uint32(h) < 1044816030 {
		b = float64(1)
		goto a
	}
	A = Fn27827(m, c, float64(0))
	a = m.M
	b = A
	goto a
j:
	E = Fn27829(m, f, e, 1)
	a = m.M
	b = E
	goto a
i:
	D = Fn27827(m, f, e)
	a = m.M
	b = base.F64_neg(D)
	goto a
h:
	C = Fn27829(m, f, e, 1)
	a = m.M
	b = base.F64_neg(C)
	goto a
}
func Fn7683(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, q, i, r, j, e, s, k, t, l, n, o, p, u, v, c int32
	var f, w int32
	var x, g, b, y, z, A, B, d float64
	h = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != h {
		goto d
	}
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 5 {
		goto e
	}
	k = 1
	g = Fn9551(m, e, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if base.F64_eq(g, g) != 0 {
		b = g
		goto c
	}
	l = k
	n = e
	o = 9
	p = 20
f:
	Fn9525(m, o, l, 0, p, n)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	v = m.G0
	c = v - 16
	m.G0 = c
	f = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(f) <= 1072243195 {
		goto g
	}
	if 2146435072 <= uint32(f) {
		goto h
	}
	w = Fn27828(m, b, c)
	a = m.M
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	B = Fn27854(m, z, A, w&1)
	a = m.M
	d = B
a:
	m.G0 = c + 16
	*(*float64)(unsafe.Add(a, uint32(l1))) = d
	return
d:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = 0
		l = j
		n = 0
		o = h
		p = j
		goto f
	}
b:
	return
e:
	x = *(*float64)(unsafe.Add(a, uint32(e)))
	b = x
	goto c
g:
	if uint32(f) < 1044381696 {
		d = b
		goto a
	}
	y = Fn27854(m, b, float64(0), 0)
	a = m.M
	d = y
	goto a
h:
	d = base.F64_sub(b, b)
	goto a
}
func Fn7684(m *base.Module, l0 int32, l1 int32) {
	d := m.M
	var n, C, o, D, p, i, E, q, F, r, s, t, u, G, f int32
	var H, j, b, c, v, a, w, e, x, y, g, z, k, A, B, h float64
	var l int64
	n = 1
	C = *(*int32)(unsafe.Add(d, uint32(l0)+28))
	if C != n {
		goto d
	}
	i = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+56)))
	if E == 5 {
		goto e
	}
	q = 1
	j = Fn9551(m, i, q)
	d = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if base.F64_eq(j, j) != 0 {
		b = j
		goto c
	}
	r = q
	s = i
	t = 9
	u = 20
f:
	Fn9525(m, t, r, 0, u, s)
	d = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	return
c:
	*(*int32)(unsafe.Add(d, uint32(l1)+8)) = 5
	l = base.I64_reinterpret_f64(b)
	f = base.I32_wrap_i64(int64(uint64(l)>>32)) & 2147483647
	if 1072693248 <= uint32(f) {
		goto g
	}
	if uint32(f) <= 1071644671 {
		goto h
	}
	v = float64(1)
	a = base.F64_mul(base.F64_sub(v, base.F64_abs(b)), float64(0.5))
	w = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), v))
	e = base.F64_sqrt(a)
	if 1072640819 <= uint32(f) {
		goto i
	}
	y = float64(0.7853981633974483)
	g = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & -4294967296)
	z = base.F64_div(base.F64_sub(a, base.F64_mul(g, g)), base.F64_add(e, g))
	k = base.F64_add(base.F64_sub(base.F64_sub(y, base.F64_add(g, g)), base.F64_sub(base.F64_mul(base.F64_add(e, e), w), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(z, z)))), y)
j:
	if l < 0 {
		goto k
	}
	A = k
l:
	B = A
m:
	h = B
a:
	*(*float64)(unsafe.Add(d, uint32(l1))) = h
	return
d:
	o = 1
	Fn9524(m, o, o)
	d = m.M
	D = m.ExcPending
	if D == 0 {
		p = 0
		r = p
		s = 0
		t = n
		u = p
		goto f
	}
b:
	return
e:
	H = *(*float64)(unsafe.Add(d, uint32(i)))
	b = H
	goto c
g:
	if base.I32_wrap_i64(l)|(f-1072693248) != 0 {
		h = base.F64_div(float64(0), base.F64_sub(b, b))
		goto a
	}
	h = base.F64_add(base.F64_mul(b, float64(1.5707963267948966)), float64(7.52316384526264e-37))
	goto a
h:
	if uint32(f+-1048576) < 1044381696 {
		B = b
		goto m
	}
	c = base.F64_mul(b, b)
	h = base.F64_add(base.F64_mul(b, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), b)
	goto a
i:
	x = base.F64_add(base.F64_mul(e, w), e)
	k = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(x, x), float64(-6.123233995736766e-17)))
	goto j
k:
	A = base.F64_neg(k)
	goto l
}
func Fn7685(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var n, C, o, D, p, j, E, q, F, r, s, t, u, G, g int32
	var H, k, c, v, d, w, b, x, y, z, a, l, h, A, B, f float64
	var i int64
	n = 1
	C = *(*int32)(unsafe.Add(e, uint32(l0)+28))
	if C != n {
		goto d
	}
	j = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+56)))
	if E == 5 {
		goto e
	}
	q = 1
	k = Fn9551(m, j, q)
	e = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if base.F64_eq(k, k) != 0 {
		c = k
		goto c
	}
	r = q
	s = j
	t = 9
	u = 20
f:
	Fn9525(m, t, r, 0, u, s)
	e = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	return
c:
	*(*int32)(unsafe.Add(e, uint32(l1)+8)) = 5
	i = base.I64_reinterpret_f64(c)
	g = base.I32_wrap_i64(int64(uint64(i)>>32)) & 2147483647
	if 1072693248 <= uint32(g) {
		goto g
	}
	if uint32(g) <= 1071644671 {
		goto h
	}
	if i < 0 {
		goto i
	}
	z = float64(1)
	a = base.F64_mul(base.F64_sub(z, c), float64(0.5))
	l = base.F64_sqrt(a)
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(l) & -4294967296)
	A = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), z)), l), base.F64_div(base.F64_sub(a, base.F64_mul(h, h)), base.F64_add(l, h))), h)
	B = base.F64_add(A, A)
j:
	f = B
a:
	*(*float64)(unsafe.Add(e, uint32(l1))) = f
	return
d:
	o = 1
	Fn9524(m, o, o)
	e = m.M
	D = m.ExcPending
	if D == 0 {
		p = 0
		r = p
		s = 0
		t = n
		u = p
		goto f
	}
b:
	return
e:
	H = *(*float64)(unsafe.Add(e, uint32(j)))
	c = H
	goto c
g:
	if base.I32_wrap_i64(i)|(g-1072693248) != 0 {
		f = base.F64_div(float64(0), base.F64_sub(c, c))
		goto a
	}
	if 0 <= i {
		goto k
	}
	v = float64(3.141592653589793)
l:
	f = v
	goto a
k:
	v = float64(0)
	goto l
h:
	if uint32(g) < 1012924417 {
		B = float64(1.5707963267948966)
		goto j
	}
	d = base.F64_mul(c, c)
	f = base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(c, base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), c), float64(1.5707963267948966))
	goto a
i:
	w = float64(1)
	b = base.F64_mul(base.F64_add(c, w), float64(0.5))
	x = base.F64_sqrt(b)
	y = base.F64_sub(float64(1.5707963267948966), base.F64_add(x, base.F64_add(base.F64_mul(x, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), w))), float64(-6.123233995736766e-17))))
	f = base.F64_add(y, y)
	goto a
}
func Fn7686(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var n, B, o, C, p, h, D, q, E, r, s, t, u, F, f, g int32
	var v int32
	var G, i, d, e, a, j, b, w, x, H, I, y, z, k, l float64
	var A int64
	n = 1
	B = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if B != n {
		goto f
	}
	h = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if D == 5 {
		goto g
	}
	q = 1
	i = Fn9551(m, h, q)
	c = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if base.F64_eq(i, i) != 0 {
		d = i
		goto c
	}
	r = q
	s = h
	t = 9
	u = 20
h:
	Fn9525(m, t, r, 0, u, s)
	c = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	return
c:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	A = base.I64_reinterpret_f64(d)
	f = base.I32_wrap_i64(int64(uint64(A)>>32)) & 2147483647
	if 1141899264 <= uint32(f) {
		goto i
	}
	if uint32(f) <= 1071382527 {
		goto j
	}
	e = base.F64_abs(d)
	if uint32(f) <= 1072889855 {
		goto k
	}
	if uint32(f) <= 1073971199 {
		goto l
	}
	a = base.F64_div(float64(-1), e)
	g = 3
a:
	j = base.F64_mul(a, a)
	b = base.F64_mul(j, j)
	w = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	x = base.F64_mul(j, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(f) <= 1071382527 {
		goto m
	}
	v = g << 3
	H = *(*float64)(unsafe.Add(c, uint32(v)+uint32(_consts[96])))
	I = *(*float64)(unsafe.Add(c, uint32(v)+uint32(_consts[97])))
	y = base.F64_sub(H, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(w, x)), I), a))
	if A < 0 {
		goto n
	}
	z = y
o:
	k = z
d:
	l = k
e:
	*(*float64)(unsafe.Add(c, uint32(l1))) = l
	return
f:
	o = 1
	Fn9524(m, o, o)
	c = m.M
	C = m.ExcPending
	if C == 0 {
		p = 0
		r = p
		s = 0
		t = n
		u = p
		goto h
	}
b:
	return
g:
	G = *(*float64)(unsafe.Add(c, uint32(h)))
	d = G
	goto c
i:
	if base.F64_ne(d, d) != 0 {
		k = d
		goto d
	}
	l = base.F64_copysign(float64(1.5707963267948966), d)
	goto e
j:
	if 1044381696 <= uint32(f) {
		a = d
		g = -1
		goto a
	}
	k = d
	goto d
k:
	if !(uint32(f) <= 1072037887) {
		a = base.F64_div(base.F64_add(e, float64(-1)), base.F64_add(e, float64(1)))
		g = 1
		goto a
	}
	a = base.F64_div(base.F64_add(base.F64_add(e, e), float64(-1)), base.F64_add(e, float64(2)))
	g = 0
	goto a
l:
	a = base.F64_div(base.F64_add(e, float64(-1.5)), base.F64_add(base.F64_mul(e, float64(1.5)), float64(1)))
	g = 2
	goto a
m:
	l = base.F64_sub(a, base.F64_mul(a, base.F64_add(w, x)))
	goto e
n:
	z = base.F64_neg(y)
	goto o
}
func Fn7688(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, t, k, u, l, e, v, n, w, o, p, q, r, x int32
	var y, f, c, d, g, b, z, s, h float64
	var i int64
	j = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != j {
		goto d
	}
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 5 {
		goto e
	}
	n = 1
	f = Fn9551(m, e, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if base.F64_eq(f, f) != 0 {
		c = f
		goto b
	}
	o = n
	p = e
	q = 9
	r = 20
f:
	Fn9525(m, q, o, 0, r, p)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	d = base.F64_copysign(float64(0.5), c)
	g = base.F64_abs(c)
	i = base.I64_reinterpret_f64(g)
	if uint64(i) <= 4649454526309335039 {
		goto g
	}
	z = Fn27831(m, g)
	a = m.M
	s = base.F64_mul(base.F64_add(d, d), z)
h:
	h = s
c:
	*(*float64)(unsafe.Add(a, uint32(l1))) = h
	return
d:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = 0
		o = l
		p = 0
		q = j
		r = l
		goto f
	}
a:
	return
e:
	y = *(*float64)(unsafe.Add(a, uint32(e)))
	c = y
	goto b
g:
	b = Fn27839(m, g)
	a = m.M
	if !(uint64(i) <= 4607182418800017407) {
		h = base.F64_mul(d, base.F64_add(b, base.F64_div(b, base.F64_add(b, float64(1)))))
		goto c
	}
	if uint64(i) < 4490088828488384512 {
		s = c
		goto h
	}
	h = base.F64_mul(d, base.F64_sub(base.F64_add(b, b), base.F64_div(base.F64_mul(b, b), base.F64_add(b, float64(1)))))
	goto c
}
func Fn7689(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, v, i, w, j, c, x, k, y, l, n, o, p, z int32
	var A, d, q, b, e, r, s, t, B, u, f float64
	var g int64
	h = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != h {
		goto d
	}
	c = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 5 {
		goto e
	}
	k = 1
	d = Fn9551(m, c, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if base.F64_eq(d, d) != 0 {
		q = d
		goto b
	}
	l = k
	n = c
	o = 9
	p = 20
f:
	Fn9525(m, o, l, 0, p, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	b = base.F64_abs(q)
	g = base.I64_reinterpret_f64(b)
	if uint64(g) <= 4604418530035630079 {
		goto g
	}
	if uint64(g) <= 4649454526309335039 {
		goto h
	}
	B = Fn27831(m, b)
	a = m.M
	u = B
i:
	f = u
c:
	*(*float64)(unsafe.Add(a, uint32(l1))) = f
	return
d:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		j = 0
		l = j
		n = 0
		o = h
		p = j
		goto f
	}
a:
	return
e:
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	q = A
	goto b
g:
	if uint64(g) < 4490088828488384512 {
		u = float64(1)
		goto i
	}
	e = Fn27839(m, b)
	a = m.M
	r = float64(1)
	s = base.F64_add(e, r)
	f = base.F64_add(base.F64_div(base.F64_mul(e, e), base.F64_add(s, s)), r)
	goto c
h:
	t = Fn27836(m, b)
	a = m.M
	f = base.F64_mul(base.F64_add(t, base.F64_div(float64(1), t)), float64(0.5))
	goto c
}
func Fn7690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, u, i, v, j, e, w, k, x, l, n, o, p, y int32
	var z, f, g, b, q, A, r, s, c, t float64
	var d int64
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto d
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 5 {
		goto e
	}
	k = 1
	f = Fn9551(m, e, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if base.F64_eq(f, f) != 0 {
		g = f
		goto c
	}
	l = k
	n = e
	o = 9
	p = 20
f:
	Fn9525(m, o, l, 0, p, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	b = base.F64_abs(g)
	d = base.I64_reinterpret_f64(b)
	if 4603122931675955200 <= uint64(d) {
		goto g
	}
	if 4598272728187797504 <= uint64(d) {
		goto h
	}
	if uint64(d) < 4503599627370496 {
		c = b
		goto a
	}
	s = Fn27839(m, base.F64_mul(b, float64(-2)))
	a = m.M
	c = base.F64_div(base.F64_neg(s), base.F64_add(s, float64(2)))
a:
	if base.I64_reinterpret_f64(g) < 0 {
		goto i
	}
	t = c
j:
	*(*float64)(unsafe.Add(a, uint32(l1))) = t
	return
d:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		j = 0
		l = j
		n = 0
		o = h
		p = j
		goto f
	}
b:
	return
e:
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	g = z
	goto c
g:
	if !(4626322721511309312 <= uint64(d)) {
		q = float64(2)
		A = Fn27839(m, base.F64_add(b, b))
		a = m.M
		c = base.F64_sub(float64(1), base.F64_div(q, base.F64_add(A, q)))
		goto a
	}
	c = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), b), float64(1))
	goto a
h:
	r = Fn27839(m, base.F64_add(b, b))
	a = m.M
	c = base.F64_div(r, base.F64_add(r, float64(2)))
	goto a
i:
	t = base.F64_neg(c)
	goto j
}
func Fn7691(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, v, i, w, j, e, x, k, y, l, n, o, p, z, f int32
	var A, g, b, c, B, q, C, r, s, D, d, t float64
	var u int64
	h = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != h {
		goto d
	}
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 5 {
		goto e
	}
	k = 1
	g = Fn9551(m, e, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if base.F64_eq(g, g) != 0 {
		b = g
		goto c
	}
	l = k
	n = e
	o = 9
	p = 20
f:
	Fn9525(m, o, l, 0, p, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	c = base.F64_abs(b)
	u = base.I64_reinterpret_f64(b)
	f = base.I32_wrap_i64(int64(uint64(u)>>52)) & 2047
	if 1049 <= uint32(f) {
		goto g
	}
	if 1024 <= uint32(f) {
		goto h
	}
	if uint32(f) < 997 {
		d = c
		goto a
	}
	r = base.F64_mul(b, b)
	s = float64(1)
	D = Fn27845(m, base.F64_add(c, base.F64_div(r, base.F64_add(base.F64_sqrt(base.F64_add(r, s)), s))))
	a = m.M
	d = D
a:
	if u < 0 {
		goto i
	}
	t = d
j:
	*(*float64)(unsafe.Add(a, uint32(l1))) = t
	return
d:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		j = 0
		l = j
		n = 0
		o = h
		p = j
		goto f
	}
b:
	return
e:
	A = *(*float64)(unsafe.Add(a, uint32(e)))
	b = A
	goto c
g:
	B = Fn27843(m, c)
	a = m.M
	d = base.F64_add(B, float64(0.6931471805599453))
	goto a
h:
	q = float64(1)
	C = Fn27843(m, base.F64_add(base.F64_add(c, c), base.F64_div(q, base.F64_add(c, base.F64_sqrt(base.F64_add(base.F64_mul(b, b), q))))))
	a = m.M
	d = C
	goto a
i:
	t = base.F64_neg(d)
	goto j
}
func Fn7692(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, r, h, s, i, d, t, j, u, k, l, n, o, v, p int32
	var w, e, b, c, x, q, y, z, f float64
	g = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != g {
		goto d
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 5 {
		goto e
	}
	j = 1
	e = Fn9551(m, d, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if base.F64_eq(e, e) != 0 {
		b = e
		goto b
	}
	k = j
	l = d
	n = 9
	o = 20
f:
	Fn9525(m, n, k, 0, o, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	p = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>52)) & 2047
	if uint32(p) <= 1023 {
		goto g
	}
	if uint32(p) <= 1048 {
		goto h
	}
	z = Fn27843(m, b)
	a = m.M
	f = base.F64_add(z, float64(0.6931471805599453))
c:
	*(*float64)(unsafe.Add(a, uint32(l1))) = f
	return
d:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		i = 0
		k = i
		l = 0
		n = g
		o = i
		goto f
	}
a:
	return
e:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	b = w
	goto b
g:
	c = base.F64_add(b, float64(-1))
	x = Fn27845(m, base.F64_add(c, base.F64_sqrt(base.F64_add(base.F64_mul(c, c), base.F64_add(c, c)))))
	a = m.M
	f = x
	goto c
h:
	q = float64(-1)
	y = Fn27843(m, base.F64_add(base.F64_add(b, b), base.F64_div(q, base.F64_add(b, base.F64_sqrt(base.F64_add(base.F64_mul(b, b), q))))))
	a = m.M
	f = y
	goto c
}
func Fn7693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, v, h, w, i, c, x, j, y, k, l, n, o, z, p int32
	var A, d, e, b, q, r, s, B, f, t float64
	var u int64
	g = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != g {
		goto c
	}
	c = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 5 {
		goto d
	}
	j = 1
	d = Fn9551(m, c, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if base.F64_eq(d, d) != 0 {
		e = d
		goto b
	}
	k = j
	l = c
	n = 9
	o = 20
e:
	Fn9525(m, n, k, 0, o, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	b = base.F64_abs(e)
	u = base.I64_reinterpret_f64(e)
	p = base.I32_wrap_i64(int64(uint64(u)>>52)) & 2047
	if uint32(p) <= 1021 {
		goto f
	}
	r = base.F64_div(b, base.F64_sub(float64(1), b))
	s = base.F64_add(r, r)
g:
	B = Fn27845(m, s)
	a = m.M
	f = base.F64_mul(B, float64(0.5))
h:
	if u < 0 {
		goto i
	}
	t = f
j:
	*(*float64)(unsafe.Add(a, uint32(l1))) = t
	return
c:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		i = 0
		k = i
		l = 0
		n = g
		o = i
		goto e
	}
a:
	return
d:
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	e = A
	goto b
f:
	if uint32(p) < 991 {
		f = b
		goto h
	}
	q = base.F64_add(b, b)
	s = base.F64_add(q, base.F64_div(base.F64_mul(b, q), base.F64_sub(float64(1), b)))
	goto g
i:
	t = base.F64_neg(f)
	goto j
}
func Fn7697(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, f, p, g, b, q, h, r, i, j, k, l, s, n int32
	var t, c, d float64
	e = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != e {
		goto c
	}
	b = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 5 {
		goto d
	}
	h = 1
	c = Fn9551(m, b, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if base.F64_eq(c, c) != 0 {
		d = c
		goto b
	}
	i = h
	j = b
	k = 9
	l = 20
e:
	Fn9525(m, k, i, 0, l, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	if base.F64_ne(d, d) != 0 {
		goto f
	}
	n = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	return
c:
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
		goto e
	}
a:
	return
d:
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	d = t
	goto b
f:
	n = 3
	goto g
}
func Fn7699(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, J, q, K, r, g, L, s, N, t, u, v, w, O, c, x int32
	var y int32
	var P, h, d, Q, R, S, z, A, B, T, U, e, i, V, W, X float64
	var Y, Z, j, C, k, D, f, E, F, G, H, I, b float64
	var l, n, aa, o int64
	p = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != p {
		goto e
	}
	g = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 5 {
		goto f
	}
	s = 1
	h = Fn9551(m, g, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if base.F64_eq(h, h) != 0 {
		d = h
		goto c
	}
	t = s
	u = g
	v = 9
	w = 20
g:
	Fn9525(m, v, t, 0, w, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	l = base.I64_reinterpret_f64(d)
	c = base.I32_wrap_i64(int64(uint64(l)>>52)) & 2047
	if uint32(c-969) < 63 {
		goto h
	}
	if uint32(c) < 969 {
		goto i
	}
	if uint32(c) < 1033 {
		x = 0
		goto d
	}
	if l == -4503599627370496 {
		goto j
	}
	if c == 2047 {
		goto k
	}
	if l < 0 {
		goto l
	}
	R = Fn27835(m, 0)
	a = m.M
	b = R
a:
	*(*float64)(unsafe.Add(a, uint32(l1))) = b
	return
e:
	q = 1
	Fn9524(m, q, q)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		r = 0
		t = r
		u = 0
		v = p
		w = r
		goto g
	}
b:
	return
f:
	P = *(*float64)(unsafe.Add(a, uint32(g)))
	d = P
	goto c
d:
	S = *(*float64)(unsafe.Add(a, _consts[98]))
	z = *(*float64)(unsafe.Add(a, _consts[99]))
	A = base.F64_add(base.F64_mul(d, S), z)
	B = base.F64_sub(A, z)
	T = *(*float64)(unsafe.Add(a, _consts[100]))
	U = *(*float64)(unsafe.Add(a, _consts[101]))
	e = base.F64_add(base.F64_mul(B, T), base.F64_add(base.F64_mul(B, U), d))
	i = base.F64_mul(e, e)
	V = *(*float64)(unsafe.Add(a, _consts[102]))
	W = *(*float64)(unsafe.Add(a, _consts[103]))
	X = *(*float64)(unsafe.Add(a, _consts[104]))
	Y = *(*float64)(unsafe.Add(a, _consts[105]))
	n = base.I64_reinterpret_f64(A)
	y = base.I32_wrap_i64(n) << 4 & 2032
	Z = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	j = base.F64_add(base.F64_mul(base.F64_mul(i, i), base.F64_add(base.F64_mul(e, V), W)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(e, X), Y)), base.F64_add(Z, e)))
	aa = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	o = aa + n<<45
	if x == 0 {
		goto m
	}
	I = base.F64_reinterpret_i64(o)
	b = base.F64_add(base.F64_mul(I, j), I)
	goto a
h:
	x = c
	goto d
i:
	b = float64(1)
	goto a
j:
	b = float64(0)
	goto a
k:
	b = base.F64_add(d, float64(1))
	goto a
l:
	Q = Fn27834(m, 0)
	a = m.M
	b = Q
	goto a
m:
	if n&2147483648 == 0 {
		goto n
	}
	k = base.F64_reinterpret_i64(o + 4602678819172646912)
	D = base.F64_mul(k, j)
	f = base.F64_add(D, k)
	if base.F64_lt(f, float64(1)) != 0 {
		goto o
	}
	G = f
p:
	H = base.F64_mul(G, float64(2.2250738585072014e-308))
q:
	b = H
	goto a
n:
	C = base.F64_reinterpret_i64(o - 4544132024016830464)
	H = base.F64_mul(base.F64_add(base.F64_mul(C, j), C), float64(5.486124068793689e+303))
	goto q
o:
	E = float64(1)
	F = base.F64_add(f, E)
	G = base.F64_add(base.F64_add(F, base.F64_add(base.F64_add(D, base.F64_sub(k, f)), base.F64_add(f, base.F64_sub(E, F)))), float64(-1))
	goto p
}
func Fn7700(m *base.Module, l0 int32, l1 int32) {
	f := m.M
	var s, N, t, O, u, k, P, v, Q, w, x, y, z, R, h, A int32
	var l, c int32
	var S, n, a, B, i, j, C, b, o, D, d, E, F, G, g, H float64
	var I, p, J, K, L, q, e float64
	var r int64
	s = 1
	N = *(*int32)(unsafe.Add(f, uint32(l0)+28))
	if N != s {
		goto g
	}
	k = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(f, uint32(l0)+56)))
	if P == 5 {
		goto h
	}
	v = 1
	n = Fn9551(m, k, v)
	f = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if base.F64_eq(n, n) != 0 {
		a = n
		goto c
	}
	w = v
	x = k
	y = 9
	z = 20
i:
	Fn9525(m, y, w, 0, z, x)
	f = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	return
c:
	*(*int32)(unsafe.Add(f, uint32(l1)+8)) = 5
	r = base.I64_reinterpret_f64(a)
	h = base.I32_wrap_i64(int64(uint64(r)>>32)) & 2147483647
	if 1078159482 <= uint32(h) {
		goto j
	}
	if uint32(h) < 1071001155 {
		goto k
	}
	if 1072734897 < uint32(h) {
		goto d
	}
	if 0 <= r {
		goto l
	}
	l = -1
	i = float64(-1.9082149292705877e-10)
	j = base.F64_add(a, float64(0.6931471803691238))
e:
	C = base.F64_sub(j, i)
	b = C
	c = l
	o = base.F64_sub(base.F64_sub(j, C), i)
m:
	D = base.F64_mul(b, float64(0.5))
	d = base.F64_mul(b, D)
	E = base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	F = base.F64_sub(float64(3), base.F64_mul(E, D))
	G = base.F64_mul(d, base.F64_div(base.F64_sub(E, F), base.F64_sub(float64(6), base.F64_mul(b, F))))
	if c == 0 {
		goto n
	}
	g = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(G, o)), o), d)
	switch c + 1 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	I = base.F64_reinterpret_i64(base.I64_extend_i32_u(c+1023) << 52)
	if 57 <= uint32(c) {
		goto q
	}
	K = base.F64_reinterpret_i64(base.I64_extend_i32_u(c^1023) << 52)
	if uint32(c) <= 19 {
		goto r
	}
	L = base.F64_add(base.F64_sub(b, base.F64_add(g, K)), float64(1))
s:
	q = base.F64_mul(L, I)
f:
	e = q
a:
	*(*float64)(unsafe.Add(f, uint32(l1))) = e
	return
g:
	t = 1
	Fn9524(m, t, t)
	f = m.M
	O = m.ExcPending
	if O == 0 {
		u = 0
		w = u
		x = 0
		y = s
		z = u
		goto i
	}
b:
	return
h:
	S = *(*float64)(unsafe.Add(f, uint32(k)))
	a = S
	goto c
k:
	if uint32(h) < 1016070144 {
		q = a
		goto f
	}
	b = a
	c = 0
	o = float64(0)
	goto m
d:
	A = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	B = base.F64_convert_i32_s(A)
	l = A
	i = base.F64_mul(B, float64(1.9082149292705877e-10))
	j = base.F64_add(a, base.F64_mul(B, float64(-0.6931471803691238)))
	goto e
j:
	if base.F64_ne(a, a) != 0 {
		q = a
		goto f
	}
	if r < 0 {
		goto t
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto d
	}
	e = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
t:
	e = float64(-1)
	goto a
l:
	l = 1
	i = float64(1.9082149292705877e-10)
	j = base.F64_add(a, float64(-0.6931471803691238))
	goto e
n:
	e = base.F64_sub(b, base.F64_sub(base.F64_mul(b, G), d))
	goto a
p:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto u
	}
	H = base.F64_sub(b, g)
	e = base.F64_add(base.F64_add(H, H), float64(1))
	goto a
o:
	e = base.F64_add(base.F64_mul(base.F64_sub(b, g), float64(0.5)), float64(-0.5))
	goto a
u:
	e = base.F64_mul(base.F64_sub(g, base.F64_add(b, float64(0.5))), float64(-2))
	goto a
q:
	p = base.F64_add(base.F64_sub(b, g), float64(1))
	if c == 1024 {
		goto v
	}
	J = base.F64_mul(p, I)
w:
	e = base.F64_add(J, float64(-1))
	goto a
v:
	J = base.F64_mul(base.F64_add(p, p), float64(8.98846567431158e+307))
	goto w
r:
	L = base.F64_add(base.F64_sub(float64(1), K), base.F64_sub(b, g))
	goto s
}
func Fn7701(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var o, E, p, F, q, i, G, r, H, s, t, u, v, I, f int32
	var J, j, a, k, g, w, x, y, c, z, A, l, B, n, d, C float64
	var h float64
	var e, D int64
	o = 1
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if E != o {
		goto g
	}
	i = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if G == 5 {
		goto h
	}
	r = 1
	j = Fn9551(m, i, r)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if base.F64_eq(j, j) != 0 {
		a = j
		goto c
	}
	s = r
	t = i
	u = 9
	v = 20
i:
	Fn9525(m, u, s, 0, v, t)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	k = float64(0)
	e = base.I64_reinterpret_f64(a)
	if e <= 4601133429810003967 {
		goto j
	}
	if uint64(e) <= 9218868437227405311 {
		goto d
	}
	h = a
a:
	*(*float64)(unsafe.Add(b, uint32(l1))) = h
	return
g:
	p = 1
	Fn9524(m, p, p)
	b = m.M
	F = m.ExcPending
	if F == 0 {
		q = 0
		s = q
		t = 0
		u = o
		v = q
		goto i
	}
b:
	return
h:
	J = *(*float64)(unsafe.Add(b, uint32(i)))
	a = J
	goto c
e:
	h = C
	goto a
f:
	l = base.F64_div(c, base.F64_add(c, float64(2)))
	B = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	n = base.F64_mul(l, l)
	d = base.F64_mul(n, n)
	C = base.F64_add(base.F64_mul(z, float64(0.6931471803691238)), base.F64_add(c, base.F64_sub(base.F64_add(base.F64_mul(l, base.F64_add(B, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(n, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), A), B)))
	goto e
d:
	g = base.F64_add(a, float64(1))
	D = base.I64_reinterpret_f64(g)
	f = base.I32_wrap_i64(int64(uint64(D)>>32)) + 614242
	if uint32(f) <= 1129316351 {
		goto k
	}
	x = k
l:
	y = base.F64_convert_i32_s(int32(uint32(f)>>20) - 1023)
	c = base.F64_add(base.F64_reinterpret_i64(D&4294967295|base.I64_extend_i32_u(f&1048575+1072079006)<<32), float64(-1))
	z = y
	A = base.F64_add(base.F64_mul(y, float64(1.9082149292705877e-10)), x)
	goto f
j:
	if 13830554455654793216 <= uint64(e) {
		goto m
	}
	if uint32(base.I32_wrap_i64(int64(uint64(e)>>31))) < 2034237440 {
		goto n
	}
	if 13822319959671308288 <= uint64(e) {
		goto d
	}
	c = a
	z = k
	A = k
	goto f
m:
	if base.F64_eq(a, float64(-1)) != 0 {
		C = math.Float64frombits(uint64(0xfff0000000000000))
		goto e
	}
	h = base.F64_div(base.F64_sub(a, a), float64(0))
	goto a
n:
	h = a
	goto a
k:
	if 1074790399 < uint32(f) {
		goto o
	}
	w = base.F64_sub(a, base.F64_add(g, float64(-1)))
p:
	x = base.F64_div(w, g)
	goto l
o:
	w = base.F64_add(base.F64_sub(a, g), float64(1))
	goto p
}
func Fn7703(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, J, r, K, s, g, L, t, N, u, v, w, x, O, y, h int32
	var i, z int32
	var P, j, b, A, B, d, k, l, C, D, E, n, o, e, F, G float64
	var f float64
	var c, H, I, p int64
	q = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != q {
		goto f
	}
	g = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 5 {
		goto g
	}
	t = 1
	j = Fn9551(m, g, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if base.F64_eq(j, j) != 0 {
		b = j
		goto d
	}
	u = t
	v = g
	w = 9
	x = 20
h:
	Fn9525(m, w, u, 0, x, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	c = base.I64_reinterpret_f64(b)
	if c <= 4503599627370495 {
		goto i
	}
	if 9218868437227405311 < uint64(c) {
		G = b
		goto e
	}
	y = -1023
	H = int64(uint64(c) >> 32)
	if H != 1072693248 {
		goto j
	}
	if base.I32_wrap_i64(c) != 0 {
		p = c
		h = y
		i = 1072693248
		goto a
	}
	f = float64(0)
b:
	*(*float64)(unsafe.Add(a, uint32(l1))) = f
	return
f:
	r = 1
	Fn9524(m, r, r)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		s = 0
		u = s
		v = 0
		w = q
		x = s
		goto h
	}
c:
	return
g:
	P = *(*float64)(unsafe.Add(a, uint32(g)))
	b = P
	goto d
e:
	f = G
	goto b
a:
	z = i + 614242
	A = base.F64_convert_i32_s(int32(uint32(z)>>20) + h)
	B = base.F64_mul(A, float64(0.30102999566361177))
	d = base.F64_add(base.F64_reinterpret_i64(p&4294967295|base.I64_extend_i32_u(z&1048575+1072079006)<<32), float64(-1))
	k = base.F64_mul(d, base.F64_mul(d, float64(0.5)))
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(d, k)) & -4294967296)
	C = float64(0.4342944818781689)
	D = base.F64_mul(l, C)
	E = base.F64_add(B, D)
	n = base.F64_div(d, base.F64_add(d, float64(2)))
	o = base.F64_mul(n, n)
	e = base.F64_mul(o, o)
	F = base.F64_add(base.F64_mul(n, base.F64_add(k, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(o, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(d, l), k))
	G = base.F64_add(E, base.F64_add(base.F64_add(D, base.F64_sub(B, E)), base.F64_add(base.F64_mul(F, C), base.F64_add(base.F64_mul(A, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(F, l), float64(2.5082946711645275e-11))))))
	goto e
k:
	I = base.I64_reinterpret_f64(base.F64_mul(b, float64(1.8014398509481984e+16)))
	p = I
	h = -1077
	i = base.I32_wrap_i64(int64(uint64(I) >> 32))
	goto a
i:
	if base.F64_eq(b, float64(0)) != 0 {
		goto l
	}
	if 0 <= c {
		goto k
	}
	f = base.F64_div(base.F64_sub(b, b), float64(0))
	goto b
l:
	f = math.Float64frombits(uint64(0xfff0000000000000))
	goto b
j:
	p = c
	h = y
	i = base.I32_wrap_i64(H)
	goto a
}
func Fn7704(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, e, o, f, b, p, g, q, h, i, j, k, r int32
	var s, c, l float64
	d = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != d {
		goto c
	}
	b = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 5 {
		goto d
	}
	g = 1
	c = Fn9551(m, b, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if base.F64_eq(c, c) != 0 {
		l = c
		goto b
	}
	h = g
	i = b
	j = 9
	k = 20
e:
	Fn9525(m, j, h, 0, k, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_sqrt(l)
	return
c:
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
		goto e
	}
a:
	return
d:
	s = *(*float64)(unsafe.Add(a, uint32(b)))
	l = s
	goto b
}
func Fn7950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, e, i, c, j, f, k, b, l, n, o, p, d, q, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 1 {
		goto c
	}
	f = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == 6 {
		goto d
	}
	o = Fn11646(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&64 != 0 {
		goto e
	}
	g = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	return
c:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if l&64 != 0 {
		d = b
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
	d = b
	goto b
e:
	g = 6
	goto f
}
func Fn7960(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, e, g, c, h, i, d, j, k, b, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 1 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch i - 4 {
	case 0, 1:
		goto d
	case 2:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
c:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < j {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = 0
	l = Fn11629(m, d+16, k, b, b, b, b, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7965(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, e, o, b, p, q, f, r, s, g, h, i, t, c, d, j int32
	var u, k, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 1 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch q - 7 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	b = 0
	Fn9525(m, 1, b, b, b, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
d:
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+76))
	if s != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = *(*int32)(unsafe.Add(a, _consts[108]))
	i = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if i == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+288))
	c = t
	d = i - 1
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	u = base.B2i32(j == h)
	if j == h {
		goto h
	}
	if d != 0 {
		c = c + 4
		d = d - 1
		goto g
	}
h:
	k = u
i:
	if k != 0 {
		goto j
	}
	l = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
f:
	k = 0
	goto i
j:
	l = 3
	goto k
}
func Fn7974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e int32
	var f, g, h, i int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 32 <= uint32(b) {
		goto b
	}
c:
	Fn8924(m, 8659263, 8192, 8910736, 0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
d:
	d = Fn7975(m, l1, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return d
b:
	f = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int64)(unsafe.Add(a, uint32(l1+24)))
	h = *(*int64)(unsafe.Add(a, uint32(l1+32)))
	i = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if f^7002084106551442785|(g^7378429356548384114)|(h^8303904808401790508|(i^4426319831556186994)) == 0 {
		goto d
	}
	goto c
a:
	return 0
}
func Fn8035(m *base.Module) int32 {
	a := m.M
	var h, c, b, i, j, d, k, l, e, f, g int32
	h = *(*int32)(unsafe.Add(a, _consts[109]))
	if h == 0 {
		goto b
	}
c:
	b = Fn9463(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11252(m, b, 16, 1104, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	k = *(*int32)(unsafe.Add(a, _consts[109]))
	if k != 0 {
		g = b
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = b
	e = b
	f = 1
e:
	*(*int32)(unsafe.Add(a, _consts[110])) = f
	g = e
d:
	return g
f:
	l = *(*int32)(unsafe.Add(a, _consts[111]))
	e = l
	f = c + 1
	goto e
b:
	c = *(*int32)(unsafe.Add(a, _consts[110]))
	if c != 0 {
		goto f
	}
	goto c
a:
	return 0
}
func Fn8117(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, o, e, p, b, q, r, f, g, s, h, i, j, k, t int32
	var l, u, n, v int32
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
	h = 9
	i = b
	j = f
	k = 4
e:
	Fn9525(m, h, j, 0, k, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 0
	Fn8077(m, l0, l1, l, u-8, 1, n, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		h = d
		i = c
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
}
func Fn8153(m *base.Module) int32 {
	a := m.M
	var f, g, h, c, i, j, d int32
	var b, e int64
	_, _ = f, i
	f = Fn3539(m, 25632496, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, _consts[112])) = b
	*(*int64)(unsafe.Add(a, _consts[113])) = b
	*(*int64)(unsafe.Add(a, _consts[114])) = b
	*(*int64)(unsafe.Add(a, _consts[115])) = b
	*(*int64)(unsafe.Add(a, _consts[116])) = b
	Fn3555(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, _consts[117])) = e
	*(*int64)(unsafe.Add(a, _consts[118])) = e
	c = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = c
	i = Fn2980(m, 25632200, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int64)(unsafe.Add(a, _consts[120])) = 0
		d = 0
		*(*int32)(unsafe.Add(a, _consts[121])) = d
		return d
	}
a:
	return 0
}
func Fn8169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, h, i, f, j, k, b, l, n, o, p, q, r, s int32
	var t, g int32
	_, _ = n, s
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto c
	}
	f = c + 16
	j = Fn8289(m, l0, f, f+d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
d:
	switch b {
	case 0:
		g = b
		goto e
	case 1:
		goto f
	default:
	}
	p = *(*int32)(unsafe.Add(a, _consts[123]))
	if p != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[124]))
	s = Fn9980(m, r, 8738259, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	g = -1
e:
	return g
f:
	l = *(*int32)(unsafe.Add(a, _consts[122]))
	n = Fn9980(m, l, 8921888, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
c:
	e = 0
	h = Fn8289(m, l0, e, e)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto d
	}
a:
	return 0
g:
	Fn9513(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, h, d, i, j, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[125]))
	e = j
	f = 6
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	return 0
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = Fn9485(m, b&-8+24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if b != 0 {
		goto d
	}
e:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(i)
	e = c
	f = 262
	goto b
c:
	return 0
d:
	base.MemoryCopy(m, d, g, b)
	goto e
}
func Fn8228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, g, h, b, i, c, j, k, e int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == d {
		goto c
	}
	b = g - d
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l2, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if c == 0 {
		goto e
	}
	if b != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	e = c + b
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	return 1
b:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	e = f
	goto a
c:
	h = 9014876
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	e = h
	goto a
d:
	return 0
e:
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, c, k, b)
	goto g
}
func Fn8258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, d, b, i, j, k, l, n, c, g, o, p, q, r, s int32
	var e int32
	f = 0
	h = m.G0
	d = h - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if l1 == f {
		goto e
	}
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		c = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		c = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l == 0 {
		c = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = base.B2i32(n != 0)
a:
	if c == 1 {
		g = l1
		goto c
	}
	e = 10
b:
	m.G0 = d + 16
	return e
c:
	if l0 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if o == 1 {
		e = f
		goto b
	}
	p = Fn8256(m, l0, d+12, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	e = f
	goto b
e:
	g = 25489312
	goto c
f:
	e = 2
	goto b
d:
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8251(m, l0, r, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	e = 3
	goto b
}
func Fn8339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, c, n, o, p int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9560(m, e, 9067766, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	if g != -1 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		k = *(*int32)(unsafe.Add(a, uint32(j-280)))
		l = *(*int32)(unsafe.Add(a, uint32(k)+12))
		c = *(*int32)(unsafe.Add(a, uint32(l)+36))
		n = *(*int32)(unsafe.Add(a, uint32(c)+36))
		o = *(*int32)(unsafe.Add(a, uint32(c)+16))
		p = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = n + o - p
	} else {
	}
	m.G0 = b + 16
	return
}
func Fn8354(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, c, f, g, h, i, d, j, k, l, n, o, p, q int32
	_ = g
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, p, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	g = Fn11843(m, b+12, 0, 9154467, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = Fn27955(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, i, d, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
}
func Fn8362(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, b, c, d, k, e, l, f, g, n, o int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto b
	}
	Fn11595(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = l0 - 16
	c = l0 - 12
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto e
	}
f:
	f = l0 - 8
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto g
	}
h:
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
	Fn12594(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto d
e:
	Fn12751(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto f
g:
	Fn12826(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto h
}
func Fn8382(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, c, e, d, f, n, g, h, i, b int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if c == 0 {
		goto b
	}
	e = -1
	if c == 0 {
		b = e
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d == 0 {
		b = e
		goto a
	}
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n != 1 {
		b = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if g == 0 {
		goto d
	}
	i = g
e:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	b = 1
a:
	if b != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
c:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if h == 0 {
		b = f
		goto a
	}
	i = h
	goto e
}
func Fn8546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, c, j, k, l, n, o int32
	var d, p, q int64
	_ = j
	b = Fn9493(m, 1, 40)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if f&64 == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	h = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	d = 1000000000
	j = Fn27713(m, 0, d, c+8)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = base.I64_div_u_s(p, d)
	m.G0 = c + 16
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	if l1 != 0 {
		goto d
	}
e:
	n = Fn27634(m, 6755, b, l2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	goto c
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if k&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
	goto g
}
func Fn8550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, g, h, d, i, j, e, k, l, n, f, o, p int32
	_, _ = g, i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto b
	}
	i = Fn27526(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != 0 {
		goto e
	}
	Fn9438(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
f:
	return -1
c:
	g = Fn27566(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
		goto d
	}
a:
	return 0
e:
	k = Fn8457(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	Fn9438(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	if k == f {
		goto f
	}
	Fn11853(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, o, d, p, q, r int32
	var s, t int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + 692
	i = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	n = *(*int32)(unsafe.Add(a, uint32(l)+180))
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 3, g, h, 0, c, i, j, k, n, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
b:
	t = m.G0
	m.G0 = t + 32
	return d
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32, int32))(m, c, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8796(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, d, c, j, k, h, l, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto b
	}
c:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
d:
	b = e
	g = f
f:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = d
	*(*int32)(unsafe.Add(a, uint32(b+88))) = d
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == d {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if j&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	h = k - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto g
	}
a:
	i = g - 1
	if i != 0 {
		b = b + 96
		g = i
		goto f
	}
	goto e
g:
	return
}
func Fn8969(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, g, b, e, h, i, o, j, k, f, c, d, p, l, q int32
	n = m.G0
	g = 1024
	b = n - g
	m.G0 = b
	e = Fn27759(m, l0)
	a = m.M
	h = Fn27955(m, e)
	a = m.M
	if uint32(g) <= uint32(h) {
		i = 1023
		base.MemoryCopy(m, b, e, i)
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(b+i))) = uint8(o)
		k = 68
	} else {
		j = h + 1
		if j != 0 {
			base.MemoryCopy(m, b, e, j)
		} else {
		}
		k = 0
	}
	if k != 0 {
		f = 8589576
	} else {
		f = b
	}
	c = Fn27955(m, f)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if c != 0 {
		base.MemoryCopy(m, l, f, c)
	} else {
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(q)
	m.G0 = b + 1024
	return d
}
func Fn9004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, c, h, i, j, k, l, d, n int32
	_ = i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[127]))
	if f != 0 {
		goto c
	}
	Fn11865(m, 1, 9025981, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, _consts[128]))
	c = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	i = Fn11285(m, 25633936, c, b)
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
	d = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto b
	}
	Fn27978(m, c)
	a = m.M
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn9005(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, c, h, i, j, k, l, d, n int32
	_ = i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[127]))
	if f != 0 {
		goto c
	}
	Fn11865(m, 1, 9026041, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, _consts[128]))
	c = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	i = Fn11285(m, 25633892, c, b)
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
	d = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto b
	}
	Fn27978(m, c)
	a = m.M
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn9006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c int32
	d = -1
	b = *(*int32)(unsafe.Add(a, _consts[129]))
	if b == 0 {
		c = d
		goto b
	}
	switch l0 {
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
		c = d
	}
b:
	return c
a:
	c = 0
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h | 8192
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g & -81
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 32
	goto a
}
func Fn9103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, y, d, o, p, q, r, i, b, j, c, k, z, A, l, s int32
	var t, u, g, h, B, C, D, v, w, E, n, F, x, G, H, I int32
	var J, e int32
	_ = H
	f = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, _consts[130]))
	if o == f {
		e = f
		goto a
	}
	p = 9006824
	if l1 == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if q != 0 {
		goto e
	}
	u = p
f:
	g = u
	h = 0
b:
	B = Fn27806(m, h)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	D = Fn27806(m, C)
	a = m.M
	v = B - D
g:
	if v == 0 {
		e = f
		goto a
	}
	w = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if w == 0 {
		e = f
		goto a
	}
	n = Fn9494(m, w)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	x = *(*int32)(unsafe.Add(a, _consts[131]))
	if x == 0 {
		e = n
		goto a
	}
	G = Fn27955(m, n)
	a = m.M
	H = m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 3, l0, d+12, G, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = J
a:
	m.G0 = d + 16
	return e
d:
	v = 0
	goto g
e:
	r = 1
	i = l0 + r
	b = p
	j = l1 - r
	c = q
h:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k == 0 {
		g = b
		h = c
		goto b
	}
	if j == 0 {
		g = b
		h = c
		goto b
	}
	if c != k {
		goto i
	}
j:
	l = 1
	s = b + l
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t != 0 {
		i = i + l
		b = s
		j = j - l
		c = t
		goto h
	}
	u = s
	goto f
i:
	z = Fn27806(m, c)
	a = m.M
	A = Fn27806(m, k)
	a = m.M
	if z != A {
		g = b
		h = c
		goto b
	}
	goto j
c:
	return 0
}
func Fn9201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, A, d, o, p, h, b, i, c, j, B, C, k, q, r, s int32
	var e, f, D, E, F, t, u, G, H, I, l, v, w, J, K, x int32
	var L, N, O, P, y, z, Q, n int32
	g = 0
	A = m.G0
	d = A - 272
	m.G0 = d
	o = 9214072
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p != 0 {
		goto d
	}
	s = o
e:
	e = s
	f = 0
b:
	D = Fn27806(m, f)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	F = Fn27806(m, E)
	a = m.M
	if D-F != 0 {
		goto f
	}
	t = 7
g:
	u = l1 + t
	G = Fn8907(m, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		n = g
		goto c
	}
	I = m.G0
	l = I - 16
	m.G0 = l
	v = Fn27732(m, u, l+12, 25709156, 25709160, 1)
	a = m.M
	w = -1
	if v == w {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[132]))
	K = Fn27729(m, v, J)
	a = m.M
	x = K
i:
	m.G0 = l + 16
	if x < 0 {
		goto j
	}
	y = 1
	z = 0
	Fn7451(m, y, z, z)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = y
c:
	m.G0 = d + 272
	return n
d:
	h = l1 + 1
	b = o
	i = 6
	c = p
k:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j == 0 {
		e = b
		f = c
		goto b
	}
	if i == 0 {
		e = b
		f = c
		goto b
	}
	if c != j {
		goto l
	}
m:
	k = 1
	q = b + k
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		h = h + k
		b = q
		i = i - k
		c = r
		goto k
	}
	s = q
	goto e
l:
	B = Fn27806(m, c)
	a = m.M
	C = Fn27806(m, j)
	a = m.M
	if B != C {
		e = b
		f = c
		goto b
	}
	goto m
f:
	t = g
	goto g
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, _consts[25])) = 44
	x = w
	goto i
j:
	L = *(*int32)(unsafe.Add(a, _consts[25]))
	N = Fn8972(m, L, d+16, 256)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	Fn9215(m, l0, l3, l2, 2, 1, 27, 8580213, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = g
	goto c
}
func Fn9237(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, k, l, n, c, o, e, f, p, q, g, h, b, i, r int32
	d = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < d {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l <= n {
		goto c
	}
	i = d
d:
	r = m.G0
	m.G0 = r + 32
	return i
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if c&8 != 0 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if e == 0 {
		b = c
		goto a
	}
	f = 0
	p = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 12, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if p != -1 {
		b = g
		goto a
	}
	h = g | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(h)
	b = h
a:
	i = int32(uint32(b&8) >> 3)
	goto d
e:
	return 0
}
func Fn9489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, d int32
	var e int64
	f = m.G0
	b = f - 16
	m.G0 = b
	e = base.I64_extend_i32_u(l2) + base.I64_extend_i32_u(l1)*base.I64_extend_i32_u(l0)
	if 4294967296 <= uint64(e) {
		goto b
	}
	c = Fn27977(m, base.I32_wrap_i64(e))
	a = m.M
	if e == 0 {
		d = c
		goto a
	}
	if c != 0 {
		d = c
		goto a
	}
	Fn9445(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return d
b:
	g = *(*int32)(unsafe.Add(a, _consts[133]))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+164)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	Fn9433(m, h, 9228203, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = 0
		goto a
	}
c:
	return 0
}
func Fn9491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, d int32
	var e int64
	f = m.G0
	b = f - 16
	m.G0 = b
	e = base.I64_extend_i32_u(l3) + base.I64_extend_i32_u(l2)*base.I64_extend_i32_u(l1)
	if 4294967296 <= uint64(e) {
		goto b
	}
	c = Fn27980(m, l0, base.I32_wrap_i64(e))
	a = m.M
	if e == 0 {
		d = c
		goto a
	}
	if c != 0 {
		d = c
		goto a
	}
	Fn9445(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return d
b:
	g = *(*int32)(unsafe.Add(a, _consts[133]))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+164)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	Fn9433(m, h, 9228203, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = 0
		goto a
	}
c:
	return 0
}
func Fn9493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, d, k, e int32
	var f int64
	g = m.G0
	b = g - 16
	m.G0 = b
	f = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	if int64(uint64(f)>>32) != 0 {
		goto b
	}
	c = base.I32_wrap_i64(f)
	d = Fn9485(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if c == 0 {
		e = d
		goto a
	}
	base.MemoryFill(m, d, int32(0), c)
	e = d
a:
	m.G0 = b + 16
	return e
b:
	h = *(*int32)(unsafe.Add(a, _consts[133]))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+164)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn9433(m, i, 9228203, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = 0
		goto a
	}
c:
	return 0
}
func Fn9496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, g, h, i, c, j, e, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	d = l1 + 1
	if d == 0 {
		goto b
	}
	c = Fn27977(m, d)
	a = m.M
	if c == 0 {
		goto c
	}
	if l1 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	base.MemoryCopy(m, c, l0, l1)
a:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(j)
	e = c
d:
	m.G0 = b + 16
	return e
c:
	Fn9445(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, _consts[133]))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+164)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9433(m, h, 9248412, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		e = 0
		goto d
	}
e:
	return 0
}
func Fn9518(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, d, o, p, e, q, c, f, g, h, r, i, j, s, t, u int32
	var k, b, v, w, x, l, y int32
	n = m.G0
	d = n - 16
	m.G0 = d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o == 6 {
		goto d
	}
	e = Fn11646(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = e
	f = e
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g == 10 {
		goto f
	}
	i = l0
	j = g
g:
	switch j&255 - 2 {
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
		k = 8710061
	}
w:
	b = k
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	Fn11863(m, 2, 8566393, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	l = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 0
	f = p
	goto e
b:
	return
u:
	k = 8704188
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
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = u + 16
	goto a
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	j = r
	goto g
}
func Fn9523(m *base.Module) {
	a := m.M
	var f, c, g, h, b, i, j, d, k, e, l int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b = Fn10019(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn11872(m, 8677174, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	if d&128 != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
c:
	Fn27978(m, b)
	a = m.M
	goto b
}
func Fn9558(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, d, e, i, c, j, k, f, l int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(e)+4))
		c = i + 16
	} else {
		c = 9355702
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if j != 0 {
		f = 9158084
	} else {
		f = 9355702
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	Fn11865(m, 16, 8577979, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, d, n, f, y, g, c, o, h, p, i, q, j, r, s, t int32
	var k, z, u, l, v, w, e, A, b, B, C, D, E, F int32
	_, _ = C, E
	x = m.G0
	d = x - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < f {
		goto b
	}
	if f <= 47 {
		goto d
	}
e:
	g = d + 12
	c = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = base.B2i32(o == 45)
	p = l1 + h
	i = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(i == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		b = c
		goto a
	}
	q = l2 - h
	if 10 < q {
		b = c
		goto a
	}
	if base.B2i32(q == 10)&base.B2i32(51 <= i) != 0 {
		b = c
		goto a
	}
	j = i - 48
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if o == 45 {
		goto f
	}
	r = 1
g:
	if l2 != r {
		goto h
	}
	e = j
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if A == 45 {
		goto j
	}
	if e < 0 {
		b = c
		goto a
	}
k:
	b = 1
a:
	if b == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = Fn11302(m, n, B, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
l:
	m.G0 = d + 16
	return
b:
	E = Fn11292(m, n, l1, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	goto l
d:
	if f != 45 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((y-58)&255) < 246 {
		goto b
	}
	goto e
f:
	r = 2
	goto g
h:
	s = h ^ -1 + l2
	t = j
	k = p + 1
m:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = (z - 48) & 255
	if 9 < uint32(u) {
		b = c
		goto a
	}
	l = t*10 + u
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	v = 1
	w = s - v
	if w != 0 {
		s = w
		t = l
		k = k + v
		goto m
	}
	e = l
	goto i
j:
	if e-1 < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0 - e
	goto k
c:
	return
}
func Fn9584(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, c, d, g, e, h, i, j, k int32
	_ = j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = Fn27955(m, l2)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if c != 0 {
		goto b
	}
c:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = Fn11302(m, i, l1, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
b:
	base.MemoryCopy(m, e, l2, c)
	goto c
}
func Fn9592(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, d, g, e, h, i, j, k int32
	_ = j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = Fn27955(m, l1)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if c != 0 {
		goto b
	}
c:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = Fn11300(m, i, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
b:
	base.MemoryCopy(m, e, l1, c)
	goto c
}
func Fn9693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, e, f, c, p, d, q, r, g, s, h, i, j, k, l int32
	var n int32
	_ = q
	if 0 < l1 {
		goto a
	}
b:
	return
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = o
	e = l1 + 1
c:
	if b != 0 {
		goto d
	}
	d = 4
e:
	q = Fn11736(m, l0, d, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = g
	i = d
	j = s
g:
	*(*int32)(unsafe.Add(a, uint32(h+j)+16)) = 538976288
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	l = 1
	n = e - l
	if l < n {
		b = k
		e = n
		goto c
	}
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) < uint32(p) {
		h = b
		i = c
		j = f
		goto g
	}
	d = c
	goto e
f:
	return
}
func Fn9727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, c, a, d, g, h, i, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	a = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if a&2 != 0 {
		d = 9032446
		goto a
	}
	if a&1 != 0 {
		d = 9036144
		goto a
	}
	if a&65536 != 0 {
		d = 9032642
		goto a
	}
	if a&268435456 == 0 {
		goto b
	}
	d = 9034266
a:
	g = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	h = Fn11845(m, 0, d, c)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	e = h
d:
	m.G0 = c + 16
	return e
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+16)) = a | 32768
	e = 0
	goto d
c:
	return 0
}
func Fn9739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k int32
	var l, n int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto c
	}
	b = Fn9460(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(g)
	l = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = n
	Fn11409(m, b, 9206203, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i&64 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	c = j - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return
c:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn9740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k int32
	var l, n int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto c
	}
	b = Fn9460(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(g)
	l = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = n
	Fn11409(m, b, 9212211, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i&64 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	c = j - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return
c:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn9745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, n, e, o, b, p, q, f, g, r, h, i, j, k, s int32
	var l, t int32
	c = 0
	d = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != d {
		goto c
	}
	b = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 6 {
		goto d
	}
	f = 1
	g = Fn9542(m, b, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	return
c:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		h = c
		i = d
		j = c
		k = 0
		goto e
	}
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	l = q
	goto b
}
func Fn9754(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, u, i, v, b, w, x, j, k, y, l, n, o, p, z int32
	var q, r, c, d, e, A, s, f, B, C, t int32
	g = 0
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto d
	}
	b = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	j = 1
	k = Fn9542(m, b, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k != 0 {
		q = k
		goto b
	}
	l = b
	n = 9
	o = j
	p = 4
f:
	Fn9525(m, n, o, 0, p, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	if r != 0 {
		goto g
	}
h:
	f = 0
c:
	B = Fn9958(m, q, f, 256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto i
	}
	t = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	return
d:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = g
		n = h
		o = g
		p = 0
		goto f
	}
a:
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	q = x
	goto b
g:
	c = r
k:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto l
	}
m:
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if s != 0 {
		c = s
		goto k
	}
	goto h
l:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if A != 1 {
		f = e
		goto c
	}
	if e != 0 {
		f = e
		goto c
	}
	goto m
i:
	t = 3
	goto j
}
func Fn9834(m *base.Module) {
	a := m.M
	var b, e, f, g, c, h, i, j, d, k, l, n, o int32
	b = *(*int32)(unsafe.Add(a, _consts[136]))
	if b != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, _consts[137]))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, _consts[138]))
	if d != 0 {
		goto f
	}
g:
	Fn11315(m, 25635764)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
b:
	Fn11312(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[136]))
	Fn9438(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(a, _consts[136])) = 0
		goto c
	}
a:
	return
d:
	Fn11312(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[137]))
	Fn9438(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 0
	goto e
f:
	Fn11312(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[138]))
	Fn9438(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = 0
	goto g
}
func Fn9952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, g, c, h, d, i, j, e, k, l, n, o, p int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = Fn27955(m, l2)
	a = m.M
	c = l3 & 1
	h = *(*int32)(unsafe.Add(a, _consts[128]))
	d = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l2, g, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3&255 | l4<<8
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto b
	}
	e = 262
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = *(*int32)(unsafe.Add(a, _consts[128]))
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	o = Fn9946(m, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 32
		return o
	}
a:
	return 0
b:
	e = 6
	goto c
}
func Fn9960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k int32
	c = m.G0
	b = c - 32
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if d&16 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn11865(m, 1, 9035964, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	Fn11865(m, 1, 9036052, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	if e == 0 {
		goto c
	}
	m.G0 = b + 32
	return 0
a:
	return 0
}
func Fn9984(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, d, a, e, f, g, h, i, j, k, l, n int32
	_ = l
	c = 0
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(b, _consts[139]))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	g = Fn9560(m, e, 9289613, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != -1 {
		goto c
	}
b:
	m.G0 = a + 32
	return
a:
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(a)+28))
	j = *(*int32)(unsafe.Add(b, uint32(a)+24))
	k = *(*int32)(unsafe.Add(b, uint32(a)+20))
	l = Fn9982(m, l0, i, j, k)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10020(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, f, g, h, i, j, c, k, l, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto c
	}
	if b == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i&64 != 0 {
		e = b
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
b:
	return e
a:
	c = Fn9459(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1852399981
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c
	goto b
c:
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = Fn9843(m, f, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
d:
	return 0
}
func Fn10021(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, i, g, j, k, l, n, c, o, p, h, q, d int32
	b = 0
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	if e == b {
		d = b
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(e)+12))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		if i == 1 {
			c = f
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(e)))
			j = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
			if j&252 != 204 {
				c = f
			} else {
				k = *(*int32)(unsafe.Add(a, _consts[15]))
				l = *(*int32)(unsafe.Add(a, uint32(g)+16))
				n = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
				c = n
			}
		}
		if l0 == 0 {
			d = b
		} else {
			if c == 0 {
				d = b
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+20))
				if uint32(o) < uint32(l0) {
					d = b
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(c)+28))
					h = 20
					q = *(*int32)(unsafe.Add(a, uint32(p+l0*h-h)))
					d = q + 16
				}
			}
		}
	}
	return d
}
func Fn10047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, g, h, d, i, j, b int32
	switch l1&15 - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	d = Fn10036(m, l0, 0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto b
	}
	Fn10046(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
b:
	return b
d:
	if l2 == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c != 0 {
		b = c
		goto b
	}
	Fn10045(m, l1, 8462735, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	return h
c:
	if l2 != 0 {
		b = l2
		goto b
	}
	Fn10045(m, l1, 8776600, 0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
e:
	Fn10045(m, l1, 8776400, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
}
func Fn10052(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, k, b, c, g, h, l, n, o, p, q, i, j int32
	_, _ = n, p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if e != 0 {
		goto a
	}
b:
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(d)+80))
	b = l0 + 56
	c = k
	g = e << 2
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l == 0 {
		goto d
	}
	p = Fn11285(m, f, h, b-8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
f:
	i = 4
	j = g - i
	if j != 0 {
		b = b + 16
		c = c + i
		g = j
		goto c
	}
	goto b
d:
	n = Fn11308(m, f, h)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto f
	}
e:
	return
}
func Fn10097(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[61]))
	if e == 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(f)+80))
	c = 2
	h = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(l0)>>(uint(c)%32))&1073741820-12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn11863(m, c, 9032346, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
	return
}
func Fn10144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, i, e, j, k, l, n, o, b, p, f, q, g, r int32
	var s, t int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 0 {
		goto c
	}
	e = d
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = Fn11655(m, l0+j, e, l0+k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t + 28
c:
	Fn10097(m, c, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		e = 25636024
		goto d
	}
a:
	return 0
}
func Fn10189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, i, e, j, k, l, n, o, b, p, f, q, g, r int32
	var s, t int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 0 {
		goto c
	}
	e = d
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = Fn11653(m, l0+j, e, l0+k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t + 28
c:
	Fn10097(m, c, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		e = 25636024
		goto d
	}
a:
	return 0
}
func Fn10201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, i, e, j, k, l, n, o, b, p, f, q, g, r int32
	var s, t int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 0 {
		goto c
	}
	e = d
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = Fn11658(m, l0+j, e, l0+k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t + 28
c:
	Fn10097(m, c, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		e = 25636024
		goto d
	}
a:
	return 0
}
func Fn10285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, g, h, i, j, b, k, l, c, d, n, o int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		h = *(*int32)(unsafe.Add(a, uint32(g)+32))
		m.T0[h].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
		a = m.M
		i = m.ExcPending
		if i != 0 {
			return
		}
		j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
		if j == 0 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l2)))
			k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			l = *(*int32)(unsafe.Add(a, uint32(l3)+12))
			c = l4 + l
			d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
			*(*int32)(unsafe.Add(a, uint32(c))) = b
			if d&65280 == 0 {
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
			}
		}
		o = m.G0
		m.G0 = o + 32
		return
	}
}
func Fn10398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, d, l, e, n, o, p int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h == 0 {
		goto c
	}
d:
	Fn10397(m, l0+16, l0+f, b, l1, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if k == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = l - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	return p + 56
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto d
a:
	return 0
}
func Fn10404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, i, j, k, c, l, d, n, e, o, p, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i == 0 {
		goto c
	}
d:
	Fn10389(m, l0+g, l0+f, b, l1, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	return q + 56
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto d
a:
	return 0
}
func Fn10466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, i, b, j, k, l, n, o, c, p, e, q, f, r, s int32
	var t, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j == 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = Fn11646(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if p == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = t
d:
	return g + 28
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	g = l1
	goto d
a:
	return 0
}
func Fn10731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, b, c, e, h, f, i, j, k, l int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = g - 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(e) <= uint32(d) {
		goto b
	}
	f = d
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+f*20)+11)))
	if j&6 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k | -2147483648
d:
	return l1 + 28
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l & 2147483647
	goto d
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if h&64 == 0 {
		goto a
	}
	f = e
	goto c
}
func Fn10739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, c, i, d, j, k, l, n, o, p, q, r, s int32
	var b, t int32
	_, _, _ = g, k, q
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	g = 25636360
	h = *(*int32)(unsafe.Add(a, _consts[140]))
	c = h + 1
	*(*int32)(unsafe.Add(a, _consts[140])) = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(c) < uint32(i) {
		b = l1
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[140])) = d
	j = *(*int32)(unsafe.Add(a, _consts[141]))
	if j == d {
		b = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = 25639804
	l = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = l + 1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[o].(func(*base.Module, int32))(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	q = 25639804
	r = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = r - 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = s
a:
	t = m.G0
	m.G0 = t + 32
	return b + 28
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn10836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, c, n, g, h, o, i, j, p, q, r, k, b, s, t int32
	var u, v, e, w, x, y, z, f int32
	l = m.G0
	d = l - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n != 7 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = Fn10837(m, u, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if e == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = z + 28
c:
	m.G0 = d + 16
	return f
d:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if g == 10 {
		goto f
	}
	i = c
	j = g
g:
	switch j&255 - 2 {
	case 0, 1, 16:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8, 9, 13, 15:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 14:
		goto s
	case 17:
		goto t
	default:
		k = 8710061
	}
u:
	b = k
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11869(m, 0, 8838090, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = t
	goto c
h:
	k = 8704188
	goto u
o:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b = 8493834
	goto a
s:
	b = 8894789
	goto a
r:
	b = 8890053
	goto a
l:
	b = 8414624
	goto a
q:
	b = 8837936
	goto a
p:
	b = 8838188
	goto a
n:
	b = 8868385
	goto a
k:
	b = 8757634
	goto a
j:
	b = 8493975
	goto a
i:
	b = 8459706
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b = r + 16
	goto a
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	j = o
	goto g
b:
	return 0
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = x
	goto c
}
func Fn10887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, j, k, b, f, l, w, n, g, o, c, d, x, p int32
	var y, z, q, h, r, i, e, A, B, C, D, E, s, F, G, H int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(t+u)))
	if v == 0 {
		goto d
	}
e:
	return l1 + 28
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H
d:
	j = *(*int32)(unsafe.Add(a, _consts[143]))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f = *(*int32)(unsafe.Add(a, uint32(j)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = *(*int32)(unsafe.Add(a, uint32(f+(l|w)<<2)))
	if n == -1 {
		goto g
	}
	g = n + f
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if o == b {
		i = g
		goto b
	}
	c = g
	d = o
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x != l {
		goto a
	}
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != y {
		goto a
	}
	z = Fn27942(m, d+16, b+16, p)
	a = m.M
	if z == 0 {
		i = c
		goto b
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == -1 {
		goto i
	}
	h = q + f
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if r != b {
		c = h
		d = r
		goto h
	}
	i = h
b:
	e = i
c:
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = Fn9846(m, e, k, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, _consts[61]))
	if E != 0 {
		goto f
	}
	s = C
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(F+G))) = s
	goto e
g:
	e = 0
	goto c
i:
	e = 0
	goto c
j:
	s = 0
	goto l
k:
	return 0
}
func Fn10915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, i, j, d, k, l, e, f, n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + g
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if c == 12 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + j
	if c == 10 {
		e = b
		f = d
		goto b
	}
	Fn11863(m, 8, 8783037, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn10723(m, b, d, 8, l1, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	return o + 28
b:
	Fn10605(m, e, f, 8, l1, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	e = i
	f = l0 + h
	goto b
a:
	return 0
}
func Fn10968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, i, e, j, k, l, n, o, b, p, f, q, g, r int32
	var s, t int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 0 {
		goto c
	}
	e = d
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = Fn11675(m, l0+j, e, l0+k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t + 28
c:
	Fn10097(m, c, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		e = 25636024
		goto d
	}
a:
	return 0
}
func Fn11008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, e, B, C, f, b, D, c, E, F, G, g, h, i, H int32
	var I int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch j - 1 {
	case 0:
		goto b
	case 1, 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	default:
		f = 0
	}
j:
	b = f
a:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 0 {
		goto k
	}
	g = 6
	h = b
l:
	i = l0 + D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H + 28
i:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = Fn11511(m, z)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[82]))
	if A != 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+192))
	f = C
	goto j
h:
	x = *(*int32)(unsafe.Add(a, _consts[82]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	b = y
	goto a
g:
	v = *(*int32)(unsafe.Add(a, _consts[82]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+184))
	b = w
	goto a
f:
	t = *(*int32)(unsafe.Add(a, _consts[82]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+120))
	b = u
	goto a
e:
	r = *(*int32)(unsafe.Add(a, _consts[82]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+180))
	b = s
	goto a
d:
	p = *(*int32)(unsafe.Add(a, _consts[82]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+176))
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, _consts[82]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+172))
	b = o
	goto a
b:
	k = *(*int32)(unsafe.Add(a, _consts[82]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+168))
	b = l
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(e)+188))
	b = B
	goto a
k:
	c = Fn9460(m)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
		*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
		F = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(F)
		I = *(*int64)(unsafe.Add(a, _consts[144]))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
		G = *(*int32)(unsafe.Add(a, _consts[145]))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
		g = 262
		h = c
		goto l
	}
	return 0
}
func Fn11203(m *base.Module, l0 int32) {
	a := m.M
	var g, c, b, d, h, e, i, j, k, l, n int32
	var f int64
	Fn11796(m, l0+120)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = f
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if b == c {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = h - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e == d {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&-1008 != 0 {
		goto b
	}
	Fn11207(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	Fn11796(m, l0+192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn11595(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
c:
	Fn11591(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11223(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, b, w, x, k, l, n, d, e, o, f, g, h, i, j int32
	var y, p, q, r, s, t, c int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u != 0 {
		c = l0
	} else {
		v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		if v != 8 {
			c = l0
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			w = *(*int32)(unsafe.Add(a, uint32(b)+16))
			x = *(*int32)(unsafe.Add(a, _consts[146]))
			if w != x {
				c = l0
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
				l = *(*int32)(unsafe.Add(a, uint32(b)+128))
				n = *(*int32)(unsafe.Add(a, uint32(l)+128))
				if n != 0 {
					e = b
					f = k
					h = l
					j = n
					d = e
					o = f
					g = h
					i = j
					for {
						y = *(*int32)(unsafe.Add(a, uint32(d)+48))
						*(*int32)(unsafe.Add(a, uint32(y)+32)) = o
						p = *(*int32)(unsafe.Add(a, uint32(d)+48))
						q = *(*int32)(unsafe.Add(a, uint32(i)+128))
						if q != 0 {
							e = g
							f = p
							h = i
							j = q
							d = e
							o = f
							g = h
							i = j
							continue
						}
						break
						break
					}
					r = g
					s = p
				} else {
					r = b
					s = k
				}
				t = *(*int32)(unsafe.Add(a, uint32(r)+48))
				*(*int32)(unsafe.Add(a, uint32(t)+32)) = s
				c = t
			}
		}
	}
	return c
}
func Fn11237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, e, h, i, j, k, f, l, n, b, o, p, c, q int32
	_, _ = h, l
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if d == 0 {
		goto c
	}
	if l2 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if k&16 != 0 {
		goto b
	}
	f = 0
	l = Fn9980(m, f, 8869835, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	e = 0
	h = Fn9980(m, e, 8586961, e)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
a:
	return 0
b:
	b = Fn9465(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn11458(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23159920
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	return b
}
func Fn11258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g int32
	var h, i int64
	b = Fn9462(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1104
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -8589934572
	*(*int64)(unsafe.Add(a, uint32(b))) = 30064771073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 8
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 8589934594
	c = Fn9469(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int64)(unsafe.Add(a, uint32(c))) = -1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 8
		f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
		h = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
		g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
		i = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
		return b
	}
a:
	return 0
}
func Fn11270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, b, g, j, k, l, n, o, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	if l1 != c {
		d = 24
		e = c * d
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		b = e + f - 16
		g = l1*d - e
		for {
			j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			if j != 0 {
				k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k - 1
				l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				n = *(*int32)(unsafe.Add(a, uint32(b+8)))
				o = *(*int32)(unsafe.Add(a, uint32(b+4)))
				*(*int32)(unsafe.Add(a, uint32(f+(l|n)<<2))) = o
			} else {
			}
			h = 24
			i = g + h
			if i != 0 {
				b = b - h
				g = i
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn11279(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, l, b, c, f, g, n, o, h, p, d, i, q, j, k int32
	e = *(*int32)(unsafe.Add(a, _consts[147]))
	if e != 0 {
		goto a
	}
b:
	return
a:
	l = *(*int32)(unsafe.Add(a, _consts[87]))
	b = 8
	c = l
	f = e
c:
	g = b + c
	n = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if l0 == n {
		goto d
	}
	j = c
e:
	k = f - 1
	if k != 0 {
		b = b + 12
		c = j
		f = k
		goto c
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(g-4)))
	h = Fn11274(m, l1, o)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		d = *(*int32)(unsafe.Add(a, _consts[87]))
		i = b + d
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(d+h*12)+8)) = q
		*(*int32)(unsafe.Add(a, uint32(i))) = h
		j = d
		goto e
	}
	return
}
func Fn11325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, l, e, n, f, o, g, h, b, p, q, i, c int32
	d = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j&4 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(f+(o|l1)<<2)))
	if g == -1 {
		c = d
		goto a
	}
	h = g
e:
	b = h + f
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p != l1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q != 0 {
		goto b
	}
	return b
a:
	return c
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(k) {
		goto f
	}
g:
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = l + l1<<4
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n != 0 {
		c = e
		goto a
	}
	goto g
c:
	c = d
	goto a
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != -1 {
		h = i
		goto e
	}
	goto c
	goto c
}
func Fn11339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, i, j, k, l, b, n, c, o, d, p, e, f, q int32
	_ = h
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g&4 != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	Fn11338(m, l0, 309, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = l - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 26 {
		goto f
	}
	e = l0
	f = c
g:
	if f&-1008 != 0 {
		goto b
	}
	Fn11207(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	return
c:
	h = Fn11266(m, l0, 0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto d
	}
a:
	return
e:
	Fn11314(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if o&2 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = d
	f = p
	goto g
}
func Fn11421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, u, c, h, i, v, w, f, j, x, y, k, l, z, A int32
	var d, b, n, o, B, C, g, p, D, E, q, r, F, G, e, H int32
	var I, J, K, L, N, O int32
	_, _ = I, L
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto i
	}
	if l1 != 1 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if u != 1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 4 {
		goto k
	}
	f = h
l:
	if f == 3 {
		goto m
	}
	k = f
n:
	if k != 2 {
		goto d
	}
	l = 2
	z = Fn11669(m, c+16, l, 8673057, l)
	a = m.M
	if z != 0 {
		goto d
	}
	d = 1
a:
	if d != 0 {
		goto e
	}
f:
	K = *(*int32)(unsafe.Add(a, _consts[148]))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, 8770718, 3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
o:
	O = m.G0
	m.G0 = O + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = *(*int32)(unsafe.Add(a, _consts[148]))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, 8689213, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	goto o
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto f
	}
	if b == 0 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 4 {
		goto q
	}
	g = n
r:
	if g == 3 {
		goto s
	}
	q = g
t:
	if q != 2 {
		goto h
	}
	r = 2
	F = Fn11669(m, b+16, r, 8673057, r)
	a = m.M
	if F != 0 {
		goto h
	}
	e = 1
b:
	if e == 0 {
		goto f
	}
	goto e
j:
	d = 0
	goto a
k:
	i = 4
	v = Fn11669(m, c+16, i, 8779819, i)
	a = m.M
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(c)+12))
		f = w
		goto l
	}
	d = 1
	goto a
d:
	A = Fn27927(m, c+16)
	a = m.M
	d = base.B2i32(A != 0)
	goto a
m:
	j = 3
	x = Fn11669(m, c+16, j, 8537793, j)
	a = m.M
	if x != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(c)+12))
		k = y
		goto n
	}
	d = 1
	goto a
p:
	e = 0
	goto b
q:
	o = 4
	B = Fn11669(m, b+16, o, 8779819, o)
	a = m.M
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)+12))
		g = C
		goto r
	}
	e = 1
	goto b
h:
	G = Fn27927(m, b+16)
	a = m.M
	e = base.B2i32(G != 0)
	goto b
s:
	p = 3
	D = Fn11669(m, b+16, p, 8537793, p)
	a = m.M
	if D != 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		q = E
		goto t
	}
	e = 1
	goto b
g:
	return
}
func Fn11423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, c, A, B, h, i, j, d, b, e, k, l, n, C, o, p int32
	var q, r, s, f, t, u, v, w, D, x, g, y, E, F, G, H int32
	var I, J int32
	_, _ = F, I
	z = m.G0
	c = z - 16
	m.G0 = c
	if l1 != 1 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if A != 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = B
e:
	j = i + 16
	d = j
b:
	b = d + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	k = e & 255
	if k == 32 {
		d = b
		goto b
	}
	if 4294967290 < uint32(e-14) {
		d = b
		goto b
	}
	l = 1
	switch k - 43 {
	case 0:
		n = l
		goto c
	default:
	case 2:
		goto f
	}
	o = b - 1
	p = e
	q = l
g:
	r = 0
	s = p - 48
	if uint32(s) <= 9 {
		goto h
	}
	g = r
i:
	if q != 0 {
		goto j
	}
	y = g
k:
	if y == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	H = *(*int32)(unsafe.Add(a, _consts[149]))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, 8580213, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto m
	}
d:
	m.G0 = c + 16
	return
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto d
	}
	i = h
	goto e
c:
	C = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	o = b
	p = C
	q = n
	goto g
f:
	n = 0
	goto c
h:
	f = o + 1
	t = s
	u = r
n:
	v = 10
	w = u*v - t
	D = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	x = D - 48
	if uint32(x) < uint32(v) {
		f = f + 1
		t = x
		u = w
		goto n
	}
	g = w
	goto i
j:
	y = 0 - g
	goto k
l:
	E = *(*int32)(unsafe.Add(a, _consts[148]))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, 8904252, 9)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto d
	}
m:
	return
}
func Fn11510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, b, f, g, h, i, d int32
	e = m.G0
	c = e - 16
	m.G0 = c
	b = Fn27977(m, 20)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	f = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	g = Fn11300(m, 25640828, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if g == 0 {
		Fn27978(m, b)
		a = m.M
		d = -1
	} else {
		i = *(*int32)(unsafe.Add(a, _consts[150]))
		d = i - 1
	}
	m.G0 = c + 16
	return d
}
func Fn11603(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, i, j, f, k, l, g, h, n, o int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d&16777216 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[151]))
	if e == -1 {
		goto a
	}
	if d&262144 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if b == 0 {
		goto a
	}
	if b&1 != 0 {
		goto b
	}
	f = b
c:
	k = *(*int32)(unsafe.Add(a, _consts[152]))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 1 {
		goto d
	}
	g = e
e:
	h = f + g<<2
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 3 {
		goto a
	}
	Fn11602(m, l0, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, _consts[40]))
	j = *(*int32)(unsafe.Add(a, uint32(i+b)))
	f = j
	goto c
d:
	g = k
	goto e
f:
	return
}
func Fn11731(m *base.Module, l0 int32) {
	a := m.M
	var q, j, r, k, s, l, t, u, b, d, c, v, w, e, f, x int32
	var n, y, g, h, z, o, i, p, A, B, C, D int32
	Fn11796(m, l0+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = j
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if r == j {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	l = s - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn11795(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d = b + 32
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if v&4 != 0 {
		goto f
	}
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
d:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+96)) = uint8(p)
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+73)) = uint8(base.B2i32(A == p))
	B = *(*int32)(unsafe.Add(a, _consts[87]))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(B+C*12)+4)) = D
	return
b:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	goto d
e:
	i = c
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = 0
	h = y + 8
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if z != 0 {
		i = g
		goto a
	}
	o = g + 1
	if c != o {
		g = o
		h = h + 24
		goto h
	}
	goto e
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = 0
	f = w + 8
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if x != 0 {
		i = e
		goto a
	}
	n = e + 1
	if c != n {
		e = n
		f = f + 16
		goto j
	}
	goto e
f:
	if c != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto d
}
func Fn11746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, j, e, k, l, f, n, o, g, h, b, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < d {
		goto a
	}
	e = d + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn9490(m, k, l, e, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = o
	h = f
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + 1
	return i
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = c
	h = j
	goto c
b:
	return 0
d:
	base.MemoryCopy(m, h+g*b, l1, b)
	goto e
}
func Fn11762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, s, d, e, f, t, n, g, h, i, o, p, q, j, r int32
	var k, u, v, w, x, b int32
	c = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if l != s {
		b = c
		goto a
	}
	switch l {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		b = c
	}
a:
	return b
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = base.B2i32(w == x)
	goto a
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(u == v)
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d == e {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != t {
		b = c
		goto a
	}
	n = 16
	g = 0
	if f == g {
		k = g
		goto b
	}
	h = d + n
	i = e + n
	o = f
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if p == q {
		goto h
	}
	k = p - q
b:
	return base.B2i32(k == 0)
f:
	return 1
h:
	j = 1
	r = o - j
	if r != 0 {
		h = h + j
		i = i + j
		o = r
		goto g
	}
	k = g
	goto b
}
func Fn11849(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, d, h, i, c, j, k, l, n, o, p, e, q int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn11847(m, b+8, l0, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h)+16)) = uint8(i)
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, _consts[148]))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, c+16, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	e = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto b
	}
	Fn9438(m, c)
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
}
func Fn11871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, b, g, h, i, j, d, k, e, l int32
	_ = i
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	b = Fn11844(m, 0, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	h = *(*int32)(unsafe.Add(a, _consts[153]))
	i = Fn10001(m, h, 0, 9036597, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	if d&128 != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
c:
	Fn27978(m, b)
	a = m.M
	goto b
}
func Fn11873(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, b, g, h, i, j, d, k, e, l int32
	_ = i
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	b = Fn11844(m, 0, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	h = *(*int32)(unsafe.Add(a, _consts[154]))
	i = Fn10001(m, h, 0, 9036597, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	if d&128 != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
c:
	Fn27978(m, b)
	a = m.M
	goto b
}
func Fn12039(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, o, f, g, h, p, d, q, b, i, j, r, s, e, k int32
	var l int32
	_ = n
	c = 0
	n = base.B2i32(l0 < c)
	if l0 < c {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[155]))
	if o <= l0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[156]))
	if f == 0 {
		goto e
	}
	g = f + l0*20
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= h {
		d = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if p != 1 {
		d = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 8
	return 0
d:
	return l
a:
	q = m.G0
	b = q - 32
	m.G0 = b
	i = Fn27714(m, d, b+8)
	a = m.M
	if i != 0 {
		e = i
		goto b
	}
	j = 59
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 2 {
		e = j
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if s&36 != 0 {
		e = j
		goto b
	}
	k = 1
f:
	m.G0 = b + 32
	l = k
	goto d
c:
	if l0 < c {
		l = c
		goto d
	}
	d = l0
	goto a
e:
	d = l0
	goto a
b:
	*(*int32)(unsafe.Add(a, _consts[25])) = e
	k = 0
	goto f
}
func Fn12065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, v, g, i, w, x, b, j, e, y, k, z, h, l, n, A int32
	var o int32
	var c, B, C, D, E, p, d, q, r, s, t, u, F, G, H int64
	f = -1
	v = m.G0
	g = v - 16
	m.G0 = g
	i = Fn27732(m, l0, g+12, 25709156, 25709160, 1)
	a = m.M
	if i == f {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[132]))
	x = m.G0
	b = x + -64
	m.G0 = b
	j = Fn27718(m, i, 0, w, b)
	a = m.M
	if j != 0 {
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = e
	p = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d = 1000000000
	q = base.I64_div_u_s(p, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+48))
	s = base.I64_div_u_s(r, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+40))
	u = base.I64_div_u_s(t, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = u
	F = t - u*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(F)
	G = r - s*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(G)
	H = p - q*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(H)
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = e
	*(*int64)(unsafe.Add(a, uint32(l1)+132)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+124)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+116)) = c
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	k = (y - 2) & 255
	if 5 < uint32(k) {
		h = e
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[157]))))
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = z
	h = e
a:
	m.G0 = b - -64
	l = h
d:
	m.G0 = g + 16
	if l == 0 {
		goto e
	}
	o = f
f:
	return o
b:
	*(*int32)(unsafe.Add(a, _consts[25])) = 44
	l = f
	goto d
c:
	*(*int32)(unsafe.Add(a, _consts[25])) = j
	h = -1
	goto a
e:
	n = 0
	Fn12063(m, l0, l1, n)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		o = n
		goto f
	}
	return 0
}
func Fn12085(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, e, i, j int32
	var k, l, f, n, c, g int64
	_ = h
	d = 0
	h = 25686040
	k = m.Gophper.Sig_take(m)
	a = m.M
	l = *(*int64)(unsafe.Add(a, _consts[158]))
	f = k | l
	*(*int64)(unsafe.Add(a, _consts[158])) = f
	n = *(*int64)(unsafe.Add(a, _consts[159]))
	base.MemoryFill(m, l0, d, int32(128))
	c = 1
	b = d
	for {
		if base.I32_wrap_i64(int64(uint64(f&n)>>(uint(c)%64))&1) != 0 {
			e = l0 + int32(uint32(b)>>3)
			i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			j = int32(int64(i) | int64(int32(1)<<(uint(b&7)%32)))
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(j)
		} else {
		}
		g = c + 1
		if g != 64 {
			c = g
			b = b + 1
			continue
		}
		break
		break
	}
	return 0
}
func Fn12104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, i, j, k, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d != f {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if h != i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j != l2 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if k == 2 {
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
		return
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g
	return
b:
	c = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = b + c
	goto a
}
func Fn12174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, c int32
	if l1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = 32
	if uint32(l0-b) < 4294967265 {
		c = b
		goto a
	}
	if l0 == 1 {
		goto c
	}
	d = l0 * 28
	e = int32(1) << (uint(l0) % 32)
	if e&2118122481 == 0 {
		goto d
	}
	if e&385 != 0 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	g = 0
	h = Fn12175(m, f, f, 3, g, g, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	c = h
a:
	return c
b:
	return 115
c:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 23242288
	return 0
e:
	return 0
}
func Fn12494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, h, b, i, g, j, k, d int32
	var c int64
	e = 1
	if l1 == 0 {
		d = e
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if l0 == f {
		d = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[161]))
	b = m.T0[h].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	g = Fn12495(m, b, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = 0
b:
	return d
a:
	return 0
c:
	return -1
d:
	Fn12496(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return g
}
func Fn12521(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, e, c, h, i, j, k, l, n, b, o, d, f int32
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = g
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != h {
		goto d
	}
e:
	n = *(*int32)(unsafe.Add(a, _consts[161]))
	b = m.T0[n].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
a:
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, i, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k < 0 {
		e = c
		goto c
	}
	goto e
b:
	return
}
func Fn12522(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, c, g, j, k, l, h, i, n, o, p, q int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != d {
		goto d
	}
	i = d
e:
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[n].(func(*base.Module, int32))(m, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
d:
	b = e
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != c {
		b = c
		goto f
	}
	i = h
	goto e
g:
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto h
	}
a:
	return
}
func Fn12538(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, h, i, j, b, k, l, c, n, o, d, p, q, r int32
	var s int32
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
	s = m.G0
	m.G0 = s + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn12449(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn12535(m, h, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d != 0 {
		goto j
	}
b:
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto e
	}
a:
	return
f:
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[n].(func(*base.Module, int32))(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	Fn12801(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12594(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, i, d, j, k, l, e, n, o, p, q int32
	_ = k
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	q = m.G0
	m.G0 = q + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[o].(func(*base.Module, int32))(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
e:
	Fn12135(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
		goto f
	}
a:
	return
g:
	Fn12184(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = m.T0[d].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto j
k:
	Fn12135(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto l
}
func Fn12653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, y, z, g, h, i, j, A, q, r, s, t, e, k int32
	var l, n, o, B, u, v, w, x, p, b int32
	if l0 == l1 {
		goto d
	}
	f = -1
	if l0 == 0 {
		b = f
		goto a
	}
	if l1 == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if c != d {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != l {
		goto h
	}
i:
	x = 0
j:
	p = x
b:
	b = p
a:
	return b
d:
	return 0
e:
	return 1
f:
	if c == 0 {
		b = f
		goto a
	}
	if d == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 0 {
		b = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == 0 {
		b = 1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g != h {
		goto l
	}
m:
	t = 0
n:
	e = t
c:
	if e != 0 {
		b = e
		goto a
	}
	goto g
k:
	return 1
l:
	if g == 0 {
		goto o
	}
	if h == 0 {
		goto p
	}
	i = g
	j = h
q:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = A - q
	if r != 0 {
		t = r
		goto n
	}
	s = 1
	if q != 0 {
		i = i + s
		j = j + s
		goto q
	}
	goto m
o:
	e = -1
	goto c
p:
	e = 1
	goto c
h:
	if k == 0 {
		goto r
	}
	if l == 0 {
		goto s
	}
	n = k
	o = l
t:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	v = B - u
	if v != 0 {
		x = v
		goto j
	}
	w = 1
	if u != 0 {
		n = n + w
		o = o + w
		goto t
	}
	goto i
r:
	p = -1
	goto b
s:
	p = 1
	goto b
}
func Fn12702(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, n, o, p, f, q, b, g, c, r, s, h, i, t, u int32
	var j, k, v, l int32
	_, _ = n, t
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == d {
		goto a
	}
	n = Fn12586(m, e, 1, 9355080)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = p + l1
	if f <= 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b = q
	g = f
	c = d
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	h = g - c
	if h < b {
		goto d
	}
	i = b
e:
	t = Fn12586(m, r, s*i, l0+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	k = j + c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = v + l1
	if k < l {
		b = j
		g = l
		c = k
		goto c
	}
a:
	return
b:
	return
d:
	i = h
	goto e
}
func Fn12744(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, d, i, e, f, c, j, k, l, n int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if b != 0 {
		goto c
	}
d:
	n = m.G0
	m.G0 = n + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d == 0 {
		goto a
	}
	m.T0[d].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if c == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j != 47 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if k != 62 {
		goto a
	}
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+58)) = uint16(l)
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	goto d
e:
	return
}
func Fn12846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, d, h, e, i, j, k, l, f, n, o, p, q int32
	b = Fn12356(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if f != 0 {
		goto e
	}
f:
	o = Fn12319(m, b, l1, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn12355(m, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return o
	}
a:
	return 0
b:
	d = 0
	if c == d {
		goto g
	}
	e = d
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, c, e, j, 18, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = h
	goto h
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto i
	}
j:
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = c
	goto j
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if b != 0 {
		goto k
	}
l:
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = f
	goto l
}
func Fn12897(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, U, V, W, X, Y, Z, e, f, d, t, u, v, w, x, y int32
	var g, z, A, h, B, C, i, D, E, F, G, j, k, l, n, H int32
	var I, o, J, K, L, c, N, p, O, aa, ab, ac, ad, ae, af, P int32
	var q, r, Q, ag, b, R, S, ah, s, ai, aj int32
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	U = T | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = Fn12227(m, W, l2, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X < 0 {
		goto f
	}
g:
	return
b:
	return
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = 0
	if e == d {
		b = d
		goto a
	}
	if f == 0 {
		b = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t == 0 {
		b = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = base.I32_rotl(u, int32(15))
	w = u ^ 15104
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if x != 0 {
		goto h
	}
	i = w
	D = v
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = i * 81
	G = 7
	j = 5
	k = base.I32_rotl(F+base.I32_rotl(D+i*9, G)*j, G) * j
	l = k ^ F + base.I32_rotl(k, int32(14))
	n = l ^ k + base.I32_rotl(l, int32(26))
	H = n ^ l + base.I32_rotl(n, j)
	I = H ^ n + base.I32_rotl(H, int32(24))
	o = t - 1
	J = I & o
	K = E + J*20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		b = d
		goto a
	}
	c = K
	N = L
	p = 0
j:
	if N != I|-2147483648 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa == 0 {
		goto d
	}
	if f != O {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac == 0 {
		goto e
	}
d:
	ad = Fn27948(m, O, f)
	a = m.M
	if ad != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af == 0 {
		goto e
	}
c:
	P = p + (J + 1)
	if P&o != 0 {
		goto k
	}
	q = E
l:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		b = d
		goto a
	}
	Q = p + 1
	if uint32(Q) <= uint32((P-r)&o) {
		c = q
		N = r
		p = Q
		goto j
	}
	b = d
a:
	if b == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	goto g
h:
	y = x
	g = f + 1
	z = w
	A = v
n:
	h = (z + y&255) * 9
	B = base.I32_rotl(h+A, int32(7)) * 5
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if C != 0 {
		y = C
		g = g + 1
		z = h
		A = B
		goto n
	}
	i = h
	D = B
	goto i
o:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b = ag
	goto a
e:
	goto o
k:
	q = c + 20
	goto l
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if R != 0 {
		goto p
	}
	s = 0
	Fn12845(m, l1, s, 1098, 9306360, s, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	return
p:
	S = 0
	Fn12845(m, l1, S, 1098, 9345128, R, S)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	return
}
func Fn12937(m *base.Module, l0 int32) int32 {
	e := m.M
	var c, d, a, f, b int32
	c = 0
	d = *(*int32)(unsafe.Add(e, uint32(l0)))
	switch d - 2 {
	case 0, 19, 20, 21, 22:
		goto c
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		b = c
		goto b
	case 2, 3, 12:
		a = 36
		goto a
	case 4, 5, 6:
		goto d
	case 13:
		goto e
	case 14:
		goto f
	case 15, 23:
		goto g
	case 24:
		goto h
	default:
	}
	if d != 2000 {
		b = c
		goto b
	}
h:
	a = 20
a:
	f = *(*int32)(unsafe.Add(e, uint32(l0+a)))
	b = f
b:
	return b
f:
	a = 32
	goto a
d:
	a = 16
	goto a
g:
	a = 24
	goto a
c:
	a = 12
	goto a
e:
	a = 52
	goto a
}
func Fn12963(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, c, j, d, k, l int32
	_ = g
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	g = Fn12938(m, b+28, l1, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8472682
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8894817
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	c = 0
	Fn12946(m, l0, l2, 3051, 2, c, c, c, 9340910, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d != 0 {
		goto c
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, b int32
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((e-58)&255) < 246 {
		b = d
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		if uint32((f-58)&255) < 246 {
			b = d
		} else {
			g = e*10 + f
			if 30 < uint32(g-529) {
				b = 2
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h&-497 + g<<4 - 8448
				*(*int32)(unsafe.Add(a, uint32(l1))) = c + 2
				b = 0
			}
		}
	}
	return b
}
func Fn13130(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, j, k, d, l, e, n, o, f, p, q, r, h, s, i int32
	var t, u, b int32
	c = -1
	if l0 == 0 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	d = k
d:
	if d == 0 {
		b = c
		goto a
	}
	if d == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = l
f:
	if e == 0 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 1 < uint32(n-9) {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn12618(m, o, 9154849)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if f < 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q != 0 {
		goto g
	}
	i = f
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12525(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = i
a:
	return b
c:
	d = 0
	goto d
e:
	e = 0
	goto f
b:
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn12618(m, r, 9355080)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if h < 0 {
		b = c
		goto a
	}
	i = f + h
	goto h
}
func Fn13131(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, j, k, d, l, e, n, o, f, p, q, r, h, s, i int32
	var t, u, b int32
	c = -1
	if l0 == 0 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	d = k
d:
	if d == 0 {
		b = c
		goto a
	}
	if d == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = l
f:
	if e == 0 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 1 < uint32(n-11) {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn12618(m, o, 9154849)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if f < 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q != 0 {
		goto g
	}
	i = f
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12525(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = i
a:
	return b
c:
	d = 0
	goto d
e:
	e = 0
	goto f
b:
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn12618(m, r, 9355080)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if h < 0 {
		b = c
		goto a
	}
	i = f + h
	goto h
}
func Fn13179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i, j, k, l, n, o int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d != 0 {
		c = d
		goto c
	}
	b = Fn12218(m, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if b != 0 {
		c = b
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn12202(m, f, 0, g, 12, l0+136)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return
a:
	return
c:
	if l3 == 0 {
		goto d
	}
	j = Fn12228(m, c, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if 0 <= j {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn12202(m, l, 0, n, 12, l0+136)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	return
d:
	Fn12240(m, c, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	return
}
func Fn13209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, g, i, j, f, k, h, d, l, n, c int32
	b = 0
	if l0 == b {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if e == 0 {
			c = b
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(e)+4))
			i = *(*int32)(unsafe.Add(a, uint32(g)+4))
			switch i - 2 {
			case 0, 16:
				c = b
			default:
				j = *(*int32)(unsafe.Add(a, uint32(e)))
				if l1 == j {
					c = b
				} else {
					if l1 == 0 {
						d = g
					} else {
						f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
						if f == 0 {
							d = l1
						} else {
							k = *(*int32)(unsafe.Add(a, uint32(f)+4))
							if k == 14 {
								h = f
							} else {
								h = l1
							}
							d = h
						}
					}
					l = *(*int32)(unsafe.Add(a, uint32(d)+4))
					if l == 9 {
						c = b
					} else {
						n = *(*int32)(unsafe.Add(a, uint32(d)+28))
						c = n
					}
				}
			}
		}
	}
	return c
}
func Fn13433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, c, j, k, d, l, n, o, p int32
	b = Fn16444(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	if b == 0 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if f == 0 {
		goto b
	}
	g = Fn14645(m, l1, 58, 1, 9047, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if 0 < g {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8982751, 1277, 8542730)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 20, 185, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn16448(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9046
	goto d
e:
	return 0
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16448(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 1
f:
	if b == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	c = i
i:
	if c != 0 {
		goto b
	}
	goto g
h:
	c = -1
	goto i
}
func Fn13448(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, d, f, g, h int32
	var c int64
	b = Fn15839(m, 8, 8984677, 67)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if c&4294901760 == 0 {
		goto c
	}
	d = Fn15855(m, base.I32_wrap_i64(int64(uint64(c)>>32)), int32(uint32(base.I32_wrap_i64(c))>>16), 8984677, 74)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d != 0 {
		goto d
	}
	Fn15841(m, 0, 8984677, 60)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15841(m, b, 8984677, 61)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
b:
	return 0
c:
	return b
d:
	return b
}
func Fn13454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, h, i, c, j, k, l, n, o, g, d, p, q, r, b int32
	_, _ = k, q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if e != 0 {
		goto c
	}
	c = Fn14229(m, 23329356)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = c
	if c == 0 {
		goto d
	}
	k = Fn14237(m, c, 9, 1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	Fn15016(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = g
	d = 1
	if l1 == g {
		b = d
		goto b
	}
	if l2 == 0 {
		b = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	q = Fn14242(m, p, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = d
b:
	return b
c:
	f = 0
	h = Fn14237(m, e, 1, f, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if 0 <= h {
		goto e
	}
	b = 0
	goto b
a:
	return 0
d:
	return 0
}
func Fn13477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, b, i, j, k, d, l, n, o, p int32
	_ = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 129 {
		goto b
	}
	b = Fn14229(m, 23329536)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = Fn14250(m, b, 104, 0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn13474(m, l0, b, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 1
b:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8987124, 1773, 8893397)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 20, 356, c, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8987124, 1780, 8893397)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 20, 524295, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn13571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, i, d, j, e, k, l, n, f, o, p, q, r, s int32
	var c int32
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		c = b
		goto b
	}
	if l1 == 0 {
		goto c
	}
	e = Fn13670(m, l0, 0, l1, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Fn13572(m, p, l1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	return c
c:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8987616, 41, 8793481)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 20, 786690, d, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8987616, 47, 8793481)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 20, e, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn13749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, l, d, n, e, o, g, f, h, p, q, i, j, k, a int32
	c = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+2680))
	if l == 0 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+2476))
	if d == 0 {
		a = c
		goto a
	}
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	e = n
d:
	if e == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+16))
	g = o
f:
	if g&8388608 == 0 {
		a = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(f-770) < 2 {
		goto b
	}
	switch f - 65277 {
	case 0, 2:
		goto b
	case 1:
		a = c
		goto a
	default:
	}
	if f != 256 {
		a = c
		goto a
	}
b:
	if l2 == 0 {
		a = c
		goto a
	}
	h = 1
	p = *(*int32)(unsafe.Add(b, uint32(l4)))
	q = base.I32_div_u_s(l2-h, p)
	i = q + h
	j = *(*int32)(unsafe.Add(b, uint32(l0)+2680))
	if uint32(i) < uint32(j) {
		goto g
	}
	k = j
h:
	a = k
a:
	return a
c:
	e = 0
	goto d
e:
	g = 0
	goto f
g:
	k = i
	goto h
}
func Fn13769(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, d, k, l, n, o, p, q, r, b, e int32
	var s int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	c = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == c {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2432))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2428))
	if uint32(n) < uint32(o) {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1008))
	if p != 0 {
		b = c
		goto a
	}
	q = Fn13733(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = q
a:
	e = b
e:
	s = m.G0
	m.G0 = s + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+984))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	if uint32(i) < uint32(j) {
		b = c
		goto a
	}
	d = 0
	k = Fn13732(m, l0, 1, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	e = 1
	goto e
b:
	return 0
}
func Fn13780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2572))
	if e == 0 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+620))
	if f == 0 {
		c = b
		goto a
	}
	d = f + l2*28
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == 0 {
		goto c
	}
	i = Fn15882(m, l3, base.I64_extend_i32_u(l1), 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		c = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = Fn15885(m, l3, k, l, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto d
	}
	c = b
a:
	return c
d:
	c = 1
	goto a
c:
	p = Fn15882(m, l3, base.I64_extend_i32_u(l1), 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		c = b
		goto a
	}
	r = Fn15882(m, l3, 0, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		c = b
		goto a
	}
	goto d
b:
	return 0
}
func Fn13818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, f, q, r, s, t, l, u, v, c, d, w, g, x, n, y int32
	var z, e, b, A, o, p, B, C, D, E, F, G, H, I, h, J int32
	var K, i, L, j int32
	k = 2
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q == f {
		goto d
	}
	if l0 == 0 {
		c = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		c = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2000))
	if l != 0 {
		c = l
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+184))
	c = v
b:
	d = c
h:
	if d == 0 {
		goto d
	}
	w = Fn16461(m, d)
	a = m.M
	if w != 0 {
		b = d
		goto i
	}
d:
	g = 0
	if l0 == g {
		e = g
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 0 {
		e = g
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1996))
	if n != 0 {
		e = n
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+180))
	e = z
c:
	b = e
i:
	if b == 0 {
		j = k
		goto e
	}
	if b == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	o = A
k:
	if o == 0 {
		j = k
		goto e
	}
	p = 1567
	B = Fn15882(m, l1, 47, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		h = p
		goto f
	}
	D = Fn15871(m, l1, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		h = p
		goto f
	}
	F = Fn14001(m, l0, b, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto l
	}
	H = Fn15872(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto m
	}
	h = 1577
f:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8977024, h, 8549596)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 80, 786691, i, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = i
e:
	return j
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	d = t
	goto h
j:
	o = -1
	goto k
a:
	return 0
l:
	return 0
m:
	return 1
}
func Fn13871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, h, a, c, i, e, f, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		goto d
	}
a:
	g = 0
e:
	return g
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = h
	c = 0
f:
	i = int32(*(*uint16)(unsafe.Add(b, uint32(a))))
	if l2 != i {
		goto b
	}
	if l1 == 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(a+4)))
	if l1 == e {
		goto c
	}
	if e != 2 {
		goto b
	}
c:
	if l3 == 0 {
		g = a
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	return a
b:
	f = c + 1
	if d != f {
		a = a + 36
		c = f
		goto f
	}
	goto a
	goto a
}
func Fn13901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, d, k, l, n, o, p, q, r, b, s int32
	var c int32
	var t int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+768)))
	if 3 < uint32((f-1)&255) {
		c = 2
		goto c
	}
	g = Fn15882(m, l1, 1, 2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	i = Fn15871(m, l1, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	d = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	t = int64(*(*uint8)(unsafe.Add(a, uint32(k)+768)))
	l = Fn15882(m, l1, t, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn15872(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = d
		goto c
	}
b:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1644, 8685623)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 80, 786691, b, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = b
c:
	return c
a:
	return 0
}
func Fn13907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, b, u int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	if c == 0 {
		goto c
	}
	d = Fn15882(m, l1, 16, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = Fn15871(m, l1, 2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	h = Fn15871(m, l1, 2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+912))
	l = Fn15885(m, l1, j, k, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn15872(m, l1)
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
	if q == 0 {
		goto b
	}
	return 1
c:
	return 2
b:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1846, 8642563)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 80, 786691, b, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return 0
	}
a:
	return 0
}
func Fn13993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var d, e, c, b, a int32
	d = 0
	if l1 == d {
		goto d
	}
	e = l1 - 769
	if uint32(l1-65277) < 3 {
		goto c
	}
	if uint32(e) < 4 {
		goto c
	}
	if l1 != 256 {
		a = d
		goto a
	}
c:
	c = 1
	if l0 != 131071 {
		goto e
	}
	if uint32(l1-65277) < 3 {
		b = l1
		goto b
	}
	if l1 != 256 {
		a = c
		goto a
	}
	b = l1
b:
	*(*int32)(unsafe.Add(f, uint32(l2))) = b
	a = 1
a:
	return a
d:
	b = 0
	goto b
e:
	if l0 != 65536 {
		a = c
		goto a
	}
	if uint32(e) < 4 {
		b = l1
		goto b
	}
	a = c
	goto a
}
func Fn14000(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, l, n, o, g, p, q, c, b, r, h, f, s, i, t int32
	var u, d, j int32
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if k == e {
		goto c
	}
	if l0 == 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2000))
	if g != 0 {
		c = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+184))
	c = q
a:
	b = c
e:
	if b == 0 {
		goto c
	}
	if b == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	h = r
g:
	if h != 0 {
		j = b
		goto h
	}
c:
	f = 0
	if l0 == f {
		d = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		d = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1996))
	if i != 0 {
		d = i
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+180))
	d = u
b:
	j = d
h:
	return j
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	b = o
	goto e
f:
	h = -1
	goto g
}
func Fn14036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, c, i, j, k, b, l, n, o, d, p, q, r, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 != f&-257 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn14349(m, j, k, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if q&1 != 0 {
		goto e
	}
b:
	return b
c:
	Fn14959(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn14960(m, 8975506, 524, 8687688)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 13, 225, c, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8975506, 530, 8687688)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 13, 105, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 0 {
		e = 1
		goto f
	}
	e = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	goto b
	goto b
}
func Fn14046(m *base.Module, l0 int32) {
	a := m.M
	var c, e, f, g, h, i, b, j, k, l, d, n int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c&4 != 0 {
		goto c
	}
	b = c
d:
	if b&8 != 0 {
		goto e
	}
	d = b
f:
	if d&1 == 0 {
		goto b
	}
	Fn15841(m, l0, 8976585, 380)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15841(m, e, 8976585, 369)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, g, 8976585, 370)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		b = i
		goto d
	}
a:
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15841(m, j, 8976585, 375)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = l
	goto f
}
func Fn14078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var c, d, e, f, g, b, h, i, j, k, l, a, n int32
	if l1 < 0 {
		return -1
	}
	c = 1
	if 31 <= l2 {
		d = l2
		e = c
		for {
			f = e + 1
			g = int32(uint32(d) >> 7)
			if g != 0 {
				d = g
				e = f
				continue
			}
			break
			break
		}
		b = f
	} else {
		b = c
	}
	if l0 == 2 {
		a = b + 3
	} else {
		h = b + 1
		if uint32(l1) < 128 {
			a = h
		} else {
			i = h
			j = l1
			for {
				k = i + 1
				l = int32(uint32(j) >> 8)
				if l != 0 {
					i = k
					j = l
					continue
				}
				break
				break
			}
			a = k
		}
	}
	if l1^2147483647 <= a {
		n = -1
	} else {
		n = l1 + a
	}
	return n
}
func Fn14173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, h, i, j, d, k, l, n, e, o, p, b int32
	c = 0
	if l0 == c {
		b = c
		goto b
	}
	if l2 == -1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto e
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14046(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = 1
	if l2 == 0 {
		b = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn14068(m, o, l2, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = e
b:
	return b
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14046(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn14156(m, h)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
		return 1
	}
a:
	return 0
e:
	d = Fn14131(m, 23328344)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	if d == 0 {
		b = c
		goto b
	}
	goto c
	goto c
}
func Fn14184(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, b, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn17028(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16973(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15841(m, r, 8978931, 35)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15841(m, l0, 8978931, 36)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto d
	}
a:
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14172(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14084(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15598(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n != 0 {
		goto g
	}
b:
	Fn15841(m, b, 8972658, 45)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto f
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15841(m, o, 8972658, 44)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14337(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, d, f, g, h, i, j int32
	if l0 == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = e << 2
	if c&8 != 0 {
		goto d
	}
	Fn15843(m, b, d, 8987060, 207)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if h&1 == 0 {
		goto c
	}
	Fn15844(m, l0, 20)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	Fn15841(m, l0, 8987060, 220)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	return
d:
	Fn15848(m, b, d, 8987060, 205)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
b:
	return
}
func Fn14344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, d, b, i, j, k, e, f, l, n, o, g, p int32
	if l0 != l1 {
		goto a
	}
b:
	return l0
a:
	c = 4
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if h&c != 0 {
		goto c
	}
	d = c
d:
	b = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b <= i {
		goto e
	}
	j = Fn14342(m, l0, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	if j == 0 {
		return 0
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < e {
		goto g
	}
	g = e
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	goto b
c:
	d = 8
	goto d
f:
	return 0
g:
	f = b << 2
	if f != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = o
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, l, n, f)
	goto j
}
func Fn14384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, c, d int32
	if l0 == l2 {
		goto b
	}
	h = Fn14329(m, 0, l0, l1, l2, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	d = 0
d:
	return d
b:
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8985533, 22, 8878472)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 3, 524550, b, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if k != 0 {
		goto f
	}
	o = Fn14380(m, l0, l0, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
g:
	d = c
	goto d
e:
	return 1
f:
	l = Fn14383(m, l0, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
	goto g
}
func Fn14459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, d, e, g, h int32
	f = m.G0
	a = f - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = 17179869188
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	c = l3 << 3
	d = 16
	e = 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = int32(uint32((c^base.I32_rotr(c, d))&-16711936)>>(uint(e)%32)) ^ base.I32_rotr(c, e)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = a + 12
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + d
	g = Fn14121(m, a, l0, 23348388)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	m.G0 = a + 32
	return g
}
func Fn14532(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, d, n, o, b, p, q, e, f, r, g, h, s, i int32
	var c, t, u, v, w int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 5 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15645(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if l1 == e {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if f == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	g = r
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = s
h:
	c = Fn15646(m, g, l1, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	u = Fn15444(m, c, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	return
c:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8981880, 55, 8406060)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 46, 197, d, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
d:
	return
b:
	Fn15645(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
e:
	g = 0
	goto f
g:
	i = 0
	goto h
}
func Fn14591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, l, n, o, d, h, e, p, i, c, q, j, r, s, t int32
	var f, u, k int32
	g = 0
	if g < l2 {
		goto c
	}
	d = g
d:
	if d != 0 {
		goto e
	}
	h = -1
f:
	e = Fn14174(m, l1, h, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto g
	}
	j = i
h:
	r = Fn16457(m, j, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		k = 1
		goto i
	}
j:
	Fn14172(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
k:
	k = 0
i:
	return k
b:
	Fn14084(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto k
c:
	b = Fn14086(m, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		f = b
		goto b
	}
	n = Fn14032(m, b, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		f = b
		goto b
	}
	d = b
	goto d
a:
	return 0
e:
	h = 2
	goto f
g:
	c = Fn16444(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c == 0 {
		goto j
	}
	j = c
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9554
	goto m
}
func Fn14616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, i, b, g, h, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = l1 - 1
c:
	e = c + 1
	f = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if f < 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d+f<<1))))
	if i&8 == 0 {
		goto a
	}
	b = c
d:
	if uint32(b) < uint32(l1) {
		goto b
	}
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if g < 0 {
		goto b
	}
	h = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d+g<<(uint(h)%32)))))
	if j&16 != 0 {
		b = b - h
		goto d
	}
b:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(k)
	return
a:
	c = e
	goto c
}
func Fn14624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, i, d, j, k, e, l int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = Fn14601(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	Fn14960(m, 8987224, 316, 8754347)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	if l1 != 0 {
		goto d
	}
	e = 9355702
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn14961(m, 14, 108, 8560342, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	Fn14960(m, 8987224, 313, 8754347)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 14, 106, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	e = l1
	goto e
}
func Fn14698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, D, E, F, t, G, u, c, e, H, k, I, J, K, L int32
	var N, b, f, g, v, O, w, l, P, h, x, i, n, o, y, z int32
	var Q, R, p, q, r, A, S, T, s, U, V, B, C, W int32
	d = 0
	if l1 != 0 {
		c = l1
		e = d
		goto c
	}
	j = Fn14313(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j != 0 {
		c = j
		e = j
		goto c
	}
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8981122, 189, 8470497)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 16, 524291, t, t)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	u = 0
	b = u
	f = d
	g = u
b:
	if b != 0 {
		goto g
	}
d:
	Fn14316(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return f
c:
	Fn14317(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = Fn14319(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k == 0 {
		b = c
		f = d
		g = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	K = Fn14685(m, k, J, l0+44)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		b = c
		f = d
		g = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = c
	f = base.B2i32(base.B2i32(N == 0) == 0)
	g = e
	goto b
a:
	return 0
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = O - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = *(*int32)(unsafe.Add(a, uint32(P+w<<2)))
	if uint32(l) <= uint32(h) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = l - h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x - i
	n = 1
	o = (x - n) & 15
	if i&n == 0 {
		p = i
		q = o
		goto f
	}
	y = 1
	z = i - y
	if o != 0 {
		p = z
		q = o - y
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	p = z
	q = 15
f:
	if l == h+n {
		goto e
	}
	r = q
	A = p
i:
	if r == 0 {
		goto j
	}
	s = r - 1
k:
	if s != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	B = 15
m:
	C = A - 2
	if C != 0 {
		r = B
		A = C
		goto i
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v - 1
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	s = 15
	goto k
l:
	B = s - 1
	goto m
}
func Fn14765(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, h, c, i, j, d, k, l, e, n, o, p int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto c
	}
b:
	Fn14959(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn14960(m, 8972899, 397, 8407035)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 16, 786690, c, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if d == 0 {
		goto d
	}
	o = m.T0[d].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return o
	}
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8972899, 402, 8407035)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 16, 786689, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
}
func Fn14768(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, U, b, x, y, V, z, r, i, W, c, A, B, C, X int32
	var Y, s, t, D, E, F, G, H, j, k, d, Z, e, I, J, u int32
	var l, aa, f, K, L, N, ab, ac, v, w, O, P, Q, R, S, n int32
	var o, g, h, ad, ae, T, af int32
	_ = V
	p = 786690
	q = 533
	if l0 == 0 {
		g = p
		h = q
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U == 0 {
		g = p
		h = q
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		g = p
		h = q
		goto a
	}
	x = 123
	y = 538
	V = 23344248
	if b == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != 0 {
		goto j
	}
	i = 1
k:
	W = *(*int32)(unsafe.Add(a, _consts[162]))
	if r != W {
		j = i
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, _consts[163]))
	if A < c {
		j = i
		goto b
	}
	if r != 0 {
		goto l
	}
	B = -1
m:
	if c < A {
		goto g
	}
	if c <= 0 {
		goto n
	}
	C = c<<2 - 4
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, _consts[164]))
	s = C + X
	t = Y + C
	D = c + 1
o:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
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
		s = s - G
		t = t - G
		D = H
		goto o
	}
	k = 0
d:
	if k < 0 {
		g = x
		h = y
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if e != 0 {
		goto p
	}
	I = 0
q:
	if I == 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != 0 {
		goto s
	}
	l = 1
t:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u != aa {
		n = l
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K < f {
		n = l
		goto c
	}
	if u != 0 {
		goto u
	}
	L = -1
v:
	if f < K {
		goto h
	}
	if f <= 0 {
		goto w
	}
	N = f<<2 - 4
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	v = N + ab
	w = ac + N
	O = f + 1
x:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(Q) < uint32(P) {
		n = l
		goto c
	}
	if uint32(P) < uint32(Q) {
		goto h
	}
	R = 4
	S = O - 1
	if 2 <= S {
		v = v - R
		w = w - R
		O = S
		goto x
	}
	o = 0
e:
	if 0 <= o {
		g = x
		h = y
		goto a
	}
	return 1
a:
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	Fn14960(m, 8972899, h, 8723401)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto f
	}
	T = 0
	Fn14961(m, 16, g, T, T)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	return 0
i:
	if b != 0 {
		goto y
	}
	z = 1
z:
	k = z
	goto d
y:
	z = -1
	goto z
j:
	i = -1
	goto k
b:
	k = j
	goto d
l:
	B = 1
	goto m
g:
	j = B
	goto b
n:
	k = 0
	goto d
p:
	I = d
	goto q
r:
	if d != 0 {
		goto A
	}
	J = base.B2i32(e != 0)
B:
	o = J
	goto e
A:
	J = -1
	goto B
s:
	l = -1
	goto t
c:
	o = n
	goto e
u:
	L = 1
	goto v
h:
	n = L
	goto c
w:
	o = 0
	goto e
f:
	return 0
}
func Fn14926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, f, g, l, d, n, e, o, h, p, i, q, r, j, s, k int32
	var t, u, c int32
	b = 0
	if l3 == b {
		e = b
		goto c
	}
	f = 58
	g = Fn27947(m, l3, f)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l == f {
		goto d
	}
	d = 0
e:
	if d == 0 {
		goto f
	}
	e = d - l3
c:
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	h = Fn15787(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h == 0 {
		c = b
		goto b
	}
	i = Fn15792(m, h, l3, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i == 0 {
		c = b
		goto b
	}
	if l0 == 0 {
		goto g
	}
	k = l0
h:
	t = Fn16230(m, k, l2, i, l4, l1, 9725, 9726)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
b:
	return c
d:
	d = g
	goto e
f:
	n = Fn27955(m, l3)
	a = m.M
	e = n
	goto c
a:
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(l5)))
	j = Fn15762(m, r, 11)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		c = b
		goto b
	}
	k = j
	goto h
}
func Fn15032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, f, g, h, i, j, k, l, n, d, o, p, q, r, s int32
	var t, e int32
	c = 0
	b = Fn15839(m, 24, 8975110, 107)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	e = c
d:
	return e
a:
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g | 1
	h = Fn15018(m, b, l4, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		d = c
		goto b
	}
	j = Fn15023(m, b, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	l = Fn15025(m, b, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = base.B2i32(l != 0)
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o&1024 == 0 {
		goto e
	}
f:
	Fn15011(m, b, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15844(m, b, 24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15841(m, b, 8975110, 116)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = d
	goto d
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15645(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto f
}
func Fn15142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, f, g, l, d, n, e, o, h, p, i, q, r, j, s, k int32
	var t, u, c int32
	b = 0
	if l3 == b {
		e = b
		goto c
	}
	f = 58
	g = Fn27947(m, l3, f)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l == f {
		goto d
	}
	d = 0
e:
	if d == 0 {
		goto f
	}
	e = d - l3
c:
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	h = Fn15787(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h == 0 {
		c = b
		goto b
	}
	i = Fn15792(m, h, l3, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i == 0 {
		c = b
		goto b
	}
	if l0 == 0 {
		goto g
	}
	k = l0
h:
	t = Fn16230(m, k, l2, i, l4, l1, 9824, 9825)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
b:
	return c
d:
	d = g
	goto e
f:
	n = Fn27955(m, l3)
	a = m.M
	e = n
	goto c
a:
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(l5)))
	j = Fn15762(m, r, 10)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		c = b
		goto b
	}
	k = j
	goto h
}
func Fn15150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, d, b, j, k, l, n, o, p, e, q, r, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto b
	}
	h = c
c:
	return h
b:
	if l0 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = i
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	l = Fn15136(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if k != l {
		goto f
	}
	f = b + 52
g:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = g
	h = g
	goto c
d:
	d = 0
	goto e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = Fn15473(m, o, p, e<<1&2|e, 9838, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		f = l1 + 16
		goto g
	}
	return 0
}
func Fn15212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, b, e, f, j, k, g, l, n, h, o, p, d int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if l0 == c {
		d = c
		goto a
	}
	e = b + 8
	f = b + 12
	if e != 0 {
		goto e
	}
f:
	if f != 0 {
		goto g
	}
h:
	if l4 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto b
	}
	l = Fn15903(m, l1, l3, 8426733, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == 0 {
		d = c
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 0 {
		goto i
	}
d:
	d = 1
a:
	m.G0 = b + 16
	return d
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	goto h
c:
	return 0
i:
	o = Fn15903(m, l1, l2, 8990353, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == 0 {
		d = c
		goto a
	}
	goto d
	goto d
}
func Fn15322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, i, j, k, c, l, n, o, p, q, d, r, s int32
	var t, u, v, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn14783(m, g, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = Fn14750(m, b, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	p = Fn14751(m, b, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	d = 1
	r = Fn14749(m, b, l0, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = Fn15603(m, f, 408, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		e = d
		goto d
	}
b:
	Fn14757(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
d:
	return e
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8982176, 603, 8694095)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 16, 524304, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn15348(m *base.Module, l0 int32) int64 {
	b := m.M
	var g, e, P, Q, R, S, T int32
	var i, az, aA, U, aB, aC, aD, j, c, V, a, W, k, X, f, Y int64
	var d, Z, aa, l, n, ab, ac, ad, o, p, ae, af, ag, q, r, ah int64
	var ai, aj, s, ak, t, al, am, an, u, v, ao, ap, aq, w, x, ar int64
	var as, y, z, A, h, B, at, C, D, au, E, F, av, G, H, aw int64
	var I, J, ax, K, L, ay, N, O, aE int64
	g = m.G0
	e = g + -64
	m.G0 = e
	i = *(*int64)(unsafe.Add(b, uint32(l0)+56))
	*(*int64)(unsafe.Add(b, uint32(e)+56)) = i
	az = *(*int64)(unsafe.Add(b, uint32(l0)+48))
	*(*int64)(unsafe.Add(b, uint32(e)+48)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(l0)+40))
	*(*int64)(unsafe.Add(b, uint32(e)+40)) = aA
	U = *(*int64)(unsafe.Add(b, uint32(l0)+32))
	*(*int64)(unsafe.Add(b, uint32(e)+32)) = U
	aB = *(*int64)(unsafe.Add(b, uint32(l0)+24))
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = aD
	j = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(e))) = j
	c = 56
	V = int64(uint64(i) >> (uint(c) % 64))
	a = 72057594037927935
	W = V + j&a
	k = W - a
	X = k & a
	f = 1
	Y = base.I64_extend_i32_u(base.B2i32(uint64(k) < uint64(W))) - f
	d = 8
	Z = Y<<(uint(d)%64) | int64(uint64(k)>>(uint(c)%64))
	P = g + -56
	aa = *(*int64)(unsafe.Add(b, uint32(P)))
	l = Z + (aa&a + int64(uint64(j)>>(uint(c)%64)))
	n = l - a
	ab = Y + base.I64_extend_i32_u(base.B2i32(uint64(l) < uint64(Z))) + base.I64_extend_i32_u(base.B2i32(uint64(n) < uint64(l))) - f
	ac = ab<<(uint(d)%64) | int64(uint64(n)>>(uint(c)%64))
	Q = g + -48
	ad = *(*int64)(unsafe.Add(b, uint32(Q)))
	o = ac + (int64(uint64(aa)>>(uint(c)%64)) + ad&a)
	p = o - a
	ae = ab>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(o) < uint64(ac))) + base.I64_extend_i32_u(base.B2i32(uint64(p) < uint64(o))) - f
	af = ae<<(uint(d)%64) | int64(uint64(p)>>(uint(c)%64))
	R = g + -40
	ag = *(*int64)(unsafe.Add(b, uint32(R)))
	q = af + (ag&a + int64(uint64(ad)>>(uint(c)%64)))
	r = q - a
	ah = ae>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(q) < uint64(af))) + base.I64_extend_i32_u(base.B2i32(uint64(r) < uint64(q))) - f
	ai = ah<<(uint(d)%64) | int64(uint64(r)>>(uint(c)%64))
	aj = U + V
	s = ai + (int64(uint64(ag)>>(uint(c)%64)) + aj&a)
	ak = 72057594037927934
	t = s - ak
	al = ah>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(ai))) + base.I64_extend_i32_u(base.B2i32(uint64(t) < uint64(s))) - f
	am = al<<(uint(d)%64) | int64(uint64(t)>>(uint(c)%64))
	S = g + -24
	an = *(*int64)(unsafe.Add(b, uint32(S)))
	u = am + (int64(uint64(aj)>>(uint(c)%64)) + an&a)
	v = u - a
	ao = al>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(u) < uint64(am))) + base.I64_extend_i32_u(base.B2i32(uint64(v) < uint64(u))) - f
	ap = ao<<(uint(d)%64) | int64(uint64(v)>>(uint(c)%64))
	T = g + -16
	aq = *(*int64)(unsafe.Add(b, uint32(T)))
	w = ap + (aq&a + int64(uint64(an)>>(uint(c)%64)))
	x = w - a
	ar = ao>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(w) < uint64(ap))) + base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(w))) - f
	as = ar<<(uint(d)%64) | int64(uint64(x)>>(uint(c)%64))
	y = as + (i&a + int64(uint64(aq)>>(uint(c)%64)))
	z = y - a
	A = (ar>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(as)))+base.I64_extend_i32_u(base.B2i32(uint64(z) < uint64(y))))<<(uint(d)%64) | int64(uint64(z)>>(uint(c)%64)) - 256
	h = A & a
	B = X + h
	*(*int64)(unsafe.Add(b, uint32(e))) = B & a
	at = base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(X)))<<(uint(d)%64) | int64(uint64(B)>>(uint(c)%64))
	C = at + n&a
	D = C + h
	*(*int64)(unsafe.Add(b, uint32(P))) = D & a
	au = (base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(at)))+base.I64_extend_i32_u(base.B2i32(uint64(D) < uint64(C))))<<(uint(d)%64) | int64(uint64(D)>>(uint(c)%64))
	E = au + p&a
	F = E + h
	*(*int64)(unsafe.Add(b, uint32(Q))) = F & a
	av = (base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(au)))+base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(E))))<<(uint(d)%64) | int64(uint64(F)>>(uint(c)%64))
	G = av + r&a
	H = G + h
	*(*int64)(unsafe.Add(b, uint32(R))) = H & a
	aw = (base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(av)))+base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(G))))<<(uint(d)%64) | int64(uint64(H)>>(uint(c)%64))
	I = aw + t&a
	J = I + A&ak
	*(*int64)(unsafe.Add(b, uint32(e)+32)) = J & a
	ax = (base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(aw)))+base.I64_extend_i32_u(base.B2i32(uint64(J) < uint64(I))))<<(uint(d)%64) | int64(uint64(J)>>(uint(c)%64))
	K = ax + v&a
	L = K + h
	*(*int64)(unsafe.Add(b, uint32(S))) = L & a
	ay = (base.I64_extend_i32_u(base.B2i32(uint64(K) < uint64(ax)))+base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(K))))<<(uint(d)%64) | int64(uint64(L)>>(uint(c)%64))
	N = ay + x&a
	O = N + h
	*(*int64)(unsafe.Add(b, uint32(T))) = O & a
	*(*int64)(unsafe.Add(b, uint32(e)+56)) = ((base.I64_extend_i32_u(base.B2i32(uint64(N) < uint64(ay)))+base.I64_extend_i32_u(base.B2i32(uint64(O) < uint64(N))))<<(uint(d)%64) | int64(uint64(O)>>(uint(c)%64)) + z + A) & a
	aE = *(*int64)(unsafe.Add(b, uint32(e)))
	m.G0 = e - -64
	return 0 - aE&1
}
func Fn15404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, b, e, c, k, f, l, n, o, p, q, r, s, g, t, d int32
	var u, v, h, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	e = b + 12
	c = b + 8
	if e != 0 {
		goto c
	}
d:
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if f == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = Fn16077(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 4294967294 <= uint32(o-1089) {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8982276, 554, 8404554)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 16, 102, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
h:
	m.G0 = b + 16
	return i
c:
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto b
i:
	d = 0
	u = Fn15479(m, l0, d, d, l5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto j
	}
	h = d
k:
	i = h
	goto h
a:
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == -1 {
		goto i
	}
	goto g
j:
	h = 2
	goto k
}
func Fn15545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, c, i, j, k, l, n, o, d, p, q, r, s, e int32
	var t, u, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 2 {
		goto b
	}
	f = 0
c:
	return f
b:
	c = Fn15609(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 408 {
		goto d
	}
	q = Fn15521(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+16))
	e = s
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = e
	t = Fn15523(m, l0, l1, l2)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = t
		goto c
	}
a:
	return 0
d:
	if c == 28 {
		goto f
	}
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8984482, 1588, 8407351)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 6, 224, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
f:
	j = Fn15607(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+72))
	e = l
	goto e
}
func Fn15586(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, d, e, f, j, k, b, l, n, c, o, g, p int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	if l0 != 0 {
		goto d
	}
e:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8986999, 86, 8507537)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 6, 168, c, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = c
f:
	p = m.G0
	m.G0 = p + 32
	return g
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		b = d
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if f == 0 {
		b = d
		goto b
	}
	j = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
b:
	if 0 < b {
		g = b
		goto f
	}
	goto e
a:
	return 0
}
func Fn15615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, j, s, t, u, v, k, l, g, w, x, c, y, d, n int32
	var o, p, e, h, i, z, q, A, f int32
	_ = A
	r = m.G0
	b = r - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto d
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if l == k {
		goto e
	}
	g = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 3, 0, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if g <= 0 {
		f = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn16069(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if 2 <= uint32(l2) {
		goto f
	}
	if l2 == 0 {
		q = c
		goto g
	}
	h = l1
	i = c
c:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(z)
	q = i
g:
	A = Fn27955(m, q)
	a = m.M
	f = g
a:
	m.G0 = b + 16
	return f
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	u = Fn15456(m, s, t, l1, l2)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		f = u
		goto a
	}
b:
	return 0
e:
	f = -2
	goto a
f:
	d = 0
h:
	n = l1 + d
	o = c + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p == 0 {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(p)
	e = d + 1
	if l2-1 != e {
		d = e
		goto h
	}
	h = l1 + e
	i = c + e
	goto c
i:
	h = n
	i = o
	goto c
}
func Fn15664(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, g, d, h, i, j, f, k, l, e, n, o int32
	c = 0
	if l0 == c {
		e = c
		goto b
	}
	b = Fn15839(m, 16, 8986799, 39)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	d = Fn16041(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	e = b
b:
	return e
c:
	Fn16043(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15841(m, b, 8986799, 60)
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
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8986799, 47, 8962868)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 524303, f, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15733(m *base.Module, l0 int32) int32 {
	l := m.M
	var b, h, c, a, d, e, i, j, f, k, g int32
	b = 0
	if l0 == b {
		g = b
	} else {
		h = int32(*(*uint8)(unsafe.Add(l, uint32(l0))))
		if h == 0 {
			g = b
		} else {
			c = 0
			a = h
			d = l0 + 1
			e = 256
			for {
				i = (int32(uint32(a)>>2) ^ a) & 15
				j = e | base.I32_extend8_s(a)
				f = int32(int64(c<<(uint(i)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(c))>>(uint(base.I64_extend_i32_u(32-i))%64))))) ^ j*j
				k = int32(*(*uint8)(unsafe.Add(l, uint32(d))))
				if k != 0 {
					c = f
					a = k
					d = d + 1
					e = e + 256
					continue
				}
				break
				break
			}
			g = int32(uint32(f)>>16) ^ f
		}
	}
	return g
}
func Fn15735(m *base.Module, l0 int32) {
	a := m.M
	var g, n, b, c, h, i, j, d, k, o, p, q, e, f, l int32
	if l0 != 0 {
		goto a
	}
b:
	return
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = n
	c = 0
	h = g
e:
	i = c << 2
	j = *(*int32)(unsafe.Add(a, uint32(b+i)))
	if j != 0 {
		goto f
	}
	e = b
	f = h
g:
	*(*int32)(unsafe.Add(a, uint32(e+i))) = 0
	l = c + 1
	if uint32(l) < uint32(f) {
		b = e
		c = l
		h = f
		goto e
	}
	goto d
f:
	d = j
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn15841(m, d, 8982660, 108)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto i
	}
	if k != 0 {
		d = k
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = q
	f = p
	goto g
i:
	return
}
func Fn15739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, d, j, b, k, e, c, f, l, n, o int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = i - 1
	if d < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(k+b<<2)))
	if e != 0 {
		goto d
	}
e:
	if 0 < b {
		b = b - 1
		goto c
	}
a:
	o = m.G0
	m.G0 = o + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = e
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[j].(func(*base.Module, int32, int32))(m, l, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	if f != 0 {
		c = f
		goto f
	}
	goto e
g:
	return
}
func Fn15752(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, k, l, n, o, p, q, f, r, g, b, s, h, i, d, e int32
	var t, u, j int32
	c = 0
	if l0 != 0 {
		e = l0
		goto b
	}
	k = Fn16044(m, 25696244, 10066)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[166]))
	if n == 0 {
		b = c
		goto a
	}
	o = Fn16044(m, 25696252, 10067)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[167]))
	if q == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(f) <= 255 {
		goto d
	}
	g = 0
e:
	b = g
a:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	h = s & 1
	if h != 0 {
		goto f
	}
	i = b
g:
	if b != 0 {
		goto h
	}
	d = i
i:
	if b != 0 {
		e = d
		goto b
	}
	if h == 0 {
		j = c
		goto j
	}
	e = d
b:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	j = base.B2i32(u == 1)
j:
	return j
c:
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[169])))
	g = r
	goto e
f:
	i = 25696076
	goto g
h:
	d = b
	goto i
}
func Fn15760(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, p, e, q, f, b, r, g, d, h, i int32
	c = 0
	j = Fn16044(m, 25696244, 10066)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j == 0 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[166]))
	if l == 0 {
		b = c
		goto a
	}
	n = Fn16044(m, 25696252, 10067)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n == 0 {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[167]))
	if p == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(e) <= 255 {
		goto d
	}
	f = 0
e:
	b = f
a:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[165])))
	if r&1 != 0 {
		goto f
	}
	g = b
g:
	if b != 0 {
		goto h
	}
	d = g
i:
	if l0 == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if l0 != 25696076 {
		goto j
	}
	h = 0
k:
	i = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(i) <= 255 {
		goto l
	}
b:
	return d
c:
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[169])))
	f = q
	goto e
f:
	g = 25696076
	goto g
h:
	d = b
	goto i
j:
	h = l0
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[169]))) = h
	goto b
}
func Fn15765(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, k, l, n, o, p, q, f, r, g, a, s, h, i, d, e int32
	var t, j int32
	c = 0
	if l0 != 0 {
		e = l0
		goto b
	}
	k = Fn16044(m, 25696244, 10066)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		a = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[166]))
	if n == 0 {
		a = c
		goto a
	}
	o = Fn16044(m, 25696252, 10067)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == 0 {
		a = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[167]))
	if q == 0 {
		a = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[168]))
	if uint32(f) <= 255 {
		goto d
	}
	g = 0
e:
	a = g
a:
	s = int32(*(*uint8)(unsafe.Add(b, _consts[165])))
	h = s & 1
	if h != 0 {
		goto f
	}
	i = a
g:
	if a != 0 {
		goto h
	}
	d = i
i:
	if a != 0 {
		e = d
		goto b
	}
	if h == 0 {
		j = c
		goto j
	}
	e = d
b:
	t = *(*int32)(unsafe.Add(b, uint32(e)+160))
	j = t
j:
	return j
c:
	return 0
d:
	r = *(*int32)(unsafe.Add(b, uint32(f<<3)+uint32(_consts[169])))
	g = r
	goto e
f:
	i = 25696076
	goto g
h:
	d = a
	goto i
}
func Fn15771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, g, h, b, i, j, k, l, c, n, o, p, q, r int32
	var s, t, u, v, w int32
	_ = q
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	w = m.G0
	m.G0 = w + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if l2 != 0 {
		goto e
	}
	c = 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	q = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, b, l0, n, o, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.T0[u].(func(*base.Module, int32, int32))(m, b, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = l
	goto f
}
func Fn15858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, d, e, f, h, i, j, k, l, n, o, b int32
	c = 0
	g = m.G0
	d = g - 16
	m.G0 = d
	if l1 != 0 {
		goto c
	}
	e = d + 12
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	f = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = f
	if l0 == f {
		b = c
		goto a
	}
	if l2 == 0 {
		b = c
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if h == 45 {
		b = c
		goto a
	}
	i = Fn27939(m, l0, e, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	k = *(*int32)(unsafe.Add(a, _consts[25]))
	if k != 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		goto f
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	b = base.B2i32(l0 != o)
a:
	m.G0 = d + 16
	return b
c:
	e = l1
	goto d
e:
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n != 0 {
		b = c
		goto a
	}
	goto b
	goto b
}
func Fn15933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, i, j, d, k, l, n, o int32
	if l1 != 0 {
		goto b
	}
	b = 0
c:
	if b == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l3 != h {
		goto e
	}
	if l2 != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	return 1
b:
	b = l0
	goto c
d:
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1488, 8716398)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 15, 786690, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1492, 8716398)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 15, 129, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	goto g
}
func Fn16054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, u, j, f, v, k, b, g, c, w, x, y, d, z int32
	var A, B, C, D, E, F, e, h, G, i, H, l, n, I, o, p int32
	var q, J int32
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = t - u
	if j != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[170]))
	if f == 0 {
		goto b
	}
	if f == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	k = v
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= b {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[170]))
	c = 0
	if g == c {
		d = c
		goto a
	}
	if b < 0 {
		d = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w <= b {
		d = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x+b<<2)))
	d = y
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	q = C
h:
	J = m.G0
	m.G0 = J + 32
	return q
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = j
i:
	q = p
	goto h
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = E
	h = F
j:
	G = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	i = Fn15801(m, G)
	a = m.M
	H = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = Fn15801(m, H)
	a = m.M
	if i != l {
		o = l
		goto k
	}
	n = 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if I != 0 {
		e = e + n
		h = h + n
		goto j
	}
	o = i
k:
	p = i - o
	goto i
e:
	k = -1
	goto f
g:
	return 0
}
func Fn16246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, e, c, h, b, i, j, k, l, n, o, p int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = d<<13 ^ d
	c = int32(uint32(e)>>17) ^ e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c<<5 ^ c
	if c&1 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o + 1
a:
	p = m.G0
	m.G0 = p + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn15737(m, h, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[k].(func(*base.Module, int32))(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn15841(m, b, 8972464, 232)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return
}
func Fn16262(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, o, p int32
	var d int64
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16043(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn16448(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn16448(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d
	Fn15841(m, l0, 8983182, 93)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	return
d:
	Fn15739(m, b, 10310)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15734(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto e
f:
	Fn15739(m, c, 10310)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15734(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto g
}
func Fn16310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, i, d, j, k, l, n, e, o, p, q, r, s int32
	var c int32
	b = 0
	if l1 == b {
		c = b
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f-g) < uint32(l1) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto d
	}
	p = Fn16308(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		c = b
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = r + s
b:
	return c
c:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8981192, 358, 8674246)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 36, 125, d, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8981192, 363, 8674246)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 36, 786691, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn16388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, p, e, b, f, g, h, d, q, r, s, c, t, u, k int32
	var l, n, o int32
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if j == i {
		e = -1
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(j)))
		e = p
	}
	if e <= 0 {
		return 0
	}
	if l1|l2 != 0 {
		b = i
		f = l1
		g = l2
		for {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
			d = 0
			if h == d {
				c = d
			} else {
				if b < 0 {
					c = d
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(h)))
					if q <= b {
						c = d
					} else {
						r = *(*int32)(unsafe.Add(a, uint32(h)+4))
						s = *(*int32)(unsafe.Add(a, uint32(r+b<<2)))
						c = s
					}
				}
			}
			if l1 != 0 {
				t = *(*int32)(unsafe.Add(a, uint32(c)+4))
				*(*int32)(unsafe.Add(a, uint32(f))) = t
			} else {
			}
			if l2 != 0 {
				u = *(*int32)(unsafe.Add(a, uint32(c)+8))
				*(*int32)(unsafe.Add(a, uint32(g))) = u
			} else {
			}
			k = 4
			l = 1
			n = b + l
			if e != n {
				b = n
				f = f + k
				g = g + k
				continue
			}
			break
			break
		}
		o = l
	} else {
		o = 1
	}
	return o
}
func Fn16454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, j, e, k, f, g, h, i, l, d int32
	b = 0
	if l0 == b {
		d = b
	} else {
		if l1 < 0 {
			d = b
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0)))
			if c <= l1 {
				d = b
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				e = j + l1<<2
				k = *(*int32)(unsafe.Add(a, uint32(e)))
				if c-1 != l1 {
					f = (c + (l1 ^ -1)) << 2
					if f != 0 {
						base.MemoryCopy(m, e, e+4, f)
					} else {
					}
					g = *(*int32)(unsafe.Add(a, uint32(l0)))
					h = g
					i = g - 1
				} else {
					h = c
					i = l1
				}
				*(*int32)(unsafe.Add(a, uint32(l0))) = i
				l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.B2i32(l != 0) | base.B2i32(h < 3)
				d = k
			}
		}
	}
	return d
}
func Fn16458(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, l, f, g, h, i, j, k, n, d int32
	b = 0
	if l0 == b {
		d = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		if e == 0 {
			d = b
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			l = *(*int32)(unsafe.Add(a, uint32(c)))
			f = 1
			g = e - f
			if g != 0 {
				h = g << 2
				if h != 0 {
					base.MemoryCopy(m, c, c+4, h)
				} else {
				}
				i = *(*int32)(unsafe.Add(a, uint32(l0)))
				j = base.B2i32(i < 3)
				k = i - 1
			} else {
				j = f
				k = b
			}
			*(*int32)(unsafe.Add(a, uint32(l0))) = k
			n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j | base.B2i32(n != 0)
			d = l
		}
	}
	return d
}
func Fn16470(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b == 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	d = f
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 0 {
		goto g
	}
	if e != 0 {
		c = 0
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto h
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+28))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	c = s
b:
	return base.B2i32(c != 0)
e:
	d = -1
	goto f
g:
	Fn16448(m, e)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		goto a
	}
d:
	return 0
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+84))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 0 {
		c = l
		goto b
	}
	goto c
	goto c
}
func Fn16563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, h, o, c, g, d, e, i, p, j, q, f, r, s, t int32
	var k, u, v, l int32
	_ = s
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if o != 0 {
		goto b
	}
	l = l2
c:
	m.G0 = b + 16
	return l
b:
	c = h
	g = -1
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != g {
		goto e
	}
	k = g
f:
	u = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if u != 0 {
		c = c + 12
		g = k
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = v
	goto c
e:
	e = 0
	if d < e {
		f = e
		goto a
	}
	if l1 == 0 {
		f = e
		goto a
	}
	i = int32(uint32(d) >> 3)
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p <= i {
		f = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		f = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j+i))))
	f = base.B2i32(q&int32(base.Ui32(int32(128))>>(uint(d&7)%32)) != 0)
a:
	if f != 0 {
		goto g
	}
h:
	k = d
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(c+4)))
	s = Fn16786(m, r, 0, b+12)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto h
	}
	return 0
}
func Fn16699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	n := m.M
	var c, d, e, j, a, b, f, g, h, k, l, i int32
	c = 0
	if l2 == c {
		i = c
		goto a
	}
	d = l0
	e = l1
	j = l2
b:
	a = int32(*(*uint8)(unsafe.Add(n, uint32(d))))
	b = int32(*(*uint8)(unsafe.Add(n, uint32(e))))
	if a != b {
		goto c
	}
d:
	h = 1
	k = j - h
	if k != 0 {
		d = d + h
		e = e + h
		j = k
		goto b
	}
	i = c
a:
	return i
e:
	if uint32(f) < uint32(g) {
		goto f
	}
	l = 1
g:
	i = l
	goto a
c:
	if uint32((a-65)&255) < 26 {
		goto h
	}
	f = a
i:
	if uint32((b-65)&255) < 26 {
		goto j
	}
	g = b
k:
	if f != g {
		goto e
	}
	goto d
h:
	f = a | 32
	goto i
j:
	g = b | 32
	goto k
f:
	l = -1
	goto g
}
func Fn16727(m *base.Module, l0 int32) int32 {
	d := m.M
	var f, h, i, a, g, j, b, k, e, l, c int32
	_ = k
	f = 0
	h = Fn16721(m, l0)
	d = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	if h == 0 {
		c = f
		goto a
	}
	a = *(*int32)(unsafe.Add(d, uint32(l0)+132))
	g = a & 2
	if g != 0 {
		goto d
	}
e:
	if a&1 != 0 {
		goto f
	}
	b = 8256
	k = base.B2i32(a&b == b)
	if a&b == b {
		goto g
	}
	e = 4
h:
	if a&b == b {
		c = e
		goto a
	}
	if g != 0 {
		c = e
		goto a
	}
	if a&8 != 0 {
		goto i
	}
b:
	c = 0
a:
	return c
c:
	return 0
d:
	j = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+136)))
	if j&4 == 0 {
		c = f
		goto a
	}
	goto e
f:
	return int32(uint32(a)>>4) & 1
g:
	e = 3
	goto h
i:
	l = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+144)))
	if l&7 != 0 {
		c = 5
		goto a
	}
	goto b
	goto b
}
func Fn16739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var a, f, g, b, h, c, i, d int32
	_ = h
	if l2 == 0 {
		goto c
	}
	a = *(*int32)(unsafe.Add(e, uint32(l1)+132))
	f = a & 2
	if f != 0 {
		goto d
	}
e:
	if a&1 != 0 {
		goto f
	}
	b = 8256
	h = base.B2i32(a&b == b)
	if a&b == b {
		goto g
	}
	c = 4
h:
	if a&b == b {
		d = c
		goto a
	}
	if f != 0 {
		d = c
		goto a
	}
	if a&8 == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(l1)+144)))
	if i&7 == 0 {
		goto b
	}
	return 5
c:
	return 1
a:
	return d
b:
	d = 0
	goto a
d:
	g = int32(*(*uint8)(unsafe.Add(e, uint32(l1)+136)))
	if g&4 == 0 {
		goto b
	}
	goto e
f:
	return int32(uint32(a)>>4) & 1
g:
	c = 3
	goto h
}
func Fn16793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, f, b, g, c, d, h, i, e, j, k, l, n, o, p, q int32
	_ = o
	if l1 == 0 {
		goto b
	}
	a = Fn14035(m, l1, 0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	b = Fn16790(m, a)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	c = 524322
	d = 191
e:
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8980752, d, 9059826)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 34, c, e, e)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14339(m, a)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
b:
	return
d:
	Fn14339(m, a)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn27955(m, b)
	o = Fn16787(m, l0, b, n, l2)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15841(m, b, 8980752, 262)
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
c:
	c = 524301
	d = 189
	goto e
}
func Fn16826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, c, e, h, d, i, j, k, l, n, o, f, b, p int32
	g = m.G0
	c = g - 32
	m.G0 = c
	e = Fn15034(m, l1, 9201853, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = 0
	i = Fn16986(m, l0, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if l3 != 0 {
		goto c
	}
d:
	if i < 0 {
		b = d
		goto a
	}
	if e == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = Fn15032(m, k, l, c, 0, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if l3 == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	b = f
a:
	Fn15012(m, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = c + 32
		return b
	}
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto d
}
func Fn16839(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, q, r, j, c, e, s, t, u, d, k, h, i, f, v, w int32
	var x, g, y, l, n, z, o, A, p int32
	a = Fn16443(m, l0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if a == 0 {
		goto d
	}
	if a == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)))
	j = r
f:
	if 0 < j {
		goto g
	}
h:
	return a
d:
	return 0
a:
	return 0
e:
	j = -1
	goto f
g:
	c = 0
i:
	e = 0
	if a == e {
		d = e
		goto b
	}
	if c < 0 {
		d = e
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(a)))
	if s <= c {
		d = e
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(a)+4))
	u = *(*int32)(unsafe.Add(b, uint32(t+c<<2)))
	d = u
b:
	k = *(*int32)(unsafe.Add(b, uint32(d)+112))
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = k + 1
	if base.B2i32(0 < k) == 0 {
		goto j
	}
	o = c + 1
	if a == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(b, uint32(a)))
	p = A
l:
	if o < p {
		c = o
		goto i
	}
	goto h
j:
	if c != 0 {
		goto m
	}
n:
	Fn16448(m, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
m:
	h = c + 1
o:
	i = h - 2
	f = 0
	if a == f {
		g = f
		goto c
	}
	if i < 0 {
		g = f
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)))
	if v <= i {
		g = f
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(a)+4))
	x = *(*int32)(unsafe.Add(b, uint32(w+i<<2)))
	g = x
c:
	Fn17028(m, g)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 1
	n = h - l
	if l < n {
		h = n
		goto o
	}
	goto n
k:
	p = -1
	goto l
}
func Fn17058(m *base.Module) int32 {
	b := m.M
	var a, e, c, f, d int32
	a = Fn14259(m, 1049, 8599381)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 10780
	c = 0
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 10781
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 10782
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 10783
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 10784
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 10785
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 10786
	d = a
c:
	return d
b:
	Fn14260(m, a)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		d = 0
		goto c
	}
a:
	return 0
}
func Fn17244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, b, l, n, o, p, q, r, s, c int32
	var d, t int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	h = g | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(h)
	if l1 != 0 {
		goto c
	}
d:
	r = Fn17245(m, l0, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
e:
	d = c
f:
	t = m.G0
	m.G0 = t + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != l2 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		c = 0
		goto e
	}
	goto d
g:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8974678, 91, 8473887)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 105, b, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = 0
		goto f
	}
a:
	return 0
}
func Fn17246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, b, l, n, o, p, q, r, s, c int32
	var d, t int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	h = g & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(h)
	if l1 != 0 {
		goto c
	}
d:
	r = Fn17245(m, l0, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
e:
	d = c
f:
	t = m.G0
	m.G0 = t + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != l2 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		c = 0
		goto e
	}
	goto d
g:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8974678, 91, 8473887)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 105, b, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = 0
		goto f
	}
a:
	return 0
}
func Fn17247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, f, g, h, i, c, j, k, l, n, o, d, e, p int32
	b = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < b {
		goto c
	}
	if l1 == 0 {
		goto b
	}
	if uint32(l5) <= uint32(l3) {
		goto b
	}
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8974678, 123, 8606978)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 106, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
d:
	p = m.G0
	m.G0 = p + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 < n {
		goto e
	}
	d = b
f:
	e = d
	goto d
a:
	return 0
e:
	if l2 != 0 {
		goto g
	}
h:
	d = 1
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l5
	goto h
}
func Fn17474(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[171]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(e)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[171]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[171]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(i)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[171]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[171]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[171]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[171]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(r)
	return
}
func Fn17660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, d, e, f, c, l, n, o, g, p, q, r int32
	_ = q
	h = m.G0
	b = h - 32
	m.G0 = b
	i = Fn15874(m, b+4, l2, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
d:
	m.G0 = b + 32
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto e
	}
f:
	q = Fn15880(m, b+4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
e:
	if l1 == 261888 {
		goto g
	}
	d = 11376
h:
	e = 0
	f = e
	c = e
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l+c, b+4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto j
	}
b:
	goto f
g:
	d = 11375
	goto h
j:
	g = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(p) {
		f = g
		c = c + 1024
		goto i
	}
	goto b
	goto b
}
func Fn17665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, e, d, f int32
	g = m.G0
	b = g - 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = base.B2i32(uint32(l0) < 15)
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == 0 {
		return 0
	}
	c = int32(uint32(l0*13109)>>16)*-5 + l0
	e = 2 - c
	d = e & (c - 8380420) >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	f = d ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = f&e | d&(8380419-c)
	return 1
}
func Fn17883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, i, j, e int32
	_, _ = i, j
	b = Fn15839(m, 112, 8982681, 484)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = 0
c:
	return e
a:
	return 0
b:
	c = Fn15838(m, 216, 8982681, 490)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 216
		d = 32
		base.MemoryFill(m, b+d, int32(0), int32(76))
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 6620516960021240235
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = -7276294671082564993
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = -6534734903820487822
		*(*int64)(unsafe.Add(a, uint32(b))) = -4942790177982912921
		i = Fn17712(m, b, l1, l2)
		a = m.M
		j = Fn17712(m, b, 23647216, 64-l2)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 112
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		e = 1
		goto c
	}
	Fn15841(m, b, 8982681, 491)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
}
func Fn18094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, b, c, d, h, i, j, e, k, l, n, o, p, q, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = m.T0[l5].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+12, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d <= 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn14242(m, l0, l, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, p, 8972491, 396)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = base.B2i32(0 < n)
c:
	m.G0 = b + 16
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
	Fn14960(m, 8972491, 391, 8634715)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524345, e, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = c
	goto c
}
func Fn18128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1544, 8856309)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1544, 8856309)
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
	f = Fn18097(m, l0, l1, l2, 6, 9010644, 11808, 11821, l5, l6, 11810, 11811)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1545, 8860770)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1545, 8860770)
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
	f = Fn18097(m, l0, l1, l2, 6, 9010644, 11808, 11822, l5, l6, 11810, 11811)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1546, 8857608)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1546, 8857608)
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
	f = Fn18097(m, l0, l1, l2, 6, 9010644, 11808, 11823, l5, l6, 11810, 11811)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1547, 8862069)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1547, 8862069)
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
	f = Fn18097(m, l0, l1, l2, 6, 9010644, 11808, 11824, l5, l6, 11810, 11811)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&2 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1548, 8858886)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1548, 8858886)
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
	f = Fn18097(m, l0, l1, l2, 6, 9011309, 11808, 11825, l5, l6, 11810, 11812)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&2 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1549, 8863347)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1549, 8863347)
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
	f = Fn18097(m, l0, l1, l2, 6, 9011309, 11808, 11826, l5, l6, 11810, 11812)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1550, 8855504)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1550, 8855504)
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
	f = Fn18097(m, l0, l1, l2, 912, 9010566, 11808, 11821, l5, l6, 11810, 11811)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1551, 8859965)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1551, 8859965)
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
	f = Fn18097(m, l0, l1, l2, 912, 9010566, 11808, 11822, l5, l6, 11810, 11811)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1552, 8856938)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1552, 8856938)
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
	f = Fn18097(m, l0, l1, l2, 912, 9010566, 11808, 11823, l5, l6, 11810, 11811)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1553, 8861399)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1553, 8861399)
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
	f = Fn18097(m, l0, l1, l2, 912, 9010566, 11808, 11824, l5, l6, 11810, 11811)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&2 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1554, 8858126)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1554, 8858126)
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
	f = Fn18097(m, l0, l1, l2, 912, 9011256, 11808, 11825, l5, l6, 11810, 11812)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&2 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1555, 8862587)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1555, 8862587)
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
	f = Fn18097(m, l0, l1, l2, 912, 9011256, 11808, 11826, l5, l6, 11810, 11812)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1557, 8855888)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1557, 8855888)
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
	f = Fn18097(m, l0, l1, l2, 28, 9010592, 11827, 11821, l5, l6, 11828, 11829)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1558, 8860349)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1558, 8860349)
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
	f = Fn18097(m, l0, l1, l2, 28, 9010592, 11827, 11822, l5, l6, 11828, 11829)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1559, 8857259)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1559, 8857259)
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
	f = Fn18097(m, l0, l1, l2, 28, 9010592, 11827, 11823, l5, l6, 11828, 11829)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1560, 8861720)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1560, 8861720)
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
	f = Fn18097(m, l0, l1, l2, 28, 9010592, 11827, 11824, l5, l6, 11828, 11829)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&2 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1561, 8858489)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1561, 8858489)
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
	f = Fn18097(m, l0, l1, l2, 28, 9011281, 11827, 11825, l5, l6, 11828, 11830)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&2 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1562, 8862950)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1562, 8862950)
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
	f = Fn18097(m, l0, l1, l2, 28, 9011281, 11827, 11826, l5, l6, 11828, 11830)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1563, 8855462)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1563, 8855462)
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
	f = Fn18097(m, l0, l1, l2, 920, 9010586, 11827, 11821, l5, l6, 11828, 11829)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1564, 8859923)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1564, 8859923)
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
	f = Fn18097(m, l0, l1, l2, 920, 9010586, 11827, 11822, l5, l6, 11828, 11829)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1565, 8856905)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1565, 8856905)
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
	f = Fn18097(m, l0, l1, l2, 920, 9010586, 11827, 11823, l5, l6, 11828, 11829)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1566, 8861366)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1566, 8861366)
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
	f = Fn18097(m, l0, l1, l2, 920, 9010586, 11827, 11824, l5, l6, 11828, 11829)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&2 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1567, 8858087)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1567, 8858087)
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
	f = Fn18097(m, l0, l1, l2, 920, 9011275, 11827, 11825, l5, l6, 11828, 11830)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var c, d, a, e, f, g, h, i, b, j int32
	if l3 != 0 {
		goto b
	}
	if l4&2 != 0 {
		goto c
	}
	Fn14959(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1568, 8862548)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 524550, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1568, 8862548)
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
	f = Fn18097(m, l0, l1, l2, 920, 9011275, 11827, 11826, l5, l6, 11828, 11830)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
}
func Fn18522(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, i, d int32
	b = Fn15839(m, 104, 8988498, 954)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = i
d:
	base.MemoryFill(m, b, int32(0), int32(104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 19
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 34359738371
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	return b
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8988498, 956, 8424941)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 786688, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
c:
	d = 0
	goto d
}
func Fn18531(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, i, d int32
	b = Fn15839(m, 104, 8988498, 935)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = i
d:
	base.MemoryFill(m, b, int32(0), int32(104))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 19
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 34359738371
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	return b
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8988498, 937, 8425118)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 786688, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
c:
	d = 0
	goto d
}
func Fn18532(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, i, d int32
	b = Fn15839(m, 104, 8988498, 973)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = i
d:
	base.MemoryFill(m, b, int32(0), int32(104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 19
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 34359738371
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	return b
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8988498, 975, 8425081)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 786688, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
c:
	d = 0
	goto d
}
func Fn18563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, j, k, l, d, e, f, g, h, n, o, i, p, q, b int32
	c = 0
	j = Fn18564(m, l0, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if l == 0 {
		goto c
	}
d:
	i = 0
	p = Fn19188(m, l0, l1, l2, i, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	b = p
a:
	return b
b:
	return 0
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if d == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if e == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if f == 0 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if g == 0 {
		b = c
		goto a
	}
	h = 0
	n = Fn19186(m, l0, d, e, f, g, h, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 1
	goto d
}
func Fn18586(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, d, b, j, k, e, c, f, l, g, n, o, p, h int32
	i = m.G0
	d = i - 32
	m.G0 = d
	b = Fn15839(m, 48, 8988538, 108)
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
	m.G0 = d + 32
	return h
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	if l0 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = k
f:
	c = d + 12
	f = 9201853
	l = Fn27955(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8445505
	g = b + 32
	n = Fn17074(m, g, d+12, 0, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2048
	h = b
	goto d
e:
	e = 0
	goto f
g:
	Fn17071(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18606(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, b, 8975237, 86)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn15012(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15841(m, f, 8975237, 97)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15843(m, h, i, 8975237, 99)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 1074790400
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	Fn15841(m, l0, 8975237, 89)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
a:
	return
}
func Fn18626(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	var b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn17068(m, l0+4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15843(m, e, f, 8984005, 134)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15843(m, h, i, 8984005, 135)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15843(m, k, l, 8984005, 136)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		b = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
a:
	return
}
func Fn18635(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	var b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn17071(m, l0+4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15843(m, e, f, 8984127, 98)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15843(m, h, i, 8984127, 99)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15843(m, k, l, 8984127, 100)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		b = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
a:
	return
}
func Fn18698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, h, d, i, j, k, e, l, b, n, o, p, q, r, s int32
	var t, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn14801(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = base.I32_div_s(g+7, int32(8))
	if base.B2i32(l4 == d)&base.B2i32(uint32(d) <= uint32(l3)) == 0 {
		goto c
	}
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	b = Fn14312(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		c = e
		goto b
	}
	o = Fn14767(m, l1, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14316(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		c = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = Fn14784(m, l2, l4, r, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = base.B2i32(0 < s)
b:
	return c
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8980145, 523, 8695103)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14961(m, 57, 142, 8890505, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn18820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, c, a, f, g, h, i, d, j, k int32
	if l0 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = e
e:
	if l1&135 == 0 {
		goto b
	}
	a = Fn15839(m, 80, 8975940, 996)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = l1
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	g = Fn18794(m, a, l2)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+4))
	if i != 0 {
		goto f
	}
	d = Fn15852(m, 9189227, 8975940, 1019)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	if d == 0 {
		goto c
	}
	return a
d:
	c = 0
	goto e
b:
	return 0
a:
	return 0
c:
	Fn18795(m, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
f:
	return a
}
func Fn18979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, d, b, f, c, g, h, i, j, k, l, n, o int32
	if l0 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = e
e:
	if l1&3 != 0 {
		goto f
	}
g:
	return 0
d:
	d = 0
	goto e
f:
	b = Fn15839(m, 64, 8975985, 523)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
b:
	Fn15841(m, b, 8975985, 543)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto g
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	c = Fn14340(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto c
	}
	h = Fn14348(m, c, 65537)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2048
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	j = Fn18980(m, b, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		return b
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn14339(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, i, b, j, f, g, k, l, n, h, o, p, d, q, r, e int32
	c = 0
	i = m.G0
	b = i - 80
	m.G0 = b
	if l0 == c {
		e = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if j&1 != 0 {
		e = c
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if g == f {
		d = c
		goto b
	}
	if l1 != 0 {
		goto d
	}
	h = 0
e:
	o = Fn19236(m, l0, l1, l2, l3, b+16, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	d = o
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	r = q | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(r)
	e = d
a:
	m.G0 = b + 80
	return e
d:
	k = Fn15025(m, g, b+16, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		d = c
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = n
	goto e
c:
	return 0
}
func Fn19311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, i, b, j, f, g, k, l, n, h, o, p, d, q, r, e int32
	c = 0
	i = m.G0
	b = i - 80
	m.G0 = b
	if l0 == c {
		e = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if j&1 != 0 {
		e = c
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if g == f {
		d = c
		goto b
	}
	if l1 != 0 {
		goto d
	}
	h = 0
e:
	o = Fn19303(m, l0, l1, l2, l3, b+16, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	d = o
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	r = q | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(r)
	e = d
a:
	m.G0 = b + 80
	return e
d:
	k = Fn15025(m, g, b+16, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		d = c
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = n
	goto e
c:
	return 0
}
func Fn19417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, f, j, k, g, e, l, n, o, c, h, p, q, d int32
	b = 0
	if l0 == b {
		d = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if i != 0 {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if f == 0 {
		goto c
	}
	h = f
d:
	p = Fn15023(m, h, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = p
a:
	return d
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	g = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == g {
		c = g
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = Fn17681(m, l, e+48, j, 0, l0+8, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = n
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = c
	if c == 0 {
		d = b
		goto a
	}
	h = c
	goto d
b:
	return 0
}
func Fn19606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, b, i, c, j, e, k, l, n, o, p, q, f, r, s, t int32
	var d, u, v, w, g int32
	_, _, _ = k, p, s
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn17066(m, i, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if c != 0 {
		goto c
	}
	g = e
d:
	m.G0 = b + 16
	return g
a:
	return 0
c:
	k = Fn14963(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn14478(m, c, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn14964(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 <= n {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto b
	}
	Fn14433(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
b:
	s = Fn14230(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = Fn19607(m, l0, d, d, d, u, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
	goto d
}
func Fn19885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, b, f, g, h, k, l, c, i, j, n, o int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if 0 < l2 {
		goto d
	}
e:
	return 0
b:
	if l1 != 0 {
		goto f
	}
	e = 0
g:
	return e
f:
	e = -1
	goto g
c:
	return 1
a:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[172]))))
	return j - o
d:
	d = l0
	b = l1
	f = l2 + 1
h:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if g == 0 {
		goto i
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[172]))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[172]))))
	if h != l {
		j = h
		goto a
	}
	c = 1
	i = f - c
	if uint32(c) < uint32(i) {
		d = d + c
		b = b + c
		f = i
		goto h
	}
	goto e
i:
	j = 0
	goto a
}
func Fn19916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, b, i, e, j, f, g, k, l int32
	c = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if base.B2i32(d == c)&base.B2i32(l1 != 3082) == c {
		if d&255 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			if h != 0 {
			} else {
				b = 0
				*(*int32)(unsafe.Add(a, uint32(l0)+296)) = b
				*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(b)
				i = *(*int32)(unsafe.Add(a, uint32(l0)+304))
				e = i - 1
				*(*int32)(unsafe.Add(a, uint32(l0)+304)) = e
				if e != 0 {
					f = b
				} else {
					j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
					f = j
				}
				*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(f)
			}
		}
		g = 7
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
		Fn19925(m, l0, g)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		return 7
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	return l & l1
}
func Fn19925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, k, c, d, e, l, n, f, o int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if b == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if i&144 != 0 {
		goto d
	}
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(k)
a:
	if l1 == 3082 {
		goto b
	}
	if l1&251 != 10 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if d != 0 {
		goto e
	}
	f = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
b:
	o = m.G0
	m.G0 = o + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn19922(m, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
g:
	return
e:
	e = 0
	l = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, c, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	f = l
	goto f
}
func Fn19984(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, d, i, e, j, k, f, l, n, o, p, q, r, b int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = g + h
	if d <= c {
		goto b
	}
	e = d
c:
	j = Fn19918(m, l0, e, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if j != 0 {
		b = 7
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + p
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	r = q & 63999
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(r)
	b = 0
a:
	return b
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if i&16 == 0 {
		b = c
		goto a
	}
	e = 1
	goto c
d:
	return 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, l+n, int32(0), f)
	goto f
}
func Fn19990(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, h, i, c int64
	var d, j, k, g, b, l, n, o, p int32
	var e float64
	_ = p
	f = 0
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if d&36 != 0 {
		h = *(*int64)(unsafe.Add(a, uint32(l0)))
		return h
	}
	if d&8 != 0 {
		e = *(*float64)(unsafe.Add(a, uint32(l0)))
		if base.F64_lt(e, float64(-9.223372036854775e+18)) != 0 {
			return int64(-9223372036854775807 - 1)
		}
		if base.F64_gt(e, float64(9.223372036854775e+18)) != 0 {
			return 9223372036854775807
		}
		return base.I64_trunc_sat_f64_s(e)
	}
	if d&18 == 0 {
		c = f
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if j == 0 {
			c = f
		} else {
			k = m.G0
			g = 16
			b = k - g
			m.G0 = b
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
			l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
			p = Fn20042(m, l, b+8, n, o)
			a = m.M
			i = *(*int64)(unsafe.Add(a, uint32(b)+8))
			m.G0 = b + g
			c = i
		}
	}
	return c
}
func Fn20108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.M
	var c, d, u, n, a, e, v, o, b, h, i, j, k, p, q, r int32
	var l, s, f, t int32
	c = 0
	if l1 == c {
		a = c
		goto a
	}
	d = l1
d:
	u = int32(*(*uint8)(unsafe.Add(g, uint32(l2-1+d))))
	if u != 32 {
		a = d
		goto a
	}
	n = d - 1
	if n != 0 {
		d = n
		goto d
	}
	a = 0
a:
	if l3 == 0 {
		b = c
		goto b
	}
	e = l3
e:
	v = int32(*(*uint8)(unsafe.Add(g, uint32(l4-1+e))))
	if v != 32 {
		goto f
	}
	o = e - 1
	if o != 0 {
		e = o
		goto e
	}
	b = c
b:
	if a < b {
		goto g
	}
	h = b
h:
	i = 0
	if h == i {
		f = i
		goto c
	}
	j = l2
	k = l4
	p = h
i:
	q = int32(*(*uint8)(unsafe.Add(g, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(g, uint32(k))))
	if q == r {
		goto j
	}
	f = q - r
c:
	if f != 0 {
		goto k
	}
	t = a - b
l:
	return t
f:
	b = e
	goto b
g:
	h = a
	goto h
j:
	l = 1
	s = p - l
	if s != 0 {
		j = j + l
		k = k + l
		p = s
		goto i
	}
	f = i
	goto c
k:
	t = f
	goto l
}
func Fn20249(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, e, i, j, f, k, c, d int32
	var l int64
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	e = Fn20282(m, h, l, 0, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j != 0 {
		goto c
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(c)
	d = c
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 91685
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	f = 11
	Fn19851(m, f, 9005116, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn20392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, j, k, l, d, n, g, e, f, o, p, h, b int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if i != 0 {
		b = 0
		goto a
	}
	c = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 100
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = n + l1
	if uint32(g) <= uint32(d) {
		goto b
	}
	e = g + d
c:
	f = Fn19876(m, l, base.I64_extend_i32_u(e))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		b = c
		goto a
	}
	base.MemoryCopy(m, f, k, h)
	b = c
a:
	return b
b:
	e = d
	goto c
d:
	return 0
e:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(p)
	return 0
}
func Fn20496(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, e, b, k, d, l, n, f, o, c int32
	_ = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h+l1<<4)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = j + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k <= d {
		l = Fn20060(m, b, 102, l1, 1, e)
		a = m.M
		n = m.ExcPending
		if n != 0 {
			return
		}
		return
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d + f
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = o + d*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 102
	return
}
func Fn20503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, i, e, j, f, k, l, n, o, p, d int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if h == 0 {
		goto b
	}
c:
	e = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j != 157 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+181)))
	if l != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	Fn19917(m, f, 8548544, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	d = 2
a:
	m.G0 = b + 16
	return d
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i | 1073741824
	goto c
d:
	n = 122
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	d = e
	goto a
e:
	return 0
}
func Fn20505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, f, i, j, k, l, e, n, g, h, o, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if f == c {
		b = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if i != 0 {
		b = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if j != 0 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+368))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	e = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, k, l1, l2, l3, l4, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if e == 1 {
		goto c
	}
	if e&-3 == 0 {
		b = e
		goto a
	}
	g = 1
	h = 8651362
d:
	Fn19917(m, l0, h, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	b = 1
a:
	return b
b:
	return 0
c:
	g = 23
	h = 8893576
	goto d
}
func Fn20548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, d, i, e, f, g int32
	if l1 == 1 {
		b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
		if b == 0 {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			c = h + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
			return c
		}
		d = b - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(d)
		i = *(*int32)(unsafe.Add(a, uint32(l0+d&255<<2)+136))
		return i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 <= e {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e - l1
		f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f + l1
		return f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g + l1
	return g + 1
}
func Fn20609(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var g, b, h, e, i, j, c, k, f, l, n, o, d int32
	_, _ = i, l
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19876(m, g, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	e = 0
	i = Fn20477(m, l0, 74, e, 1, e, b, -14)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k <= c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = o + c*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967382
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = l1
	goto c
d:
	f = 1
	l = Fn20060(m, l0, 86, f, f, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
}
func Fn20630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var d, a, e, c, f, g, h int32
	d = m.G0
	a = d - 48
	m.G0 = a
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+27)))
	c = 32
	f = e | c
	*(*uint16)(unsafe.Add(b, uint32(l0)+27)) = uint16(f)
	*(*int32)(unsafe.Add(b, uint32(a+c))) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l3
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1
	Fn20495(m, l0, 9294054, a+16)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
b:
	m.G0 = a + 48
	return
a:
	return
c:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l3
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	Fn20495(m, l0, 9294229, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, c, d, h, i, j, k, l, e int32
	_ = j
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == h {
		e = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	j = Fn20504(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l & -1073741825
	e = 1
a:
	m.G0 = b + 16
	return e
b:
	return 0
}
func Fn20727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, i, e, f, g, j, k, l, n, h, o, p, c int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if d == b {
		c = b
	} else {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		e = i - 169
		if int32(1)<<(uint(e)%32)&1027 != 0 {
			f = base.B2i32(uint32(e) <= 10)
		} else {
			f = 0
		}
		if f != 0 {
			c = b
		} else {
			g = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
			j = *(*int32)(unsafe.Add(a, uint32(d)+28))
			if j <= g {
				c = b
			} else {
				k = 170
				*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(k)
				l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l & -532993
				n = *(*int32)(unsafe.Add(a, uint32(d)+24))
				h = n + g*20
				o = *(*int32)(unsafe.Add(a, uint32(h)+8))
				*(*int32)(unsafe.Add(a, uint32(l1)+28)) = o
				p = *(*int32)(unsafe.Add(a, uint32(h)+12))
				*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(p)
				c = 1
			}
		}
	}
	return c
}
func Fn20878(m *base.Module, l0 int32) {
	a := m.M
	var e, h, i, j, k, b, c, l, n, o int32
	var f, p, g, d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(e)+16)))
	if 0 <= h {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = k
b:
	if b != 0 {
		goto c
	}
d:
	return
a:
	i = Fn20016(m, l0, 24)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		b = i
		goto b
	}
e:
	return
c:
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto f
	}
	d = f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if l&144 != 0 {
		goto h
	}
	o = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	g = f + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	d = g
	goto g
h:
	Fn19920(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	return
}
func Fn21193(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_, _ = k, n
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	r = m.G0
	m.G0 = r + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, _consts[173]))
	if g != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, _consts[175]))
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[e].(func(*base.Module, int32))(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto f
	}
a:
	return
g:
	h = *(*int32)(unsafe.Add(a, _consts[174]))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 25702016
	l = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, _consts[176])) = l - i
	n = 25702052
	o = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, _consts[177])) = o - 1
	goto h
}
func Fn21262(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_, _, _ = f, l, o
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	Fn21263(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Fn19911(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[173]))
	if h != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[175]))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = m.G0
	m.G0 = s + 32
	return 0
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	i = *(*int32)(unsafe.Add(a, _consts[174]))
	j = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 25702016
	n = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, _consts[176])) = n - j
	o = 25702052
	p = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, _consts[177])) = p - 1
	goto d
}
func Fn21285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, d, b, i, j, e, k, l, n, f, o, p, c, q int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if d&1 == 0 {
		goto c
	}
d:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(p)
	c = 0
a:
	q = m.G0
	m.G0 = q + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto e
	}
	f = d
f:
	o = f | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(o)
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, b, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	if e != 0 {
		c = e
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l != 1 {
		c = 0
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	f = n
	goto f
g:
	return 0
}
func Fn21298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, g, h, c, b, i, d, j, k, l, n, o, e, p int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h+l1<<2+192)))
	if c != 0 {
		goto c
	}
d:
	Fn21447(m, l0, 8907357, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	e = 2
e:
	p = m.G0
	m.G0 = p + 32
	return e
b:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+32))
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b, l0, l2, l3, l4, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
	goto e
c:
	b = c
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if i&1 != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		b = d
		goto g
	}
	goto d
a:
	return 0
}
func Fn21307(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, l, e, f, n, o, g, h, c, p, i, j, q, r, k int32
	_, _ = n, q
	d = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if d != 0 {
		goto b
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	if h != 0 {
		goto d
	}
e:
	return
b:
	b = d
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if e != 14560 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g != 0 {
		b = g
		goto f
	}
	goto c
g:
	f = 0
	n = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, l0, 256, f, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto h
	}
i:
	return
d:
	c = h
j:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if i != 14560 {
		goto k
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k != 0 {
		c = k
		goto j
	}
	goto e
k:
	j = 0
	q = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, l0, 256, j, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	goto a
	goto a
}
func Fn21452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f, g, h, i, j, k, l, n int32
	d = m.G0
	b = d - 16
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if e&8 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if c != 0 {
		goto b
	}
	if l1 == 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	Fn21451(m, l0, i, k, l, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
a:
	m.G0 = b + 16
	return
b:
	if l1 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < f {
		goto c
	}
	goto a
d:
	return
}
func Fn21498(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, c, f, n, o, g, e, p, q, r, h, i, j, s, t int32
	var k, u, v, w, b int32
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == d {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+36))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o&-1073741821 == 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if g != 0 {
		goto c
	}
d:
	i = 0
e:
	if i != 0 {
		b = d
		goto a
	}
	j = Fn21821(m, c+12, l0, 23802428, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if j != 0 {
		b = j
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = Fn21824(m, l0, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if k == 0 {
		b = 0
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn21822(m, l0, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = k
a:
	m.G0 = c + 16
	return b
c:
	e = g
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Fn27948(m, 8489498, q)
	a = m.M
	if r == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h != 0 {
		e = h
		goto f
	}
	goto d
g:
	i = e
	goto e
b:
	return 0
}
func Fn21502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, d, h, i, c int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[178]))) = 14625
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[179]))) = 14626
	f = Fn13290(m, l1+16408)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 1
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[180])))
	if d != 0 {
		goto d
	}
	Fn21447(m, l0, 9221605, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 61
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn21447(m, l0, 8573175, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 61
	goto b
}
func Fn21508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, d, h, i, c int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[178]))) = 14625
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[179]))) = 14626
	f = Fn13289(m, l1+16408, 47)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 4
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[180])))
	if d != 0 {
		goto d
	}
	Fn21447(m, l0, 9221605, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 61
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn21447(m, l0, 8573175, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 61
	goto b
}
func Fn21534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, e, f, i, d, j, c int32
	b = 0
	g = Fn27941(m, l1, b, l2)
	a = m.M
	if g != 0 {
		d = 8616272
		goto b
	}
	if uint32(l2) < 3 {
		goto c
	}
	h = Fn27941(m, l1, 13, l2-2)
	a = m.M
	if h == 0 {
		goto c
	}
	d = 8616291
b:
	Fn21447(m, l0, d, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	c = 8
a:
	return c
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if e < 2 {
		c = b
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(base.B2i32(f != 32)&base.B2i32(f != 9) == 0)&base.B2i32(e != 2) != 0 {
		c = b
		goto a
	}
	i = Fn27941(m, l1, 58, l2)
	a = m.M
	if i != 0 {
		c = b
		goto a
	}
	d = 8644274
	goto b
d:
	return 0
}
func Fn21566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, h, d, i, j, e, c, k, l, n, o, b, p int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto b
	}
	switch l2 - 11 {
	case 0:
		goto c
	default:
	case 4:
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+52))
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, l1, l2, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	b = n
a:
	p = m.G0
	m.G0 = p + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	b = e
	goto a
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	b = 0
	goto a
e:
	b = 48
	goto a
f:
	return 0
}
func Fn21626(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c != 0 {
		goto d
	}
e:
	Fn21570(m, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, _consts[181]))
	m.T0[h].(func(*base.Module, int32))(m, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, _consts[181]))
	m.T0[k].(func(*base.Module, int32))(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	o = *(*int32)(unsafe.Add(a, _consts[181]))
	m.T0[o].(func(*base.Module, int32))(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.T0[c].(func(*base.Module, int32))(m, d)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
		goto e
	}
a:
	return
}
func Fn21652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, c, k, l, f, n, h, o, p, q, d, i, g, e, r int32
	var s, t int32
	b = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	k = Fn21334(m, c+8, l0, 6, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if l0 == 0 {
		d = b
		goto b
	}
	if k == 0 {
		d = b
		goto b
	}
	f = l0 + 116
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		d = b
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn21569(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q & 2147483647
	d = o + 16
b:
	i = c + 8
	g = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if g == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	if e == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r != 764702 {
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	if uint32(s) < uint32(g) {
		goto a
	}
	t = g - 1
	*(*uint16)(unsafe.Add(a, uint32(e)+84)) = uint16(t)
a:
	m.G0 = c + 16
	return d
c:
	return 0
}
func Fn21736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, b, d, v, w, x, y, h, i, j, k, l, n, e, o, p int32
	var f, q, c int32
	var r, g, s, z, t, A int64
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	d = 0
	if uint32(l3) < 4 {
		c = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 9 < uint32((v-48)&255) {
		c = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if 9 < uint32((w-48)&255) {
		c = d
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if 9 < uint32((x-48)&255) {
		c = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if y != 32 {
		c = d
		goto a
	}
	h = b + 12
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	i = 8
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((k-58)&255) < 246 {
		f = i
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[182]))))
	if l == 0 {
		f = i
		goto b
	}
	n = l
	e = j + 1
	g = r
c:
	s = base.I64_extend_i32_u(n) & 15
	z = base.I64_div_s(999-s, int64(10))
	if z < g {
		goto d
	}
	t = g*10 + s
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((o-58)&255) < 246 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[182]))))
	if p != 0 {
		n = p
		e = e + 1
		g = t
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	f = 0
b:
	q = f
f:
	if q != 0 {
		c = d
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(A)
	c = 1
a:
	m.G0 = b + 16
	return c
d:
	q = 7
	goto f
}
func Fn21999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var j, a, d, g, e, h, i, f, b int32
	j = *(*int32)(unsafe.Add(c, uint32(l2)))
	a = j
b:
	d = 2
	g = a + 1
	if uint32(l1) < uint32(g) {
		b = d
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l0+a))))
	h = e & 192
	if h != 0 {
		goto c
	}
	f = e + g
	if uint32(l1) < uint32(f) {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = f
	if e != 0 {
		a = f
		goto b
	}
d:
	b = 0
a:
	return b
c:
	if h != 192 {
		goto e
	}
	i = a + 2
	if uint32(l1) < uint32(i) {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = i
	goto d
e:
	return 1
}
func Fn22002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, d, i, j, k, c, e, l, f int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	d = h & 4
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+68)))
	if i&3 != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	if d != 0 {
		goto c
	}
	f = 6
d:
	return f
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = 9355702
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if d != 0 {
		goto e
	}
	e = 8439047
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21447(m, l0, 8558484, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	goto b
e:
	e = 8390214
	goto f
g:
	return 0
c:
	f = 5
	goto d
}
func Fn22015(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var f, b, d, a, g, h, e, i, j, k int32
	_ = j
	f = m.G0
	b = f - 256
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, _consts[183]))
	if d == 0 {
		goto a
	}
	a = Fn27955(m, l1)
	c = m.M
	if uint32(a-255) < 4294967042 {
		goto a
	}
	if a != 0 {
		goto b
	}
c:
	g = int32(*(*uint8)(unsafe.Add(c, uint32(a+l1-1))))
	if g != 10 {
		goto d
	}
	e = a
e:
	i = 0
	*(*uint8)(unsafe.Add(c, uint32(e+b))) = uint8(i)
	j = Fn27904(m, b, d)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
a:
	m.G0 = b + 256
	return
b:
	base.MemoryCopy(m, b, l1, a)
	goto c
d:
	h = 10
	*(*uint8)(unsafe.Add(c, uint32(a+b))) = uint8(h)
	e = a + 1
	goto e
f:
	return
}
func Fn22152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, e, f, g, h, b, j, k, l int32
	i = m.G0
	c = 16
	d = i - c
	e = 8
	*(*int32)(unsafe.Add(a, uint32(d)+11)) = int32(uint32((l1^base.I32_rotr(l1, c))&-16711936)>>(uint(e)%32)) ^ base.I32_rotr(l1, e)
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	h = 5
	b = g + f*h - h
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)+11))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == k {
		goto c
	}
	if uint32(g) < uint32(b) {
		b = b - 5
		goto b
	}
a:
	return 0
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	return l
}
func Fn22178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, e int32
	if l0 == 0 {
	} else {
		if l1 == 0 {
		} else {
			b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
			if b&16 == 0 {
			} else {
				c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
				if c == 3 {
					if l2 != 0 {
						d = *(*int32)(unsafe.Add(a, uint32(l1)+116))
						*(*int32)(unsafe.Add(a, uint32(l2))) = d
					} else {
					}
					if l4 == 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(l4))) = l1 + 120
					}
				} else {
					if l4 != 0 {
						*(*int32)(unsafe.Add(a, uint32(l4))) = l1 + 120
					} else {
					}
					if l2 == 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(l2))) = 0
					}
				}
				if l3 == 0 {
				} else {
					e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
					*(*int32)(unsafe.Add(a, uint32(l3))) = e
				}
			}
		}
	}
	return
}
func Fn22325(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, f, k, e, g, h int32
	var i, j int64
	c = l0
	b = 0
	for {
		d = l1 + b
		i = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
		f = *(*int32)(unsafe.Add(a, uint32(d+256)))
		k = *(*int32)(unsafe.Add(a, uint32(d+768)))
		j = base.I64_extend_i32_u(k + 32)
		e = *(*int32)(unsafe.Add(a, uint32(l2+b)))
		if e < 0 {
			g = 0 - base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(f-e)*i)>>(uint(j)%64)))
		} else {
			g = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(e+f)*i) >> (uint(j) % 64)))
		}
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
		h = b + 4
		if h != 256 {
			c = c + 2
			b = h
			continue
		}
		break
		break
	}
	return
}
func Fn22836(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, d, e, h, i, b, j, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g <= 0 {
		c = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(c)
		*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(c)
		d = 257
		*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(d)
		*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(c)
		*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(d)
		e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+156)))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = e
		h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+157)))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
		i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+158)))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
		b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
		j = base.B2i32(0 < b)
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
		if 0 < b {
			f = b
		} else {
			f = c - b
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	} else {
	}
	return
}
func Fn22985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, h, c, i, j, k, l, f, d, n, o, p, q, g int32
	var r int64
	e = 0
	b = Fn23199(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23890912
	if b != l1 {
		goto b
	}
c:
	return b
a:
	return 0
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if c != 0 {
		goto d
	}
	f = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	d = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if d != 0 {
		goto f
	}
	g = e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = r
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
	goto e
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
	goto g
}
func Fn23008(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, h, e, f, i, j, k, l, n, o, p, q, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
d:
	f = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+112))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+112))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = base.B2i32(p != 0)
b:
	m.G0 = b + 16
	return c
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if int32(uint32(h)>>4)&1 != 0 {
		goto d
	}
	c = e
	goto b
a:
	return 0
}
func Fn23089(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, d, g, e, c, f, h, i, j, k, n int32
	l = m.G0
	b = l - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	g = 1
	if uint32(l1) <= uint32(g) {
		goto c
	}
	e = l1
d:
	c = e
	f = 0
e:
	if c == 1 {
		goto f
	}
	h = 10
	i = base.I32_div_s(c, h)
	if c == i*h {
		c = i
		f = f + 1
		goto e
	}
	j = 0
	k = e
g:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn23046(m, l0, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	goto b
c:
	e = g
	goto d
f:
	j = f
	k = 1
	goto g
h:
	return
}
func Fn23195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, u, v, w, x, y, b, l, z, A, g, e, n, B, c, h int32
	var i, C, d, D, E, F int32
	var o, p, q, r, s, t, j, k int64
	var G float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	if l1 != 0 {
		goto e
	}
f:
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32))(m, f)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto d
	}
b:
	return
e:
	x = Fn23569(m, l1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = Fn23553(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = G
	goto f
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = z + A
	e = l + g - 1
	if 0 <= e {
		goto h
	}
	j = o
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto j
	}
	k = j
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	if uint64(k+2147483648) <= 4294967295 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 5
	return
h:
	n = 2
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	c = e - g
	q = o
	h = e<<(uint(n)%32) - g<<(uint(n)%32)
	r = base.I64_extend_i32_u(e) + 1
m:
	if B&1 != 0 {
		goto n
	}
	if 15 < uint32(c) {
		d = 0
		goto a
	}
	d = base.I32_wrap_i64(int64(uint64(p)>>(uint(base.I64_extend_i32_u(h))%64))) & 15
a:
	s = base.I64_extend8_s(base.I64_extend_i32_u(d)) + q*10
	t = r - 1
	if 0 < t {
		c = c - 1
		q = s
		h = h - 4
		r = t
		goto m
	}
	j = s
	goto i
n:
	i = 0
	if c < i {
		d = i
		goto a
	}
	if l <= c {
		d = i
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(p)))))
	d = C
	goto a
j:
	k = 0 - j
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2
	return
}
func Fn23251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, c, i, j, k, l, n, o int32
	d = Fn24702(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn25519(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = Fn22804(m, l0, d, f, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+248)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(b))) = 23896028
	Fn22825(m, b, 0, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn22825(m, b, 1, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn22825(m, b, 2, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn22825(m, b, 5, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn22825(m, b, 11, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn22825(m, b, 12, l5)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return b
	}
a:
	return 0
}
func Fn23283(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var y, f, z, g, b, A, c, B, C, D, h, o, E, p, q, F int32
	var i, r, G, s, d, H, t, u, j, k, l, n, v, w, I, J int32
	var K int32
	var x, e float64
	y = m.G0
	f = y - 16
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < z {
		goto a
	}
	x = float64(8.64e+07)
	e = base.F64_floor(base.F64_div(l0, x))
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(l0), base.F64_mul(e, x)))
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto d
	}
	g = base.I32_trunc_sat_f64_s(e)
	b = f + 14
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	B = Fn23282(m, g, b, l6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < C {
		goto b
	}
	D = Fn25721(m, g, 719162, c+12)
	a = m.M
	if D != 0 {
		goto e
	}
	h = 0
	o = 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = base.I32_rem_s(E+o, int32(7))
	if p < h {
		goto f
	}
	q = o
g:
	F = q + p
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(F)
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i&3 != 0 {
		goto h
	}
	G = base.I32_rem_s(i, int32(100))
	if G != 0 {
		goto i
	}
	d = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	H = base.I32_rem_s(i, int32(400))
	if H != 0 {
		goto j
	}
	t = d
	u = base.B2i32(60 < d)
k:
	j = 12
	k = u
	l = t
	n = 1
c:
	if k != 0 {
		goto l
	}
	v = 0
m:
	w = base.I32_div_s((v+l)*12-6, int32(367))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(w)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j<<1+w<<24>>23)+uint32(_consts[184]))))
	K = I - J
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(K)
b:
	m.G0 = c + 16
a:
	m.G0 = f + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto b
f:
	q = 8
	goto g
h:
	r = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	j = h
	k = base.B2i32(59 < r)
	l = r
	n = 2
	goto c
i:
	s = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	t = s
	u = base.B2i32(60 < s)
	goto k
j:
	j = h
	k = base.B2i32(59 < d)
	l = d
	n = 2
	goto c
l:
	v = n
	goto m
}
func Fn23329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var h, b, i, d, j, e, f, k, l, n int32
	var g, c int64
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < i {
		c = 0
		goto a
	}
	d = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	if 1^base.B2i32(d < l1) != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = base.I64_extend_i32_s(int32(12)) * base.I64_extend_i32_s(j)
	*(*uint32)(unsafe.Add(a, uint32(b+8))) = uint32(g)
	if uint64(g-2147483648) < 18446744069414584320 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = e + l2
	*(*int32)(unsafe.Add(a, uint32(b+12))) = f
	if base.B2i32(l2 < 0)^base.B2i32(f < e) == 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	c = 0
a:
	m.G0 = b + 16
	return c
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = Fn23327(m, k, l3)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = base.I64_extend_i32_s(l)
		goto a
	}
	return 0
}
func Fn23336(m *base.Module, l0 int32, l1 int32) int32 {
	l := m.M
	var a, n, b, o, c, d, e, f, g, h, i, j, k int32
	a = Fn22823(m, l0, 19, l1)
	l = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	b = 0
	o = *(*int32)(unsafe.Add(l, uint32(l1)))
	if o <= b {
		if 1397 <= a {
			c = a - 1397
			d = 67
			e = base.I32_div_u_s(c, d)
			if 32 < uint32(c-e*d) {
				f = -1
			} else {
				f = 0
			}
			j = f - e<<1
		} else {
			g = 1396 - a
			h = 67
			i = base.I32_div_u_s(g, h)
			j = i<<1 - base.B2i32(uint32(g-i*h) < 34) + 2
		}
		k = j + a + 579
	} else {
		k = b
	}
	return k
}
func Fn23381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, o, b, p, q, r, g, s, h, f, t, i, j, u, v, c int32
	var k, l, w, n, x, y, z, d int32
	e = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < p {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+228))
	g = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	f = *(*int32)(unsafe.Add(a, _consts[185]))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t <= h {
		goto e
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < w {
		d = e
		goto a
	}
	n = 1
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != x {
		d = n
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l2 != y-1 {
		d = n
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = z
a:
	m.G0 = b + 16
	return d
d:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < i {
		goto b
	}
	j = g - i
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u <= j {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(v+j<<2)))
	if c == 0 {
		goto b
	}
	k = 255
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c & k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(c)>>8) & k
	if c == -2147483391 {
		goto f
	}
	l = c >> 16
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
f:
	l = -1
	goto g
}
func Fn23392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, b, h, i, j, k, l, n, o int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < e {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, l0, b, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = m.G0
	m.G0 = o + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	Fn26629(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	return
e:
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	Fn26629(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn23393(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, b, h, i, j, k, l, n, o int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < e {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, l0, b, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = m.G0
	m.G0 = o + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	Fn26629(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	return
e:
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	Fn26629(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn23546(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, f, g, h, b, i, j, k int32
	var c, d int64
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if e == 1 {
		goto b
	}
c:
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(b)
	if 9223372036854775809 <= uint64(l1) {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	d = l1
f:
	Fn23541(m, l0, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn23539(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
e:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25407(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(h)
		goto c
	}
a:
	return
d:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(i)
	d = 0 - l1
	goto f
}
func Fn23611(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, f, o, c, g, h, i, j, k, l, p, e, q, d, r int32
	var s, t, u, v, w, x, y int32
	var z int64
	_ = x
	n = m.G0
	b = n - 112
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f != 0 {
		goto d
	}
	c = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g != 0 {
		goto e
	}
	j = -1
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if k < 0 {
		e = j
		goto b
	}
	l = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
	if l < 0 {
		e = j
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[186])))
	e = p + l
b:
	q = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[187])))
	d = q
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto g
	}
	r = Fn27955(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
h:
	z = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn23602(m, b+24, b+8, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn23603(m, l0, b+24, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if u != 0 {
		goto i
	}
c:
	x = Fn23371(m, b+36)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
j:
	m.G0 = b + 112
	return
d:
	Fn23428(m, l0, f, l2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto j
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if h != 0 {
		goto k
	}
	i = 9355702
l:
	d = i
	goto f
k:
	i = h
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto h
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn25407(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, i, j, e, d, f, k, g, l int32
	var n int64
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if j == c {
		g = c
	} else {
		e = c
		d = l1 + 2
		for {
			f = e + 1
			k = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
			if k != 0 {
				e = f
				d = d + 2
				continue
			}
			break
			break
		}
		g = f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn26687(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	m.G0 = b + 16
	return l0
}
func Fn23722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, h, i, d, j, k, l, n, e, o, p int32
	_ = l
	f = m.G0
	b = f + -64
	m.G0 = b
	c = Fn23217(m, l1, l2, l0+4, l4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if h == 1 {
		goto b
	}
	e = c
c:
	o = Fn23217(m, l1, l3+e, l0+136, l4)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b - -64
		return o + e
	}
a:
	return 0
b:
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	d = 0
	j = Fn23216(m, l1, l2+c, l3+c, b, d, d, d, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26647(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = j + c
	goto c
}
func Fn23806(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, b, h, i, c, j, k, l int32
	_ = k
	d = 1536
	if l2&d == d {
		b = 384
	} else {
		if l2&1024 != 0 {
			b = 224
		} else {
			e = 768
			if l2&e == e {
				b = 368
			} else {
				if l2&512 != 0 {
					f = 376
				} else {
					f = 216
				}
				if l2&256 != 0 {
					g = 208
				} else {
					g = f
				}
				b = g
			}
		}
	}
	h = b + l1
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == c {
		j = 2
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j)
		*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
		return
	}
	k = Fn26645(m, l0, l1+4, c, i-c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	return
}
func Fn23851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, h, f, i, j, k, l, d, n, g, o, p, q, r, b int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	switch e - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
e:
	return l0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	goto e
d:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == d {
		b = d
		goto a
	}
	g = Fn25405(m, 84)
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
	q = Fn24042(m, g, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = q
	goto a
c:
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h == c {
		b = c
		goto a
	}
	f = Fn25405(m, 2436)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if f == 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = Fn23030(m, f, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		b = k
		goto a
	}
b:
	return 0
}
func Fn23857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, O, aj, ak, b, al, P, c, d, Q, R, S, v, w, k, T int32
	var x, U, y, z, l, V, A, W, n, B, o, X, C, Y, D, Z int32
	var e, f, g, j, am, E, p, q, F, aa, G, ab, ac, H, r, s int32
	var I, ad, ae, af, J, t, K, ag, L, ah, ai, N, h, i int32
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	if l0 == l1 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aj == 0 {
		goto c
	}
	if 0 < O {
		goto c
	}
	ak = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	b = Fn25405(m, ak+1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b == 0 {
		goto j
	}
	P = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(P)
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = P + 1
	if (b^c)&3 != 0 {
		goto k
	}
	Q = 0
	R = base.B2i32(d != Q)
	if c&3 == Q {
		goto l
	}
	if d == 0 {
		goto m
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
	if S == 0 {
		goto n
	}
	v = 1
	w = b + v
	k = d - v
	T = 0
	x = c + v
	if x&3 == T {
		goto d
	}
	if k == 0 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(U)
	if U == 0 {
		h = k
		i = w
		goto a
	}
	y = 2
	z = b + y
	l = d - y
	V = 0
	A = c + y
	if A&3 == V {
		goto e
	}
	if l == 0 {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(W)
	if W == 0 {
		h = l
		i = z
		goto a
	}
	n = 3
	B = b + n
	o = d - n
	X = 0
	C = c + n
	if C&n == X {
		goto f
	}
	if o == 0 {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Y)
	if Y == 0 {
		h = o
		i = B
		goto a
	}
	D = 4
	Z = d - D
	e = Z
	f = b + D
	g = c + D
	j = base.B2i32(Z != 0)
b:
	if j == 0 {
		N = f
		goto g
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if am == 0 {
		goto o
	}
	if uint32(e) < 4 {
		r = e
		s = f
		I = g
		goto h
	}
	E = e
	p = f
	q = g
p:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = -2139062144
	if (16843008-F|F)&aa != aa {
		ad = E
		ae = p
		af = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	G = 4
	ab = p + G
	ac = q + G
	H = E - G
	if 3 < uint32(H) {
		E = H
		p = ab
		q = ac
		goto p
	}
	r = H
	s = ab
	I = ac
h:
	if r == 0 {
		N = s
		goto g
	}
	ad = r
	ae = s
	af = I
q:
	J = ad
	t = ae
	K = af
r:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ag)
	if ag == 0 {
		goto s
	}
	L = 1
	ah = t + L
	ai = J - L
	if ai != 0 {
		J = ai
		t = ah
		K = K + L
		goto r
	}
	N = ah
g:
	h = 0
	i = N
a:
	if h != 0 {
		goto t
	}
c:
	return l0
i:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	return l0
k:
	r = d
	s = b
	I = c
	goto h
l:
	e = d
	f = b
	g = c
	j = R
	goto b
m:
	e = d
	f = b
	g = c
	j = R
	goto b
n:
	h = d
	i = b
	goto a
d:
	e = k
	f = w
	g = x
	j = base.B2i32(k != T)
	goto b
e:
	e = l
	f = z
	g = A
	j = base.B2i32(l != V)
	goto b
f:
	e = o
	f = B
	g = C
	j = base.B2i32(o != X)
	goto b
o:
	h = e
	i = f
	goto a
s:
	h = J
	i = t
	goto a
t:
	base.MemoryFill(m, i, int32(0), h)
	goto c
}
func Fn23872(m *base.Module, l0 int32) {
	a := m.M
	var f, b, k, g, h, c, i, l, d, n, o, p, e, j, q, r int32
	var s, t int32
	f = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto c
	}
d:
	return
c:
	Fn23865(m, b+52)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < g {
		goto e
	}
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if q != 0 {
		goto g
	}
b:
	Fn24872(m, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto d
	}
a:
	return
e:
	h = g
	c = f
	i = f
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l+c)))
	if d != 0 {
		goto i
	}
	e = h
j:
	j = i + 1
	if j < e {
		h = e
		c = c + 4
		i = j
		goto h
	}
	goto f
i:
	Fn23866(m, d+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn24872(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = p
	goto j
g:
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
func Fn23896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, k, l, n, f, c, d, e, g, h, i, o, p, q int32
	var r, s int64
	b = Fn23199(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23915296
	if b != l1 {
		goto b
	}
c:
	return b
a:
	return 0
b:
	Fn23200(m, b, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(l)
	r = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(n)
	f = 98
	c = b + f
	d = l1 + f
	e = 3
d:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
	if g == 0 {
		goto e
	}
	h = 2
	i = 1
	if uint32(i) < uint32(e) {
		c = c + h
		d = d + h
		e = e - i
		goto d
	}
e:
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+97)))
	*(*uint8)(unsafe.Add(a, uint32(b)+97)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	goto c
}
func Fn24207(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, g, h, i, j, f, c, k, l, n, e, o, p, q, r int32
	var s int32
	_ = r
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if d != b {
		goto c
	}
	c = d
d:
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if e != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	r = Fn26647(m, l0+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return l0
c:
	if b != 0 {
		goto h
	}
	f = d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	c = f
	goto d
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[h].(func(*base.Module, int32))(m, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		f = j
		goto i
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.T0[p].(func(*base.Module, int32))(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24266(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_, _, _ = l, o, q
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23927704
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c != 0 {
		goto f
	}
b:
	l = Fn26647(m, l0+140)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26647(m, l0+76)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26647(m, l0+4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn24872(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = m.G0
	m.G0 = t + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto e
	}
a:
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, l, g, n, h, c, o, d, i, p, j, q, r, k, s int32
	var b int32
	e = 0
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if f&1 != 0 {
		l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
		b = l
	} else {
		g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
		if g&1 != 0 {
			b = e
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			h = base.I32_extend16_s(f)
			if h < 0 {
				c = n
			} else {
				c = h >> 5
			}
			o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			d = base.I32_extend16_s(g)
			if d < 0 {
				i = o
			} else {
				i = d >> 5
			}
			if c != i {
				b = e
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				if d&2 != 0 {
					j = l1 + 6
				} else {
					j = p
				}
				q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
				if r&2 != 0 {
					k = l0 + 6
				} else {
					k = q
				}
				s = Fn27942(m, k, j, c<<1)
				a = m.M
				b = base.B2i32(base.B2i32(s == 0) != 0)
			}
		}
	}
	return (b ^ -1) & 1
}
func Fn24419(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, o, c, p, q, r, s, d, g, h, e, i, t, j, k int32
	var f, l, u int32
	b = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < b {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if c != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		f = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		f = b
		goto a
	}
	h = g
	e = d + 4
	i = b
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+121)))
	j = i + base.B2i32(t != 0)
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		h = k
		e = e + 4
		i = j
		goto d
	}
	f = j
a:
	l = f
e:
	u = m.G0
	m.G0 = u + 32
	return l
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		l = r
		goto e
	}
	return 0
}
func Fn24558(m *base.Module, l0 int32) {
	a := m.M
	var b, h, i, j, c, k, l, n, d, o, p, q, f, e, r, s int32
	var t, u int32
	var g int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if d != 0 {
		goto g
	}
h:
	f = l0 + 120
	e = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if e != 0 {
		goto i
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = g
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g
	return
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
	return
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
	goto b
	goto b
}
func Fn24714(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, h, a, e, i, c, j, k, l, n, o, p, q, r, f, g int32
	d = 0
	h = m.G0
	a = h - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	e = Fn26805(m, d, 9180643, a+12)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = Fn26792(m, e, 8546982, 0, a+12)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn24713(m, c, l0, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26782(m, c, k, 0, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(a)+12))
	Fn26767(m, c)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn26767(m, e)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = a + 16
	f = 0
	if p <= f {
		goto b
	}
	g = f
c:
	return g
a:
	return 0
b:
	g = n
	goto c
}
func Fn24757(m *base.Module) int32 {
	a := m.M
	var f, g, b, h, i, j, d, c, k, l, n, e, o int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[188]))
	if b != 0 {
		goto c
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = d
	*(*int32)(unsafe.Add(a, _consts[188])) = d
	c = *(*int32)(unsafe.Add(a, _consts[190]))
	if c != 0 {
		goto e
	}
a:
	e = 0
	*(*int32)(unsafe.Add(a, _consts[191])) = e
	*(*int32)(unsafe.Add(a, _consts[190])) = e
	o = m.G0
	m.G0 = o + 32
	return 1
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
f:
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn24846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, i, j, d, k, l int32
	e = m.G0
	b = e - 16
	m.G0 = b
	Fn26629(m, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn26494(m, 25705164)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = Fn24833(m, l0, l1, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, _consts[192]))
	Fn27779(m, j)
	a = m.M
	if c == 0 {
		goto b
	}
	if 0 < i {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	Fn26639(m, l2, 1, b+8, -1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
b:
	m.G0 = b + 16
	return l2
a:
	return 0
}
func Fn24905(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, c, d, h, i, e, j, k, l, n int32
	var o int64
	_ = h
	b = Fn25405(m, 344)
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
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 23940836
	d = 4
	h = Fn26640(m, b+d, l0+d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23940996
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	o = *(*int64)(unsafe.Add(a, uint32(l0)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = o
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn24901(m, b, k, l, c+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = c + 16
	goto c
}
func Fn25036(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, h, i, e, j, k, f, l, n, o, p, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23942452
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c - d
	if c != d {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto f
	}
g:
	Fn24872(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto h
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn25407(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return l0
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25407(m, h)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto e
	}
a:
	return 0
f:
	Fn26356(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto g
h:
	l = Fn26540(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn24872(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, f, d, i, j, k, l, n, b, e int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 0 {
		goto c
	}
d:
	e = 0
b:
	return e
c:
	if l0 == 0 {
		goto e
	}
	c = 3
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 944111087 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		e = l0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 944111087 {
		b = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if j != 2 {
		b = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if k != 0 {
		b = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if l != 0 {
		b = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if n == 0 {
		e = l0
		goto b
	}
	b = c
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	goto d
e:
	b = 1
	goto a
}
func Fn25053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, e, b, g, h, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if d == f {
		return -1
	}
	e = d - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = e
	b = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if e == f {
		c = b
	} else {
		if b&64512 != 56320 {
			c = b
		} else {
			g = d - 4
			h = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
			if h&64512 != 55296 {
				c = b
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+380)) = g
				c = b + h<<10 - 56613888
			}
		}
	}
	return c
}
func Fn25107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, c, b, k, l, n, e, g, o, h, p, q, r, s, t int32
	var i, u, v, w int32
	var f int64
	_, _ = k, v
	d = 0
	j = m.G0
	c = j - 160
	m.G0 = c
	b = c + 8
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307000
	k = Fn26564(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < n {
		goto c
	}
b:
	v = Fn26540(m, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = c + 160
		return l1
	}
a:
	return 0
c:
	e = d
	g = d
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+64))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, h, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn26560(m, l1, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = g + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if i < u {
		e = e + 4
		g = i
		goto d
	}
	goto b
	goto b
}
func Fn25155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, g, b, d, f, h, i, j, k, l, e, n, o, p, q, r int32
	var s int32
	_ = r
	c = 0
	g = m.G0
	b = g + -64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if d < c {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if d == f {
		e = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.T0[i].(func(*base.Module, int32, int32, int32, int32))(m, l1, d, f, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	e = k - l
a:
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, l1, l2, l3, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = Fn26647(m, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b - -64
		return e
	}
b:
	return 0
}
func Fn25156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, g, b, d, f, h, i, j, k, l, e, n, o, p, q, r int32
	var s int32
	_ = r
	c = 0
	g = m.G0
	b = g + -64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if d < c {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d == f {
		e = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.T0[i].(func(*base.Module, int32, int32, int32, int32))(m, l1, d, f, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = k - l
a:
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, l1, l2, l3, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = Fn26647(m, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b - -64
		return e
	}
b:
	return 0
}
func Fn25303(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, i, j, k, b, c, d, e, l, n, o, p int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+32))
	j = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b < 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c < b {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if d < c {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e < d {
		goto a
	}
	if j < e {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+48))
	m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1, l2, 0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	p = m.G0
	m.G0 = p + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn25324(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, n, o, c int32
	_, _ = i, n
	d = m.G0
	a = d - 80
	m.G0 = a
	e = Fn12103(m, l0, 23938628, 23919884, 0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = 0
	h = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+16)) = uint16(h)
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 24307284
	i = Fn26653(m, a+12, l0+4)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn25321(m, a+12, a+76)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26647(m, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = k
c:
	m.G0 = a + 80
	return c
a:
	return 0
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	c = g
	goto c
}
func Fn25394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, j, c, d, k, b, l, e, n, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < h {
		goto d
	}
	if 0 <= l2 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	return j
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	return i
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == l1 {
		b = c
		goto b
	}
	if c <= 0 {
		b = c
		goto b
	}
	if l2 < c {
		b = c
		goto b
	}
	if c != 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b = k
b:
	if l3 == 0 {
		goto a
	}
	if b < 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < l {
		goto a
	}
	if b < l2 {
		goto i
	}
	if l2 == b {
		goto j
	}
	f = 15
k:
	g = f
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
a:
	return b
e:
	if l1 != 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	goto f
g:
	base.MemoryCopy(m, l1, d, c)
	goto h
i:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(e)
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n == -124 {
		g = e
		goto l
	}
	goto a
j:
	f = -124
	goto k
}
func Fn25402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, d, j, k, l, n, o, p, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < f {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = g + (b ^ -1)
	if l1 <= c {
		goto b
	}
	d = 1
	j = Fn25396(m, l0, l1+b+d, l2+b+d, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(l3))) = l + (n ^ -1)
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		return o + p
	}
a:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	return h + i
c:
	return 0
}
func Fn25446(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, b, i, d, j, e, k, l, n, o, p int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto b
	}
	c = Fn25405(m, 124)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	p = m.G0
	m.G0 = p + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	b = Fn25341(m, c, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23949124
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	goto d
}
func Fn25455(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, k, t, u, v, w, x, l, b, c, d, y, h, z, e, n int32
	var A, i, f, j, o, p, q, g, B, r, C int32
	_ = C
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s <= 0 {
		goto c
	}
d:
	return
c:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(k) <= 31 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn24872(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = base.I32_extend16_s(k)
	if l < 0 {
		goto f
	}
	b = l >> 5
g:
	c = b + 1
	d = Fn25405(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if d == 0 {
		goto h
	}
	h = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	if c < h {
		goto b
	}
	if c != 0 {
		goto i
	}
	n = 1
j:
	if n == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if i < 0 {
		goto k
	}
	f = i >> 5
l:
	if h < f {
		goto m
	}
	j = f
n:
	o = f - j
	if b < o {
		goto o
	}
	p = o
p:
	q = 0
	if q <= b {
		goto q
	}
	g = q
r:
	if g <= c {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	C = Fn26907(m, d, c, g, e+12)
	a = m.M
b:
	m.G0 = e + 16
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn24872(m, t)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
		return
	}
a:
	return
f:
	b = v
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return
i:
	n = d
	goto j
k:
	f = A
	goto l
m:
	j = h
	goto n
o:
	p = b
	goto p
q:
	g = p
	goto r
s:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i&2 != 0 {
		goto u
	}
	r = B
v:
	Fn26399(m, j<<1+r, d, g)
	a = m.M
	goto t
u:
	r = l0 + 6
	goto v
}
func Fn25462(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, i, j, k, l, d, n, b, e int32
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f <= c {
		goto d
	}
	b = c
e:
	if b != 0 {
		goto f
	}
	e = 0
g:
	return e
d:
	g = *(*int32)(unsafe.Add(a, _consts[193]))
	if g == 2 {
		goto b
	}
	h = Fn26496(m, 25705756)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	Fn25460(m, 8967906, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[194])) = k
	Fn26497(m, 25705756)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[195]))
	b = n
	goto e
b:
	d = *(*int32)(unsafe.Add(a, _consts[194]))
	if d <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto c
a:
	return 0
f:
	e = b + 4
	goto g
}
func Fn25467(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, i, j, k, l, n, d, e, f, o, b int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c < g {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[196]))
	if h == 2 {
		goto c
	}
	i = Fn26496(m, 25705764)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	Fn25460(m, 8771407, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[197])) = l
	Fn26497(m, 25705764)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[198]))
	if f == e {
		b = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	b = o
b:
	return b
c:
	d = *(*int32)(unsafe.Add(a, _consts[197]))
	if d <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto d
a:
	return 0
}
func Fn25499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, i, j, k, p, f, g, q, h, c, l, d, b, r, n, s int32
	var t, u, e, v, w, x, y, z, A, B, C int32
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if i < 0 {
		goto e
	}
	j = i >> 5
f:
	if j <= 0 {
		goto a
	}
	k = 0
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if f < k {
		goto g
	}
	g = f >> 5
h:
	if uint32(g) <= uint32(k) {
		d = 65535
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if f&2 != 0 {
		goto i
	}
	h = q
j:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(h+0))))
	if c&63488 != 55296 {
		d = c
		goto b
	}
	if c&1024 == 0 {
		goto k
	}
	d = c
b:
	b = d
l:
	if uint32(b) <= 55295 {
		goto m
	}
	if uint32(b) <= 65535 {
		goto n
	}
	if 1114111 < uint32(b) {
		e = 4756
		goto c
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[199]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+t<<1)+uint32(_consts[200]))))
	e = b&31 + u<<2
c:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[200]))))
	if base.B2i32(v&31 == 2) == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if x != 258 {
		goto o
	}
p:
	Fn26494(m, 25705832)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	Fn26708(m, l2, A, l0+4, 768)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[201]))
	Fn27779(m, C)
	a = m.M
a:
	return l2
e:
	j = o
	goto f
g:
	g = p
	goto h
i:
	h = l2 + 6
	goto j
k:
	if 1 == g {
		d = c
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if l&64512 != 56320 {
		d = c
		goto b
	}
	b = c<<10 + l - 56613888
	goto l
m:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[200]))))
	e = b&31 + r<<2
	goto c
n:
	if uint32(b) < 56320 {
		goto q
	}
	n = 0
r:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+n)+uint32(_consts[200]))))
	e = b&31 + s<<2
	goto c
q:
	n = 640
	goto r
o:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1)+600)))
	if y != 1 {
		goto a
	}
	goto p
d:
	return 0
}
func Fn25506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, i, j, k int32
	b = Fn25711(m, 4106, l1, 1)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if d == 513 {
		goto c
	}
d:
	c = l0 + 44
	g = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if g == 768 {
		goto e
	}
	Fn25495(m, c, 8501914, 0, b, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = Fn25499(m, l0, 1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
c:
	Fn25495(m, l0+44, 8448288, 0, b, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if f&1 == 0 {
		goto b
	}
	goto d
a:
	return 0
e:
	Fn25494(m, c, 8501914, 0, b, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, j, e, f, b, k, l, g, h, c, n int32
	d = 9355702
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch i {
	case 0:
		b = d
		goto a
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = Fn27948(m, b, c)
	a = m.M
	return base.B2i32(n == 0)
f:
	c = l0 + 19
	goto b
a:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch k {
	case 0:
		c = d
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
		goto e
	}
c:
	b = l1 + 19
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if e != 0 {
		goto h
	}
	f = 9355702
i:
	b = f
	goto a
h:
	f = e
	goto i
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if g != 0 {
		goto j
	}
	h = 9355702
k:
	c = h
	goto b
j:
	h = g
	goto k
}
func Fn25552(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, o, b, f, g, h, i, c, p, j, k, l, n, d int32
	e = 9355702
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch o {
	case 0:
		d = e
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
	return d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if l != 0 {
		goto d
	}
	n = 9355702
e:
	d = n
	goto a
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto f
	}
	h = 9355702
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		goto g
	}
	c = h
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p == 64 {
		goto i
	}
	j = c
j:
	k = j
k:
	return k + f
f:
	k = g
	goto k
g:
	c = i
	goto h
i:
	j = h
	goto j
d:
	n = l0 + l + 19
	goto e
}
func Fn25707(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var d, a, e, c, i, f, g, b int32
	if l1 <= 0 {
		b = l0
		goto a
	}
	d = 1
	a = l0
	e = l1 + d
b:
	c = int32(*(*uint16)(unsafe.Add(h, uint32(a))))
	if 256 <= uint32(c) {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(h, uint32(c)+uint32(_consts[202]))))
	if i&4 == 0 {
		b = a
		goto a
	}
d:
	f = 1
	g = e - f
	if f < g {
		a = a + 2
		e = g
		goto b
	}
	b = l0 + l1<<(uint(d)%32)
a:
	return b
c:
	if uint32((c-8234)&65535) < 65508 {
		b = a
		goto a
	}
	if 24 <= uint32((c-8208)&65535) {
		goto d
	}
	b = a
	goto a
}
func Fn25732(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_, _, _, _, _ = h, j, l, o, q
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24036440
	b = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	if b != 0 {
		goto c
	}
d:
	h = Fn26540(m, l0+612)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26540(m, l0+460)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26540(m, l0+308)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26540(m, l0+156)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24036404
	q = Fn26540(m, l0+4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = m.G0
	m.G0 = s + 32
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
func Fn25736(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_, _, _, _ = h, j, l, o
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24036600
	b = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if b != 0 {
		goto c
	}
d:
	h = Fn26540(m, l0+460)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26540(m, l0+308)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26540(m, l0+156)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24036404
	o = Fn26540(m, l0+4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn24872(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = m.G0
	m.G0 = r + 32
	return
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
	return
}
func Fn25739(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_, _, _, _ = h, j, l, o
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24036760
	b = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if b != 0 {
		goto c
	}
d:
	h = Fn26540(m, l0+460)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26540(m, l0+308)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26540(m, l0+156)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24036404
	o = Fn26540(m, l0+4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn24872(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = m.G0
	m.G0 = r + 32
	return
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
	return
}
func Fn25741(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_, _, _, _ = h, j, l, o
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24036920
	b = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if b != 0 {
		goto c
	}
d:
	h = Fn26540(m, l0+460)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26540(m, l0+308)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26540(m, l0+156)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24036404
	o = Fn26540(m, l0+4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn24872(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = m.G0
	m.G0 = r + 32
	return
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
	return
}
func Fn25810(m *base.Module) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, d, n int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[203]))
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[203])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[204]))
	if c != 0 {
		goto e
	}
a:
	d = 0
	*(*int32)(unsafe.Add(a, _consts[205])) = d
	*(*int32)(unsafe.Add(a, _consts[204])) = d
	*(*int32)(unsafe.Add(a, _consts[206])) = d
	n = m.G0
	m.G0 = n + 32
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
		goto d
	}
f:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn25872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, l, g, n, h, c, o, d, i, p, j, q, r, k, s int32
	var b int32
	e = 0
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if f&1 != 0 {
		l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
		b = l
	} else {
		g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
		if g&1 != 0 {
			b = e
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			h = base.I32_extend16_s(f)
			if h < 0 {
				c = n
			} else {
				c = h >> 5
			}
			o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			d = base.I32_extend16_s(g)
			if d < 0 {
				i = o
			} else {
				i = d >> 5
			}
			if c != i {
				b = e
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				if d&2 != 0 {
					j = l0 + 10
				} else {
					j = p
				}
				q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
				if r&2 != 0 {
					k = l1 + 6
				} else {
					k = q
				}
				s = Fn27942(m, k, j, c<<1)
				a = m.M
				b = base.B2i32(base.B2i32(s == 0) != 0)
			}
		}
	}
	return b & 1
}
func Fn25903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, c, p, d, e, q, r int32
	var s int32
	_ = q
	f = m.G0
	b = f - 16
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if g&1 == 0 {
		goto b
	}
	Fn26629(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return l1
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+36))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, _consts[207])))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(l)
	n = Fn26628(m, j, b+14, 0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+204)))
	if d < c {
		goto d
	}
	e = d >> 5
e:
	q = Fn26686(m, n, l0+200, c, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	return 0
d:
	e = p
	goto e
}
func Fn25912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, p, q, r, s int32
	var t, u, v, w, x, y, d int32
	_, _ = r, x
	e = m.G0
	b = e - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+40))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn25525(m, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+48))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+28))
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, l, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn25523(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = v
c:
	m.G0 = b + 48
	return d
a:
	return 0
b:
	d = 0
	goto c
}
func Fn25985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	var t, u, b int32
	c = 0
	if l0 == l1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	g = *(*int32)(unsafe.Add(a, uint32(f-d)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i-d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if h != k {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l != n {
		b = c
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if e != o {
		b = c
		goto a
	}
	if e != 0 {
		goto d
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r != s {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b = base.B2i32(t == u)
a:
	return b
c:
	return 1
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if p != q {
		b = c
		goto a
	}
	goto b
	goto b
}
func Fn26092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(e)
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f <= c {
		goto b
	}
c:
	return l0
b:
	d = Fn25405(m, 20)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto c
a:
	return 0
d:
	h = Fn27020(m, d, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = h
	return l0
}
func Fn26113(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e <= d {
		c = 65535
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		b = int32(*(*uint16)(unsafe.Add(a, uint32(f+d<<1))))
		if b&64512 != 55296 {
			c = b
		} else {
			g = d + 1
			if g == e {
				c = b
			} else {
				h = int32(*(*uint16)(unsafe.Add(a, uint32(f+g<<1))))
				if h&64512 != 56320 {
					c = b
				} else {
					c = b<<10 + h - 56613888
				}
			}
		}
	}
	return c
}
func Fn26287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, l, d, e, f, g, p, b, h, n, o, q, r, i int32
	_ = p
	j = 65534
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		i = j
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		l = 0
		if c != 1 {
			d = l
			e = c
			for {
				f = int32(uint32(d+e) >> 1)
				g = *(*int32)(unsafe.Add(a, uint32(k+f<<3)))
				p = base.B2i32(uint32(l1) < uint32(g))
				if uint32(l1) < uint32(g) {
					b = d
				} else {
					b = f
				}
				if uint32(l1) < uint32(g) {
					h = f
				} else {
					h = e
				}
				if uint32(b) < uint32(h-1) {
					d = b
					e = h
					continue
				}
				break
				break
			}
			n = b
		} else {
			n = l
		}
		o = k + n<<3
		q = *(*int32)(unsafe.Add(a, uint32(o)))
		if l1 != q {
			i = j
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(o)+4))
			i = r
		}
	}
	return i
}
func Fn26298(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, h, i, b, e, c, j, d, k, l, n, g int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(f)+36))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	b = l1
	e = -1024
	for {
		c = e + (h + i<<10)
		j = *(*int32)(unsafe.Add(a, uint32(c+1024)))
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(base.B2i32(d <= j))
		k = *(*int32)(unsafe.Add(a, uint32(c+1028)))
		*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(base.B2i32(d <= k))
		l = *(*int32)(unsafe.Add(a, uint32(c+1032)))
		*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(base.B2i32(d <= l))
		n = *(*int32)(unsafe.Add(a, uint32(c+1036)))
		*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(base.B2i32(d <= n))
		g = e + 16
		if g != 0 {
			b = b + 4
			e = g
			continue
		}
		break
		break
	}
	return
}
func Fn26393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, e, l, f, d, g, q, n, o, p, h, i, r, j int32
	k = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == c {
		goto c
	}
	e = 0
	if b == e {
		j = e
		goto a
	}
	if c == 0 {
		j = e
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if l == 0 {
		h = c
		i = k
		goto b
	}
	f = l
	d = c
	g = b + 2
d:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if q != f&65535 {
		goto e
	}
	n = 2
	o = d + n
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if p != 0 {
		f = p
		d = o
		g = g + n
		goto d
	}
	h = o
	i = k
b:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	j = base.B2i32(r == i&65535)
a:
	return j
c:
	return 1
e:
	h = d
	i = f
	goto b
}
func Fn26394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, e, l, f, d, g, q, n, o, p, h, i, r, j int32
	k = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == c {
		goto c
	}
	e = 0
	if b == e {
		j = e
		goto a
	}
	if c == 0 {
		j = e
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l == 0 {
		h = c
		i = k
		goto b
	}
	f = l
	d = c
	g = b + 1
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q != f&255 {
		goto e
	}
	n = 1
	o = d + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p != 0 {
		f = p
		d = o
		g = g + n
		goto d
	}
	h = o
	i = k
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	j = base.B2i32(r == i&255)
a:
	return j
c:
	return 1
e:
	h = d
	i = f
	goto b
}
func Fn26395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, j, o, e, p, g, k, q, h, l, i, n, r, c int32
	f = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == d {
		goto b
	}
	if b == 0 {
		c = f
		goto a
	}
	if d == 0 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != o {
		c = f
		goto a
	}
	if j == 0 {
		goto c
	}
	e = 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	g = int32(*(*int8)(unsafe.Add(a, uint32(p+e))))
	if uint32((g-65)&255) < 26 {
		goto e
	}
	k = g
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(q+e))))
	if uint32((h-65)&255) < 26 {
		goto g
	}
	l = h
h:
	i = base.B2i32(k == l)
	if i == 0 {
		c = i
		goto a
	}
	n = e + 1
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(n) < uint32(r) {
		e = n
		goto d
	}
	c = i
a:
	return c
b:
	return 1
c:
	return 1
e:
	k = g | 32
	goto f
g:
	l = h | 32
	goto h
}
func Fn26491(m *base.Module) {
	a := m.M
	var b int64
	var c, d, e int32
	b = 0
	*(*int64)(unsafe.Add(a, _consts[208])) = b
	*(*int64)(unsafe.Add(a, _consts[209])) = b
	c = 25707532
	*(*int64)(unsafe.Add(a, _consts[210])) = b
	*(*int32)(unsafe.Add(a, _consts[211])) = c
	d = 25707556
	*(*int64)(unsafe.Add(a, _consts[212])) = b
	*(*int64)(unsafe.Add(a, _consts[213])) = b
	*(*int64)(unsafe.Add(a, _consts[214])) = b
	*(*int64)(unsafe.Add(a, _consts[215])) = b
	*(*int64)(unsafe.Add(a, _consts[216])) = b
	*(*int64)(unsafe.Add(a, _consts[217])) = b
	*(*int32)(unsafe.Add(a, _consts[218])) = d
	Fn26125(m, 28, 18041)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn26606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, G, d, o, p, f, q, r, s, b, t, u, H, I, J, v int32
	var K, L, N, O, P, g, h, w, x, e, y, z, Q, R, A, B int32
	var i, C, S, D, j, T, U, V, k, W, l, X, E, Y, F, Z int32
	var n int32
	_ = X
	c = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = 2
	f = base.I32_div_s(o, p)
	if o < p {
		i = c
		goto b
	}
	q = 3
	r = f & q
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q) <= uint32(f-1) {
		goto d
	}
	w = c
	x = c
e:
	e = s + x<<3
	y = w
	z = r
f:
	Q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	A = Q + y - R
	B = z - 1
	if B != 0 {
		e = e + 8
		y = A
		z = B
		goto f
	}
	i = A
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if C != 0 {
		goto g
	}
	D = c
h:
	if D+i < 30 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	j = Fn26600(m, 34, d+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < U {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = base.I32_div_s(V, int32(2))
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	l = base.I32_div_s(W, int32(2))
	X = base.B2i32(l < k)
	if l < k {
		goto k
	}
	E = l0
l:
	Fn26569(m, l1, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l < k {
		goto m
	}
	F = j
n:
	Fn26569(m, l1, F)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = l1
c:
	m.G0 = d + 16
	return n
d:
	b = s
	t = c
	u = c
o:
	H = *(*int32)(unsafe.Add(a, uint32(b+28)))
	I = *(*int32)(unsafe.Add(a, uint32(b+20)))
	J = *(*int32)(unsafe.Add(a, uint32(b+12)))
	v = 4
	K = *(*int32)(unsafe.Add(a, uint32(b+v)))
	L = *(*int32)(unsafe.Add(a, uint32(b+24)))
	N = *(*int32)(unsafe.Add(a, uint32(b+16)))
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(b+8)))
	g = H + (I + (J + (K + t))) - (L + (N + (O + P)))
	h = u + v
	if f&1073741820 != h {
		b = b + 32
		t = g
		u = h
		goto o
	}
	if r == 0 {
		i = g
		goto b
	}
	w = g
	x = h
	goto e
g:
	S = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = S
	goto h
i:
	n = l0
	goto c
a:
	return 0
j:
	n = l0
	goto c
k:
	E = j
	goto l
m:
	F = l0
	goto n
}
func Fn26609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, e, d, o, c, f, p, g, q, r, s, h int32
	var i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23988876
	Fn26608(m, l0, l1, b+4, 0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
		d = base.I32_extend16_s(e)
		if e&17 != 0 {
			c = 0
		} else {
			if d&2 != 0 {
				c = l1 + 6
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				c = o
			}
		}
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		if d < 0 {
			g = p
		} else {
			g = d >> 5
		}
		q = Fn25707(m, c+f<<1, g-f)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b))) = (q - c) >> 1
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		h = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
		if h < 0 {
			i = s
		} else {
			i = h >> 5
		}
		if r == i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		}
	}
	m.G0 = b + 16
	return
}
func Fn26618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, c, q, i, r, s, t, d, u, v, j, w, x, f, k int32
	var g, l, n, e, h, o int32
	p = m.G0
	b = p - 16
	m.G0 = b
	c = b + 12
	if c != 0 {
		if uint32(l0) <= 55295 {
			q = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[29]))))
			d = l0&31 + q<<2
		} else {
			if uint32(l0) <= 65535 {
				if uint32(l0) < 56320 {
					i = 640
				} else {
					i = 0
				}
				r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+i)+uint32(_consts[29]))))
				d = l0&31 + r<<2
			} else {
				if 1114111 < uint32(l0) {
					d = 6052
				} else {
					s = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[28]))))
					t = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+s<<1)+uint32(_consts[29]))))
					d = l0&31 + t<<2
				}
			}
		}
		u = 0
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(u)
		v = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[29]))))
		j = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[30])))
		w = int32(uint32(j) >> 26)
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
		x = int32(uint32(j)>>24) & 3
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(x)
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = 8
	if int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(k)%32))^base.I32_rotr(f, k) != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+12))
		l = 16
		n = -16711936
		e = 8
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		o = base.B2i32(uint32(int32(uint32((g^base.I32_rotr(g, l))&n)>>(uint(e)%32))^base.I32_rotr(g, e)) <= uint32(int32(uint32((h^base.I32_rotr(h, l))&n)>>(uint(e)%32))^base.I32_rotr(h, e)))
	} else {
		o = 0
	}
	m.G0 = b + 16
	return o
}
func Fn26642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	b = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(b)
	if b&2 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	if b < 0 {
		goto c
	}
d:
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
a:
	return
b:
	if l0 == l1 {
		goto a
	}
	c = b >> 5 << 1
	if c == 0 {
		goto a
	}
	d = 6
	base.MemoryCopy(m, l0+d, l1+d, c)
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	goto d
}
func Fn26668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.M
	var p, e, f, q, g, a, h, i, b, j, k, l, n, c, o int32
	p = *(*int32)(unsafe.Add(d, uint32(l0)+16))
	e = int32(*(*uint16)(unsafe.Add(d, uint32(l0)+4)))
	if e&2 != 0 {
		f = l0 + 6
	} else {
		f = p
	}
	q = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	g = base.I32_extend16_s(e)
	if g < 0 {
		a = q
	} else {
		a = g >> 5
	}
	if l1 < a {
		h = l1
	} else {
		h = a
	}
	i = 0
	if i <= l1 {
		b = h
	} else {
		b = i
	}
	j = f + b<<1
	if l3 == j {
	} else {
		k = a - b
		if l2 < k {
			l = l2
		} else {
			l = k
		}
		n = 0
		if n <= l2 {
			c = l
		} else {
			c = n
		}
		if c <= 0 {
		} else {
			o = c << 1
			if o == 0 {
			} else {
				base.MemoryCopy(m, l3, j, o)
			}
		}
	}
	return
}
func Fn26677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, n, w, h, i, x, c, o, p, j, k, q, r, s, d, l int32
	var y, e, z, f, A, t, b, u, v int32
	g = l1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if n&1 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = base.I32_extend16_s(n)
	if h&2 != 0 {
		goto c
	}
	i = w
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < 0 {
		goto e
	}
	c = h >> 5
f:
	if l2 < c {
		goto g
	}
	o = c
h:
	p = 0
	if p <= l2 {
		goto i
	}
	j = p
j:
	k = i + j<<1
	q = c - j
	if l3 < q {
		goto k
	}
	r = q
l:
	s = 0
	if s <= l3 {
		goto m
	}
	d = s
n:
	l = 0
	y = m.G0
	e = y - 16
	m.G0 = e
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(g)
	if d <= l {
		b = l
		goto a
	}
	if g&63488 == 55296 {
		goto o
	}
	f = d << 1
p:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(f+(k-2)))))
	if g != A {
		goto q
	}
	b = k + f - 2
a:
	m.G0 = e + 16
	if b != 0 {
		goto r
	}
	u = -1
s:
	v = u
t:
	return v
b:
	v = -1
	goto t
c:
	i = l0 + 6
	goto d
e:
	c = x
	goto f
g:
	o = l2
	goto h
i:
	j = o
	goto j
k:
	r = l3
	goto l
m:
	d = r
	goto n
o:
	z = Fn26894(m, k, d, e+14, 1)
	a = m.M
	b = z
	goto a
q:
	t = f - 2
	if t != 0 {
		f = t
		goto p
	}
	b = l
	goto a
r:
	u = (b - i) >> 1
	goto s
}
func Fn26685(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, h, d, e, f, i, j, k, g, l, n, o int32
	_ = n
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if b&17 != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if c < 0 {
		goto d
	}
	g = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = Fn26644(m, l0, g, l1, l, g, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	return
d:
	if b&4 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = h - 4
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e - f
	if e != f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25407(m, i-4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	return
a:
	return
}
func Fn26687(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, g, d, e, f, h, i, j, k, l, n int32
	_ = l
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if c&17 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == 0 {
		goto a
	}
	if b < 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = Fn26628(m, l0, k, 0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	return
d:
	if c&4 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = g - 4
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e - f
	if e != f {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25407(m, h-4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
c:
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	return
b:
	return
}
func Fn26693(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, a, g, h, d, i, j, k, l, e int32
	c = l1
	f = m.G0
	a = f - 16
	m.G0 = a
	if uint32(c) <= 65535 {
		goto a
	}
	if 1114111 < uint32(c) {
		e = 0
		goto b
	}
	g = c&1023 | 56320
	*(*uint16)(unsafe.Add(b, uint32(a)+14)) = uint16(g)
	h = int32(uint32(c)>>10) - 10304
	*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(h)
	d = 2
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = Fn26628(m, i, a+12, 0, d)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(j)+4)))
	e = base.B2i32(l&17 == 0)
b:
	m.G0 = a + 16
	return e
a:
	*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(c)
	d = 1
	goto c
d:
	return 0
}
func Fn26717(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, _consts[219]))
	Fn26356(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[219])) = 0
	e = *(*int32)(unsafe.Add(a, _consts[220]))
	Fn25407(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[220])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[221]))
	Fn25407(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[221])) = 0
	i = *(*int32)(unsafe.Add(a, _consts[222]))
	Fn25407(m, i)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		b = 0
		*(*int32)(unsafe.Add(a, _consts[223])) = b
		*(*int32)(unsafe.Add(a, _consts[222])) = b
		*(*int32)(unsafe.Add(a, _consts[224])) = b
		*(*int32)(unsafe.Add(a, _consts[225])) = b
		*(*int32)(unsafe.Add(a, _consts[226])) = b
		return 1
	}
a:
	return 0
}
func Fn26813(m *base.Module, l0 int32) {
	a := m.M
	var h, c, i, e, j, d, k, f, b, g, l, n int32
	Fn26819(m, l0+20)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	if c == l0+60 {
		goto b
	}
	Fn25407(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto g
	}
h:
	Fn25407(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
c:
	Fn25407(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto d
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = k - 1
	goto f
g:
	b = f
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		b = g
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l - 1
	goto h
}
func Fn26869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var f, b, d, g, h, i, e int32
	var c int64
	f = m.G0
	b = f - 32
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	d = Fn26868(m, l0, l1, l3, l4, l5, b+4, 0, l6, l7, l8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < h {
	} else {
		if l4 < d {
			*(*int32)(unsafe.Add(a, uint32(l8))) = 15
		} else {
			if l7 == 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(l8)))
				if 0 < i {
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(l7)+20))
					if e <= 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(l8))) = e
					}
				}
			}
		}
	}
	m.G0 = b + 32
	return d
}
func Fn26895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var n, o, x, e, d, g, r, s, p, h, y, t, q, u, z, i int32
	var v, j, c, A, B, C, f, a, k, D, w, l int32
	n = l1
	o = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	*(*uint16)(unsafe.Add(b, uint32(e)+14)) = uint16(n)
	if l2 <= o {
		l = o
		goto c
	}
	if n&63488 == 55296 {
		goto f
	}
	k = l2 << 1
g:
	D = int32(*(*uint16)(unsafe.Add(b, uint32(k+(l0-2)))))
	if n != D {
		goto h
	}
	l = l0 + k - 2
c:
	m.G0 = e + 16
	return l
f:
	if e+14 == 0 {
		goto i
	}
	if l0 == 0 {
		goto j
	}
	if l2 < -1 {
		goto k
	}
	d = int32(*(*uint16)(unsafe.Add(b, uint32(e+14))))
	if d&-2048 == 55296 {
		goto l
	}
	if l2 < 0 {
		goto m
	}
	if l2 == 0 {
		goto n
	}
	h = l2 << 1
o:
	y = int32(*(*uint16)(unsafe.Add(b, uint32(l0-2+h))))
	if y == d {
		goto p
	}
	t = h - 2
	if t != 0 {
		h = t
		goto o
	}
	a = 0
a:
	l = a
	goto c
i:
	a = l0
	goto a
j:
	a = 0
	goto a
k:
	a = 0
	goto a
b:
	a = f
	goto a
p:
	f = l0 + h - 2
	goto b
l:
	if l2 < 0 {
		goto q
	}
	i = l2
r:
	if i < 1 {
		goto s
	}
	if i == 0 {
		goto t
	}
	v = l0 + i<<1
	j = v
u:
	c = j - 2
	A = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if A != d {
		goto d
	}
	if l0 == c {
		goto e
	}
	if d&64512 != 56320 {
		goto e
	}
	B = int32(*(*uint16)(unsafe.Add(b, uint32(c-2))))
	if B&64512 == 55296 {
		goto d
	}
e:
	if j == v {
		f = c
		goto b
	}
	if d&64512 != 55296 {
		f = c
		goto b
	}
	C = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if C&64512 != 56320 {
		f = c
		goto b
	}
d:
	if c != l0+0 {
		j = c
		goto u
	}
	a = 0
	goto a
m:
	g = l0
	r = 0
v:
	s = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if s == d {
		goto w
	}
	p = r
x:
	if s != 0 {
		g = g + 2
		r = p
		goto v
	}
	f = p
	goto b
w:
	p = g
	goto x
n:
	a = 0
	goto a
q:
	q = 0
y:
	u = q + 2
	z = int32(*(*uint16)(unsafe.Add(b, uint32(l0+q))))
	if z != 0 {
		q = u
		goto y
	}
	i = (u - 2) >> 1
	goto r
s:
	a = 0
	goto a
t:
	a = 0
	goto a
h:
	w = k - 2
	if w != 0 {
		k = w
		goto g
	}
	l = o
	goto c
}
func Fn26898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, o, c, h, i, d, e, j, k, p, f, l, n, a int32
	if l2 <= 0 {
		goto b
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
	c = g - o
	if g == 0 {
		a = c
		goto a
	}
	if c != 0 {
		a = c
		goto a
	}
	h = l2 - 1
	if h == 0 {
		goto c
	}
	i = 2
	d = l0 + i
	e = l1 + i
	j = h
d:
	k = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	f = k - p
	if k == 0 {
		a = f
		goto a
	}
	if f != 0 {
		a = f
		goto a
	}
	l = 2
	n = j - 1
	if n != 0 {
		d = d + l
		e = e + l
		j = n
		goto d
	}
	return 0
b:
	return 0
a:
	return a
c:
	return 0
}
func Fn26970(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var z, c, h, A, n, o, B, i, j, C, k, p, d, q, r, s int32
	var e, a, D, t, E, F, G, g, u, v, w, f, x, l, H int32
	var y int64
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = z
	h = 0
f:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	if n < 0 {
		goto g
	}
	o = n >> 5
h:
	if o <= c {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	if i < 0 {
		goto i
	}
	j = i >> 5
j:
	if uint32(j) <= uint32(c) {
		e = 65535
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if i&2 != 0 {
		goto k
	}
	k = C
l:
	p = k + c<<1
	d = int32(*(*uint16)(unsafe.Add(b, uint32(p))))
	if d&63488 != 55296 {
		e = d
		goto a
	}
	if d&1024 == 0 {
		goto m
	}
	if c <= 0 {
		e = d
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(b, uint32(p-2))))
	if s&64512 != 55296 {
		e = d
		goto a
	}
	e = d + s<<10 - 56613888
a:
	a = e
n:
	if uint32(a) <= 55295 {
		goto o
	}
	if uint32(a) <= 65535 {
		goto p
	}
	if 1114111 < uint32(a) {
		g = 4756
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[199]))))
	G = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+F<<1)+uint32(_consts[200]))))
	g = a&31 + G<<2
c:
	u = int32(*(*uint16)(unsafe.Add(b, uint32(g<<1)+uint32(_consts[200]))))
	if 703 < uint32(u) {
		goto e
	}
	v = int32(uint32(u) >> 6)
	if v == 0 {
		goto e
	}
	f = v - 1
b:
	x = base.I32_extend8_s(f)
	if 10 <= x {
		goto q
	}
	l = x
r:
	if l < 0 {
		goto d
	}
	y = base.I64_extend_i32_u(l) + base.I64_extend_i32_s(h)*10
	if y <= 2147483647 {
		c = c + 1
		h = base.I32_wrap_i64(y)
		goto f
	}
	return -1
d:
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == H {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	return h
g:
	o = A
	goto h
i:
	j = B
	goto j
k:
	k = l0 + 6
	goto l
m:
	q = c + 1
	if q == j {
		e = d
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(b, uint32(k+q<<1))))
	if r&64512 != 56320 {
		e = d
		goto a
	}
	a = d<<10 + r - 56613888
	goto n
e:
	if uint32(a-97) <= 25 {
		f = a - 87
		goto b
	}
	if uint32(a-65) <= 25 {
		f = a - 55
		goto b
	}
	if uint32(a-65345) <= 25 {
		f = a - 55
		goto b
	}
	if 26 <= uint32(a-65313) {
		goto t
	}
	w = a - 23
u:
	f = w
	goto b
o:
	D = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[200]))))
	g = a&31 + D<<2
	goto c
p:
	if uint32(a) < 56320 {
		goto v
	}
	t = 0
w:
	E = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+t)+uint32(_consts[200]))))
	g = a&31 + E<<2
	goto c
v:
	t = 640
	goto w
t:
	w = -1
	goto u
q:
	l = -1
	goto r
s:
	return -1
}
func Fn27054(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, bc, j, B, aw, V, bd, W, ax, X, Y, be, ay, bf, az, r int32
	var b, bg, Z, aA, aB, aa, aC, C, aD, aE, ab, aF, D, aG, ac, ad int32
	var aH, E, aI, aJ, f, d, g, s, bh, F, G, ae, af, aK, ag, aL int32
	var aM, ah, t, u, v, k, l, n, H, I, aN, aO, ai, aP, aQ, aR int32
	var J, K, bi, bj, bk, aS, bl, bm, aj, aT, ak, c, al, aU, aV, am int32
	var aW, L, aX, aY, an, aZ, N, a0, ao, ap, a1, O, a2, a3, h, e int32
	var i, w, bn, P, Q, aq, ar, a4, as, a5, a6, at, x, y, z, o int32
	var p, q, R, S, a7, a8, au, a9, ba, bb, T, U, bo, bp, av int32
	_, _ = bj, bp
	A = 0
	bc = m.G0
	j = bc - 1056
	m.G0 = j
	B = 9109123
	Fn27733(m)
	a = m.M
	aw = Fn27947(m, B, 61)
	a = m.M
	if B == aw {
		goto l
	}
	V = aw - B
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[227]))))
	if bd != 0 {
		r = A
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[91]))
	if W == 0 {
		r = A
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if ax == 0 {
		r = A
		goto c
	}
	X = ax
	Y = W + 4
m:
	be = Fn27958(m, B, X, V)
	a = m.M
	if be == 0 {
		goto n
	}
o:
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if az != 0 {
		X = az
		Y = Y + 4
		goto m
	}
	r = A
c:
	b = r
p:
	if b == 0 {
		goto j
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bg == 0 {
		goto j
	}
	Z = 1023
	if (l0^b)&3 != 0 {
		goto q
	}
	if b&3 == 0 {
		goto r
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aA)
	if aA == 0 {
		goto s
	}
	aB = 1
	aa = l0 + aB
	aC = 1022
	C = b + aB
	if C&3 == 0 {
		f = aa
		d = C
		g = aC
		s = 1
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aD)
	if aD == 0 {
		k = aa
		l = C
		n = aC
		goto a
	}
	aE = 2
	ab = l0 + aE
	aF = 1021
	D = b + aE
	if D&3 == 0 {
		f = ab
		d = D
		g = aF
		s = 1
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aG)
	if aG == 0 {
		k = ab
		l = D
		n = aF
		goto a
	}
	ac = 3
	ad = l0 + ac
	aH = 1020
	E = b + ac
	if E&ac == 0 {
		f = ad
		d = E
		g = aH
		s = 1
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aI)
	if aI == 0 {
		k = ad
		l = E
		n = aH
		goto a
	}
	aJ = 4
	f = l0 + aJ
	d = b + aJ
	g = 1019
	s = 1
d:
	if s == 0 {
		J = f
		K = d
		goto f
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bh == 0 {
		t = f
		u = d
		v = g
		goto g
	}
	if uint32(g) < 4 {
		t = f
		u = d
		v = g
		goto g
	}
	F = f
	G = d
	ae = g
t:
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	aK = -2139062144
	if (16843008-af|af)&aK != aK {
		k = F
		l = G
		n = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af
	ag = 4
	aL = F + ag
	aM = G + ag
	ah = ae - ag
	if 3 < uint32(ah) {
		F = aL
		G = aM
		ae = ah
		goto t
	}
	t = aL
	u = aM
	v = ah
g:
	if v == 0 {
		J = t
		K = u
		goto f
	}
	k = t
	l = u
	n = v
a:
	H = k
	I = l
	aN = n
u:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(aO)
	if aO == 0 {
		J = H
		K = I
		goto f
	}
	ai = 1
	aP = H + ai
	aQ = I + ai
	aR = aN - ai
	if aR != 0 {
		H = aP
		I = aQ
		aN = aR
		goto u
	}
	J = aP
	K = aQ
f:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bi)
	bj = Fn27955(m, K)
	a = m.M
	av = 1
k:
	m.G0 = j + 1056
	return av
j:
	bk = Fn12051(m)
	a = m.M
	aS = 1024
	bl = Fn12054(m, bk, j+1028, j, aS, j+aS)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto v
	}
	aj = 0
	aT = *(*int32)(unsafe.Add(a, uint32(j)+1024))
	ak = base.B2i32(bl == aj) & base.B2i32(aT != aj)
	if ak == aj {
		av = ak
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	al = 1023
	if (l0^c)&3 != 0 {
		goto w
	}
	if c&3 == 0 {
		goto x
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aU)
	if aU == 0 {
		goto y
	}
	aV = 1
	am = l0 + aV
	aW = 1022
	L = c + aV
	if L&3 == 0 {
		h = am
		e = L
		i = aW
		w = 1
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(aX)
	if aX == 0 {
		o = am
		p = L
		q = aW
		goto b
	}
	aY = 2
	an = l0 + aY
	aZ = 1021
	N = c + aY
	if N&3 == 0 {
		h = an
		e = N
		i = aZ
		w = 1
		goto e
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(a0)
	if a0 == 0 {
		o = an
		p = N
		q = aZ
		goto b
	}
	ao = 3
	ap = l0 + ao
	a1 = 1020
	O = c + ao
	if O&ao == 0 {
		h = ap
		e = O
		i = a1
		w = 1
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(a2)
	if a2 == 0 {
		o = ap
		p = O
		q = a1
		goto b
	}
	a3 = 4
	h = l0 + a3
	e = c + a3
	i = 1019
	w = 1
e:
	if w == 0 {
		T = h
		U = e
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bn == 0 {
		x = h
		y = e
		z = i
		goto i
	}
	if uint32(i) < 4 {
		x = h
		y = e
		z = i
		goto i
	}
	P = h
	Q = e
	aq = i
z:
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	a4 = -2139062144
	if (16843008-ar|ar)&a4 != a4 {
		o = P
		p = Q
		q = aq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar
	as = 4
	a5 = P + as
	a6 = Q + as
	at = aq - as
	if 3 < uint32(at) {
		P = a5
		Q = a6
		aq = at
		goto z
	}
	x = a5
	y = a6
	z = at
i:
	if z == 0 {
		T = x
		U = y
		goto h
	}
	o = x
	p = y
	q = z
b:
	R = o
	S = p
	a7 = q
A:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(a8)
	if a8 == 0 {
		T = R
		U = S
		goto h
	}
	au = 1
	a9 = R + au
	ba = S + au
	bb = a7 - au
	if bb != 0 {
		R = a9
		S = ba
		a7 = bb
		goto A
	}
	T = a9
	U = ba
h:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bo)
	bp = Fn27955(m, U)
	a = m.M
	av = ak
	goto k
l:
	b = 0
	goto p
B:
	r = ay + 1
	goto c
n:
	ay = X + V
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bf == 61 {
		goto B
	}
	goto o
q:
	t = l0
	u = b
	v = Z
	goto g
r:
	f = l0
	d = b
	g = Z
	s = 1
	goto d
s:
	k = l0
	l = b
	n = Z
	goto a
v:
	return 0
w:
	x = l0
	y = c
	z = al
	goto i
x:
	h = l0
	e = c
	i = al
	w = 1
	goto e
y:
	o = l0
	p = c
	q = al
	goto b
}
func Fn27119(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, v, e, l, n, i, c, j, f, o, k, p, q, g, h, r int32
	var s, w, x, y, z, t, A, u, d int32
	b = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if l0 == b {
		d = b
		goto a
	}
	l = 9293700
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if n == 0 {
		goto c
	}
	i = l0 + 33
	c = l
	j = 6
	f = n
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f != o {
		g = c
		h = f
		goto b
	}
	if o == 0 {
		g = c
		h = f
		goto b
	}
	if j == 0 {
		g = c
		h = f
		goto b
	}
	k = 1
	p = c + k
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != 0 {
		i = i + k
		c = p
		j = j - k
		f = q
		goto d
	}
	g = p
	h = 0
b:
	r = g
	s = h
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s-w != 0 {
		d = b
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	if uint32((x-58)&255) < 246 {
		d = b
		goto a
	}
	y = Fn27939(m, l0+39, e+12, 10)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t == 0 {
		d = b
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = 32
	if A|u != u {
		d = b
		goto a
	}
	d = y
a:
	m.G0 = e + 16
	return d
c:
	r = l
	s = 0
	goto e
f:
	return 0
}
func Fn27135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, c, n, o, d, p, q, e, f int32
	var g int64
	h = m.G0
	b = h - 32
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = 4294967300
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = Fn27109(m, l0, l, b+28, b+24, b, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = o
d:
	Fn27076(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d != 1 {
		goto e
	}
	e = q
f:
	f = e
g:
	m.G0 = b + 32
	return f
a:
	return 0
b:
	f = -1
	goto g
c:
	d = 7
	goto d
e:
	e = -1
	goto f
}
func Fn27273(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, a, f, g, h, b int32
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if uint32((d+127)&255) < 13 {
		a = 2
		goto c
	}
	if uint32((d+112)&255) < 12 {
		a = 3
		goto c
	}
	if d&254 == 156 {
		goto d
	}
	e = 1
e:
	a = e
c:
	if l1 < a {
		goto b
	}
	if uint32(a) <= 1 {
		b = a
		goto a
	}
	f = int32(*(*int8)(unsafe.Add(c, uint32(l0)+1)))
	if 0 <= f {
		goto b
	}
	if a == 2 {
		b = a
		goto a
	}
	g = int32(*(*int8)(unsafe.Add(c, uint32(l0)+2)))
	if 0 <= g {
		goto b
	}
	if uint32(a) < 4 {
		b = a
		goto a
	}
	h = int32(*(*int8)(unsafe.Add(c, uint32(l0)+3)))
	if h < 0 {
		b = a
		goto a
	}
b:
	b = -1
a:
	return b
d:
	e = 4
	goto e
}
func Fn27277(m *base.Module, l0 int32, l1 int32) int32 {
	k := m.M
	var e, a, f, b, l, d, g, h, i, j, c int32
	_ = l
	e = 1
	a = int32(*(*int8)(unsafe.Add(k, uint32(l0))))
	f = base.B2i32(0 <= a) | base.B2i32(uint32((a+95)&255) < 63)
	if f != 0 {
		goto b
	}
	b = 2
c:
	l = base.B2i32(l1 < b)
	if l1 < b {
		goto d
	}
	d = e
e:
	if f != 0 {
		c = d
		goto a
	}
	if l1 < b {
		c = d
		goto a
	}
	if 31 <= uint32((a+127)&255) {
		goto f
	}
g:
	g = 2
	h = int32(*(*int8)(unsafe.Add(k, uint32(l0)+1)))
	if uint32((h+-64)&255) < 63 {
		goto h
	}
	i = -1
i:
	if h < -3 {
		goto j
	}
	j = i
k:
	c = j
a:
	return c
b:
	b = e
	goto c
d:
	d = -1
	goto e
f:
	if 28 < uint32((a+32)&255) {
		c = -1
		goto a
	}
	goto g
h:
	i = g
	goto i
j:
	j = g
	goto k
}
func Fn27343(m *base.Module, l0 int32) {
	z := m.M
	var F, E, N, G, O, n, P, A, i, Q, a, R, S, e, T, U int32
	var r, V, W, X, Y, Z, aa, ab, ac, ad, ae, s, af, ag, ah, ai int32
	var aj, ak, H, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, o, aC, B, j, aD, b, aE, aF, f, aG, aH, aI int32
	var t, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, u, aT, aU, aV, aW int32
	var aX, aY, I, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, J, bf, p, C, k, bg, c, bh, bi, g, bj, bk, bl int32
	var v, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, w, bw, bx, by, bz int32
	var bA, bB, K, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, q, bS, D, l, bT, d, bU, bV, h, bW, bX, bY, x int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, y, b9, ca, cb, cc, cd int32
	var ce, L, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv int32
	F = 0
	for {
		E = l0 + F
		N = E + 28
		G = 16
		O = E + G
		n = *(*int32)(unsafe.Add(z, uint32(O)))
		P = 24
		A = int32(uint32(n) >> (uint(P) % 32))
		i = 1
		Q = A << (uint(i) % 32)
		a = 27
		R = Q ^ n>>31&a
		S = R ^ A
		e = 7
		T = S << (uint(i) % 32)
		U = int32(uint32(base.I32_extend8_s(S))>>(uint(e)%32))&a ^ T
		r = int32(uint32(n) >> (uint(G) % 32))
		V = r << (uint(i) % 32)
		W = int32(uint32(base.I32_extend8_s(r))>>(uint(e)%32))&a ^ V
		X = W << (uint(i) % 32)
		Y = X ^ int32(uint32(base.I32_extend8_s(V))>>(uint(e)%32))&a
		Z = Y ^ r
		aa = n << (uint(i) % 32)
		ab = aa ^ int32(uint32(base.I32_extend8_s(n))>>(uint(e)%32))&a
		ac = ab << (uint(i) % 32)
		ad = ac ^ int32(uint32(base.I32_extend8_s(aa))>>(uint(e)%32))&a
		ae = 8
		s = int32(uint32(n) >> (uint(ae) % 32))
		af = s << (uint(i) % 32)
		ag = int32(uint32(base.I32_extend8_s(s))>>(uint(e)%32))&a ^ af
		ah = ag ^ s
		ai = ah << (uint(i) % 32)
		aj = int32(uint32(base.I32_extend8_s(ah))>>(uint(e)%32))&a ^ ai
		ak = aj ^ s
		H = 255
		al = n ^ ab
		am = al << (uint(i) % 32)
		an = int32(uint32(base.I32_extend8_s(al))>>(uint(e)%32))&a ^ am
		ao = an ^ n
		ap = ag << (uint(i) % 32)
		aq = ap ^ int32(uint32(base.I32_extend8_s(af))>>(uint(e)%32))&a
		ar = aq ^ s
		as = r ^ W
		at = as << (uint(i) % 32)
		au = int32(uint32(base.I32_extend8_s(as))>>(uint(e)%32))&a ^ at
		av = R << (uint(i) % 32)
		aw = av ^ int32(uint32(base.I32_extend8_s(Q))>>(uint(e)%32))&a
		ax = A ^ aw
		ay = r ^ au
		az = n ^ ad
		aA = A ^ U
		aB = E + 20
		o = *(*int32)(unsafe.Add(z, uint32(aB)))
		aC = 24
		B = int32(uint32(o) >> (uint(aC) % 32))
		j = 1
		aD = B << (uint(j) % 32)
		b = 27
		aE = aD ^ o>>31&b
		aF = aE ^ B
		f = 7
		aG = aF << (uint(j) % 32)
		aH = int32(uint32(base.I32_extend8_s(aF))>>(uint(f)%32))&b ^ aG
		aI = 16
		t = int32(uint32(o) >> (uint(aI) % 32))
		aJ = t << (uint(j) % 32)
		aK = int32(uint32(base.I32_extend8_s(t))>>(uint(f)%32))&b ^ aJ
		aL = aK << (uint(j) % 32)
		aM = aL ^ int32(uint32(base.I32_extend8_s(aJ))>>(uint(f)%32))&b
		aN = aM ^ t
		aO = o << (uint(j) % 32)
		aP = aO ^ int32(uint32(base.I32_extend8_s(o))>>(uint(f)%32))&b
		aQ = aP << (uint(j) % 32)
		aR = aQ ^ int32(uint32(base.I32_extend8_s(aO))>>(uint(f)%32))&b
		aS = 8
		u = int32(uint32(o) >> (uint(aS) % 32))
		aT = u << (uint(j) % 32)
		aU = int32(uint32(base.I32_extend8_s(u))>>(uint(f)%32))&b ^ aT
		aV = aU ^ u
		aW = aV << (uint(j) % 32)
		aX = int32(uint32(base.I32_extend8_s(aV))>>(uint(f)%32))&b ^ aW
		aY = aX ^ u
		I = 255
		aZ = o ^ aP
		a0 = aZ << (uint(j) % 32)
		a1 = int32(uint32(base.I32_extend8_s(aZ))>>(uint(f)%32))&b ^ a0
		a2 = a1 ^ o
		a3 = aU << (uint(j) % 32)
		a4 = a3 ^ int32(uint32(base.I32_extend8_s(aT))>>(uint(f)%32))&b
		a5 = a4 ^ u
		a6 = t ^ aK
		a7 = a6 << (uint(j) % 32)
		a8 = int32(uint32(base.I32_extend8_s(a6))>>(uint(f)%32))&b ^ a7
		a9 = aE << (uint(j) % 32)
		ba = a9 ^ int32(uint32(base.I32_extend8_s(aD))>>(uint(f)%32))&b
		bb = B ^ ba
		bc = t ^ a8
		bd = o ^ aR
		be = B ^ aH
		J = 24
		bf = E + J
		p = *(*int32)(unsafe.Add(z, uint32(bf)))
		C = int32(uint32(p) >> (uint(J) % 32))
		k = 1
		bg = C << (uint(k) % 32)
		c = 27
		bh = bg ^ p>>31&c
		bi = bh ^ C
		g = 7
		bj = bi << (uint(k) % 32)
		bk = int32(uint32(base.I32_extend8_s(bi))>>(uint(g)%32))&c ^ bj
		bl = 16
		v = int32(uint32(p) >> (uint(bl) % 32))
		bm = v << (uint(k) % 32)
		bn = int32(uint32(base.I32_extend8_s(v))>>(uint(g)%32))&c ^ bm
		bo = bn << (uint(k) % 32)
		bp = bo ^ int32(uint32(base.I32_extend8_s(bm))>>(uint(g)%32))&c
		bq = bp ^ v
		br = p << (uint(k) % 32)
		bs = br ^ int32(uint32(base.I32_extend8_s(p))>>(uint(g)%32))&c
		bt = bs << (uint(k) % 32)
		bu = bt ^ int32(uint32(base.I32_extend8_s(br))>>(uint(g)%32))&c
		bv = 8
		w = int32(uint32(p) >> (uint(bv) % 32))
		bw = w << (uint(k) % 32)
		bx = int32(uint32(base.I32_extend8_s(w))>>(uint(g)%32))&c ^ bw
		by = bx ^ w
		bz = by << (uint(k) % 32)
		bA = int32(uint32(base.I32_extend8_s(by))>>(uint(g)%32))&c ^ bz
		bB = bA ^ w
		K = 255
		bC = p ^ bs
		bD = bC << (uint(k) % 32)
		bE = int32(uint32(base.I32_extend8_s(bC))>>(uint(g)%32))&c ^ bD
		bF = bE ^ p
		bG = bx << (uint(k) % 32)
		bH = bG ^ int32(uint32(base.I32_extend8_s(bw))>>(uint(g)%32))&c
		bI = bH ^ w
		bJ = v ^ bn
		bK = bJ << (uint(k) % 32)
		bL = int32(uint32(base.I32_extend8_s(bJ))>>(uint(g)%32))&c ^ bK
		bM = bh << (uint(k) % 32)
		bN = bM ^ int32(uint32(base.I32_extend8_s(bg))>>(uint(g)%32))&c
		bO = C ^ bN
		bP = v ^ bL
		bQ = p ^ bu
		bR = C ^ bk
		q = *(*int32)(unsafe.Add(z, uint32(N)))
		bS = 24
		D = int32(uint32(q) >> (uint(bS) % 32))
		l = 1
		bT = D << (uint(l) % 32)
		d = 27
		bU = bT ^ q>>31&d
		bV = bU ^ D
		h = 7
		bW = bV << (uint(l) % 32)
		bX = int32(uint32(base.I32_extend8_s(bV))>>(uint(h)%32))&d ^ bW
		bY = 16
		x = int32(uint32(q) >> (uint(bY) % 32))
		bZ = x << (uint(l) % 32)
		b0 = int32(uint32(base.I32_extend8_s(x))>>(uint(h)%32))&d ^ bZ
		b1 = b0 << (uint(l) % 32)
		b2 = b1 ^ int32(uint32(base.I32_extend8_s(bZ))>>(uint(h)%32))&d
		b3 = b2 ^ x
		b4 = q << (uint(l) % 32)
		b5 = b4 ^ int32(uint32(base.I32_extend8_s(q))>>(uint(h)%32))&d
		b6 = b5 << (uint(l) % 32)
		b7 = b6 ^ int32(uint32(base.I32_extend8_s(b4))>>(uint(h)%32))&d
		b8 = 8
		y = int32(uint32(q) >> (uint(b8) % 32))
		b9 = y << (uint(l) % 32)
		ca = int32(uint32(base.I32_extend8_s(y))>>(uint(h)%32))&d ^ b9
		cb = ca ^ y
		cc = cb << (uint(l) % 32)
		cd = int32(uint32(base.I32_extend8_s(cb))>>(uint(h)%32))&d ^ cc
		ce = cd ^ y
		L = 255
		cf = q ^ b5
		cg = cf << (uint(l) % 32)
		ch = int32(uint32(base.I32_extend8_s(cf))>>(uint(h)%32))&d ^ cg
		ci = ch ^ q
		cj = ca << (uint(l) % 32)
		ck = cj ^ int32(uint32(base.I32_extend8_s(b9))>>(uint(h)%32))&d
		cl = ck ^ y
		cm = x ^ b0
		cn = cm << (uint(l) % 32)
		co = int32(uint32(base.I32_extend8_s(cm))>>(uint(h)%32))&d ^ cn
		cp = bU << (uint(l) % 32)
		cq = cp ^ int32(uint32(base.I32_extend8_s(bT))>>(uint(h)%32))&d
		cr = D ^ cq
		cs = x ^ co
		ct = q ^ b7
		cu = D ^ bX
		*(*int32)(unsafe.Add(z, uint32(N))) = ((bX^b3)<<(uint(l)%32)^(int32(uint32(base.I32_extend8_s(bW))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(b6))>>(uint(h)%32))&d^b7<<(uint(l)%32)))^int32(uint32(base.I32_extend8_s(b3))>>(uint(h)%32))&d^ce<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(ce))>>(uint(h)%32))&d^q^D^x)&L<<(uint(b8)%32) | ((ci^(cl^co))<<(uint(l)%32)^(int32(uint32(base.I32_extend8_s(cn))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(cp))>>(uint(h)%32))&d^cq<<(uint(l)%32)))^int32(uint32(base.I32_extend8_s(cl))>>(uint(h)%32))&d^int32(uint32(base.I32_extend8_s(ci))>>(uint(h)%32))&d^D^x^y)&L | (int32(uint32(base.I32_extend8_s(cj))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(cg))>>(uint(h)%32))&d^cr<<(uint(l)%32))^ck<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(cr))>>(uint(h)%32))&d^(ch^cs)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(cs))>>(uint(h)%32))&d^q^D^y)&L<<(uint(bY)%32) | (int32(uint32(base.I32_extend8_s(cc))>>(uint(h)%32))&d^(int32(uint32(base.I32_extend8_s(b1))>>(uint(h)%32))&d^(b2^ct)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(ct))>>(uint(h)%32))&d)^(cu^cd)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(cu))>>(uint(h)%32))&d^q^x^y)<<(uint(bS)%32)
		*(*int32)(unsafe.Add(z, uint32(bf))) = ((bk^bq)<<(uint(k)%32)^(int32(uint32(base.I32_extend8_s(bj))>>(uint(g)%32))&c^(int32(uint32(base.I32_extend8_s(bt))>>(uint(g)%32))&c^bu<<(uint(k)%32)))^int32(uint32(base.I32_extend8_s(bq))>>(uint(g)%32))&c^bB<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bB))>>(uint(g)%32))&c^p^C^v)&K<<(uint(bv)%32) | ((bF^(bI^bL))<<(uint(k)%32)^(int32(uint32(base.I32_extend8_s(bK))>>(uint(g)%32))&c^(int32(uint32(base.I32_extend8_s(bM))>>(uint(g)%32))&c^bN<<(uint(k)%32)))^int32(uint32(base.I32_extend8_s(bI))>>(uint(g)%32))&c^int32(uint32(base.I32_extend8_s(bF))>>(uint(g)%32))&c^C^v^w)&K | (int32(uint32(base.I32_extend8_s(bG))>>(uint(g)%32))&c^(int32(uint32(base.I32_extend8_s(bD))>>(uint(g)%32))&c^bO<<(uint(k)%32))^bH<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bO))>>(uint(g)%32))&c^(bE^bP)<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bP))>>(uint(g)%32))&c^p^C^w)&K<<(uint(bl)%32) | (int32(uint32(base.I32_extend8_s(bz))>>(uint(g)%32))&c^(int32(uint32(base.I32_extend8_s(bo))>>(uint(g)%32))&c^(bp^bQ)<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bQ))>>(uint(g)%32))&c)^(bR^bA)<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bR))>>(uint(g)%32))&c^p^v^w)<<(uint(J)%32)
		*(*int32)(unsafe.Add(z, uint32(aB))) = ((aH^aN)<<(uint(j)%32)^(int32(uint32(base.I32_extend8_s(aG))>>(uint(f)%32))&b^(int32(uint32(base.I32_extend8_s(aQ))>>(uint(f)%32))&b^aR<<(uint(j)%32)))^int32(uint32(base.I32_extend8_s(aN))>>(uint(f)%32))&b^aY<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(aY))>>(uint(f)%32))&b^o^B^t)&I<<(uint(aS)%32) | ((a2^(a5^a8))<<(uint(j)%32)^(int32(uint32(base.I32_extend8_s(a7))>>(uint(f)%32))&b^(int32(uint32(base.I32_extend8_s(a9))>>(uint(f)%32))&b^ba<<(uint(j)%32)))^int32(uint32(base.I32_extend8_s(a5))>>(uint(f)%32))&b^int32(uint32(base.I32_extend8_s(a2))>>(uint(f)%32))&b^B^t^u)&I | (int32(uint32(base.I32_extend8_s(a3))>>(uint(f)%32))&b^(int32(uint32(base.I32_extend8_s(a0))>>(uint(f)%32))&b^bb<<(uint(j)%32))^a4<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(bb))>>(uint(f)%32))&b^(a1^bc)<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(bc))>>(uint(f)%32))&b^o^B^u)&I<<(uint(aI)%32) | (int32(uint32(base.I32_extend8_s(aW))>>(uint(f)%32))&b^(int32(uint32(base.I32_extend8_s(aL))>>(uint(f)%32))&b^(aM^bd)<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(bd))>>(uint(f)%32))&b)^(be^aX)<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(be))>>(uint(f)%32))&b^o^t^u)<<(uint(aC)%32)
		*(*int32)(unsafe.Add(z, uint32(O))) = ((U^Z)<<(uint(i)%32)^(int32(uint32(base.I32_extend8_s(T))>>(uint(e)%32))&a^(int32(uint32(base.I32_extend8_s(ac))>>(uint(e)%32))&a^ad<<(uint(i)%32)))^int32(uint32(base.I32_extend8_s(Z))>>(uint(e)%32))&a^ak<<(uint(i)%32)^int32(uint32(base.I32_extend8_s(ak))>>(uint(e)%32))&a^n^A^r)&H<<(uint(ae)%32) | ((ao^(ar^au))<<(uint(i)%32)^(int32(uint32(base.I32_extend8_s(at))>>(uint(e)%32))&a^(int32(uint32(base.I32_extend8_s(av))>>(uint(e)%32))&a^aw<<(uint(i)%32)))^int32(uint32(base.I32_extend8_s(ar))>>(uint(e)%32))&a^int32(uint32(base.I32_extend8_s(ao))>>(uint(e)%32))&a^A^r^s)&H | (int32(uint32(base.I32_extend8_s(ap))>>(uint(e)%32))&a^(int32(uint32(base.I32_extend8_s(am))>>(uint(e)%32))&a^ax<<(uint(i)%32))^aq<<(uint(i)%32)^int32(uint32(base.I32_extend8_s(ax))>>(uint(e)%32))&a^(an^ay)<<(uint(i)%32)^int32(uint32(base.I32_extend8_s(ay))>>(uint(e)%32))&a^n^A^s)&H<<(uint(G)%32) | (int32(uint32(base.I32_extend8_s(ai))>>(uint(e)%32))&a^(int32(uint32(base.I32_extend8_s(X))>>(uint(e)%32))&a^(Y^az)<<(uint(i)%32)^int32(uint32(base.I32_extend8_s(az))>>(uint(e)%32))&a)^(aA^aj)<<(uint(i)%32)^int32(uint32(base.I32_extend8_s(aA))>>(uint(e)%32))&a^n^r^s)<<(uint(P)%32)
		cv = F + 16
		if cv != 144 {
			F = cv
			continue
		}
		break
		break
	}
	return
}
func Fn27354(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = b
	*(*int64)(unsafe.Add(a, uint32(l0 - -64))) = b
	c = *(*int64)(unsafe.Add(a, _consts[228]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int64)(unsafe.Add(a, _consts[229]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int64)(unsafe.Add(a, _consts[230]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	f = *(*int64)(unsafe.Add(a, _consts[231]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	g = *(*int64)(unsafe.Add(a, _consts[232]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g
	h = *(*int64)(unsafe.Add(a, _consts[233]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = h
	i = *(*int64)(unsafe.Add(a, _consts[234]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = i
	j = *(*int64)(unsafe.Add(a, _consts[235]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = j
	return
}
func Fn27541(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, i, j, k, d, l, e, b, c int32
	var n int64
	f = 18
	n = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(n) <= uint64(l1) {
		e = f
		goto b
	}
	g = base.I32_wrap_i64(l1)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	i = l2 & 8
	if i == 0 {
		goto c
	}
d:
	k = h + g<<4
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
		e = f
		goto b
	}
	if i != 0 {
		c = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if l&1 == 0 {
		c = d
		goto a
	}
	e = 23
b:
	if l3 != 0 {
		goto e
	}
	b = l0 + 8
f:
	if b != 0 {
		goto g
	}
h:
	c = 0
a:
	return c
c:
	j = *(*int32)(unsafe.Add(a, uint32(h+g<<4)+4))
	if j != 0 {
		c = j
		goto a
	}
	goto d
e:
	b = l3
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	goto h
}
func Fn27559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, g, h, d, e, f, i int32
	if l0 != 0 {
		goto b
	}
c:
	if l4 != 0 {
		goto d
	}
e:
	return 0
f:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if l1 != 0 {
		goto g
	}
h:
	if f&65535 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	return i
b:
	b = l0
	c = 0
j:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if g != l2 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l3&768&h == 0 {
		d = c
		goto a
	}
	if 0 <= c {
		goto f
	}
	d = c + 1
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		b = e
		c = d
		goto j
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
	goto e
g:
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(f)
	goto h
i:
	return 24456048
}
func Fn27598(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var c, l, d, n, o, h, p, i, j, e, q, r, s, t, u, v int32
	var w, b int32
	var k, x, f, g, y, z int64
	c = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	if uint64(l2) <= uint64(l0) {
		goto e
	}
	s = Fn27653(m, l3, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s < 0 {
		b = c
		goto a
	}
	z = Fn27651(m, l3, d+12, 4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if z != 4 {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	b = base.B2i32(v == w)
a:
	m.G0 = d + 16
	return b
e:
	k = l0 - l2
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(x) < uint64(k) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = k
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(o)
	h = 0
g:
	if h < 0 {
		b = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p != 1 {
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	g = f + 4
	if uint64(g) < uint64(f) {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(g) <= uint64(y) {
		goto h
	}
c:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(i)
	e = i
d:
	if e == 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	b = base.B2i32(q == r)
	goto a
f:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	h = -1
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j != 0 {
		*(*int64)(unsafe.Add(a, uint32(l1)+16)) = g
		e = j + base.I32_wrap_i64(f)
		goto d
	}
	e = 0
	goto d
b:
	return 0
}
func Fn27610(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, d, e, f, b, l, g, n, o, h, i, c, p int32
	var q int64
	_ = q
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto c
	}
	d = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == 0 {
		goto d
	}
	f = e - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	b = 0
	if f != 0 {
		c = b
		goto a
	}
	q = Fn27609(m, l0, 0, 0, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		c = b
		goto a
	}
	n = Fn27610(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if 0 <= n {
		c = b
		goto a
	}
	h = b
	i = 20
e:
	if d != 0 {
		goto f
	}
g:
	c = h
a:
	p = m.G0
	m.G0 = p + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = -1
	i = 18
	goto e
b:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	goto g
}
func Fn27643(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	a := m.M
	var f, g, e int64
	var h, b, c, d int32
	switch l3 {
	case 0, 2, 5, 19, 20:
		e = 0
		goto b
	case 1, 4, 6, 7, 18, 21:
		goto c
	case 3:
		goto d
	case 8, 9, 10, 11, 12, 13, 15, 17:
		goto e
	case 14:
		goto f
	default:
	}
	d = l0 + 12
	if d != 0 {
		goto g
	}
a:
	e = -1
b:
	return e
f:
	if uint64(l2) <= 7 {
		goto h
	}
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	return g
e:
	b = l0 + 12
	if b != 0 {
		goto i
	}
j:
	goto a
c:
	f = Fn27609(m, l0, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto k
	}
	return f
d:
	return 64
k:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 28
	goto j
h:
	c = l0 + 12
	if c != 0 {
		goto l
	}
m:
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 20
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 28
	goto a
}
func Fn27730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, J, j, n, o, K, L, b, p, q, h, N, r, O, k, s int32
	var P, c, t, u, i, Q, v, R, l int32
	var d, S, T, U, V, w, f, x, y, z, A, B, W, X, Y, e int64
	var Z, aa, ab, ac, C, g, D, E, F, G, H, ad, ae, af int64
	if l0 != -2 {
		goto c
	}
d:
	J = m.G0
	j = J - 16
	m.G0 = j
	n = Fn27732(m, l1, j+12, 25709156, 25709160, 1)
	a = m.M
	o = -1
	if n == o {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[132]))
	L = m.G0
	b = L + -64
	m.G0 = b
	p = -1
	q = Fn27718(m, n, (l3^p)&1, K, b)
	a = m.M
	if q != 0 {
		goto f
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = d
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = U
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = d
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = d
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+56))
	f = 1000000000
	x = base.I64_div_u_s(w, f)
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	z = base.I64_div_u_s(y, f)
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	B = base.I64_div_u_s(A, f)
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = B
	W = A - B*f
	*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(W)
	X = y - z*f
	*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(X)
	Y = w - x*f
	*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(Y)
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = h
	*(*int64)(unsafe.Add(a, uint32(l2)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+124)) = d
	*(*int64)(unsafe.Add(a, uint32(l2)+116)) = d
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	r = (N - 2) & 255
	if 5 < uint32(r) {
		k = h
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[157]))))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = O
	k = h
a:
	m.G0 = b - -64
	s = k
g:
	m.G0 = j + 16
	return s
h:
	P = m.G0
	c = P + -64
	m.G0 = c
	t = -1
	u = Fn27718(m, l0, (l3^t)&1, l1, c)
	a = m.M
	if u != 0 {
		goto i
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = e
	Z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ab
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = e
	ac = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = e
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = i
	C = *(*int64)(unsafe.Add(a, uint32(c)+56))
	g = 1000000000
	D = base.I64_div_u_s(C, g)
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+48))
	F = base.I64_div_u_s(E, g)
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+40))
	H = base.I64_div_u_s(G, g)
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = H
	ad = G - H*g
	*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(ad)
	ae = E - F*g
	*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(ae)
	af = C - D*g
	*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(af)
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = i
	*(*int64)(unsafe.Add(a, uint32(l2)+132)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+124)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+116)) = e
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	v = (Q - 2) & 255
	if 5 < uint32(v) {
		l = i
		goto b
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[157]))))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = R
	l = i
b:
	m.G0 = c - -64
	return l
c:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if I != 47 {
		goto h
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[25])) = 44
	s = o
	goto g
f:
	*(*int32)(unsafe.Add(a, _consts[25])) = q
	k = p
	goto a
i:
	*(*int32)(unsafe.Add(a, _consts[25])) = u
	l = t
	goto b
}
func Fn27747(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, f, k, u, c, e, v, w, l, n, o, x, d, b, g, p int32
	var y, h, q, r, i, z, j, s int32
	_, _ = v, z
	t = m.G0
	f = t - 16
	m.G0 = f
	k = Fn27732(m, l0, f+12, 25709156, 25709160, 1)
	a = m.M
	if k == -1 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[132]))
	c = Fn27725(m, k, u, 67117060)
	a = m.M
	if c == -1 {
		j = 0
		goto b
	}
	e = 0
	v = base.B2i32(c < e)
	if c < e {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[155]))
	if w <= c {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[156]))
	if l == 0 {
		goto g
	}
	n = l + c*20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 <= o {
		d = o
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if x != 1 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 8
	i = 0
h:
	if i != 0 {
		j = i
		goto b
	}
	z = Fn12021(m, c)
	a = m.M
	j = 0
b:
	s = j
i:
	m.G0 = f + 16
	return s
f:
	*(*int32)(unsafe.Add(a, _consts[25])) = 44
	s = 0
	goto i
d:
	i = r
	goto h
a:
	b = Fn27977(m, 40)
	a = m.M
	if b != 0 {
		goto j
	}
	q = 0
k:
	r = q
	goto d
c:
	if c < e {
		r = e
		goto d
	}
	d = c
	goto a
g:
	d = c
	goto a
j:
	g = Fn27977(m, 4096)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto l
	}
	p = Fn27716(m, d, g, 4096, 0, b+28)
	a = m.M
	if p != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = b
e:
	q = h
	goto k
l:
	Fn27978(m, b)
	a = m.M
	h = 0
	goto e
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn27978(m, y)
	a = m.M
	Fn27978(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[25])) = p
	h = 0
	goto e
}
func Fn27795(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if uint32(l0) <= 250 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(c, _consts[25])) = 28
	return -1
c:
	if -2 < a {
		goto d
	}
	switch a&255 - 1 {
	case 0:
		b = 200809
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto g
	case 5, 6:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
d:
	b = a
e:
	return b
a:
	a = int32(*(*int16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[236]))))
	if a != 0 {
		goto c
	}
	goto b
i:
	return 0
h:
	return 1
j:
	return 2147483647
g:
	return 65536
f:
	return 131072
}
func Fn27826(m *base.Module, l0 float64) float64 {
	var b, n, o, a, i, f, p, q, r, c, s, t, j, u, k, d float64
	var v, g, l, w float64
	var x, e, y int64
	var z, h int32
	b = base.F64_abs(l0)
	x = base.I64_reinterpret_f64(l0)
	z = base.I32_wrap_i64(int64(uint64(x)>>52)) & 2047
	if uint32(z) <= 1021 {
		goto e
	}
	o = base.F64_div(b, base.F64_sub(float64(1), b))
	a = base.F64_add(o, o)
f:
	i = float64(0)
	e = base.I64_reinterpret_f64(a)
	if e <= 4601133429810003967 {
		goto g
	}
	if uint64(e) <= 9218868437227405311 {
		goto b
	}
	g = a
a:
	l = base.F64_mul(g, float64(0.5))
h:
	if x < 0 {
		goto i
	}
	w = l
j:
	return w
e:
	if uint32(z) < 991 {
		l = b
		goto h
	}
	n = base.F64_add(b, b)
	a = base.F64_add(n, base.F64_div(base.F64_mul(b, n), base.F64_sub(float64(1), b)))
	goto f
c:
	g = v
	goto a
d:
	j = base.F64_div(c, base.F64_add(c, float64(2)))
	u = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	k = base.F64_mul(j, j)
	d = base.F64_mul(k, k)
	v = base.F64_add(base.F64_mul(s, float64(0.6931471803691238)), base.F64_add(c, base.F64_sub(base.F64_add(base.F64_mul(j, base.F64_add(u, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(k, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), t), u)))
	goto c
b:
	f = base.F64_add(a, float64(1))
	y = base.I64_reinterpret_f64(f)
	h = base.I32_wrap_i64(int64(uint64(y)>>32)) + 614242
	if uint32(h) <= 1129316351 {
		goto k
	}
	q = i
l:
	r = base.F64_convert_i32_s(int32(uint32(h)>>20) - 1023)
	c = base.F64_add(base.F64_reinterpret_i64(y&4294967295|base.I64_extend_i32_u(h&1048575+1072079006)<<32), float64(-1))
	s = r
	t = base.F64_add(base.F64_mul(r, float64(1.9082149292705877e-10)), q)
	goto d
g:
	if 13830554455654793216 <= uint64(e) {
		goto m
	}
	if uint32(base.I32_wrap_i64(int64(uint64(e)>>31))) < 2034237440 {
		goto n
	}
	if 13822319959671308288 <= uint64(e) {
		goto b
	}
	c = a
	s = i
	t = i
	goto d
m:
	if base.F64_eq(a, float64(-1)) != 0 {
		v = math.Float64frombits(uint64(0xfff0000000000000))
		goto c
	}
	g = base.F64_div(base.F64_sub(a, a), float64(0))
	goto a
n:
	g = a
	goto a
k:
	if 1074790399 < uint32(h) {
		goto o
	}
	p = base.F64_sub(a, base.F64_add(f, float64(-1)))
p:
	q = base.F64_div(p, f)
	goto l
o:
	p = base.F64_add(base.F64_sub(a, f), float64(1))
	goto p
i:
	w = base.F64_neg(l)
	goto j
}
func Fn27890(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, h, i, j, b, k, l, e int32
	_ = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c - 1 | c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != g {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&4 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = k + l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	return b << 27 >> 31
a:
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b | 32
	return -1
}
func Fn27896(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	a := m.M
	var g, b, d, e, h, f, i int32
	var j, c int64
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l1
	if 3 <= uint32(l2) {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, h, b+8, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	if f < 0 {
		goto e
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	c = j
a:
	m.G0 = b + 16
	return c
b:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	c = -1
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[25])) = 58
	c = -1
	goto a
d:
	return 0
e:
	c = base.I64_extend_i32_s(f)
	goto a
}
func Fn27923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 18436
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = a + 132
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 143
	f = Fn27967(m, a, l2, l3)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	m.G0 = a + 144
	return f
}
