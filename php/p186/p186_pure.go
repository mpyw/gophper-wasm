//go:build !arm64 && !amd64

package p186

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p185"
	"math"
	"unsafe"
)

func Fn110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn114(m, l0, l1, 3, l3, f)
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
	Fn11805(m, g)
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
	r = Fn11592(m, l0, l1, l2, l3)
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
	v = Fn11668(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	h = v
	goto o
}
func Fn112(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn11547(m, l0, d+12)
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
	n = Fn11544(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = Fn11286(m, n)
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
	Fn246(m, l0-32, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = e
		goto a
	}
b:
	return 0
}
func Fn210(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, b, h, i, j, d, k, l, n, e, f, o, p, q, r int32
	g = m.G0
	c = 16
	b = g - c
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if i == 8 {
		goto c
	}
	d = 0
d:
	k = Fn9566(m, h, d, 9069318, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	f = e - 24
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 0 {
		goto e
	}
	Fn208(m, f, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	d = l0 + c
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
	goto b
}
func Fn235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, d, e, f, b, c, j, g, k int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d != 0 {
		goto b
	}
	e = 9749860
c:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	b = Fn28022(m, f)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(k)
	return
a:
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
d:
	return
b:
	e = d
	goto c
e:
	base.MemoryCopy(m, g, f, b)
	goto f
}
func Fn243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, c, l, d, e, n, f, g, h, i, o, p, q, r, s int32
	var t, u, v, j, w int32
	_ = r
	b = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != b {
		goto c
	}
	e = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if n == 7 {
		goto d
	}
	f = 6
	g = e
	h = 9
	i = 1
e:
	Fn9530(m, h, i, 0, f, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = Fn9574(m, l1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = Fn244(m, t-32, p)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
b:
	return
c:
	c = 1
	Fn9529(m, c, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = 0
		f = d
		g = 0
		h = b
		i = d
		goto e
	}
a:
	return
f:
	j = 0
	Fn11878(m, j, 8492106, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn304(m *base.Module, l0 int32) {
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
func Fn338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, h, l, i, n, j, g, k int32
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
	if d == 0 {
		goto a
	}
	e = l0
	f = l1
	h = d
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[3]))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[3]))))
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
func Fn475(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, c, d, e, l, n, o, p, f, q int32
	_ = o
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	i = Fn9565(m, h, 8389974, b)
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
	e = Fn531(m, k, c, d, d, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = Fn9574(m, l1, n)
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
func Fn506(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, d, q, b, c, r, s, t, u, v, w, x, y, h, e int32
	var f, i, z, A, j, B, C, g, k, D, l, E, F, n, G int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	d = Fn9490(m, 656)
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
	e = 23353824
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
	B = Fn11261(m)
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
	l = Fn16136(m, D)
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
	Fn9443(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
c:
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
a:
	return
h:
	Fn9597(m, l1, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = 8703260
	h = 8801014
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = Fn28022(m, g)
	a = m.M
	i = Fn11258(m, n, g, o)
	a = m.M
	if i == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = Fn28022(m, h)
	a = m.M
	r = Fn11258(m, p, h, q)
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
	t = Fn11649(m, c)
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
func Fn722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, j, k, c, l, d, n, o, p, e int32
	f = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	j = Fn9565(m, i, 8990918, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	c = h - 71
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l != 0 {
		goto d
	}
	d = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if n != 0 {
		goto f
	}
	Fn8929(m, 9187216, 8192, 8913883, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	e = p
g:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	goto c
d:
	d = 3
	goto e
f:
	e = 1
	goto g
}
func Fn822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, p, q, r, s, k, t, e, u, v, c, w, x, f, l int32
	var g, d, n, y, h, z, i int32
	var o, A int64
	j = -1
	if l1 == 0 {
		i = j
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == 0 {
		i = j
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	if p == 1 {
		goto e
	}
	e = -2
	if b == 0 {
		d = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if u == 0 {
		d = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v == 0 {
		d = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w != b {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 31 < uint32(x-16180) {
		d = e
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 32768
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = -4294967295
	g = c + 1332
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	d = f
a:
	if d == 0 {
		goto c
	}
	n = 0
	Fn8929(m, n, 2, 8789540, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	return -1
b:
	return i
c:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(h)
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = A
	i = h
	goto b
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r = Fn13356(m, b, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if r == 0 {
		goto c
	}
	k = 0
	Fn8929(m, k, 2, 8789586, k)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return -1
	}
d:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l & 1
	goto g
}
func Fn823(m *base.Module, l0 int32) {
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
	Fn9443(m, c)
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
	Fn9443(m, d)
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
	Fn9443(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
c:
	f = Fn13360(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	return
e:
	Fn28045(m, c)
	a = m.M
	goto f
g:
	Fn28045(m, d)
	a = m.M
	goto h
i:
	Fn28045(m, b)
	a = m.M
	return
}
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, c, b, q, i, d, e, f, j, k, l, g, n, h, r, s int32
	var t, u, o, v, w, x int32
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	c = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if l1 == c {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b == q {
		goto e
	}
f:
	if b != 5 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if r^1818321779|(s^101) != 0 {
		goto b
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o = 16
	Fn10068(m, u+o, l1+o)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	return 25638072
b:
	w = Fn11562(m, l0, l1, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	return w
e:
	i = 16
	d = 0
	if b == d {
		h = d
		goto d
	}
	e = l1 + i
	f = c + i
	j = b
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k == l {
		goto h
	}
	h = k - l
d:
	if h == 0 {
		goto a
	}
	goto f
h:
	g = 1
	n = j - g
	if n != 0 {
		e = e + g
		f = f + g
		j = n
		goto g
	}
	h = d
	goto d
c:
	return 0
}
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, S, T, U, V, W, d, X, Y, e, Z, l, aa, p, h, n int32
	var ab, q, ac, ad, r, i, s, ae, f, g, t, af, o, u, v, ag int32
	var w, ah, x, y, z, j, A, k, B, C, D, E, F, G, b, c int32
	var H, I, J, K, L, N, O, P int32
	var Q, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T-8)))
	V = Fn891(m, U, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	X = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = Fn9490(m, (X-int32(uint32(Y^-1)>>30)&1)<<4 - -64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	l = e + 16
	Fn11602(m, l, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = p
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == p {
		goto b
	}
	n = e + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ab&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if q == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[16]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+q)))
	r = ad
e:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	s = i + h<<4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae != 1 {
		goto f
	}
	z = h & 3
	if z != 0 {
		goto g
	}
	F = n
	G = i
h:
	if uint32((h-1)&268435455) < 3 {
		goto b
	}
	b = F
	c = G
i:
	ak = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	H = 24
	am = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = am
	I = 16
	an = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = an
	J = 40
	ao = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ao
	K = 32
	ap = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = ap
	L = 48
	aq = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = aq
	N = 56
	ar = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = ar
	O = -64
	P = c - O
	if P != s {
		b = b - O
		c = P
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	return
d:
	Fn9528(m)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return
	}
a:
	return
c:
	r = d + 32
	goto e
f:
	f = n
	g = i
j:
	t = 4
	af = *(*int32)(unsafe.Add(a, uint32(g+t)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(g+u)))
	*(*int32)(unsafe.Add(a, uint32(f+u))) = v
	*(*int32)(unsafe.Add(a, uint32(f+t))) = af
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if v&65280 != 0 {
		goto k
	}
l:
	w = 12
	ah = *(*int32)(unsafe.Add(a, uint32(g+w)))
	*(*int32)(unsafe.Add(a, uint32(f+w))) = ah
	x = 16
	y = g + x
	if y != s {
		f = f + x
		g = y
		goto j
	}
	goto b
k:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
	goto l
g:
	j = n
	A = z
	k = i
m:
	ai = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aj
	B = 16
	C = j + B
	D = k + B
	E = A - 1
	if E != 0 {
		j = C
		A = E
		k = D
		goto m
	}
	F = C
	G = D
	goto h
}
func Fn936(m *base.Module, l0 int32) {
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
	Fn9443(m, c)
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
	Fn9443(m, d)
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
	Fn9443(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return
c:
	Fn12194(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
a:
	return
e:
	Fn28045(m, c)
	a = m.M
	goto f
g:
	Fn28045(m, d)
	a = m.M
	goto h
i:
	Fn28045(m, b)
	a = m.M
	return
}
func Fn972(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, a, e, f, g, c, h int32
	d = m.G0
	a = d - 32
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a + 28
	f = Fn9565(m, e, 8720096, a+16)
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
	Fn9538(m, 1, 8959225, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1042(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn21697(m, 128, 911, 97, 71, 25)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[17]))
	F = Fn9574(m, l1, E)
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
	Fn9528(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	return
f:
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn11878(m, 0, 8835653, c)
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
	p = 8676233
l:
	r = p
	goto j
g:
	z = *(*int32)(unsafe.Add(a, _consts[19]))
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
func Fn1077(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn9547(m, b, f)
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
	Fn9530(m, h, j, 0, k, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9656(m, t, u, 8821760, 4, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9529(m, e, e)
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
func Fn1078(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn9547(m, b, f)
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
	Fn9530(m, h, j, 0, k, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9656(m, t, u, 8823312, 8, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9529(m, e, e)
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
func Fn1090(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, f, o, p, q, c, d, g, r, e int32
	var s, t int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9565(m, i, 8580701, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = Fn12503(m, 0, l, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = q - 16
	d = 0
	if c == d {
		e = d
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		e = d
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	e = r
c:
	if e != 0 {
		goto f
	}
d:
	Fn397(m, c, f, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
e:
	Fn1206(m, 11, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	Fn402(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1095(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, d, i, j, k, l, n, o, p int32
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	g = Fn9565(m, f, 8580701, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn12558(m, l, n, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn11878(m, 0, 9036108, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1279(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, d, c, e, j, k, l, n, o, p, f, q, r int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = d - 16
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f = Fn11261(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Fn1280(m, p+8, f, n, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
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
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn11878(m, 0, 9036108, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1381(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1206(m, 11, 1)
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
	g = 25536084
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	h = o
h:
	p = Fn9574(m, l1, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 0
	Fn1449(m, l0, r-16, d, d, d, 9908032)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return 0
e:
	l = *(*int32)(unsafe.Add(a, _consts[21]))
	h = l
	goto h
f:
	g = 25536132
	goto g
}
func Fn1408(m *base.Module, l0 int32, l1 int32) {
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
	Fn1550(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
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
b:
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn11878(m, 0, 9036108, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
c:
	Fn1549(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn1567(m, b, l1+16, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return base.B2i32(p != 0)
a:
	return base.B2i32(e != 0)
e:
	d = Fn12550(m, b, l1+16, l2)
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
	r = Fn12549(m, b, l1+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = r
	goto a
}
func Fn1543(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, c, d, i, j, k, l, n, e, f, o, p, q int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto d
	}
	if l0 != 0 {
		goto e
	}
f:
	q = m.G0
	m.G0 = q + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = l0
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		goto b
	}
	Fn12516(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	if c != 0 {
		b = c
		goto g
	}
	goto f
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 5 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn1543(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if int32(1)<<(uint(e)%32)&214028 != 0 {
		goto h
	}
	f = 0
i:
	if f != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1543(m, o)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto a
	}
c:
	return
h:
	f = base.B2i32(uint32(e) <= 17)
	goto i
}
func Fn1578(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn28022(m, g)
	a = m.M
	c = Fn9490(m, b&-8+24)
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
	Fn1206(m, 11, 1)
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
func Fn1616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, l, b, n, o, p, h, e, q, c, i, r, d, s, t, j int32
	var u, v, w, x, y, z, f, A, B, C, k int32
	_ = B
	g = Fn12247(m, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = Fn12671(m, l0, g, 0)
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
	e = Fn12771(m, p, h, l4, 32)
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
	B = Fn12663(m, b)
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
	Fn12251(m, g)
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
	u = Fn1621(m, e, b, l2, l3, c, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn12664(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn12786(m, e)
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
func Fn1660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1511(m, l0, l1, v)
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
	r = Fn1651(m, c, d)
	a = m.M
	if r != 0 {
		g = r
		goto c
	}
	goto q
j:
	return
}
func Fn1682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	h = Fn11538(m, d, c, a+12, a+8)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+12))
	Fn9443(m, j)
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
	Fn8929(m, 0, 2, 9266532, a)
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
func Fn1760(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a, e, f, i, o, g, j, k, h int32
	var l, n int64
	c = 0
	d = c
	l = 0
c:
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l1+d))))
	if uint32((a-65)&255) <= 25 {
		goto d
	}
	if a != 0 {
		f = a
		goto b
	}
	return 0
a:
	return h
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(n)
	h = 1
	goto a
b:
	i = Fn28014(m, 24632864, f)
	b = m.M
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if o == f&255 {
		goto f
	}
	g = 0
g:
	if g == 0 {
		h = c
		goto a
	}
	j = g - 24632864
	if j == -1 {
		h = c
		goto a
	}
	n = base.I64_extend_i32_u(j) | l<<4
	k = d + 1
	if k != 2 {
		d = k
		l = n
		goto c
	}
	goto e
d:
	if uint32(a-65) < 26 {
		goto h
	}
	e = a
i:
	if e&255 != 0 {
		f = e
		goto b
	}
	return 0
h:
	e = a | 32
	goto i
f:
	g = i
	goto g
}
func Fn1989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, h, i, j, k, l, c, b, n, o, p, q, r, s int32
	var t, u, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[22]))))
	Fn2048(m, e, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if g == 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	Fn2050(m, j, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if l == 0 {
		goto e
	}
b:
	return
a:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn2049(m, h, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto d
e:
	c = 0
f:
	b = l0 + c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	Fn2048(m, n, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b+1040))))
	Fn2048(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b+2064))))
	Fn2048(m, r, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))))
	Fn2048(m, t, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = c + 4
	if d != 1024 {
		c = d
		goto f
	}
	goto b
	goto b
}
func Fn2029(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, e, d float64
	b = float64(0)
	if base.F64_lt(l0, b) != 0 {
		a = base.F64_neg(l0)
	} else {
		a = l0
	}
	if base.F64_lt(a, float64(1)) != 0 {
		c = base.F64_mul(a, a)
		return base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_mul(c, float64(0.5))), c), float64(0.6666666666666666))
	}
	if base.F64_lt(a, float64(2)) != 0 {
		e = Fn27915(m, base.F64_sub(float64(2), a), float64(3))
		d = base.F64_div(e, float64(6))
	} else {
		d = b
	}
	return d
}
func Fn2039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2259(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, g, A, B, d, T, U, b, h, i, o, p, q, C, D, r int32
	var E, e, V, F, G, H, s, j, I, J, W, t, X, K, u, Y int32
	var Z, c, k, l, v, w, x, L, N, y, O, f, aa, P, Q, R int32
	var z, n, ab int32
	S = m.G0
	g = S - 16
	m.G0 = g
	A = 3
	B = l2 << (uint(A) % 32)
	d = int32(uint32(B) >> (uint(A) % 32))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if T != 0 {
		goto f
	}
	if d != 0 {
		goto g
	}
h:
	I = 0
i:
	J = B & 7
	if J == 0 {
		goto a
	}
	if I != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	t = W << (uint(J) % 32)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	K = int32(int64(t) | int64(X))
	if uint32(t) <= 255 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(K)
	u = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if Y != 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	c = int32(uint32(Z) >> 3)
	k = g + 15
	l = 0
l:
	v = u - l
	w = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if w != 0 {
		goto b
	}
	if uint32(v) < uint32(c) {
		goto b
	}
	x = k
	L = 0 - l
m:
	Fn2150(m, l0, x, 0, c)
	a = m.M
	Fn2152(m, l0)
	a = m.M
	N = x + c
	y = L - c
	if uint32(c) <= uint32(u+y) {
		x = N
		L = y
		goto m
	}
	z = N
	n = 0 - y
c:
	if uint32(n) < uint32(u) {
		k = z
		l = n
		goto l
	}
k:
	ab = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(ab)
a:
	m.G0 = g + 16
	return
f:
	I = 1
	goto i
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	b = int32(uint32(U) >> 3)
	h = l1
	i = 0
n:
	o = d - i
	p = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if p != 0 {
		goto d
	}
	if uint32(o) < uint32(b) {
		goto d
	}
	q = h
	C = 0 - i
o:
	Fn2150(m, l0, q, 0, b)
	a = m.M
	Fn2152(m, l0)
	a = m.M
	D = q + b
	r = C - b
	if uint32(b) <= uint32(d+r) {
		q = D
		C = r
		goto o
	}
	s = D
	j = 0 - r
e:
	if uint32(j) < uint32(d) {
		h = s
		i = j
		goto n
	}
	goto h
d:
	E = b - p
	if uint32(o) < uint32(E) {
		goto p
	}
	e = E
q:
	Fn2150(m, l0, h, p, e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	F = V + e
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = F
	G = h + e
	H = i + e
	if b != F {
		s = G
		j = H
		goto e
	}
	Fn2152(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	s = G
	j = H
	goto e
p:
	e = o
	goto q
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(K)
	goto a
b:
	O = c - w
	if uint32(v) < uint32(O) {
		goto r
	}
	f = O
s:
	Fn2150(m, l0, k, w, f)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	P = aa + f
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = P
	Q = k + f
	R = l + f
	if c != P {
		z = Q
		n = R
		goto c
	}
	Fn2152(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	z = Q
	n = R
	goto c
r:
	f = v
	goto s
}
func Fn2412(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, f, g, h, i, d, j, k, l, n, o int32
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2376(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if h == 8 {
		goto b
	}
	d = 0
c:
	j = Fn9566(m, g, d, 9069318, b)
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
b:
	d = l0 + 16
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n-12)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto e
}
func Fn2430(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, b, e, k, l, n, o, c, f, d, p, q int32
	_ = h
	g = *(*int32)(unsafe.Add(a, _consts[26]))
	h = Fn9574(m, l1, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = j - 8
	e = Fn9472(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11466(m, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(n)+48)) = l0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(o)+56)) = 13
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1811
		f = 0
		*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = 20829728
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
		*(*int32)(unsafe.Add(a, uint32(c)+96)) = 776
		*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
		q = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(q)+80)) = f
		return
	}
a:
	return
}
func Fn2433(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, i, j, c, k, b, d, l, n, e, o, p, q int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	Fn2376(m, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2376(m, c-16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if b == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if e != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
b:
	q = m.G0
	m.G0 = q + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
e:
	d = 0
	Fn11878(m, d, 8586326, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
f:
	m.T0[e].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, f, g, h, i, d, j, k, l, n, o int32
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2376(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if h == 8 {
		goto b
	}
	d = 0
c:
	j = Fn9566(m, g, d, 9069318, b)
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
b:
	d = l0 + 16
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n-28)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto e
}
func Fn2593(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, f, g, h, i, d, j, k, l, n, o int32
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2376(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if h == 8 {
		goto b
	}
	d = 0
c:
	j = Fn9566(m, g, d, 9069318, b)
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
b:
	d = l0 + 16
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n-12)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto e
}
func Fn2600(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, i, j, k, b, l, n, c, o, p, d, q, e, r, f int32
	var s, t int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, _consts[29]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+252))
	b = m.T0[k].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn11608(m, b, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if c != 0 {
		goto d
	}
	f = 0
	Fn11878(m, f, 8622538, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = m.G0
	m.G0 = t + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(b-8))) = d
		goto b
	}
	e = 0
	Fn11878(m, e, 8622509, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, f, g, h, i, d, j, k, l, n, o int32
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2376(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if h == 8 {
		goto b
	}
	d = 0
c:
	j = Fn9566(m, g, d, 9069318, b)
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
b:
	d = l0 + 16
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n-12)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto e
}
func Fn2675(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, f, g, h, i, d, j, k, l, n, o int32
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2376(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if h == 8 {
		goto b
	}
	d = 0
c:
	j = Fn9566(m, g, d, 9069318, b)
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
b:
	d = l0 + 16
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n-12)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto e
}
func Fn2696(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if h == 8 {
		e = l0 + d
	} else {
		e = c
	}
	j = Fn9566(m, g, e, 9069318, b)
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
func Fn2708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, h, i, j, f, k, l, b, n, o, c, p, d int32
	_, _ = g, k
	if l2 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i-32)))
	if j == 0 {
		goto c
	}
	b = Fn9472(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn11466(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1943
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 20842384
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	return b
b:
	e = 0
	g = Fn9987(m, e, 8901043, e)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
c:
	f = 0
	k = Fn9987(m, f, 8906453, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn2779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, f, g, h, i, d, j, k, l, n, o int32
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2376(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if h == 8 {
		goto b
	}
	d = 0
c:
	j = Fn9566(m, g, d, 9069318, b)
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
b:
	d = l0 + 16
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n-12)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto e
}
func Fn2819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, i, d, e, j, b, f, g, k, l, n, o, h, p, q, r int32
	var s, t int32
	if l1 == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if d == 10 {
		goto c
	}
	b = l1
	f = d
d:
	switch f&255 - 4 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn11879(m, s, b, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
b:
	c = 0
	Fn11878(m, c, 8491823, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
a:
	return 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	h = 0
	p = Fn2820(m, l0, o, h, l3, 1, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return p
e:
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = Fn2820(m, l0, g, k, l3, 1, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	b = e + 8
	f = j
	goto d
}
func Fn2825(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, f, g, h, i, d, j, k, l, n, o int32
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2376(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if h == 8 {
		goto b
	}
	d = 0
c:
	j = Fn9566(m, g, d, 9069318, b)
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
b:
	d = l0 + 16
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n-12)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto e
}
func Fn2868(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, n, d, o, e, p, c, q, r, f, g, s, h, i, j, k int32
	var t, l, u, v int32
	b = 0
	Fn2376(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != d {
		goto c
	}
	c = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 6 {
		goto d
	}
	f = 1
	g = Fn9547(m, c, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		l = g
		goto b
	}
	h = c
	i = f
	j = 9
	k = 4
e:
	Fn9530(m, j, i, 0, k, h)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
b:
	u = Fn25780(m, l+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	return
c:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = b
	i = b
	j = d
	k = 0
	goto e
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	l = r
	goto b
}
func Fn2874(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, k, b, d, l, f, n, o, p, e, q, r, g int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	h = m.G0
	c = h - 16
	m.G0 = c
	Fn2376(m, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn2852(m, l0, c+12)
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
	u = Fn11261(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	Fn9591(m, l1, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	Fn9591(m, l1, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	Fn9591(m, l1, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	Fn9591(m, l1, C)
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
	o = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[34]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+o<<1)+uint32(_consts[35]))))
	e = b&31 + p<<2
b:
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(q)
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[35]))))
	g = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[36])))
	s = int32(uint32(g) >> 26)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(s)
	t = int32(uint32(g)>>24) & 3
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(t)
	goto e
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[35]))))
	e = b&31 + l<<2
	goto b
h:
	if uint32(b) < 56320 {
		goto i
	}
	f = 0
j:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+f)+uint32(_consts[35]))))
	e = b&31 + n<<2
	goto b
i:
	f = 640
	goto j
}
func Fn2994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, t, g, u, v, h, i, b, j, k, c, d, e, l, w int32
	var n, f, o, x, p, q int32
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[37]))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[37]))))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = base.I32_rem_u_s(s*(g*g)+l2, u)
	h = l0 + v<<4 + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto a
	}
	b = h
	j = i
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l2 == k {
		goto c
	}
	if uint32(l2) < uint32(k) {
		goto a
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = l0 + x<<4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		b = p
		j = q
		goto b
	}
a:
	return 0
c:
	if l2 == 0 {
		goto e
	}
	c = j
	d = l1
	e = l2 - 1
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[37]))))
	if l != n {
		goto g
	}
	f = 1
	if e != 0 {
		c = c + f
		d = d + f
		e = e - f
		goto f
	}
g:
	o = base.B2i32(l == n)
h:
	if o == 0 {
		goto d
	}
	return b
e:
	o = 1
	goto h
}
func Fn3007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, p, g, h, i, c, d, j, k, q, l, n, o, b int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[37]))))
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
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[37]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[37]))))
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
func Fn3016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, b, l, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(f) <= uint32(e) {
		goto b
	}
	c = e
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 4
	d = 0
a:
	return d
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = f - g
	i = h >> 2
	if 4294966271 < uint32(i) {
		d = 13
		goto a
	}
	j = 2
	k = i + 1024
	b = Fn3535(m, g, k<<(uint(j)%32))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if b == 0 {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b + k<<2
	c = b + h
	goto c
d:
	return 0
}
func Fn3082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, d, f, b, j, g, h, k, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(e-c) <= uint32(l2) {
		goto a
	}
	h = c
b:
	if l2 != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k + l2
	return 0
e:
	i = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	return i
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = l2 + (e - d) + 1024
	b = Fn3535(m, d, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b + f
	g = b + (c - d)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	h = g
	goto b
f:
	return 0
c:
	base.MemoryCopy(m, h, l1, l2)
	goto d
}
func Fn3333(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, f, d, i, c, j, k, l, n, o, e int32
	_ = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = Fn2987(m, g, 96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l0 == f {
		goto c
	}
	d = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	i = *(*int32)(unsafe.Add(a, uint32(d)+84))
	c = Fn2987(m, i, 56)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	e = b
b:
	return e
a:
	return 0
c:
	d = l0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 11
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	goto f
g:
	l = Fn3135(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn3148(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn3465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, d, h, i, j, k, l, n, o, p, e, c, f int32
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
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))))
	if d == 255 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(e) <= 1114111 {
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
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if i == 59 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, l, b, 28)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn3466(m, l0, b, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return o
h:
	j = Fn3466(m, l0, b+1, l2)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e*10 + d
	goto g
}
func Fn3468(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	_ = w
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b == 0 {
		goto b
	}
	c = b - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	if c != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = Fn2950(m, d, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = Fn2950(m, g, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = Fn2950(m, j, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = Fn2950(m, n, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = Fn2950(m, q, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = Fn3364(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	w = Fn3537(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	return 0
a:
	return 0
}
func Fn3479(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn2995(m, b+8, h, c+1)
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
	q = Fn3480(m, l0, b+8)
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
func Fn3486(m *base.Module, l0 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, uint32(e<<5)+uint32(_consts[39])))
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
func Fn3495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3542(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, i, b, j, d, e, f int32
	if l0 == 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
	f = 3
c:
	return f
a:
	return 3
b:
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	g = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	i = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	b = Fn3534(m, 32768)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	if b != 0 {
		goto e
	}
	e = 2
f:
	f = e
	goto c
d:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1024
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 32768
	e = d
	goto f
}
func Fn3803(m *base.Module, l0 int32) int32 {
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
func Fn3816(m *base.Module, l0 int32, l1 int32) {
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
	b = Fn9464(m)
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
func Fn3824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3946(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn9507(m, n, 1, i, 0)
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
func Fn4041(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, b, c, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[42]))
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
a:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
c:
	return
b:
	b = Fn28022(m, d)
	a = m.M
	c = Fn9490(m, b&-8+24)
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
func Fn4233(m *base.Module) {
	a := m.M
	var i, c, b, j, k, l, d, e, f, g, h, n, o, p, q, r int32
	i = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -32
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	k = Fn12031(m, j, 8, c+-48)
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
	d = *(*int32)(unsafe.Add(a, _consts[45]))
	e = *(*int32)(unsafe.Add(a, _consts[46]))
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
	n = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[47]))))
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	p = Fn27883(m, n+24459168, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	Fn4146(m, 1, 9243252, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 25711880
	*(*int32)(unsafe.Add(a, _consts[46])) = f
	g = f
	goto d
e:
	h = d
	goto f
}
func Fn4342(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, d, c, k, l, n, o, p, e, q, r, s, f int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(d-8)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if k == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(p)+56))
	if e != 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	f = int32(uint32(s&16) >> 4)
f:
	if f != 0 {
		goto g
	}
	g = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
a:
	m.G0 = b + 16
	return
c:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
e:
	q = m.T0[e].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = q
	goto f
g:
	g = 3
	goto h
}
func Fn4343(m *base.Module, l0 int32, l1 int32) int32 {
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
		j = 8710982
	}
z:
	a = j
a:
	*(*int32)(unsafe.Add(b, uint32(c))) = a
	Fn11880(m, 8681675, c)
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
	r = Fn11703(m, q, l0, 0)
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
	o = Fn11642(m, l1, 0)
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
	j = 8705109
	goto z
l:
	a = 8780740
	goto a
k:
	a = 8800673
	goto a
s:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a = 8493992
	goto a
w:
	a = 8896023
	goto a
v:
	a = 8891287
	goto a
p:
	a = 8414685
	goto a
u:
	a = 8839066
	goto a
t:
	a = 8839331
	goto a
r:
	a = 8869551
	goto a
o:
	a = 8758555
	goto a
n:
	a = 8494133
	goto a
m:
	a = 8459864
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
func Fn4356(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, d, S, g, T, o, h, l, U, p, V, W, q, i, r int32
	var X, e, f, s, Y, n, t, u, Z, v, aa, w, x, y, j, z int32
	var k, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, ab, ac, ad, ae, af, ag, P, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as int64
	_, _ = ac, af
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+56)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	g = d + 8
	Fn11602(m, g, l0)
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
	V = *(*int32)(unsafe.Add(a, _consts[16]))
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
	af = Fn11542(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	P = Fn9498(m, 1, 96)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = P
		ai = *(*int32)(unsafe.Add(a, _consts[48]))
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
	ac = Fn11503(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4417(m *base.Module, l0 int32) {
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
	h = Fn4371(m, e, d, b, b, b, b)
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
	Fn11805(m, d)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
		goto d
	}
a:
	return
e:
	j = Fn28015(m, c-80, 9211274)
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
	Fn4332(m, k, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4422(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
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
	Fn11878(m, 0, 8895041, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4434(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, j, c, k int32
	var l, n int64
	b = Fn9466(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(e)
	l = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	f = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(f)
	g = Fn4432(m, l0, b)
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
	Fn9443(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return int32(uint32(g^-1) >> 31)
a:
	return 0
}
func Fn4458(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, i, d, c, j, k, e, l, n int32
	_ = j
	f = m.G0
	b = f - 48
	m.G0 = b
	Fn7601(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9080877
	Fn7603(m, 2, b+16)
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
	j = Fn9116(m, b+d, 16, 8953993, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 32
	m.G0 = c + e
	*(*int32)(unsafe.Add(a, uint32(b))) = 8671812
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + e
	Fn7603(m, 2, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn4678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, e, c, l, f, n, o, b, p, q, g, h, i, j, r, s int32
	var t, d int32
	k = m.G0
	e = 16
	c = k - e
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l + e
	if l2&1024 != 0 {
		goto c
	}
	b = Fn27164(m, l1, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = q
e:
	if g == 1 {
		goto f
	}
	if b == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if h != 0 {
		goto h
	}
	i = 9357320
i:
	j = i
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	Fn8929(m, 0, 2, 8580673, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn27143(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
k:
	d = 0
b:
	m.G0 = c + 16
	return d
f:
	Fn27143(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 1
	goto b
c:
	n = Fn27150(m, l1, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto k
	}
	d = 1
	goto b
a:
	return 0
d:
	g = 7
	goto e
g:
	j = 9357320
	goto j
h:
	i = h
	goto i
}
func Fn4701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, d, l, e, n, o, p int32
	_ = n
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9565(m, g, 8702610, b)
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
	l = *(*int32)(unsafe.Add(a, _consts[52]))
	e = 0
	n = Fn10008(m, l, e, 8490653, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4753(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
b:
	j = *(*int32)(unsafe.Add(a, _consts[52]))
	d = 0
	k = Fn10008(m, j, d, 8490653, d)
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
func Fn4814(m *base.Module, l0 int32) {
	a := m.M
	var b, g, h, c, i, e, j, f, d, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if g == 1 {
		goto d
	}
	Fn11326(m, 25547412, 3682, b)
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
	Fn4816(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return
d:
	Fn11325(m, b+36, 3681)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, _consts[54]))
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
func Fn4866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, b, d, k, l, n, c, o, p, q, g, r, h, s, t int32
	var u, e, v, w int32
	var i, x, y int64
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
	o = Fn27780(m, 0, i, c+8)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(c)+8))
	y = base.I64_div_u_s(x, i)
	m.G0 = c + 16
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint32)(unsafe.Add(a, uint32(p)+4)) = uint32(y)
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	g = Fn4823(m, q, b+12)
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
	Fn9221(m, l0, 0, 2, 1, 7, 8580673, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = g
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn4821(m, v)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		m.G0 = b + 16
		return e
	}
a:
	return 0
}
func Fn4867(m *base.Module, l0 int32) int32 {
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
	o = Fn27780(m, 0, i, c+8)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(c)+8))
	w = base.I64_div_u_s(v, i)
	m.G0 = c + 16
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint32)(unsafe.Add(a, uint32(p)+4)) = uint32(w)
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	g = Fn4823(m, q, b+12)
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
	Fn9221(m, l0, 0, 2, 1, 7, 8580673, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, t)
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
func Fn4890(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4828(m, b+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	return 0
b:
	h = Fn9499(m, e)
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
func Fn4975(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, c, l, b, n, d, e, f, g, h, i, o, p int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+252))
	b = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 8
	e = *(*int32)(unsafe.Add(a, uint32(l0-d)))
	*(*int32)(unsafe.Add(a, uint32(b-d))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if f != 0 {
		goto c
	}
d:
	Fn11608(m, b, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = m.G0
	m.G0 = p + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	g = b - 4
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	goto d
e:
	base.MemoryCopy(m, h, f, i)
	goto f
}
func Fn5001(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
b:
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[55]))
	o = Fn9987(m, n, 8459675, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, an, p, G, g, ao, H, q, c, b, r, h, ap, I, f, J int32
	var d, aq, K, L, i, N, s, t, ar, as, O, j, P, at, u, Q int32
	var R, S, T, v, au, U, av, V, k, W, w, x, aw, ax, X, l int32
	var Y, ay, y, Z, aa, ab, ac, z, az, ad, aA, ae, af, A, ag, B int32
	var C, aB, ah, n, ai, aj, D, aC, aD, E, ak, al, F, aE, am, aF int32
	var e, aG, aH, aI int32
	o = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	if o == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = an + l2
	G = 1
	g = Fn9498(m, p+G, G)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	q = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if q != 0 {
		goto h
	}
i:
	if l2 == 0 {
		c = g
		b = p
		goto d
	}
	base.MemoryCopy(m, q+g, l1, l2)
	c = g
	b = p
d:
	if l4 != 0 {
		goto j
	}
k:
	Fn5446(m, l0, c, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if o != 0 {
		goto l
	}
e:
	return
g:
	c = l1
	b = l2
	goto d
c:
	return
h:
	base.MemoryCopy(m, g, H+16, q)
	goto i
j:
	r = 0
	if b <= r {
		f = r
		goto f
	}
	h = r
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+h))))
	if ap == 123 {
		f = h
		goto f
	}
	I = h + 1
	if b != I {
		h = I
		goto m
	}
n:
	if b <= 0 {
		goto o
	}
	L = 0
	if b != 1 {
		goto p
	}
	T = c
	v = L
q:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = 8
	av = int32(*(*uint16)(unsafe.Add(a, uint32((au^int32(uint32(v&65280)>>(uint(U)%32)))<<1)+uint32(_consts[56]))))
	e = av ^ v<<(uint(U)%32)
a:
	aG = e & 16383
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(aG)
	goto k
r:
	if d <= 0 {
		goto s
	}
	ae = c + f
	af = 0
	if d != 1 {
		goto t
	}
	al = ae
	F = af
u:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	am = 8
	aF = int32(*(*uint16)(unsafe.Add(a, uint32((aE^int32(uint32(F&65280)>>(uint(am)%32)))<<1)+uint32(_consts[56]))))
	e = aF ^ F<<(uint(am)%32)
	goto a
b:
	if b <= 0 {
		goto v
	}
	V = 0
	if b != 1 {
		goto w
	}
	ac = c
	z = V
x:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ad = 8
	aA = int32(*(*uint16)(unsafe.Add(a, uint32((az^int32(uint32(z&65280)>>(uint(ad)%32)))<<1)+uint32(_consts[56]))))
	e = aA ^ z<<(uint(ad)%32)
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
	J = f + 1
	if b <= J {
		goto b
	}
	d = 0
z:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+(c+J)))))
	if aq == 125 {
		goto y
	}
	K = d + 1
	if f^-1+b != K {
		d = K
		goto z
	}
	goto b
o:
	e = 0
	goto a
p:
	i = c
	N = b & 2147483646
	s = L
A:
	t = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i+t))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	O = 65280
	j = 8
	P = int32(*(*uint16)(unsafe.Add(a, uint32((as^int32(uint32(s&O)>>(uint(j)%32)))<<(uint(t)%32))+uint32(_consts[56]))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32((ar^int32(uint32((P^s<<(uint(j)%32))&O)>>(uint(j)%32)))<<(uint(t)%32))+uint32(_consts[56]))))
	u = at ^ P<<(uint(j)%32)
	Q = 2
	R = i + Q
	S = N - Q
	if S != 0 {
		i = R
		N = S
		s = u
		goto A
	}
	if b&1 == 0 {
		e = u
		goto a
	}
	T = R
	v = u
	goto q
v:
	e = 0
	goto a
w:
	k = c
	W = b & 2147483646
	w = V
B:
	x = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k+x))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	X = 65280
	l = 8
	Y = int32(*(*uint16)(unsafe.Add(a, uint32((ax^int32(uint32(w&X)>>(uint(l)%32)))<<(uint(x)%32))+uint32(_consts[56]))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32((aw^int32(uint32((Y^w<<(uint(l)%32))&X)>>(uint(l)%32)))<<(uint(x)%32))+uint32(_consts[56]))))
	y = ay ^ Y<<(uint(l)%32)
	Z = 2
	aa = k + Z
	ab = W - Z
	if ab != 0 {
		k = aa
		W = ab
		w = y
		goto B
	}
	if b&1 == 0 {
		e = y
		goto a
	}
	ac = aa
	z = y
	goto x
s:
	e = 0
	goto a
t:
	A = ae
	ag = d & 2147483646
	B = af
C:
	C = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A+C))))
	ah = 65280
	n = 8
	ai = int32(*(*uint16)(unsafe.Add(a, uint32((aB^int32(uint32(B&ah)>>(uint(n)%32)))<<(uint(C)%32))+uint32(_consts[56]))))
	aj = 2
	D = A + aj
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((ai^B<<(uint(n)%32))&ah)>>(uint(n)%32))^aC)<<(uint(C)%32))+uint32(_consts[56]))))
	E = aD ^ ai<<(uint(n)%32)
	ak = ag - aj
	if ak != 0 {
		A = D
		ag = ak
		B = E
		goto C
	}
	if d&1 == 0 {
		e = E
		goto a
	}
	al = D
	F = E
	goto u
l:
	Fn9443(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn5509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, d, i, e, j, f, k, b, l, g, n int32
	h = m.G0
	c = h - 16
	m.G0 = c
	d = Fn5463(m, l1, c+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Fn9443(m, d)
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
	Fn9593(m, l2, b)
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
	var e, b, f, g, h, i, j, c, k, l, n, o, p int32
	var d, q int64
	_ = o
	e = m.G0
	b = e - 32
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	f = Fn5461(m, l2, b+28)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	c = -1
d:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if k == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = Fn11309(m, n, b+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
f:
	m.G0 = b + 32
	return c
a:
	return 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = Fn5510(m, l2, b+8, h, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		c = 0
		goto d
	}
	goto c
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = q
	goto f
}
func Fn5517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	e = Fn5461(m, l2, b+12)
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
	l = Fn11309(m, k, b+16)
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
	g = Fn5513(m, b+16, l2, o, base.B2i32(l4 != 0))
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
func Fn5821(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, b, c, g, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(f-1328)))
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		return
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = Fn9490(m, b&-8+24)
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
func Fn5918(m *base.Module, l0 int32) {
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
	Fn9443(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn9443(m, b)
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
	Fn9443(m, l)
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
	Fn9443(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, i, j, k, l, n, o, p int32
	var c float64
	d = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[57])))
	if d == 36 {
		goto b
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	if i != 1 {
		goto d
	}
	Fn9593(m, l2+81952, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
e:
	c = Fn27993(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9443(m, b)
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
	Fn9595(m, l2+81952, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[58])))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[59])))
	b = Fn5457(m, e, f)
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
func Fn5937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	var k int64
	b = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[57])))
	if b != 43 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[59])))
	if k != 2 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[60]))))
	if c != 79 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[61]))))
	if d == 75 {
		goto c
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e)+120)))
	if f != 1 {
		goto d
	}
	Fn9593(m, l2+81952, 0)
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
	Fn9593(m, l2+81952, 1)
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
func Fn5950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	var i int64
	if l3 == 0 {
		goto b
	}
	Fn5936(m, l2, l1, l2, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[57])))
	if d != 58 {
		goto c
	}
	if b&65535 != 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[59])))
	Fn9591(m, l2+81952, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
c:
	if b&65535 != 1 {
		goto e
	}
	Fn9593(m, l2+81952, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	return
d:
	i = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(i)
	return
}
func Fn6015(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[54]))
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
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	if i == j {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6017(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
d:
	d = *(*int32)(unsafe.Add(a, _consts[54]))
	if d != 0 {
		goto f
	}
b:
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
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	if i == j {
		goto a
	}
	goto b
	goto b
}
func Fn6047(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, b, n, o, p, q, r, f, s, c, g, h, i, e int32
	var t, u, v, d, w int32
	_ = p
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l-32)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if n == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if r == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if f == 0 {
		goto f
	}
	e = f
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if t != 0 {
		d = e
		goto a
	}
	u = Fn11234(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = u
a:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return
c:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
b:
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[62]))
	p = Fn9987(m, o, 8587858, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return
e:
	d = b
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c = s
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if g != 0 {
		c = g
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if h != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	e = c
	goto g
i:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(h)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i
	goto j
}
func Fn6053(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[54]))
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
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	if i == j {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6065(m *base.Module, l0 int32, l1 int32) {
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
	Fn6031(m, l0, l1, o, l+1, n, 32, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, _consts[62]))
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
func Fn6096(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, c, f, q, r, g, s, t, h, i, j, d, b, u int32
	var k, e, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if c == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&12582912 == 4194304 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = h + 16
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = 0
	if j == d {
		e = d
		goto a
	}
	b = j
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+(i-1)))))
	if 92 != u {
		goto f
	}
	e = i + b - 1
a:
	if e != 0 {
		goto g
	}
	l = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
i:
	return
b:
	Fn9528(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
j:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[54]))
	if f != 0 {
		goto k
	}
l:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto j
	}
	return
k:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	if q == r {
		goto i
	}
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	k = b - 1
	if k != 0 {
		b = k
		goto e
	}
	e = d
	goto a
g:
	l = 3
	goto h
}
func Fn6104(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
g:
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[54]))
	if g != 0 {
		goto h
	}
i:
	h = 0
	Fn11878(m, h, 8491231, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	return
h:
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = *(*int32)(unsafe.Add(a, _consts[62]))
	if v == w {
		goto f
	}
	goto i
d:
	j = i + 16
	k = 8487998
	if j == k {
		goto j
	}
	b = j
	c = k
	l = 10
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[63]))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[63]))))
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
func Fn6137(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[54]))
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
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	if i == j {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6157(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, b, c, i, j, d, k, l, e, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l&268435539 != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if e == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n&1 | 2
e:
	return
a:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[54]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	if i == j {
		goto e
	}
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn6260(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[54]))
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
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	if i == j {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6274(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, d, c, e, i, j, k, l, n, o, p, q int32
	_ = p
	f = m.G0
	b = f - 16
	m.G0 = b
	Fn6110(m, l0, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[54]))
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
	o = *(*int32)(unsafe.Add(a, _consts[62]))
	p = Fn10008(m, o, 0, 8801883, b)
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
	Fn11878(m, e, 8491231, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6284(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[54]))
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
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	if i == j {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6318(m *base.Module, l0 int32) {
	b := m.M
	var a, e, f, g, h, d, c int32
	a = -128
b:
	e = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[64])))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[65])))
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[66])))
	if g == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[67])))
	if h == 0 {
		goto f
	}
	d = a + 16
	if d != 0 {
		a = d
		goto b
	}
	return
a:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	return
c:
	c = a + 25490768
	goto a
d:
	c = a + 25490772
	goto a
e:
	c = a + 25490776
	goto a
f:
	c = a + 25490780
	goto a
}
func Fn6346(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[68]))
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
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto f
	}
g:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[69]))
	if i == 0 {
		goto h
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
i:
	*(*int32)(unsafe.Add(a, _consts[68])) = 1
	c = 3
	goto e
h:
	j = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if j&1 == 0 {
		goto i
	}
	goto a
	goto a
}
func Fn6426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, d, e, l, n, f, c, g, o, h, p, q, i, r int32
	var s int32
	_ = r
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = b - 72
	e = b - 32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l != 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto e
	}
f:
	g = 0
	Fn11878(m, g, 8895068, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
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
	Fn11805(m, b-40)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto d
g:
	h = *(*int32)(unsafe.Add(a, uint32(b-44)))
	if uint32(h) <= 3 {
		goto h
	}
	i = c
i:
	r = Fn6406(m, d, i, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c != 0 {
		goto g
	}
	goto f
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[72]))))
	q = *(*int32)(unsafe.Add(a, uint32(c+p)))
	i = q
	goto i
}
func Fn6433(m *base.Module, l0 int32) int32 {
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
	i = Fn9490(m, (as-int32(uint32(at^-1)>>30)&1)<<4+120)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	G = 72
	base.MemoryFill(m, i, int32(0), G)
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = F
	u = i + G
	Fn11602(m, u, l0)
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
	ax = *(*int32)(unsafe.Add(a, _consts[16]))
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
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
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
	ap = Fn28009(m, h+16, d+16, B)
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
	ar = *(*int32)(unsafe.Add(a, _consts[73]))
	if aq != ar {
		F = E
		goto i
	}
	goto h
o:
	ak = Fn11774(m, d)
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
func Fn6543(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, h, i, j, k, l, n, o, p, q, d int32
	_ = n
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	b = Fn9471(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	c = b + 16
	Fn27541(m, c, 32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn27510(m, b+48, c)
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
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
c:
	Fn9443(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[74]))
	n = Fn9987(m, l, 8591181, 0)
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
func Fn6554(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, g, b, h, i int32
	var j, k, l, n int64
	d = m.G0
	c = d - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	Fn27541(m, c, 32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = Fn9468(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	j = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
c:
	m.G0 = c + 32
	return
b:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
a:
	return
}
func Fn6608(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, k, d, l, n, o, e, c, p, f, q, r, s int32
	var g, t int32
	_ = n
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	b = Fn9482(m, 3608)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 15393162788864
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	k = m.G0
	d = k + -64
	m.G0 = d
	Fn27541(m, d, 64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn27444(m, b+2416, b+16, d)
	a = m.M
	o = m.G0
	e = o - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	c = 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(p+c))) = uint8(f)
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(q+c+1))) = uint8(f)
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(r+c+2))) = uint8(f)
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(s+c+3))) = uint8(f)
	g = c + 4
	if 64 != g {
		c = g
		goto c
	}
	m.G0 = d - -64
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+3600)) = uint8(t)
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
}
func Fn6628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, l, n, o, d, p, e, q int32
	_ = n
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9565(m, g, 9053415, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn11712(m, j, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn9736(m, l, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	e = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto b
	}
	if d&128 != 0 {
		goto c
	}
	Fn9443(m, c)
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
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn6656(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, c, l, d, n, e, o, p, f, g, h, q, r int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != c {
		goto b
	}
	e = l0 + 48
	o = Fn9546(m, e, b+12, 1, 0)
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
	Fn9530(m, 1, g, h, h, f)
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
	Fn9529(m, d, d)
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
func Fn6695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, n, o, p, d, q, r, e, f, s int32
	var t, u, v, w, g int32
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
	if k != n {
		goto a
	}
	o = Fn6640(m, b-56)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Fn6640(m, c-56)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	f = Fn11686(m, d, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if f != 0 {
		g = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d != t {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e != u {
		goto a
	}
	return 0
c:
	return g
a:
	v = Fn11590(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		g = v
		goto c
	}
b:
	return 0
}
func Fn6881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, g, c, h, i, j, k, l, e, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if d != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
a:
	m.G0 = b + 16
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = 0
	Fn10039(m, d, l0, g, b, c, c, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch i {
	case 0:
		goto d
	default:
	case 4:
		goto e
	}
	k = Fn11642(m, b, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = k
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Fn11805(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	e = j
	goto f
}
func Fn6906(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i, j, k, l int32
	_ = j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f = Fn9565(m, e, 8720096, b)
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
	i = *(*int32)(unsafe.Add(a, _consts[76]))
	j = Fn9987(m, i, 8767827, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6952(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	return
e:
	d = 0
	Fn11878(m, d, 8923822, d)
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
func Fn6958(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn11440(m, j, k, b+32, 8685136, 11, l1, c, c, c)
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
	Fn9528(m)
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
func Fn6959(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn11440(m, l, n, b+36, 8685120, 11, l1, c, c, c)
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
	Fn9528(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
c:
	f = 0
	Fn11878(m, f, 8923822, f)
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
func Fn6995(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, c, j, d, k, e, l int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9565(m, g, 8720096, b)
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
	Fn9538(m, 1, 9118373, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
d:
	e = 0
	Fn11878(m, e, 8923822, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7008(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, d, j, k, l, n int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9565(m, f, 8720096, b)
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
	Fn7005(m, c-120, k)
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
	Fn11878(m, d, 8923822, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7044(m *base.Module, l0 int32, l1 int32) {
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
	E = Fn6640(m, p)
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
	I = *(*int32)(unsafe.Add(a, _consts[77]))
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
	Fn9528(m)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return
	}
b:
	return
f:
	n = 0
	Fn11878(m, n, 8923822, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return
g:
	Fn6651(m, b, p)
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
func Fn7073(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, v, n, w, o, x, p, q, r, s, y, d, b, z, A int32
	var B, C, e, c, D, E, f, g, F, t, G, h, i, H, u, j int32
	_ = A
	k = 0
	l = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != l {
		goto e
	}
	o = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 8 {
		goto f
	}
	p = 9
	q = o
	r = 1
	s = 18
g:
	Fn9530(m, p, r, 0, s, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = d + -64
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = Fn7074(m, b, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[54]))
	if C == 0 {
		goto h
	}
i:
	return
e:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		p = l
		q = k
		r = k
		s = 0
		goto g
	}
b:
	return
h:
	e = d - 16
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if D&4 != 0 {
		goto j
	}
	if c != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(d-20))) = 0
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	goto c
d:
	j = c
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = 0
	i = G + 8
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if H != 0 {
		j = h
		goto a
	}
	u = h + 1
	if c != u {
		h = u
		i = i + 24
		goto l
	}
	goto d
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = 0
	g = E + 8
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if F != 0 {
		j = f
		goto a
	}
	t = f + 1
	if c != t {
		f = t
		g = g + 16
		goto n
	}
	goto d
j:
	if c != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto c
}
func Fn7077(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, h, i, d, j, k, l, n, o int32
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9565(m, f, 9069318, b)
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
	l = Fn7078(m, c+d, k+d)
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
func Fn7082(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, h, i, j, d, k, l, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9565(m, g, 8702610, b)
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
	d = Fn7121(m, c+-64)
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
func Fn7099(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, e, q, r, s, c, t, u, v, w, x, f, d, y int32
	var z, g, h, A, l, B, i, j, C, n, k int32
	_ = v
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	r = Fn9565(m, p, 9069318, b)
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
	v = Fn7074(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[54]))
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
func Fn7109(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn11590(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	return o
d:
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, _consts[78]))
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
	s = Fn11348(m, b+g, c+g, 5571, 0)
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
func Fn7117(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, c, j, d, k, l, n, o int32
	_ = n
	e = *(*int32)(unsafe.Add(a, _consts[80]))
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
	Fn11570(m, l0, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
d:
	b = 0
	Fn11878(m, b, 8905601, b)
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
	Fn11880(m, 8875917, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
g:
	n = Fn7070(m, l0+-64, c, l2)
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
func Fn7210(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, f, n, C, o, D, p, q, E, r, s, t, u, F, c, d int32
	var b, G, v, H, h, i, I, w, x, J, j, k, K, y, z, g int32
	var L, A, e, N, O, P, l int32
	B = m.G0
	f = B - 16
	m.G0 = f
	n = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != n {
		goto d
	}
	q = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 7 {
		goto e
	}
	r = 1
	s = q
	t = 9
	u = 6
f:
	Fn9530(m, t, r, 0, u, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
h:
	m.G0 = f + 16
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = *(*int32)(unsafe.Add(a, uint32(f+12)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = G & 4
	if v != 0 {
		goto i
	}
	if uint32(b) < uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	goto h
d:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		p = 0
		r = p
		s = 0
		t = n
		u = p
		goto f
	}
g:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto a
c:
	if uint32(d) <= uint32(g) {
		goto k
	}
	if v != 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = L + g*24
	e = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if e != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
n:
	l = 4
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = b
	k = J + b*24 + 8
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if K != 0 {
		g = j
		goto c
	}
	y = 1
	z = j + y
	if d != z {
		j = z
		k = k + 24
		goto o
	}
	l = y
	goto b
p:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = b
	i = H + b<<4 + 8
q:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I != 0 {
		g = h
		goto c
	}
	w = 1
	x = h + w
	if d != x {
		h = x
		i = i + 16
		goto q
	}
	l = w
	goto b
i:
	if uint32(b) < uint32(d) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto n
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if N&64 == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
}
func Fn7211(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, h, t, O, u, P, v, w, Q, x, y, z, A, R, c, B int32
	var b, S, T, U, j, k, V, C, D, l, n, W, E, F, e, f int32
	var d, X, G, Y, o, p, Z, H, I, aa, q, r, ab, J, K, i int32
	var ac, L, g, ad, ae, af, s int32
	N = m.G0
	h = N - 16
	m.G0 = h
	t = 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != t {
		goto e
	}
	w = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 7 {
		goto f
	}
	x = 1
	y = w
	z = 9
	A = 6
g:
	Fn9530(m, z, x, 0, A, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto h
	}
i:
	m.G0 = h + 16
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	B = h + 12
	b = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S&4 != 0 {
		goto j
	}
	if b == 0 {
		e = b
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = U + b*24 - 16
	n = 1 - b
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if W == 0 {
		goto l
	}
	e = 0 - n
b:
	*(*int32)(unsafe.Add(a, uint32(B))) = e
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(h+12)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = X & 4
	if G != 0 {
		goto n
	}
	if uint32(d) < uint32(f) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	goto i
e:
	u = 1
	Fn9529(m, u, u)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		v = 0
		x = v
		y = 0
		z = t
		A = v
		goto g
	}
h:
	return
p:
	j = T + b<<4 - 8
	k = 1 - b
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if V == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0 - k
	goto m
j:
	if b == 0 {
		e = b
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto p
r:
	C = 1
	D = k + C
	if D != C {
		j = j - 16
		k = D
		goto q
	}
	e = b
	goto b
l:
	E = 1
	F = n + E
	if F != E {
		l = l - 24
		n = F
		goto k
	}
	e = b
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	goto a
d:
	if uint32(f) <= uint32(i) {
		goto s
	}
	if G != 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = ac + i*24
	g = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if g != 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
v:
	s = 4
	goto c
o:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = d
	r = aa + d*24 + 8
w:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ab != 0 {
		i = q
		goto d
	}
	J = 1
	K = q + J
	if f != K {
		q = K
		r = r + 24
		goto w
	}
	s = J
	goto c
x:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = d
	p = Y + d<<4 + 8
y:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Z != 0 {
		i = o
		goto d
	}
	H = 1
	I = o + H
	if f != I {
		o = I
		p = p + 16
		goto y
	}
	s = H
	goto c
n:
	if uint32(d) < uint32(f) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto v
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ad&64 == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = ae + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
}
func Fn7252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, p, q, c, b, d, r, s, e, t, f, g, h, i, u int32
	var j, k, l, v int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 0
	b = q
	d = p
b:
	r = *(*int32)(unsafe.Add(a, _consts[81]))
	s = *(*int32)(unsafe.Add(a, uint32(r+c)))
	e = m.T0[s].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
	g = 24
	h = d + g
	i = b + g
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+32))))
	if u != 0 {
		c = c + 4
		b = i
		d = h
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = base.B2i32(uint32(k) < uint32(j)) - base.B2i32(uint32(j) < uint32(k))
e:
	v = m.G0
	m.G0 = v + 32
	return l
a:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
d:
	if e <= 0 {
		goto f
	}
	f = 1
g:
	l = f
	goto e
f:
	f = -1
	goto g
}
func Fn7292(m *base.Module, l0 int32) {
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
	p = Fn28014(m, d, 61)
	a = m.M
	if d != p {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[45])) = 28
b:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn28045(m, B)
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
	Fn9443(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
c:
	Fn9443(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	return
f:
	n = Fn28014(m, b, 61)
	a = m.M
	if b != n {
		goto j
	}
k:
	v = Fn27825(m, b)
	a = m.M
l:
	goto b
m:
	w = Fn27821(m, b, o, 0)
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
	Fn27800(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[82]))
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
	z = Fn28025(m, d, f, j)
	a = m.M
	if z != 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+j))))
	if A != 61 {
		goto e
	}
	Fn27823(m, f, 0)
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
	Fn28045(m, g)
	a = m.M
	Fn9443(m, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return
	}
d:
	return
}
func Fn7506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, c, t, u, j, b, k, f, l, g, n, d, o, p, v, e int32
	var q, r, s, h, w, x, y, z, A int32
	_ = y
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t == -1 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j != 0 {
		goto d
	}
	h = i
e:
	if l4 != 0 {
		goto f
	}
g:
	if l5&2 != 0 {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A + h
	return 2
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	goto c
d:
	b = j
	k = i
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	d = g
a:
	if d == 0 {
		goto l
	}
	p = d
m:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b != e {
		goto o
	}
p:
	r = k + v
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s != 0 {
		b = s
		k = r
		goto j
	}
	h = r
	goto e
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	d = l
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == 0 {
		goto n
	}
	p = o
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e != 0 {
		goto q
	}
	q = l3
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = b
	goto p
q:
	q = e
	goto r
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = Fn9253(m, l0, w+x, 0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto i
	}
	return 0
}
func Fn7615(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, h, c, d, i int32
	e = m.G0
	a = e - 48
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[83]))
	if f == 0 {
		goto a
	}
	h = Fn28022(m, l1)
	b = m.M
	c = 9300121
	*(*int32)(unsafe.Add(b, uint32(a+32))) = c
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	d = base.I32_div_s(74-h, int32(2))
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d
	Fn7600(m, 9309659, a+16)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
c:
	m.G0 = a + 48
	return
a:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	Fn7600(m, 9330243, a)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
b:
	return
}
func Fn7619(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, b, c, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[84]))
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
c:
	return
b:
	b = Fn28022(m, d)
	a = m.M
	c = Fn9490(m, b&-8+24)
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
func Fn7621(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, b, c, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[85]))
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
c:
	return
b:
	b = Fn28022(m, d)
	a = m.M
	c = Fn9490(m, b&-8+24)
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
func Fn7622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, b, c, h, e, i int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[86]))
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
c:
	return
b:
	b = Fn28022(m, d)
	a = m.M
	c = Fn9490(m, b&-8+24)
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
func Fn7647(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(b) <= 4 {
		goto c
	}
	g = 8632354
d:
	c = Fn9977(m, l, g)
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
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
e:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[88])))
	g = n
	goto d
}
func Fn7686(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9556(m, g, n)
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
	Fn9530(m, q, o, 0, r, p)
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
	y = Fn27895(m, b, d)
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
	B = Fn27896(m, f, e, 1)
	a = m.M
	c = B
a:
	m.G0 = d + 16
	*(*float64)(unsafe.Add(a, uint32(l1))) = c
	return
d:
	k = 1
	Fn9529(m, k, k)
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
	A = Fn27896(m, b, float64(0), 0)
	a = m.M
	c = A
	goto a
h:
	c = base.F64_sub(b, b)
	goto a
k:
	E = Fn27894(m, f, e)
	a = m.M
	c = base.F64_neg(E)
	goto a
j:
	D = Fn27896(m, f, e, 1)
	a = m.M
	c = base.F64_neg(D)
	goto a
i:
	C = Fn27894(m, f, e)
	a = m.M
	c = C
	goto a
}
func Fn7687(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9556(m, g, n)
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
	Fn9530(m, q, o, 0, r, p)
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
	y = Fn27895(m, c, d)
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
	B = Fn27894(m, f, e)
	a = m.M
	b = B
a:
	m.G0 = d + 16
	*(*float64)(unsafe.Add(a, uint32(l1))) = b
	return
d:
	k = 1
	Fn9529(m, k, k)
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
	A = Fn27894(m, c, float64(0))
	a = m.M
	b = A
	goto a
j:
	E = Fn27896(m, f, e, 1)
	a = m.M
	b = E
	goto a
i:
	D = Fn27894(m, f, e)
	a = m.M
	b = base.F64_neg(D)
	goto a
h:
	C = Fn27896(m, f, e, 1)
	a = m.M
	b = base.F64_neg(C)
	goto a
}
func Fn7688(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn9556(m, e, k)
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
	Fn9530(m, o, l, 0, p, n)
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
	w = Fn27895(m, b, c)
	a = m.M
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	B = Fn27921(m, z, A, w&1)
	a = m.M
	d = B
a:
	m.G0 = c + 16
	*(*float64)(unsafe.Add(a, uint32(l1))) = d
	return
d:
	i = 1
	Fn9529(m, i, i)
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
	y = Fn27921(m, b, float64(0), 0)
	a = m.M
	d = y
	goto a
h:
	d = base.F64_sub(b, b)
	goto a
}
func Fn7689(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9556(m, i, q)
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
	Fn9530(m, t, r, 0, u, s)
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
	Fn9529(m, o, o)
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
func Fn7690(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9556(m, j, q)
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
	Fn9530(m, t, r, 0, u, s)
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
	Fn9529(m, o, o)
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
func Fn7691(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9556(m, h, q)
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
	Fn9530(m, t, r, 0, u, s)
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
	H = *(*float64)(unsafe.Add(c, uint32(v)+uint32(_consts[89])))
	I = *(*float64)(unsafe.Add(c, uint32(v)+uint32(_consts[90])))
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
	Fn9529(m, o, o)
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
func Fn7693(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn9556(m, e, n)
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
	Fn9530(m, q, o, 0, r, p)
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
	z = Fn27898(m, g)
	a = m.M
	s = base.F64_mul(base.F64_add(d, d), z)
h:
	h = s
c:
	*(*float64)(unsafe.Add(a, uint32(l1))) = h
	return
d:
	k = 1
	Fn9529(m, k, k)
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
	b = Fn27906(m, g)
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
func Fn7694(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn9556(m, c, k)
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
	Fn9530(m, o, l, 0, p, n)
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
	B = Fn27898(m, b)
	a = m.M
	u = B
i:
	f = u
c:
	*(*float64)(unsafe.Add(a, uint32(l1))) = f
	return
d:
	i = 1
	Fn9529(m, i, i)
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
	e = Fn27906(m, b)
	a = m.M
	r = float64(1)
	s = base.F64_add(e, r)
	f = base.F64_add(base.F64_div(base.F64_mul(e, e), base.F64_add(s, s)), r)
	goto c
h:
	t = Fn27903(m, b)
	a = m.M
	f = base.F64_mul(base.F64_add(t, base.F64_div(float64(1), t)), float64(0.5))
	goto c
}
func Fn7695(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn9556(m, e, k)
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
	Fn9530(m, o, l, 0, p, n)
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
	s = Fn27906(m, base.F64_mul(b, float64(-2)))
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
	Fn9529(m, i, i)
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
		A = Fn27906(m, base.F64_add(b, b))
		a = m.M
		c = base.F64_sub(float64(1), base.F64_div(q, base.F64_add(A, q)))
		goto a
	}
	c = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), b), float64(1))
	goto a
h:
	r = Fn27906(m, base.F64_add(b, b))
	a = m.M
	c = base.F64_div(r, base.F64_add(r, float64(2)))
	goto a
i:
	t = base.F64_neg(c)
	goto j
}
func Fn7696(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn9556(m, e, k)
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
	Fn9530(m, o, l, 0, p, n)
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
	D = Fn27912(m, base.F64_add(c, base.F64_div(r, base.F64_add(base.F64_sqrt(base.F64_add(r, s)), s))))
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
	Fn9529(m, i, i)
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
	B = Fn27910(m, c)
	a = m.M
	d = base.F64_add(B, float64(0.6931471805599453))
	goto a
h:
	q = float64(1)
	C = Fn27910(m, base.F64_add(base.F64_add(c, c), base.F64_div(q, base.F64_add(c, base.F64_sqrt(base.F64_add(base.F64_mul(b, b), q))))))
	a = m.M
	d = C
	goto a
i:
	t = base.F64_neg(d)
	goto j
}
func Fn7697(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn9556(m, d, j)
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
	Fn9530(m, n, k, 0, o, l)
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
	z = Fn27910(m, b)
	a = m.M
	f = base.F64_add(z, float64(0.6931471805599453))
c:
	*(*float64)(unsafe.Add(a, uint32(l1))) = f
	return
d:
	h = 1
	Fn9529(m, h, h)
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
	x = Fn27912(m, base.F64_add(c, base.F64_sqrt(base.F64_add(base.F64_mul(c, c), base.F64_add(c, c)))))
	a = m.M
	f = x
	goto c
h:
	q = float64(-1)
	y = Fn27910(m, base.F64_add(base.F64_add(b, b), base.F64_div(q, base.F64_add(b, base.F64_sqrt(base.F64_add(base.F64_mul(b, b), q))))))
	a = m.M
	f = y
	goto c
}
func Fn7698(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn9556(m, c, j)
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
	Fn9530(m, n, k, 0, o, l)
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
	B = Fn27912(m, s)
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
	Fn9529(m, h, h)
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
func Fn7700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, e, p, f, b, q, g, r, h, i, j, k, s, l int32
	var t, c, n float64
	d = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != d {
		goto c
	}
	b = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 5 {
		goto d
	}
	g = 1
	c = Fn9556(m, b, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if base.F64_eq(c, c) != 0 {
		n = c
		goto b
	}
	h = g
	i = b
	j = 9
	k = 20
e:
	Fn9530(m, j, h, 0, k, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	if uint64(base.I64_reinterpret_f64(n)<<1) < 18437736874454810624 {
		goto f
	}
	l = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	return
c:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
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
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	n = t
	goto b
f:
	l = 3
	goto g
}
func Fn7701(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, e, p, f, b, q, g, r, h, i, j, k, s, l int32
	var t, c, n float64
	d = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != d {
		goto c
	}
	b = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 5 {
		goto d
	}
	g = 1
	c = Fn9556(m, b, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if base.F64_eq(c, c) != 0 {
		n = c
		goto b
	}
	h = g
	i = b
	j = 9
	k = 20
e:
	Fn9530(m, j, h, 0, k, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto f
	}
	l = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	return
c:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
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
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	n = t
	goto b
f:
	l = 3
	goto g
}
func Fn7702(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn9556(m, b, h)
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
	Fn9530(m, k, i, 0, l, j)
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
	Fn9529(m, f, f)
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
func Fn7704(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn9556(m, g, s)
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
	Fn9530(m, v, t, 0, w, u)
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
	R = Fn27902(m, 0)
	a = m.M
	b = R
a:
	*(*float64)(unsafe.Add(a, uint32(l1))) = b
	return
e:
	q = 1
	Fn9529(m, q, q)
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
	S = *(*float64)(unsafe.Add(a, _consts[91]))
	z = *(*float64)(unsafe.Add(a, _consts[92]))
	A = base.F64_add(base.F64_mul(d, S), z)
	B = base.F64_sub(A, z)
	T = *(*float64)(unsafe.Add(a, _consts[93]))
	U = *(*float64)(unsafe.Add(a, _consts[94]))
	e = base.F64_add(base.F64_mul(B, T), base.F64_add(base.F64_mul(B, U), d))
	i = base.F64_mul(e, e)
	V = *(*float64)(unsafe.Add(a, _consts[95]))
	W = *(*float64)(unsafe.Add(a, _consts[96]))
	X = *(*float64)(unsafe.Add(a, _consts[97]))
	Y = *(*float64)(unsafe.Add(a, _consts[98]))
	n = base.I64_reinterpret_f64(A)
	y = base.I32_wrap_i64(n) << 4 & 2032
	Z = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
	j = base.F64_add(base.F64_mul(base.F64_mul(i, i), base.F64_add(base.F64_mul(e, V), W)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(e, X), Y)), base.F64_add(Z, e)))
	aa = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[100])))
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
	Q = Fn27901(m, 0)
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
func Fn7705(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn9556(m, k, v)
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
	Fn9530(m, y, w, 0, z, x)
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
	Fn9529(m, t, t)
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
func Fn7706(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9556(m, i, r)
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
	Fn9530(m, u, s, 0, v, t)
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
	Fn9529(m, p, p)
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
func Fn7708(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9556(m, g, t)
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
	Fn9530(m, w, u, 0, x, v)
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
	Fn9529(m, r, r)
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
func Fn7709(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn9556(m, b, g)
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
	Fn9530(m, j, h, 0, k, i)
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
	Fn9529(m, e, e)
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
func Fn7752(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, g, h, i, j, k, d, l, e, n, f, a int32
	b = 0
	g = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if g != 60 {
		a = b
	} else {
		h = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+16)))
		if h != 36 {
			a = b
		} else {
			i = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+17)))
			if i != 50 {
				a = b
			} else {
				j = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+18)))
				if j != 121 {
					a = b
				} else {
					k = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+19)))
					if k != 36 {
						a = b
					} else {
						d = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+20)))
						if 9 < uint32((d-48)&255) {
							a = b
						} else {
							l = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+21)))
							e = l - 48
							if 9 < uint32(e&255) {
								a = b
							} else {
								n = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+22)))
								if n != 36 {
									a = b
								} else {
									f = 28
									a = base.B2i32(uint32(base.I32_extend8_s(d*10)+e&255+f) < uint32(f))
								}
							}
						}
					}
				}
			}
		}
	}
	return a
}
func Fn7853(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, p, e, q, b, r, s, f, g, t, h, i, j, k, u int32
	var l, n, v, w, o int32
	c = 0
	d = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != d {
		goto c
	}
	b = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 6 {
		goto d
	}
	f = 1
	g = Fn9547(m, b, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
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
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
b:
	n = Fn11713(m, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if w&64 != 0 {
		goto f
	}
	o = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	return
c:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = c
		i = d
		j = c
		k = 0
		goto e
	}
a:
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	l = s
	goto b
f:
	o = 6
	goto g
}
func Fn7949(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, e, j, d, k, f, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, g, D, E, h, b, c, F, G, H int32
	var I int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 1 {
		goto c
	}
	f = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch l - 1 {
	case 0:
		goto d
	case 1, 2:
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
	case 8:
		goto k
	default:
		h = 0
	}
l:
	b = h
a:
	if b != 0 {
		goto m
	}
	c = Fn9465(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	I = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	H = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	return
c:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
b:
	return
k:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = Fn11519(m, B)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	if C != 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+192))
	h = E
	goto l
j:
	z = *(*int32)(unsafe.Add(a, _consts[14]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	b = A
	goto a
i:
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+184))
	b = y
	goto a
h:
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+120))
	b = w
	goto a
g:
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+180))
	b = u
	goto a
f:
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+176))
	b = s
	goto a
e:
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+172))
	b = q
	goto a
d:
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+168))
	b = o
	goto a
n:
	D = *(*int32)(unsafe.Add(a, uint32(g)+188))
	b = D
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
}
func Fn7965(m *base.Module, l0 int32, l1 int32) {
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
	Fn9529(m, e, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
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
	l = Fn11638(m, d+16, k, b, b, b, b, b)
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
func Fn7990(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, n, f, o, b, p, q, g, h, r, i, j, k, l, s int32
	var c, t, u, v int32
	d = 0
	e = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != e {
		goto c
	}
	b = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 6 {
		goto d
	}
	g = 1
	h = Fn9547(m, b, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = Fn7989(m, c+16, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	return
c:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		i = d
		j = e
		k = d
		l = 0
		goto e
	}
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	c = q
	goto b
}
func Fn7995(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, n, f, o, b, p, q, g, h, r, i, j, k, l, s int32
	var c, t, u, v int32
	d = 0
	e = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != e {
		goto c
	}
	b = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 6 {
		goto d
	}
	g = 1
	h = Fn9547(m, b, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = Fn7993(m, c+16, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	return
c:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		i = d
		j = e
		k = d
		l = 0
		goto e
	}
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	c = q
	goto b
}
func Fn8025(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var p, k, d, e, q, i, a, l, n, o, f, b, j, g, r, s int32
	var h int32
	p = *(*int32)(unsafe.Add(c, uint32(l0)))
	k = p + 32
	if l1 < 1018 {
		n = k
		o = l1
		goto b
	}
	d = k
	e = l1
d:
	q = *(*int32)(unsafe.Add(c, uint32(d)))
	if q != 1018 {
		n = d
		o = e
		goto b
	}
	i = e - 1018
	a = *(*int32)(unsafe.Add(c, uint32(d)+4))
	l = base.B2i32(a != 0)
	if e < 2036 {
		f = a
		b = i
		j = l
		goto c
	}
	if a != 0 {
		d = a
		e = i
		goto d
	}
	f = a
	b = i
	j = l
c:
	g = 0
	if b < g {
		h = g
		goto a
	}
	if j == 0 {
		h = g
		goto a
	}
	r = *(*int32)(unsafe.Add(c, uint32(f)))
	if r <= b {
		h = g
		goto a
	}
	s = *(*int32)(unsafe.Add(c, uint32(f+b<<2)+8))
	h = s
a:
	return h
b:
	f = n
	b = o
	j = 1
	goto c
}
func Fn8074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, c, d, i, e, j, k, f, b, l, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = c + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	switch i {
	case 0:
		goto b
	default:
		f = d
	case 10:
		goto c
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b != 0 {
		goto e
	}
f:
	return
a:
	Fn9528(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
g:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	f = k + 8
	goto d
b:
	e = 0
	Fn11878(m, e, 8656831, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto g
	}
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if l&64 == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn8122(m *base.Module, l0 int32, l1 int32) {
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
	h = 9
	i = b
	j = f
	k = 4
e:
	Fn9530(m, h, j, 0, k, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 0
	Fn8082(m, l0, l1, l, u-8, 1, n, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9529(m, e, e)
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
func Fn8158(m *base.Module) int32 {
	a := m.M
	var f, g, h, c, i, j, d int32
	var b, e int64
	_, _ = f, i
	f = Fn3544(m, 25634528, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, _consts[103])) = b
	*(*int64)(unsafe.Add(a, _consts[104])) = b
	*(*int64)(unsafe.Add(a, _consts[105])) = b
	*(*int64)(unsafe.Add(a, _consts[106])) = b
	*(*int64)(unsafe.Add(a, _consts[107])) = b
	Fn3560(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, _consts[108])) = e
	*(*int64)(unsafe.Add(a, _consts[109])) = e
	c = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = c
	i = Fn2985(m, 25634232, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int64)(unsafe.Add(a, _consts[111])) = 0
		d = 0
		*(*int32)(unsafe.Add(a, _consts[112])) = d
		return d
	}
a:
	return 0
}
func Fn8171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, i, d, e, j, k, l, b, n, o, p, q, r, s int32
	var t, u, f int32
	_, _ = o, t
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = d + 16
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = Fn8298(m, l0, e, e+j)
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
	}
	q = *(*int32)(unsafe.Add(a, _consts[114]))
	if q != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[115]))
	t = Fn9987(m, s, 8822738, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	f = -1
e:
	return f
f:
	n = *(*int32)(unsafe.Add(a, _consts[113]))
	o = Fn9987(m, n, 8923319, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	c = 0
	h = Fn8298(m, l0, c, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto d
	}
a:
	return 0
g:
	Fn9518(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn8294(m, l0, f, f+d)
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
	p = *(*int32)(unsafe.Add(a, _consts[114]))
	if p != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[115]))
	s = Fn9987(m, r, 8739180, 0)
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
	l = *(*int32)(unsafe.Add(a, _consts[113]))
	n = Fn9987(m, l, 8923287, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
c:
	e = 0
	h = Fn8294(m, l0, e, e)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto d
	}
a:
	return 0
g:
	Fn9518(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, i, d, e, j, k, l, b, n, o, p, q, r, s int32
	var t, u, f int32
	_, _ = o, t
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = d + 16
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = Fn8296(m, l0, e, e+j)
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
	}
	q = *(*int32)(unsafe.Add(a, _consts[114]))
	if q != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[115]))
	t = Fn9987(m, s, 8399406, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	f = -1
e:
	return f
f:
	n = *(*int32)(unsafe.Add(a, _consts[113]))
	o = Fn9987(m, n, 8923088, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	c = 0
	h = Fn8296(m, l0, c, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto d
	}
a:
	return 0
g:
	Fn9518(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, i, d, e, j, k, l, b, n, o, p, q, r, s int32
	var t, u, f int32
	_, _ = o, t
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = d + 16
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = Fn8285(m, l0, e, e+j)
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
	}
	q = *(*int32)(unsafe.Add(a, _consts[114]))
	if q != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[115]))
	t = Fn9987(m, s, 8466577, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	f = -1
e:
	return f
f:
	n = *(*int32)(unsafe.Add(a, _consts[113]))
	o = Fn9987(m, n, 8923185, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	c = 0
	h = Fn8285(m, l0, c, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto d
	}
a:
	return 0
g:
	Fn9518(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, h, d, i, j, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[116]))
	e = j
	f = 6
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	return 0
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = Fn9490(m, b&-8+24)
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
func Fn8263(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn8261(m, l0, d+12, g)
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
	g = 25491344
	goto c
f:
	e = 2
	goto b
d:
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8256(m, l0, r, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	e = 3
	goto b
}
func Fn8280(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, c, o, p, q, b int32
	switch l1 - 1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
f:
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(b)
	goto f
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = 4
	o = l + n<<(uint(c)%32)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	b = p + q<<(uint(c)%32)
	goto a
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(i)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	b = j + k<<4
	goto a
c:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = g + h<<4
	goto a
b:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(d)
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = e
	goto a
}
func Fn8359(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn11852(m, b+12, 0, 9156019, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = Fn28022(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, i, d, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
}
func Fn8387(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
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
func Fn8502(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, b, d, l, e, n, o, f, g, h, i, p, q, r, s int32
	var j, t, u int32
	_ = t
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	d = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != d {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o == 7 {
		goto c
	}
	f = 9
	g = l0 + 48
	h = 6
	i = 1
d:
	Fn9530(m, f, i, 0, h, g)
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	j = 0
	t = Fn10008(m, j, j, 8477842, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto e
b:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		f = d
		g = c
		h = c
		i = 0
		goto d
	}
a:
	return
}
func Fn8551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, c, j, k, l, n, o int32
	var d, p, q int64
	_ = j
	b = Fn9498(m, 1, 40)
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
	h = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	d = 1000000000
	j = Fn27780(m, 0, d, c+8)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = base.I64_div_u_s(p, d)
	m.G0 = c + 16
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	if l1 != 0 {
		goto d
	}
e:
	n = Fn27701(m, 6755, b, l2)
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
func Fn8555(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn27593(m, d)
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
	Fn9443(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
f:
	return -1
c:
	g = Fn27633(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
		goto d
	}
a:
	return 0
e:
	k = Fn8462(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	Fn9443(m, b)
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
	Fn11862(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8576(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, e, b, j, h, c, k, i, f, d int32
	g = 16
	if uint32(l0) <= uint32(g) {
		goto b
	}
	e = l0
c:
	b = Fn9490(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + e
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if 32 <= uint32(l0) {
		goto d
	}
	c = Fn9465(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	i = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	f = c
	d = c + 16
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 6779
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = f
	return d
b:
	e = g
	goto c
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	f = b
	d = h
	goto e
}
func Fn8634(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, a, c, h, i, j, d, k, l, n, e, o, p, f int32
	g = m.G0
	a = g - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	if c != 0 {
		goto b
	}
	f = 0
c:
	m.G0 = a + 16
	return f
b:
	h = Fn28007(m, c, a+12, 10)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+12))
	d = j + 1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	k = Fn28007(m, d, a+12, 10)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+12))
	e = n + 1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	o = Fn28007(m, e, a+12, 10)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		f = o + (k*100 + h*10000)
		goto c
	}
a:
	return 0
}
func Fn8801(m *base.Module, l0 int32) {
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
	Fn9443(m, c)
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
func Fn8817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, b, i, j, k, l, n, c, o, p, q, r, s, e int32
	var t, u, v, f, w int32
	d = 0
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < d {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	c = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 1 {
		goto e
	}
	f = d
f:
	w = m.G0
	m.G0 = w + 32
	return f
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+28))
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
		goto d
	}
a:
	return 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+28))
	m.T0[u].(func(*base.Module, int32))(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	f = 1
	goto f
}
func Fn8852(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.M
	var a, c, d, e int64
	var f, g, h int32
	a = l1
	if uint64(a) <= 250 {
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
		return l0 + 1
	}
	if uint64(a) <= 65535 {
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(a)
		f = 252
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(f)
		c = int64(uint64(a) >> 8)
		*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(c)
		return l0 + 3
	}
	if uint64(a) <= 16777215 {
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(a)
		g = 253
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(g)
		d = int64(uint64(a) >> 16)
		*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(d)
		e = int64(uint64(a) >> 8)
		*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(e)
		return l0 + 4
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+1)) = a
	h = 254
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(h)
	return l0 + 9
}
func Fn9009(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, c, h, i, j, k, l, d, n int32
	_ = i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[117]))
	if f != 0 {
		goto c
	}
	Fn11874(m, 1, 9027533, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, _consts[118]))
	c = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	i = Fn11293(m, 25635968, c, b)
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
	Fn28045(m, c)
	a = m.M
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn9010(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, c, h, i, j, k, l, d, n int32
	_ = i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[117]))
	if f != 0 {
		goto c
	}
	Fn11874(m, 1, 9027593, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, _consts[118]))
	c = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	i = Fn11293(m, 25635924, c, b)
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
	Fn28045(m, c)
	a = m.M
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn9011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c int32
	d = -1
	b = *(*int32)(unsafe.Add(a, _consts[119]))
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
func Fn9108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, y, d, o, p, q, r, i, b, j, c, k, z, A, l, s int32
	var t, u, g, h, B, C, D, v, w, E, n, F, x, G, H, I int32
	var J, e int32
	_ = H
	f = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	if o == f {
		e = f
		goto a
	}
	p = 9008376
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
	B = Fn27873(m, h)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	D = Fn27873(m, C)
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
	n = Fn9499(m, w)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	x = *(*int32)(unsafe.Add(a, _consts[121]))
	if x == 0 {
		e = n
		goto a
	}
	G = Fn28022(m, n)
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
	z = Fn27873(m, c)
	a = m.M
	A = Fn27873(m, k)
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
func Fn9202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, l, n, o, p, q, r, s, t, u, c, f, v, d, g, w int32
	var e, b, h, x, y, z, A, B, i, j, C int32
	_, _ = w, B
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	if l3&4096 != 0 {
		goto e
	}
	if l3&1024 == 0 {
		goto f
	}
g:
	u = m.G0
	c = u - 16
	m.G0 = c
	f = Fn27799(m, l1, c+12, 25711556, 25711560, 1)
	a = m.M
	if f == -1 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[123]))
	d = Fn27792(m, f, v, 67117060)
	a = m.M
	if d == -1 {
		e = 0
		goto a
	}
	g = Fn12049(m, d)
	a = m.M
	if g != 0 {
		e = g
		goto a
	}
	w = Fn12030(m, d)
	a = m.M
	e = 0
a:
	b = e
i:
	m.G0 = c + 16
	if b == 0 {
		goto b
	}
	h = Fn9233(m, 23127740, b, 0, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if h != 0 {
		i = h
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn28045(m, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn28045(m, A)
	a = m.M
	Fn28045(m, b)
	a = m.M
	B = Fn12030(m, y)
	a = m.M
b:
	i = 0
j:
	j = i
k:
	C = m.G0
	m.G0 = C + 32
	return j
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = 23127520
	o = *(*int32)(unsafe.Add(a, _consts[122]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, n, l1, l2, l3, l4, l5)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = q
		goto k
	}
c:
	return 0
f:
	s = Fn8912(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s != 0 {
		goto b
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[45])) = 44
	b = 0
	goto i
}
func Fn9206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, A, d, o, p, h, b, i, c, j, B, C, k, q, r, s int32
	var e, f, D, E, F, t, u, G, H, I, l, v, w, J, K, x int32
	var L, N, O, P, y, z, Q, n int32
	g = 0
	A = m.G0
	d = A - 272
	m.G0 = d
	o = 9215624
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p != 0 {
		goto d
	}
	s = o
e:
	e = s
	f = 0
b:
	D = Fn27873(m, f)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	F = Fn27873(m, E)
	a = m.M
	if D-F != 0 {
		goto f
	}
	t = 7
g:
	u = l1 + t
	G = Fn8912(m, u)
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
	v = Fn27799(m, u, l+12, 25711556, 25711560, 1)
	a = m.M
	w = -1
	if v == w {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[123]))
	K = Fn27796(m, v, J)
	a = m.M
	x = K
i:
	m.G0 = l + 16
	if x < 0 {
		goto j
	}
	y = 1
	z = 0
	Fn7456(m, y, z, z)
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
	B = Fn27873(m, c)
	a = m.M
	C = Fn27873(m, j)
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
	*(*int32)(unsafe.Add(a, _consts[45])) = 44
	x = w
	goto i
j:
	L = *(*int32)(unsafe.Add(a, _consts[45]))
	N = Fn8977(m, L, d+16, 256)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	Fn9220(m, l0, l3, l2, 2, 1, 27, 8580673, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = g
	goto c
}
func Fn9242(m *base.Module, l0 int32) int32 {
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
func Fn9356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, i, j, k, l, n, g, o, h, p, q, b int32
	c = -1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if base.B2i32(d != 253)&base.B2i32(d != 7) != 0 {
		b = c
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if base.B2i32(e != 253)&base.B2i32(e != 7) != 0 {
		b = c
		goto b
	}
	f = Fn11261(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9358(m, f, j, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if n == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	h = o - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11804(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 509
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	b = 0
b:
	return b
a:
	return 0
}
func Fn9496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn28047(m, l0, base.I32_wrap_i64(e))
	a = m.M
	if e == 0 {
		d = c
		goto a
	}
	if c != 0 {
		d = c
		goto a
	}
	Fn9450(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[124]))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+164)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	Fn9438(m, h, 9229755, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = 0
		goto a
	}
c:
	return 0
}
func Fn9501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, g, h, i, c, j, e, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	d = l1 + 1
	if d == 0 {
		goto b
	}
	c = Fn28044(m, d)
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
	Fn9450(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, _consts[124]))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+164)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9438(m, h, 9249964, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		e = 0
		goto d
	}
e:
	return 0
}
func Fn9523(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn11655(m, l1)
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
		k = 8710982
	}
w:
	b = k
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	Fn11872(m, 2, 8566664, d)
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
	Fn9443(m, c)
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
	k = 8705109
	goto w
i:
	b = 8780740
	goto a
h:
	b = 8800673
	goto a
p:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	b = 8493992
	goto a
t:
	b = 8896023
	goto a
s:
	b = 8891287
	goto a
m:
	b = 8414685
	goto a
r:
	b = 8839066
	goto a
q:
	b = 8839331
	goto a
o:
	b = 8869551
	goto a
l:
	b = 8758555
	goto a
k:
	b = 8494133
	goto a
j:
	b = 8459864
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
func Fn9578(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, n, f, y, g, d, o, h, p, i, q, j, r, s, t int32
	var k, z, u, l, v, w, e, A, c, B, C, D, E, F int32
	_, _ = C, E
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < f {
		goto b
	}
	if f <= 47 {
		goto d
	}
e:
	g = b + 28
	d = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = base.B2i32(o == 45)
	p = l1 + h
	i = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(i == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		c = d
		goto a
	}
	q = l2 - h
	if 10 < q {
		c = d
		goto a
	}
	if base.B2i32(q == 10)&base.B2i32(51 <= i) != 0 {
		c = d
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
		c = d
		goto a
	}
k:
	c = 1
a:
	if c == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = Fn11310(m, n, B, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
l:
	m.G0 = b + 32
	return
b:
	E = Fn11300(m, n, l1, l2, b+8)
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
		c = d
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
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0 - e
	goto k
c:
	return
}
func Fn9589(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, c, d, g, e, h, i, j, k int32
	_ = j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = Fn28022(m, l2)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
	j = Fn11310(m, i, l1, b)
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
func Fn9597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, d, g, e, h, i, j, k int32
	_ = j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = Fn28022(m, l1)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
	j = Fn11308(m, i, b)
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
func Fn9733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, c, a, d, g, h, i, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	a = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if a&2 != 0 {
		d = 9033998
		goto a
	}
	if a&1 != 0 {
		d = 9037696
		goto a
	}
	if a&65536 != 0 {
		d = 9034194
		goto a
	}
	if a&268435456 == 0 {
		goto b
	}
	d = 9035818
a:
	g = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	h = Fn11854(m, 0, d, c)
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
func Fn9823(m *base.Module, l0 int32) int32 {
	return l0 + 48
}
func Fn9840(m *base.Module) {
	a := m.M
	var b, e, f, g, c, h, i, j, d, k, l, n, o int32
	b = *(*int32)(unsafe.Add(a, _consts[125]))
	if b != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, _consts[126]))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, _consts[127]))
	if d != 0 {
		goto f
	}
g:
	Fn11323(m, 25637796)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
b:
	Fn11320(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[125]))
	Fn9443(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(a, _consts[125])) = 0
		goto c
	}
a:
	return
d:
	Fn11320(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[126]))
	Fn9443(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = 0
	goto e
f:
	Fn11320(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn9443(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = 0
	goto g
}
func Fn9895(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, h, i, j, d, k, l, n, o int32
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[128]))
	if uint32(f) < uint32(b) {
		goto c
	}
	Fn9882(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, _consts[129]))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9910(m, b+8, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn9911(m, g, b+8, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch j - 1 {
	case 0:
		goto d
	case 1, 3:
		goto e
	default:
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	Fn9897(m, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	d = 0
	k = Fn9866(m, d, 70, b+8, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 4
	goto b
}
func Fn9991(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(b, _consts[130]))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	g = Fn9565(m, e, 9291231, a)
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
	l = Fn9989(m, l0, i, j, k)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10028(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, i, g, j, k, l, n, c, o, p, h, q, d int32
	b = 0
	e = *(*int32)(unsafe.Add(a, _consts[18]))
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
				k = *(*int32)(unsafe.Add(a, _consts[19]))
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
func Fn10054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, g, h, d, i, j, b int32
	switch l1&15 - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	d = Fn10043(m, l0, 0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto b
	}
	Fn10053(m, l0, l1)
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
	Fn10052(m, l1, 8462893, 0)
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
	Fn10052(m, l1, 8777521, 0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
e:
	Fn10052(m, l1, 8777321, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
}
func Fn10059(m *base.Module, l0 int32) {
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
	p = Fn11293(m, f, h, b-8)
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
	n = Fn11316(m, f, h)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto f
	}
e:
	return
}
func Fn10150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, i, j, e, k, l, n, o, b, p, f, q, g, r int32
	var s, t int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + c
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i == 0 {
		goto c
	}
	e = d
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = Fn11664(m, l0+k, l0+h, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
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
	Fn11804(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t + 28
c:
	Fn10105(m, c, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = 25638056
		goto d
	}
a:
	return 0
}
func Fn10152(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn11664(m, l0+j, e, l0+k)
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
	Fn11804(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t + 28
c:
	Fn10105(m, c, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		e = 25638056
		goto d
	}
a:
	return 0
}
func Fn10156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, i, j, d, k, l, n, o, e, f, p, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + g
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 4 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	switch d + 1 {
	case 0:
		e = 0
		goto b
	case 1:
		goto c
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.I32_rem_s(n, d)
	e = o
b:
	f = l0 + j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	return l1 + 28
a:
	p = Fn10155(m, l0, l1, c, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	return p
c:
	k = Fn10157(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
d:
	return 0
}
func Fn10158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, h, i, j, d, k, l, n, o, e, f, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 4 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	switch d + 1 {
	case 0:
		e = 0
		goto b
	case 1:
		goto c
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.I32_rem_s(n, d)
	e = o
b:
	f = l0 + j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	return l1 + 28
a:
	p = Fn10155(m, l0, l1, c, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	return p
c:
	k = Fn10157(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
d:
	return 0
}
func Fn10159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, i, j, k, d, l, n, o, p, e, f, q, r int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 4 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 4 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	switch d + 1 {
	case 0:
		e = 0
		goto b
	case 1:
		goto c
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = base.I32_rem_s(o, d)
	e = p
b:
	f = l0 + k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	return l1 + 28
a:
	q = Fn10155(m, l0, l1, c, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	return q
c:
	l = Fn10157(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
d:
	return 0
}
func Fn10195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, i, j, e, k, l, n, o, b, p, f, q, g, r int32
	var s, t int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + c
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i == 0 {
		goto c
	}
	e = d
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = Fn11662(m, l0+k, l0+h, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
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
	Fn11804(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t + 28
c:
	Fn10105(m, c, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = 25638056
		goto d
	}
a:
	return 0
}
func Fn10197(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn11662(m, l0+j, e, l0+k)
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
	Fn11804(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t + 28
c:
	Fn10105(m, c, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		e = 25638056
		goto d
	}
a:
	return 0
}
func Fn10209(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn11667(m, l0+j, e, l0+k)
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
	Fn11804(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t + 28
c:
	Fn10105(m, c, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		e = 25638056
		goto d
	}
a:
	return 0
}
func Fn10293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn10373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, c, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int64
	_, _ = f, i
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if c != 8 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if e != 6 {
		goto b
	}
	f = Fn11677(m, l1, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[131])))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, b, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n = Fn10072(m, l0, b, int32(uint32(l)>>31))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	Fn11805(m, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	return
d:
	Fn11805(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	goto c
}
func Fn10412(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10397(m, l0+g, l0+f, b, l1, l0)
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
	Fn11804(m, o)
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
func Fn10474(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn11655(m, b)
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
	Fn11804(m, r)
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
func Fn10747(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = 25638392
	h = *(*int32)(unsafe.Add(a, _consts[132]))
	c = h + 1
	*(*int32)(unsafe.Add(a, _consts[132])) = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(c) < uint32(i) {
		b = l1
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[132])) = d
	j = *(*int32)(unsafe.Add(a, _consts[133]))
	if j == d {
		b = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = 25641836
	l = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = l + 1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[o].(func(*base.Module, int32))(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	q = 25641836
	r = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = r - 1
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
func Fn10811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, b, j, k, f, g, l, n, c, d, o, h, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = e + i
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = 1
	if int32(uint32(k)>>(uint(f<<(uint(g)%32)+6)%32))&g != 0 {
		l = Fn10809(m, l0, l1, f, b)
		a = m.M
		n = m.ExcPending
		if n != 0 {
			return 0
		}
		return l
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if h&65280 != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	} else {
	}
	return l1 + 28
}
func Fn10844(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn10845(m, u, v)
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
		k = 8710982
	}
u:
	b = k
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11878(m, 0, 8839233, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = t
	goto c
h:
	k = 8705109
	goto u
o:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b = 8493992
	goto a
s:
	b = 8896023
	goto a
r:
	b = 8891287
	goto a
l:
	b = 8414685
	goto a
q:
	b = 8839066
	goto a
p:
	b = 8839331
	goto a
n:
	b = 8869551
	goto a
k:
	b = 8758555
	goto a
j:
	b = 8494133
	goto a
i:
	b = 8459864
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
func Fn10923(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11872(m, 8, 8783958, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn10731(m, b, d, 8, l1, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	return o + 28
b:
	Fn10613(m, e, f, 8, l1, l0)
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
func Fn10974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, i, j, e, k, l, n, o, b, p, f, q, g, r int32
	var s, t int32
	_ = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + c
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i == 0 {
		goto c
	}
	e = d
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = Fn11684(m, l0+k, l0+h, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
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
	Fn11804(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t + 28
c:
	Fn10105(m, c, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = 25638056
		goto d
	}
a:
	return 0
}
func Fn10976(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn11684(m, l0+j, e, l0+k)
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
	Fn11804(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	return t + 28
c:
	Fn10105(m, c, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		e = 25638056
		goto d
	}
a:
	return 0
}
func Fn11016(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn11519(m, z)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	if A != 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+192))
	f = C
	goto j
h:
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	b = y
	goto a
g:
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+184))
	b = w
	goto a
f:
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+120))
	b = u
	goto a
e:
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+180))
	b = s
	goto a
d:
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+176))
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+172))
	b = o
	goto a
b:
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+168))
	b = l
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(e)+188))
	b = B
	goto a
k:
	c = Fn9465(m)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
		*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
		F = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(F)
		I = *(*int64)(unsafe.Add(a, _consts[101]))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
		G = *(*int32)(unsafe.Add(a, _consts[102]))
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
		g = 262
		h = c
		goto l
	}
	return 0
}
func Fn11152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, c, f, k, l, g, h, i, n, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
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
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = c
		h = k
		i = l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	return l1 + 28
}
func Fn11156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, c, f, k, l, g, h, i, n, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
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
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = c
		h = k
		i = l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	return l1 + 28
}
func Fn11178(m *base.Module, l0 int32) {
	a := m.M
	var h, p, i, q, j, k, r, b, s, t, e, u, v, d, w, f int32
	var x, l, n, y, z, A, B, o, g, C, D, c, E int32
	var F int64
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[135]))))
	i = *(*int32)(unsafe.Add(a, _consts[136]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i+h<<2)+2)))
	if q&128 == 0 {
	} else {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
		if uint32(k) <= uint32(j) {
		} else {
			*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(k)
			*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(j)
			F = *(*int64)(unsafe.Add(a, uint32(l0)+4))
			*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(F, int64(32))
		}
	}
	r = *(*int32)(unsafe.Add(a, _consts[137]))
	b = *(*int32)(unsafe.Add(a, uint32(i+p<<2)))
	if b&65536 != 0 {
		s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
		t = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[138])))
		e = t
	} else {
		e = 0
	}
	if b&131072 != 0 {
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
		v = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[138])))
		d = v + e*5
	} else {
		d = e
	}
	if uint32(b) < 262144 {
		c = d
	} else {
		if b&524288 != 0 {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
			f = d<<1 | base.B2i32(w != 0)
			x = *(*int32)(unsafe.Add(a, _consts[139]))
			if x != -1 {
				l = f + 2
			} else {
				l = f
			}
			if int32(uint32(b&33554432)>>25) != 0 {
				n = l
			} else {
				n = f
			}
			c = n
		} else {
			if b&1048576 != 0 {
				y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				c = d<<1 | base.B2i32(uint32(y) < 13)
			} else {
				if b&262144 != 0 {
					z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
					A = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[138])))
					c = A + d*5
				} else {
					if b&16777216 != 0 {
						B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
						o = 1
						c = B&o | d<<(uint(o)%32)
					} else {
						if b&2097152 != 0 {
							g = d * 3
							C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
							switch C - 18 {
							case 0:
								c = g + 1
							default:
								c = g
							case 16:
								c = g + 2
							}
						} else {
							if b&33554432 == 0 {
								c = d
							} else {
								D = *(*int32)(unsafe.Add(a, _consts[139]))
								c = d<<1 | base.B2i32(D != -1)
							}
						}
					}
				}
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(r+(c+b&65535)<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	return
}
func Fn11211(m *base.Module, l0 int32) {
	a := m.M
	var g, c, b, d, h, e, i, j, k, l, n int32
	var f int64
	Fn11805(m, l0+120)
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
	Fn11215(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	Fn11805(m, l0+192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn11604(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
c:
	Fn11600(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11231(m *base.Module, l0 int32) int32 {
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
			x = *(*int32)(unsafe.Add(a, _consts[140]))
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
func Fn11266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g int32
	var h, i int64
	b = Fn9467(m)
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
	c = Fn9474(m)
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
func Fn11278(m *base.Module, l0 int32, l1 int32) {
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
func Fn11287(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, l, b, c, f, g, n, o, h, p, d, i, q, j, k int32
	e = *(*int32)(unsafe.Add(a, _consts[141]))
	if e != 0 {
		goto a
	}
b:
	return
a:
	l = *(*int32)(unsafe.Add(a, _consts[77]))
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
	h = Fn11282(m, l1, o)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		d = *(*int32)(unsafe.Add(a, _consts[77]))
		i = b + d
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(d+h*12)+8)) = q
		*(*int32)(unsafe.Add(a, uint32(i))) = h
		j = d
		goto e
	}
	return
}
func Fn11333(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11417(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, h, c, d, e, i, j, k, f, l, g, n int32
	_ = j
	b = Fn9490(m, 24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	e = 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(d)
	j = Fn11416(m, l0, b, l2, e)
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
		goto c
	}
	Fn9443(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	Fn28045(m, b)
	a = m.M
	return
}
func Fn11427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, i, d, j, e, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn11426(m, l0, 0, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	Fn11872(m, 2, 9038118, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d&64 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	e = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return g
b:
	return 0
c:
	Fn28045(m, c)
	a = m.M
	goto a
}
func Fn11428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, i, d, j, e, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn11426(m, l0, 1, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	Fn11872(m, 2, 9038118, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d&64 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	e = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return g
b:
	return 0
c:
	Fn28045(m, c)
	a = m.M
	goto a
}
func Fn11431(m *base.Module, l0 int32, l1 int32) {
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
	H = *(*int32)(unsafe.Add(a, _consts[142]))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, 8580673, c)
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
	E = *(*int32)(unsafe.Add(a, _consts[143]))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, 8905486, 9)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto d
	}
m:
	return
}
func Fn11457(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, c, b, d, k, l, n, e, o, f, p, q, r int32
	var s int32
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if b == 0 {
		goto e
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if e == 0 {
		goto f
	}
	m.T0[e].(func(*base.Module, int32))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = 0
a:
	s = m.G0
	m.G0 = s + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	return
e:
	d = 0
	Fn11878(m, d, 8895155, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o == 0 {
		goto a
	}
	f = 0
	Fn11878(m, f, 8764106, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11612(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, i, j, f, k, l, g, h, n, o int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d&16777216 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[139]))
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
	k = *(*int32)(unsafe.Add(a, _consts[144]))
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
	Fn11611(m, l0, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	j = *(*int32)(unsafe.Add(a, uint32(i+b)))
	f = j
	goto c
d:
	g = k
	goto e
f:
	return
}
func Fn11740(m *base.Module, l0 int32) {
	a := m.M
	var q, j, r, k, s, l, t, u, b, d, c, v, w, e, f, x int32
	var n, y, g, h, z, o, i, p, A, B, C, D int32
	Fn11805(m, l0+128)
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
	Fn11804(m, t)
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
	B = *(*int32)(unsafe.Add(a, _consts[77]))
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
func Fn11808(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, i, d, j, g, k, e, f int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i != 10 {
		goto c
	}
	if c != 1 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if g&65280 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = k
	f = d
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 1
a:
	return
c:
	e = c
	f = b
	goto b
d:
	e = c
	f = b
	goto b
}
func Fn11851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, b, j, k, e, l, f, g, n, h, o, p, d int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if l0 == c {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, b, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = n
a:
	m.G0 = b + 16
	return d
b:
	return 0
c:
	h = 0
	o = Fn9500(m, 9357320, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	d = h
	goto a
}
func Fn12076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, f, d, g, n, o, h, e, p, q, c, r, i, j int32
	_ = p
	k = m.G0
	b = k - 8208
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 47 {
		c = l0
		goto a
	}
	f = b + 4112
	d = *(*int32)(unsafe.Add(a, _consts[146]))
	if f == 0 {
		goto c
	}
	n = Fn28022(m, d)
	a = m.M
	if 4096 < uint32(n+1) {
		goto d
	}
	o = Fn28016(m, f, d)
	a = m.M
	h = o
e:
	e = h
b:
	if e == 0 {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 4112
	p = Fn27984(m, b+16, 4096, 8562068, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	c = b + 16
a:
	r = Fn28022(m, c)
	a = m.M
	i = m.Gophper.Path_chmod(m, c, r, l1)
	a = m.M
	if i != 0 {
		goto g
	}
	j = 0
h:
	m.G0 = b + 8208
	return j
c:
	g = Fn28018(m, d)
	a = m.M
	if g != 0 {
		h = g
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 48
	e = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, _consts[45])) = 68
	e = 0
	goto b
f:
	return 0
g:
	*(*int32)(unsafe.Add(a, _consts[45])) = i
	j = -1
	goto h
}
func Fn12079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, f, d, g, n, o, h, e, p, q, c, r, i, j int32
	_ = p
	k = m.G0
	b = k - 8208
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 47 {
		c = l0
		goto a
	}
	f = b + 4112
	d = *(*int32)(unsafe.Add(a, _consts[146]))
	if f == 0 {
		goto c
	}
	n = Fn28022(m, d)
	a = m.M
	if 4096 < uint32(n+1) {
		goto d
	}
	o = Fn28016(m, f, d)
	a = m.M
	h = o
e:
	e = h
b:
	if e == 0 {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 4112
	p = Fn27984(m, b+16, 4096, 8562068, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	c = b + 16
a:
	r = Fn28022(m, c)
	a = m.M
	i = m.Gophper.Path_chown(m, c, r, l1, l2, int32(0))
	a = m.M
	if i != 0 {
		goto g
	}
	j = 0
h:
	m.G0 = b + 8208
	return j
c:
	g = Fn28018(m, d)
	a = m.M
	if g != 0 {
		h = g
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 48
	e = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, _consts[45])) = 68
	e = 0
	goto b
f:
	return 0
g:
	*(*int32)(unsafe.Add(a, _consts[45])) = i
	j = -1
	goto h
}
func Fn12094(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, e, i, j int32
	var k, l, f, n, c, g int64
	_ = h
	d = 0
	h = 25688072
	k = m.Gophper.Sig_take(m)
	a = m.M
	l = *(*int64)(unsafe.Add(a, _consts[147]))
	f = k | l
	*(*int64)(unsafe.Add(a, _consts[147])) = f
	n = *(*int64)(unsafe.Add(a, _consts[148]))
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
func Fn12121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, d, e, l, f, c, g, h, i int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(k-b) < 4 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(l-e) {
		c = d
		g = 0
		goto b
	}
a:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
	c = 0
	g = f
b:
	if l1 != 0 {
		goto c
	}
d:
	if g == 0 {
		goto e
	}
	i = 9357320
f:
	return i
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + c + 1
	i = h
	goto f
}
func Fn12146(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, d, j, c, k, e, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b-40))))
	if h == 0 {
		goto d
	}
a:
	d = b - 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b-16)))
	k = *(*int32)(unsafe.Add(a, uint32(b-12)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if e&65280 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
b:
	return
c:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
d:
	Fn12147(m, b-48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn12148(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, i, d, j, c, k, e, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b-40))))
	if h == 0 {
		goto d
	}
a:
	d = b - 24
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b-32)))
	k = *(*int32)(unsafe.Add(a, uint32(b-28)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if e&65280 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
b:
	return
c:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
d:
	Fn12147(m, b-48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn12156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l, n, o, c int32
	var p int64
	var q float64
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int64)(unsafe.Add(a, uint32(f)))
	Fn12123(m, b+24, p)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn12123(m, b+24, base.I64_extend_i32_s(l1))
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn12122(m, b+24, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = -1
	j = Fn12153(m, l0, -5, b+24, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if l != 5 {
		c = d
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.I32_trunc_sat_f64_s(q)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	o = n & 65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(o)
	c = 0
b:
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn12171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn12212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, d, j, k, l, e, n, o, f, g, p, b int32
	c = -1
	if l0 == 0 {
		b = c
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if h&7 != 0 {
		b = c
		goto a
	}
	if l2 == 0 {
		goto b
	}
	if l1 == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(i-d) < uint32(l2) {
		goto c
	}
	e = d
d:
	if l2 != 0 {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = o + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(p+f))) = uint8(g)
	b = g
a:
	return b
b:
	return 0
c:
	j = Fn12205(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	if j < 0 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = l
	goto d
g:
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, n+e, l1, l2)
	goto f
}
func Fn12467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, j, h, k, i, l, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	if l1 == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e == 58 {
		goto b
	}
	b = 1
	f = e
c:
	g = f & 255
	if g == 0 {
		goto b
	}
	if g != 58 {
		goto d
	}
	h = l0 + b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if k == 0 {
		goto b
	}
	i = Fn12688(m, l0, b-1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	return h
a:
	return d
b:
	d = l0
	goto a
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	b = b + 1
	f = j
	goto c
e:
	return 0
f:
	return 0
}
func Fn12589(m *base.Module, l0 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[n].(func(*base.Module, int32))(m, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[149]))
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
	k = *(*int32)(unsafe.Add(a, _consts[149]))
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
func Fn12661(m *base.Module, l0 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[o].(func(*base.Module, int32))(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
e:
	Fn12202(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
		goto f
	}
a:
	return
g:
	Fn12251(m, c)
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
	Fn12202(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto l
}
func Fn12784(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, b int32
	var s, t, u, v int32
	_, _, _, _, _, _ = c, f, i, o, q, u
	c = Fn12653(m, l1, 11, 9295605)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn12685(m, l1, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto b
	}
	q = Fn12653(m, l1, 8, 9295663)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = l0 + 8
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12686(m, l1, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = Fn12653(m, l1, 3, 9338002)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return
	}
a:
	return
b:
	i = Fn12653(m, l1, 8, 9296577)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12686(m, l1, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto d
	}
	o = Fn12653(m, l1, 1, 9300121)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = l0 + 8
	goto c
}
func Fn12811(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn12913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, d, h, e, i, j, k, l, f, n, o, p, q int32
	b = Fn12423(m)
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
	o = Fn12386(m, b, l1, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn12422(m, b)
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
	Fn12269(m, c, e, j, 18, 0)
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
func Fn12994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, h, i, j, c, k, l, d, b, n, o, p, q int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	g = Fn12689(m, 9299373)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn12703(m, g, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = Fn12703(m, i, 9344683)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch l - 1 {
	case 0:
		goto e
	case 1:
		d = 1818
		goto c
	default:
	}
f:
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[o].(func(*base.Module, int32))(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = m.G0
	m.G0 = q + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	b = 0
	Fn12997(m, l0, 2, d, b, b, c, l1, b, b, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto f
e:
	d = 3069
	goto c
}
func Fn13004(m *base.Module, l0 int32) int32 {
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
func Fn13030(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, c, j, d, k, l int32
	_ = g
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	g = Fn13005(m, b+28, l1, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8472840
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8896051
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	c = 0
	Fn13013(m, l0, l2, 3051, 2, c, c, c, 9342528, b)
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
	k = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13167(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13193(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, j, k, b, l, e, n, o, f, p, q, r, h, s, i int32
	var t, u, c int32
	d = 0
	if l0 == d {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	b = k
e:
	if b == 0 {
		c = d
		goto a
	}
	if b == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = l
g:
	if e == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n&-2 != 4 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn12685(m, o, 9156026)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if f < 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q != 0 {
		goto j
	}
	i = f
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12592(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = i
a:
	return c
c:
	return -1
d:
	b = 0
	goto e
f:
	e = 0
	goto g
h:
	return -1
b:
	return 0
i:
	return -1
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn12685(m, r, 9356698)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if h < 0 {
		c = -1
		goto a
	}
	i = f + h
	goto k
}
func Fn13246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	b = Fn12285(m, 0)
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
	Fn12269(m, f, 0, g, 12, l0+136)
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
	j = Fn12295(m, c, l1, l2, l3)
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
	Fn12269(m, l, 0, n, 12, l0+136)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	return
d:
	Fn12307(m, c, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	return
}
func Fn13276(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13515(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, d, f, g, h int32
	var c int64
	b = Fn15906(m, 8, 8986229, 67)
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
	d = Fn15922(m, base.I32_wrap_i64(int64(uint64(c)>>32)), int32(uint32(base.I32_wrap_i64(c))>>16), 8986229, 74)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d != 0 {
		goto d
	}
	Fn15908(m, 0, 8986229, 60)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15908(m, b, 8986229, 61)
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
func Fn13638(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn13737(m, l0, 0, l1, 1)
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
	r = Fn13639(m, p, l1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
b:
	return c
c:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8989168, 41, 8794402)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 20, 786690, d, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8989168, 47, 8794402)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 20, e, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn13714(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, c, j, k, l, b int32
	*(*int64)(unsafe.Add(a, uint32(l0)+748)) = 0
	Fn13715(m, l0+752, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn14039(m, l0, l0+756, l0+760)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		b = 0
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1972))
	if g == 0 {
		goto c
	}
d:
	c = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2700)))
	if j&32 != 0 {
		b = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = k | 64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+748))
	*(*int32)(unsafe.Add(a, uint32(l0)+748)) = l | 32
	b = c
b:
	return b
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = h | 16
	i = *(*int32)(unsafe.Add(a, uint32(l0)+748))
	*(*int32)(unsafe.Add(a, uint32(l0)+748)) = i | 456
	goto d
}
func Fn13730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, g, H, h, I, r, s, J, t, c, i, K, j, L, u, v int32
	var N, w, d, k, O, l, P, x, y, Q, z, e, n, R, o, S int32
	var A, B, T, C, f, p, U, q, V, D, E, W, F, G, X, Y int32
	var Z int32
	b = l2
	g = 9134332
b:
	H = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = Fn15868(m, H)
	a = m.M
	I = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	r = Fn15868(m, I)
	a = m.M
	if h != r {
		t = r
		goto c
	}
	s = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if J != 0 {
		b = b + s
		g = g + s
		goto b
	}
	t = h
c:
	if h-t == 0 {
		goto d
	}
	c = l2
	i = 9040261
e:
	K = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	j = Fn15868(m, K)
	a = m.M
	L = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	u = Fn15868(m, L)
	a = m.M
	if j != u {
		w = u
		goto f
	}
	v = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N != 0 {
		c = c + v
		i = i + v
		goto e
	}
	w = j
f:
	if j-w != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 912
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	return
i:
	e = l2
	n = 9134417
j:
	R = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	o = Fn15868(m, R)
	a = m.M
	S = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	A = Fn15868(m, S)
	a = m.M
	if o != A {
		C = A
		goto k
	}
	B = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if T != 0 {
		e = e + B
		n = n + B
		goto j
	}
	C = o
k:
	if o-C == 0 {
		goto l
	}
	f = l2
	p = 9134415
m:
	U = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	q = Fn15868(m, U)
	a = m.M
	V = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	D = Fn15868(m, V)
	a = m.M
	if q != D {
		F = D
		goto n
	}
	E = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if W != 0 {
		f = f + E
		p = p + E
		goto m
	}
	F = q
n:
	if q-F == 0 {
		goto o
	}
	G = Fn16139(m, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	if G == 0 {
		goto p
	}
q:
	return
g:
	d = l2
	k = 9040265
r:
	O = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	l = Fn15868(m, O)
	a = m.M
	P = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	x = Fn15868(m, P)
	a = m.M
	if l != x {
		z = x
		goto s
	}
	y = 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Q != 0 {
		d = d + y
		k = k + y
		goto r
	}
	z = l
s:
	if l-z != 0 {
		goto i
	}
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 116
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 408
	return
a:
	return
p:
	Y = Fn16140(m, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto q
}
func Fn13758(m *base.Module, l0 int32) {
	a := m.M
	var b, g, c, i, d, f, j, k, l, n, o, p, q, r, s, t int32
	var h, e, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != 0 {
		goto b
	}
c:
	if c != 0 {
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	goto c
d:
	d = c
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2008)))
	if k&2 != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Fn15908(m, p, 8990385, 65)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn15908(m, r, 8990385, 66)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn13414(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e != 0 {
		goto i
	}
j:
	if e != 0 {
		d = e
		goto f
	}
	goto e
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn15911(m, l, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto h
	}
a:
	return
i:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	goto j
}
func Fn13816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn13847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn15949(m, l3, base.I64_extend_i32_u(l1), 2)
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
	n = Fn15952(m, l3, k, l, 2)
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
	p = Fn15949(m, l3, base.I64_extend_i32_u(l1), 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		c = b
		goto a
	}
	r = Fn15949(m, l3, 0, 2)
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
func Fn13854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var h, c, d, i, f, j, k, e, l, a int32
	var g, n int64
	h = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if h == 0 {
		goto c
	}
	d = 1
	i = *(*int32)(unsafe.Add(b, uint32(l0)+2608))
	if i == 0 {
		a = d
		goto a
	}
	if l2 != 0 {
		a = d
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(l0)+2008))
	if n&262144 != 0 {
		a = d
		goto a
	}
	f = 1195
d:
	Fn15026(m)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	Fn15027(m, 8978550, f, 8791866)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 0
	Fn13998(m, l0, 40, 338, e, e)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	a = e
a:
	return a
c:
	c = 1
	g = *(*int64)(unsafe.Add(b, uint32(l0)+2008))
	if g&4 != 0 {
		a = c
		goto a
	}
	if l2 != 0 {
		a = c
		goto a
	}
	if g&262144 != 0 {
		a = c
		goto a
	}
	f = 1183
	goto d
b:
	return 0
}
func Fn13857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, b, c, j, k, l, n, o, p, q, r, d, e, s, f int32
	var t, g, u int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if b == 0 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+768)))
	if c == 255 {
		goto e
	}
	if 3 < uint32((c-1)&255) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	n = *(*int32)(unsafe.Add(a, uint32(l)+80))
	m.T0[n].(func(*base.Module, int32, int32))(m, k, int32(256)<<(uint(c)%32))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	q = *(*int32)(unsafe.Add(a, uint32(p)+80))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if d == 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+768)))
	if 3 < uint32((e-1)&255) {
		goto c
	}
	f = int32(256) << (uint(e) % 32)
f:
	m.T0[q].(func(*base.Module, int32, int32))(m, r, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	g = 1
g:
	u = m.G0
	m.G0 = u + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+768)) = uint8(j)
	g = 1
	goto g
b:
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2044))
	f = s
	goto f
}
func Fn13885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	w = Fn16528(m, d)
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
	B = Fn15949(m, l1, 47, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		h = p
		goto f
	}
	D = Fn15938(m, l1, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		h = p
		goto f
	}
	F = Fn14068(m, l0, b, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto l
	}
	H = Fn15939(m, l1)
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
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8978550, h, 8549792)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 80, 786691, i, i)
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
func Fn13967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, g, h, e, i, j, f, k, l, n, o, p, q, d, r, b int32
	c = 2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2576))
	if g != 1 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if h != 0 {
		goto d
	}
e:
	k = Fn15949(m, l1, 0, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto f
	}
c:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	Fn15027(m, 8979220, 1621, 8824921)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = 0
	Fn13998(m, l0, 80, 786691, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = d
a:
	return b
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+116))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+40)))
	if j&8 != 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f < 772 {
		b = c
		goto a
	}
	if f == 65536 {
		b = c
		goto a
	}
	goto e
b:
	return 0
f:
	n = Fn15949(m, l1, 0, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		b = 1
		goto a
	}
	goto c
	goto c
}
func Fn13968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	g = Fn15949(m, l1, 1, 2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	i = Fn15938(m, l1, 2)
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
	l = Fn15949(m, l1, t, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn15939(m, l1)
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
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1644, 8686404)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 80, 786691, b, b)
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
func Fn13974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, b, u int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	if c == 0 {
		goto c
	}
	d = Fn15949(m, l1, 16, 2)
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
	h = Fn15938(m, l1, 2)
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
	l = Fn15952(m, l1, j, k, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn15939(m, l1)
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
	return 1
c:
	return 2
b:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1846, 8643268)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 80, 786691, b, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return 0
	}
a:
	return 0
}
func Fn14060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn14067(m *base.Module, l0 int32) int32 {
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
func Fn14103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, c, i, j, k, b, l, n, o, d, p, q, r, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 != f&-257 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn14416(m, j, k, l1)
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
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8977032, 524, 8688469)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 13, 225, c, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8977032, 530, 8688469)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 13, 105, d, d)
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
func Fn14113(m *base.Module, l0 int32) {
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
	Fn15908(m, l0, 8978111, 380)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15908(m, e, 8978111, 369)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, g, 8978111, 370)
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
	Fn15908(m, j, 8978111, 375)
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
func Fn14569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, g, h, i, c, j, b, k, d, l, n, o, e, p, f, q int32
	var r, s, t, u, v int32
	_, _, _ = q, s, u
	a = Fn14296(m, 23373900)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	b = Fn14319(m, a, l0)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn14546(m, l1, b, l2, l3, l4)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
b:
	f = 0
	q = Fn14304(m, b, 11, f, f)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn14320(m, b)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn14297(m, a)
	v = m.ExcPending
	if v == 0 {
		return d
	}
a:
	return 0
c:
	Fn15026(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8986562, 143, 9201757)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 13, 524320, c, c)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8986562, 149, 9201757)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 13, 110, e, e)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, aq, f, x, y, n, z, A, B, C, ar, as, D, E, at, au int32
	var F, av, aw, c, G, H, I, J, K, L, N, O, g, P, ax, ay int32
	var az, o, aA, aB, Q, R, S, T, U, p, aC, V, h int32
	var q, i, W, X, Y, Z, aa, r, ab, ac, ad, ae, af, j, ag, ah int64
	var ai, aD, e, aj, s, t, u, d, k, v, ak, l, al, w, am, an int64
	var ao, ap int64
	b = 0
	aq = m.G0
	f = aq - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = base.I64_extend_i32_s(x) + 1900
	if 9999 < uint64(q) {
		c = b
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y <= 0 {
		c = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = base.I64_extend_i32_s(n) + 1
	if 12 < uint64(i) {
		c = b
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int64(1) << (uint(i) % 64)
	if W&5546 != 0 {
		r = 31
		goto c
	}
	if W&2640 == 0 {
		goto e
	}
	r = 30
c:
	ab = base.I64_extend_i32_s(y)
	if uint64(r) < uint64(ab) {
		c = b
		goto a
	}
	if 59 < z {
		c = b
		goto a
	}
	if 59 < A {
		c = b
		goto a
	}
	if 23 < B {
		c = b
		goto a
	}
	ac = base.I64_extend_i32_s(z)
	ad = base.I64_extend_i32_s(A)
	ae = base.I64_extend_i32_s(B)
	if ac|(ad|ae) < 0 {
		c = b
		goto a
	}
	D = 1
	if D < n {
		goto f
	}
	af = 9
g:
	E = 2
	at = base.I32_div_u_s((base.I32_wrap_i64(af+i)*153+E)&65535, int32(5))
	j = q - base.I64_extend_i32_u(base.B2i32(n < E))
	if j < 0 {
		goto h
	}
	ag = j
i:
	au = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(ag)), int32(400))
	ah = base.I64_extend16_s(base.I64_extend_i32_u(au))
	ai = ah*-400 + j
	F = base.I32_extend16_s(base.I32_wrap_i64(ai))
	av = base.I32_div_s(F, int32(4))
	aw = base.I32_div_s(F, int32(-100))
	*(*int64)(unsafe.Add(a, uint32(f+8))) = ae*3600 + ad*60 + ac + (ab+base.I64_extend_i32_u(at)+ah*146097+ai*365+base.I64_extend16_s(base.I64_extend_i32_u(av))+base.I64_extend16_s(base.I64_extend_i32_u(aw)))*86400 - 62162121600
	c = D
a:
	if c == 0 {
		h = b
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(f)+8))
	e = aD + base.I64_extend_i32_s(l1)*86400
	if 0 < e {
		goto j
	}
	s = base.I64_extend_i32_s(l2)
	if e == 0 {
		t = s
		goto d
	}
	if s < int64(-9223372036854775807-1)-e {
		h = b
		goto b
	}
	t = s
d:
	u = e + t
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	if 18446743758140031616 <= uint64(u-253402300800) {
		goto k
	}
	V = 0
l:
	h = V
b:
	m.G0 = f + 16
	return h
e:
	if i != 2 {
		c = b
		goto a
	}
	X = 28
	C = base.I32_wrap_i64(q) & 65535
	ar = base.I32_rem_u_s(C, int32(100))
	if ar != 0 {
		goto m
	}
	Y = X
n:
	if x&3 != 0 {
		goto o
	}
	Z = Y
p:
	as = base.I32_rem_u_s(C, int32(400))
	if as != 0 {
		goto q
	}
	aa = 29
r:
	r = aa
	goto c
m:
	Y = 29
	goto n
o:
	Z = X
	goto p
q:
	aa = Z
	goto r
f:
	af = 65533
	goto g
h:
	ag = j + 65137
	goto i
j:
	aj = base.I64_extend_i32_s(l2)
	if aj <= e^9223372036854775807 {
		t = aj
		goto d
	}
	h = b
	goto b
k:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = k
	v = 86400
	ak = base.I64_div_s(u, v)
	l = u - ak*v
	if l < k {
		goto s
	}
	al = l
t:
	G = base.I32_wrap_i64(al)
	H = 3600
	I = base.I32_div_u_s(G, H)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	J = G - I*H
	K = 65535
	L = 60
	N = base.I32_div_u_s(J&K, L)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = (J - N*L) & K
	w = l>>63 + ak
	am = w + 719468
	if -719468 < w {
		goto u
	}
	an = w + 573372
v:
	O = base.I32_div_s(base.I32_wrap_i64(an), int32(146097))
	ao = base.I64_extend_i32_s(O)*-146097 + am
	g = base.I32_wrap_i64(ao)
	P = -1460
	ax = base.I32_div_s(g, P)
	ay = base.I32_div_s(g, int32(36524))
	az = base.I32_div_s(g, int32(-146096))
	o = ax + g + ay + az
	aA = base.I32_div_s(o, P)
	aB = base.I32_div_s(o, int32(36500))
	Q = base.I32_div_s(o, int32(365))
	ap = ao + base.I64_extend_i32_s(aA) + base.I64_extend_i32_s(aB) + base.I64_extend_i32_s(Q)*-365
	R = base.I32_wrap_i64(ap)
	S = base.I32_div_s(R*5+2, int32(153))
	if ap < 306 {
		goto w
	}
	T = -9
x:
	U = S + T
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U - p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O*400 + Q + base.B2i32(U < 3) - 1900
	aC = base.I32_div_s(S*153+2, int32(-5))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R + aC + p
	V = p
	goto l
s:
	al = l + v
	goto t
u:
	an = am
	goto v
w:
	T = 3
	goto x
}
func Fn14599(m *base.Module, l0 int32, l1 int32) {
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
	Fn15712(m, p)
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
	c = Fn15713(m, g, l1, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	u = Fn15511(m, c, 0)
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
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8983432, 55, 8406070)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 46, 197, d, d)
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
	Fn15712(m, c)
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
func Fn14658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn14241(m, l1, h, d)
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
	r = Fn16524(m, j, e)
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
	Fn14239(m, e)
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
	Fn14151(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto k
c:
	b = Fn14153(m, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		f = b
		goto b
	}
	n = Fn14099(m, b, l2)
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
	c = Fn16511(m)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9577
	goto m
}
func Fn14683(m *base.Module, l0 int32, l1 int32) {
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
func Fn14689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, f, b, g, h, c, i, d, j, k, e, l, n, o, p, q int32
	_ = p
	a = Fn14348(m, l1, 8992232)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	n = Fn14679(m, l0, a, l2)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn14297(m, a)
	q = m.ExcPending
	if q == 0 {
		return n
	}
a:
	return 0
b:
	b = Fn15019(m)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15026(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b < 0 {
		goto c
	}
	c = 8388607
d:
	if b&c == 128 {
		goto e
	}
	Fn15027(m, 8985495, 181, 8938509)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 14, 524290, e, e)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
c:
	c = 2147483647
	goto d
e:
	Fn15027(m, 8985495, 179, 8938509)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 14, 114, d, d)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
}
func Fn14691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, i, d, j, k, e, l int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = Fn14668(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	Fn15027(m, 8988776, 316, 8755268)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	if l1 != 0 {
		goto d
	}
	e = 9357320
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn15028(m, 14, 108, 8560538, b)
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
	Fn15027(m, 8988776, 313, 8755268)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 14, 106, d, d)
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
func Fn14827(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, j, c, k, l, d, e, n, o, f, p, q, b, r, g int32
	if l0 != 0 {
		goto b
	}
c:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8974425, 190, 8407410)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 16, 786690, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if d != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8974425, 202, 8407410)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 16, 152, b, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = b
f:
	return g
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto d
	}
	goto c
a:
	return 0
e:
	e = m.T0[d].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 1 {
		g = e
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o + f
	return f
}
func Fn15099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, f, g, h, i, j, k, l, n, d, o, p, q, r, s int32
	var t, e int32
	c = 0
	b = Fn15906(m, 24, 8976636, 107)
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
	h = Fn15085(m, b, l4, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		d = c
		goto b
	}
	j = Fn15090(m, b, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	l = Fn15092(m, b, l2, l3)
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
	Fn15078(m, b, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15911(m, b, 24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15908(m, b, 8976636, 116)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = d
	goto d
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15712(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto f
}
func Fn15152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, d, b, g, h, e, i, j, k, l, f, n int32
	_ = g
	c = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	g = Fn15148(m, d+-40, c, l1, c, c, l4, l5, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e != 0 {
		goto c
	}
d:
	j = Fn15829(m, l0, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn16304(m, j, 9819, d+-52)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if f != 0 {
		goto e
	}
b:
	m.G0 = b - -64
	return
a:
	return
c:
	Fn16304(m, e, 9819, d+-52)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto d
e:
	Fn16294(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	l = Fn15970(m, l1, l3, 8426841, g)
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
	o = Fn15970(m, l1, l2, 8991905, h)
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
func Fn15306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, c, l, n, d, o, p, q, e, r, s int32
	var t, u, v, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = Fn15242(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n & -61441
	if l2 != 28 {
		goto d
	}
	d = 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o | d
	p = Fn15276(m, b, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	e = 1
	r = Fn15277(m, b, l0, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = Fn15670(m, g, l2, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		f = e
		goto f
	}
b:
	Fn15243(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
f:
	return f
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8983707, 517, 8809120)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 5, 524293, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
d:
	d = 4096
	goto e
}
func Fn15389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, i, j, k, c, l, n, o, p, q, d, r, s int32
	var t, u, v, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn14850(m, g, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = Fn14817(m, b, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	p = Fn14818(m, b, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	d = 1
	r = Fn14816(m, b, l0, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = Fn15670(m, f, 408, b)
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
	Fn14824(m, b)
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
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8983728, 603, 8694953)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 16, 524304, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn15418(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var j, b, W, X, Y, Z, aa int32
	var aW, aX, h, l, aY, aZ, n, a0, a1, o, a2, a3, p, a4, a5, ab int64
	var a6, a7, q, a8, a9, r, ba, bb, e, f, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, d, ap, aq, c, ar, s, as, i, at int64
	var g, au, av, t, u, aw, ax, ay, v, w, az, aA, aB, x, y, aC int64
	var aD, bc, aE, z, aF, A, aG, aH, aI, B, C, aJ, aK, aL, D, E int64
	var aM, aN, F, G, H, k, I, aO, J, K, aP, L, N, aQ, O, P int64
	var aR, Q, R, aS, S, T, aT, U, V, bd, be, bf, bg, bh, bi, bj int64
	var bk, aU, aV int64
	j = m.G0
	b = j + -64
	m.G0 = b
	aW = *(*int64)(unsafe.Add(a, uint32(l0)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = 144115188075855870
	l = aW - aX + h
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	n = aY - aZ + h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	o = a0 - a1 + h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	p = a2 - a3 + h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	ab = a4 - a5 + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	q = a6 - a7 + h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	r = a8 - a9 + h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	e = 72057594037927935
	f = 56
	ac = o&e + int64(uint64(n)>>(uint(f)%64))
	ad = p&e + int64(uint64(o)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(ac)>>(uint(f)%64)) + ad&e
	ae = n&e + int64(uint64(l)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac&e + int64(uint64(ae)>>(uint(f)%64))
	af = r&e + int64(uint64(q)>>(uint(f)%64))
	ag = bb - ba + h
	ah = int64(uint64(r)>>(uint(f)%64)) + ag&e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(af)>>(uint(f)%64)) + ah&e
	ai = int64(uint64(ag) >> (uint(f) % 64))
	aj = l&e + ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae&e + int64(uint64(aj)>>(uint(f)%64))
	ak = int64(uint64(ah) >> (uint(f) % 64))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak + aj&e
	al = ai + ab
	am = q&e + int64(uint64(al)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af&e + int64(uint64(am)>>(uint(f)%64))
	an = al&e + int64(uint64(p)>>(uint(f)%64)) + ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am&e + int64(uint64(an)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an&e + int64(uint64(ad)>>(uint(f)%64))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d = 56
	ap = int64(uint64(ao) >> (uint(d) % 64))
	aq = *(*int64)(unsafe.Add(a, uint32(b)))
	c = 72057594037927935
	ar = ap + aq&c
	s = ar - c
	as = s & c
	i = 1
	at = base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(ar))) - i
	g = 8
	au = at<<(uint(g)%64) | int64(uint64(s)>>(uint(d)%64))
	W = j + -56
	av = *(*int64)(unsafe.Add(a, uint32(W)))
	t = au + (av&c + int64(uint64(aq)>>(uint(d)%64)))
	u = t - c
	aw = at + base.I64_extend_i32_u(base.B2i32(uint64(t) < uint64(au))) + base.I64_extend_i32_u(base.B2i32(uint64(u) < uint64(t))) - i
	ax = aw<<(uint(g)%64) | int64(uint64(u)>>(uint(d)%64))
	X = j + -48
	ay = *(*int64)(unsafe.Add(a, uint32(X)))
	v = ax + (int64(uint64(av)>>(uint(d)%64)) + ay&c)
	w = v - c
	az = aw>>(uint(d)%64) + base.I64_extend_i32_u(base.B2i32(uint64(v) < uint64(ax))) + base.I64_extend_i32_u(base.B2i32(uint64(w) < uint64(v))) - i
	aA = az<<(uint(g)%64) | int64(uint64(w)>>(uint(d)%64))
	Y = j + -40
	aB = *(*int64)(unsafe.Add(a, uint32(Y)))
	x = aA + (aB&c + int64(uint64(ay)>>(uint(d)%64)))
	y = x - c
	aC = az>>(uint(d)%64) + base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(aA))) + base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(x))) - i
	aD = aC<<(uint(g)%64) | int64(uint64(y)>>(uint(d)%64))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aE = bc + ap
	z = aD + (int64(uint64(aB)>>(uint(d)%64)) + aE&c)
	aF = 72057594037927934
	A = z - aF
	aG = aC>>(uint(d)%64) + base.I64_extend_i32_u(base.B2i32(uint64(z) < uint64(aD))) + base.I64_extend_i32_u(base.B2i32(uint64(A) < uint64(z))) - i
	aH = aG<<(uint(g)%64) | int64(uint64(A)>>(uint(d)%64))
	Z = j + -24
	aI = *(*int64)(unsafe.Add(a, uint32(Z)))
	B = aH + (int64(uint64(aE)>>(uint(d)%64)) + aI&c)
	C = B - c
	aJ = aG>>(uint(d)%64) + base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(aH))) + base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(B))) - i
	aK = aJ<<(uint(g)%64) | int64(uint64(C)>>(uint(d)%64))
	aa = j + -16
	aL = *(*int64)(unsafe.Add(a, uint32(aa)))
	D = aK + (aL&c + int64(uint64(aI)>>(uint(d)%64)))
	E = D - c
	aM = aJ>>(uint(d)%64) + base.I64_extend_i32_u(base.B2i32(uint64(D) < uint64(aK))) + base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(D))) - i
	aN = aM<<(uint(g)%64) | int64(uint64(E)>>(uint(d)%64))
	F = aN + (ao&c + int64(uint64(aL)>>(uint(d)%64)))
	G = F - c
	H = (aM>>(uint(d)%64)+base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(aN)))+base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(F))))<<(uint(g)%64) | int64(uint64(G)>>(uint(d)%64)) - 256
	k = H & c
	I = as + k
	*(*int64)(unsafe.Add(a, uint32(b))) = I & c
	aO = base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(as)))<<(uint(g)%64) | int64(uint64(I)>>(uint(d)%64))
	J = aO + u&c
	K = J + k
	*(*int64)(unsafe.Add(a, uint32(W))) = K & c
	aP = (base.I64_extend_i32_u(base.B2i32(uint64(J) < uint64(aO)))+base.I64_extend_i32_u(base.B2i32(uint64(K) < uint64(J))))<<(uint(g)%64) | int64(uint64(K)>>(uint(d)%64))
	L = aP + w&c
	N = L + k
	*(*int64)(unsafe.Add(a, uint32(X))) = N & c
	aQ = (base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(aP)))+base.I64_extend_i32_u(base.B2i32(uint64(N) < uint64(L))))<<(uint(g)%64) | int64(uint64(N)>>(uint(d)%64))
	O = aQ + y&c
	P = O + k
	*(*int64)(unsafe.Add(a, uint32(Y))) = P & c
	aR = (base.I64_extend_i32_u(base.B2i32(uint64(O) < uint64(aQ)))+base.I64_extend_i32_u(base.B2i32(uint64(P) < uint64(O))))<<(uint(g)%64) | int64(uint64(P)>>(uint(d)%64))
	Q = aR + A&c
	R = Q + H&aF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R & c
	aS = (base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(aR)))+base.I64_extend_i32_u(base.B2i32(uint64(R) < uint64(Q))))<<(uint(g)%64) | int64(uint64(R)>>(uint(d)%64))
	S = aS + C&c
	T = S + k
	*(*int64)(unsafe.Add(a, uint32(Z))) = T & c
	aT = (base.I64_extend_i32_u(base.B2i32(uint64(S) < uint64(aS)))+base.I64_extend_i32_u(base.B2i32(uint64(T) < uint64(S))))<<(uint(g)%64) | int64(uint64(T)>>(uint(d)%64))
	U = aT + E&c
	V = U + k
	*(*int64)(unsafe.Add(a, uint32(aa))) = V & c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ((base.I64_extend_i32_u(base.B2i32(uint64(U) < uint64(aT)))+base.I64_extend_i32_u(base.B2i32(uint64(V) < uint64(U))))<<(uint(g)%64) | int64(uint64(V)>>(uint(d)%64)) + G + H) & c
	bd = *(*int64)(unsafe.Add(a, uint32(b)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	m.G0 = b - -64
	aU = 0
	if bk|(bj|(bi|(bh|(bg|(bf|(bd|be)))))) == aU {
		aV = -1
	} else {
		aV = aU
	}
	return aV
}
func Fn15612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn15676(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 408 {
		goto d
	}
	q = Fn15588(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+16))
	e = s
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = e
	t = Fn15590(m, l0, l1, l2)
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
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8986034, 1588, 8407361)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 6, 224, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
f:
	j = Fn15674(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+72))
	e = l
	goto e
}
func Fn15615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, h, i, j, k, l, n, g, o, p, q, r, c, d, s int32
	var t, u, v, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	f = Fn15676(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 116 {
		goto c
	}
	p = Fn15672(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = r
d:
	d = 0
	if c == d {
		e = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 2 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = c
	u = Fn15590(m, l0, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
b:
	return e
a:
	return 0
c:
	if f == 28 {
		goto e
	}
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8986034, 1748, 8631898)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 224, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
e:
	i = Fn15674(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = k
	goto d
}
func Fn15731(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, g, d, h, i, j, f, k, l, e, n, o int32
	c = 0
	if l0 == c {
		e = c
		goto b
	}
	b = Fn15906(m, 16, 8988351, 39)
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
	d = Fn16108(m)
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
	Fn16110(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15908(m, b, 8988351, 60)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8988351, 47, 8964394)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 524303, f, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, s, E, F, d, b, G, H, c, I, J, K, L, N, i int32
	var t, O, P, Q, R, j, S, e, u, T, v, k, U, f, w, g int32
	var l, n, x, y, V, W, o, p, q, z, X, Y, r, Z, aa, A int32
	var B, ab, h int32
	C = Fn15753(m, l0, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	s = 1
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E != 0 {
		h = s
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F == 0 {
		h = s
		goto b
	}
	d = 0
	b = Fn14379(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		h = d
		goto b
	}
	Fn14384(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = Fn14386(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c == 0 {
		e = d
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = Fn14397(m, c, l1, J, K, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		e = d
		goto c
	}
	i = 1
	t = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O != i {
		j = t
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 1 {
		j = t
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = base.B2i32(R == 0)
d:
	if j != 0 {
		e = i
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = S | 4
	e = i
c:
	if b != 0 {
		goto i
	}
e:
	Fn14383(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = e
b:
	return h
a:
	return 0
h:
	return 0
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if u != 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = T - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(U+v<<2)))
	if uint32(k) <= uint32(f) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = k - f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w - g
	l = 1
	n = (w - l) & 15
	if g&l == 0 {
		o = g
		p = n
		goto g
	}
	x = 1
	y = g - x
	if n != 0 {
		o = y
		p = n - x
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	o = y
	p = 15
g:
	if k == f+l {
		goto f
	}
	q = p
	z = o
k:
	if q == 0 {
		goto l
	}
	r = q - 1
m:
	if r != 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	A = 15
o:
	B = z - 2
	if B != 0 {
		q = A
		z = B
		goto k
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u - 1
	goto e
l:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	r = 15
	goto m
n:
	A = r - 1
	goto o
}
func Fn15790(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, H, h, I, r, s, J, t, c, i, K, j, L, u, v int32
	var N, w, d, k, O, l, P, x, y, Q, z, e, n, R, o, S int32
	var A, B, T, C, f, p, U, q, V, D, E, W, F, X, Y, G int32
	var Z int32
	b = l0
	g = 9173025
b:
	H = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = Fn15868(m, H)
	a = m.M
	I = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	r = Fn15868(m, I)
	a = m.M
	if h != r {
		t = r
		goto c
	}
	s = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if J != 0 {
		b = b + s
		g = g + s
		goto b
	}
	t = h
c:
	if h-t == 0 {
		goto d
	}
	c = l0
	i = 9181784
e:
	K = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	j = Fn15868(m, K)
	a = m.M
	L = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	u = Fn15868(m, L)
	a = m.M
	if j != u {
		w = u
		goto f
	}
	v = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N != 0 {
		c = c + v
		i = i + v
		goto e
	}
	w = j
f:
	if j-w == 0 {
		goto g
	}
	d = l0
	k = 9204641
h:
	O = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	l = Fn15868(m, O)
	a = m.M
	P = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	x = Fn15868(m, P)
	a = m.M
	if l != x {
		z = x
		goto i
	}
	y = 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Q != 0 {
		d = d + y
		k = k + y
		goto h
	}
	z = l
i:
	if l-z == 0 {
		goto j
	}
	e = l0
	n = 9160650
k:
	R = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	o = Fn15868(m, R)
	a = m.M
	S = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	A = Fn15868(m, S)
	a = m.M
	if o != A {
		C = A
		goto l
	}
	B = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if T != 0 {
		e = e + B
		n = n + B
		goto k
	}
	C = o
l:
	if o-C == 0 {
		goto m
	}
	f = l0
	p = 9163828
n:
	U = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	q = Fn15868(m, U)
	a = m.M
	V = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	D = Fn15868(m, V)
	a = m.M
	if q != D {
		F = D
		goto o
	}
	E = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if W != 0 {
		f = f + E
		p = p + E
		goto n
	}
	F = q
o:
	if q-F == 0 {
		goto p
	}
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8982889, 168, 8775739)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 57, 176, G, G)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
d:
	return 23447824
g:
	return 23447860
j:
	return 23447896
m:
	return 23447932
p:
	return 23447968
a:
	return 0
}
func Fn15800(m *base.Module, l0 int32) int32 {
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
func Fn15802(m *base.Module, l0 int32) {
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
	Fn15908(m, d, 8984212, 108)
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
func Fn15806(m *base.Module, l0 int32, l1 int32) {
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
func Fn15808(m *base.Module, l0 int32) int32 {
	n := m.M
	var a, h, b, c, d, e, i, j, k, f, l, g int32
	a = 0
	if l0 == a {
		g = a
	} else {
		h = int32(*(*uint8)(unsafe.Add(n, uint32(l0))))
		if h == 0 {
			g = a
		} else {
			b = 0
			c = h
			d = l0 + 1
			e = 256
			for {
				i = c & 223
				j = (int32(uint32(i)>>2) ^ c) & 15
				k = e | base.I32_extend8_s(i)
				f = int32(int64(b<<(uint(j)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(b))>>(uint(base.I64_extend_i32_u(32-j))%64))))) ^ k*k
				l = int32(*(*uint8)(unsafe.Add(n, uint32(d))))
				if l != 0 {
					b = f
					c = l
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
func Fn15819(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, k, l, n, o, p, q, f, r, g, b, s, h, i, d, e int32
	var t, u, j int32
	c = 0
	if l0 != 0 {
		e = l0
		goto b
	}
	k = Fn16111(m, 25698644, 10089)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[151]))
	if n == 0 {
		b = c
		goto a
	}
	o = Fn16111(m, 25698652, 10090)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[152]))
	if q == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[153]))
	if uint32(f) <= 255 {
		goto d
	}
	g = 0
e:
	b = g
a:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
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
	r = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[154])))
	g = r
	goto e
f:
	i = 25698476
	goto g
h:
	d = b
	goto i
}
func Fn15827(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, p, e, q, f, b, r, g, d, h, i int32
	c = 0
	j = Fn16111(m, 25698644, 10089)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j == 0 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[151]))
	if l == 0 {
		b = c
		goto a
	}
	n = Fn16111(m, 25698652, 10090)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n == 0 {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[152]))
	if p == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[153]))
	if uint32(e) <= 255 {
		goto d
	}
	f = 0
e:
	b = f
a:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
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
	if l0 != 25698476 {
		goto j
	}
	h = 0
k:
	i = *(*int32)(unsafe.Add(a, _consts[153]))
	if uint32(i) <= 255 {
		goto l
	}
b:
	return d
c:
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[154])))
	f = q
	goto e
f:
	g = 25698476
	goto g
h:
	d = b
	goto i
j:
	h = l0
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[154]))) = h
	goto b
}
func Fn15832(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, k, l, n, o, p, q, f, r, g, a, s, h, i, d, e int32
	var t, j int32
	c = 0
	if l0 != 0 {
		e = l0
		goto b
	}
	k = Fn16111(m, 25698644, 10089)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		a = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[151]))
	if n == 0 {
		a = c
		goto a
	}
	o = Fn16111(m, 25698652, 10090)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == 0 {
		a = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[152]))
	if q == 0 {
		a = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[153]))
	if uint32(f) <= 255 {
		goto d
	}
	g = 0
e:
	a = g
a:
	s = int32(*(*uint8)(unsafe.Add(b, _consts[150])))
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
	r = *(*int32)(unsafe.Add(b, uint32(f<<3)+uint32(_consts[154])))
	g = r
	goto e
f:
	i = 25698476
	goto g
h:
	d = a
	goto i
}
func Fn15863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, g, h, n, i, o, j, p, q, d, e, f, k, r, s int32
	var l int32
	b = 0
	if l2 == b {
		goto a
	}
	if l2 != 1 {
		goto b
	}
	f = b
	k = b
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f))))
	l = k | (r ^ s)
d:
	return l
a:
	return 0
b:
	c = b
	g = b
e:
	h = l0 + c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = l1 + c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h+j))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i+j))))
	d = g | (n ^ o) | (p ^ q)
	e = c + 2
	if l2&-2 != e {
		c = e
		g = d
		goto e
	}
	if l2&1 == 0 {
		l = d
		goto d
	}
	f = e
	k = d
	goto c
}
func Fn15923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var g, h, a, i, j, k, b, d, e, f, o, l, n, p int32
	g = 0
	if 2 <= uint32(l2) {
		goto b
	}
	if l2 == 0 {
		l = l1
		n = g
		goto c
	}
	d = l0
	e = l1
	f = g
a:
	o = 0
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(o)
	l = e
	n = f
c:
	p = Fn28022(m, l)
	c = m.M
	return p + n
b:
	h = l2 - 1
	a = 0
d:
	i = l0 + a
	j = l1 + a
	k = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if k == 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(c, uint32(i))) = uint8(k)
	b = a + 1
	if h != b {
		a = b
		goto d
	}
	d = l0 + b
	e = l1 + b
	f = h
	goto a
e:
	d = i
	e = j
	f = a
	goto a
}
func Fn15925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[45])) = f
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
	i = Fn28006(m, l0, e, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	k = *(*int32)(unsafe.Add(a, _consts[45]))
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
func Fn16002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, c, i, j, d, k, l, n, e, o, f int32
	b = 0
	if l0 == b {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if l1 != 0 {
		goto c
	}
	d = b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 6 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto f
	}
g:
	return 1
b:
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1525, 8581673)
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
c:
	j = Fn28022(m, l1)
	a = m.M
	d = j
	goto d
e:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1513, 8717302)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 15, 129, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	goto g
}
func Fn16018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, i, j, k, l, n int32
	if l1 != 0 {
		goto c
	}
	b = 0
d:
	if b == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 1 {
		goto f
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, k, l, 8986163, 29)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return 1
c:
	b = l0
	goto d
e:
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8986163, 55, 8994623)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 15, 786690, c, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15910(m, h, i, 8986163, 21)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, i, j, k, l, n int32
	if l1 != 0 {
		goto c
	}
	b = 0
d:
	if b == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 1 {
		goto f
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, k, l, 8986163, 29)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	return 1
c:
	b = l0
	goto d
e:
	Fn15026(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15027(m, 8986163, 69, 8994583)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 15, 786690, c, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15910(m, h, i, 8986163, 21)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, c int32
	var h, i, j, k, l int64
	d = m.G0
	b = d - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	h = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9078472
	e = Fn16021(m, l0, l1, b+44, b, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.G0 = b + 48
	if e != 0 {
		c = g
	} else {
		c = -1
	}
	return c
}
func Fn16023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, c int32
	var h, i, j, k, l int64
	d = m.G0
	b = d - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	h = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9086246
	e = Fn16021(m, l0, l1, b+44, b, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.G0 = b + 48
	if e != 0 {
		c = g
	} else {
		c = -1
	}
	return c
}
func Fn16118(m *base.Module) int64 {
	b := m.M
	var n, d, a, o, c, p, q int32
	var e, f, g, h, i, j, k, r, l int64
	_ = p
	n = m.G0
	d = 16
	a = n - d
	m.G0 = a
	o = m.G0
	c = o - d
	m.G0 = c
	if a != 0 {
		*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
		p = Fn27780(m, 0, 1000, c+8)
		b = m.M
		e = *(*int64)(unsafe.Add(b, uint32(c)+8))
		f = 1000000000
		g = base.I64_div_u_s(e, f)
		*(*int64)(unsafe.Add(b, uint32(a))) = g
		q = base.I32_div_u_s(base.I32_wrap_i64(e-g*f), int32(1000))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(q)
	} else {
	}
	m.G0 = c + 16
	h = *(*int64)(unsafe.Add(b, uint32(a)))
	if h <= 0 {
		i = *(*int64)(unsafe.Add(b, uint32(a)+8))
		j = 0
		if j < i {
			k = i
		} else {
			k = j
		}
		l = k
	} else {
		r = *(*int64)(unsafe.Add(b, uint32(a)+8))
		l = r + h*1000000
	}
	m.G0 = a + 16
	return l * 1000
}
func Fn16121(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[160]))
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
	g = *(*int32)(unsafe.Add(a, _consts[160]))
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
	i = Fn15868(m, G)
	a = m.M
	H = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = Fn15868(m, H)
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
func Fn16206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, g, b, h, i, j, k, d, l, n, o, e, p, q, r, f int32
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	h = Fn16194(m, b+8, b+4, c, l1, l2, l4, l5)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	f = c
d:
	m.G0 = b + 16
	return f
a:
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = m.T0[l0].(func(*base.Module, int32, int32, int32) int32)(m, l3, b+12, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, q, 8983665, 34)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = d
	goto d
e:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8983665, 33, 8635467)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 9, 524301, e, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var c, a, g, h, i, d, j, k, l, e, n, o, p, q, r, s int32
	var f, t, b, u int32
	_ = n
	c = 0
	a = Fn16269(m, l0, c)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	k = Fn14563(m, l1, a, l2)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = c
		goto b
	}
	e = 0
	n = Fn14304(m, a, 11, e, e)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn16272(m, l0, a)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		b = 1
		goto b
	}
	Fn15026(m)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8986537, 88, 8718382)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 33, 145, f, f)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
b:
	Fn14323(m, a)
	u = m.ExcPending
	if u == 0 {
		return b
	}
a:
	return 0
c:
	Fn15026(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8986537, 78, 8718382)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 33, 524321, d, d)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
}
func Fn16313(m *base.Module, l0 int32, l1 int32) {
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
	b = Fn15804(m, h, l0)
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
	Fn15908(m, b, 8973990, 232)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return
}
func Fn16377(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn16375(m, l0, l1)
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
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8982718, 358, 8675027)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 36, 125, d, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8982718, 363, 8675027)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 36, 786691, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn16455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn16521(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn16766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn16782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, f, c, g, e, n, o, p, d, q, r, s, t, u int32
	var v, w, x, h, y, i, z, j int32
	_, _, _ = r, u, w
	k = m.G0
	b = k - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l2
	if l1 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = l
d:
	if 0 < f {
		goto e
	}
	j = l2
f:
	m.G0 = b + 176
	return j
c:
	f = -1
	goto d
e:
	c = 0
g:
	g = 80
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
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = Fn14109(m, b+g, g, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = Fn14109(m, b, 80, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = Fn16853(m, b+80, b, b+172)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	h = c + 1
	if l1 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = y
i:
	if h < i {
		c = h
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	j = z
	goto f
b:
	return 0
h:
	i = -1
	goto i
}
func Fn16860(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, f, b, g, c, d, h, i, e, j, k, l, n, o, p, q int32
	_ = o
	if l1 == 0 {
		goto b
	}
	a = Fn14102(m, l1, 0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	b = Fn16857(m, a)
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
	Fn15026(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8982278, d, 9061378)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 34, c, e, e)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14406(m, a)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
b:
	return
d:
	Fn14406(m, a)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn28022(m, b)
	o = Fn16854(m, l0, b, n, l2)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15908(m, b, 8982278, 262)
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
func Fn17109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, A, l, n, c, B, C, o, d, p, D, q, r, e int32
	var E, F, s, f, t, G, u, v, g, H, I, w, h, x, J, y int32
	var z, i, K, L int32
	if l1 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto b
	}
	b = l1
	k = j
i:
	A = Fn28015(m, 8827883, k)
	a = m.M
	if A == 0 {
		goto j
	}
	l = b + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		b = l
		k = n
		goto i
	}
b:
	c = 0
k:
	if c == 0 {
		goto l
	}
	B = Fn16002(m, c, 8615938)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		return 0
	}
l:
	if l1 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		goto c
	}
	d = l1
	p = o
m:
	D = Fn28015(m, 8670880, p)
	a = m.M
	if D == 0 {
		goto n
	}
	q = d + 20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		d = q
		p = r
		goto m
	}
c:
	e = 0
o:
	if e == 0 {
		goto d
	}
	E = Fn16002(m, e, 9189381)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	return 0
j:
	c = b
	goto k
a:
	return 0
d:
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		goto e
	}
	f = l1
	t = s
p:
	G = Fn28015(m, 8636118, t)
	a = m.M
	if G == 0 {
		goto q
	}
	u = f + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		f = u
		t = v
		goto p
	}
e:
	g = 0
r:
	if g == 0 {
		goto f
	}
	H = Fn16002(m, g, 9189381)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto f
	}
	return 0
n:
	e = d
	goto o
f:
	if l1 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto g
	}
	h = l1
	x = w
s:
	J = Fn28015(m, 8498271, x)
	a = m.M
	if J == 0 {
		goto t
	}
	y = h + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		h = y
		x = z
		goto s
	}
g:
	i = 0
u:
	if i == 0 {
		goto h
	}
	K = Fn15976(m, i, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto h
	}
	return 0
q:
	g = f
	goto r
h:
	return 1
t:
	i = h
	goto u
}
func Fn17113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, A, l, n, c, B, C, o, d, p, D, q, r, e int32
	var E, F, s, f, t, G, u, v, g, H, I, w, h, x, J, y int32
	var z, i, K, L int32
	if l1 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto b
	}
	b = l1
	k = j
i:
	A = Fn28015(m, 8827883, k)
	a = m.M
	if A == 0 {
		goto j
	}
	l = b + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		b = l
		k = n
		goto i
	}
b:
	c = 0
k:
	if c == 0 {
		goto l
	}
	B = Fn16002(m, c, 8615891)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		return 0
	}
l:
	if l1 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		goto c
	}
	d = l1
	p = o
m:
	D = Fn28015(m, 8670880, p)
	a = m.M
	if D == 0 {
		goto n
	}
	q = d + 20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		d = q
		p = r
		goto m
	}
c:
	e = 0
o:
	if e == 0 {
		goto d
	}
	E = Fn16002(m, e, 9189381)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	return 0
j:
	c = b
	goto k
a:
	return 0
d:
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		goto e
	}
	f = l1
	t = s
p:
	G = Fn28015(m, 8636118, t)
	a = m.M
	if G == 0 {
		goto q
	}
	u = f + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		f = u
		t = v
		goto p
	}
e:
	g = 0
r:
	if g == 0 {
		goto f
	}
	H = Fn16002(m, g, 9189381)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto f
	}
	return 0
n:
	e = d
	goto o
f:
	if l1 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto g
	}
	h = l1
	x = w
s:
	J = Fn28015(m, 8498271, x)
	a = m.M
	if J == 0 {
		goto t
	}
	y = h + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		h = y
		x = z
		goto s
	}
g:
	i = 0
u:
	if i == 0 {
		goto h
	}
	K = Fn15976(m, i, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto h
	}
	return 0
q:
	g = f
	goto r
h:
	return 1
t:
	i = h
	goto u
}
func Fn17118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, A, l, n, c, B, C, o, d, p, D, q, r, e int32
	var E, F, s, f, t, G, u, v, g, H, I, w, h, x, J, y int32
	var z, i, K, L int32
	if l1 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto b
	}
	b = l1
	k = j
i:
	A = Fn28015(m, 8827883, k)
	a = m.M
	if A == 0 {
		goto j
	}
	l = b + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		b = l
		k = n
		goto i
	}
b:
	c = 0
k:
	if c == 0 {
		goto l
	}
	B = Fn16002(m, c, 8615867)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		return 0
	}
l:
	if l1 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		goto c
	}
	d = l1
	p = o
m:
	D = Fn28015(m, 8670880, p)
	a = m.M
	if D == 0 {
		goto n
	}
	q = d + 20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		d = q
		p = r
		goto m
	}
c:
	e = 0
o:
	if e == 0 {
		goto d
	}
	E = Fn16002(m, e, 9189381)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	return 0
j:
	c = b
	goto k
a:
	return 0
d:
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		goto e
	}
	f = l1
	t = s
p:
	G = Fn28015(m, 8636118, t)
	a = m.M
	if G == 0 {
		goto q
	}
	u = f + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		f = u
		t = v
		goto p
	}
e:
	g = 0
r:
	if g == 0 {
		goto f
	}
	H = Fn16002(m, g, 9189381)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto f
	}
	return 0
n:
	e = d
	goto o
f:
	if l1 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto g
	}
	h = l1
	x = w
s:
	J = Fn28015(m, 8498271, x)
	a = m.M
	if J == 0 {
		goto t
	}
	y = h + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		h = y
		x = z
		goto s
	}
g:
	i = 0
u:
	if i == 0 {
		goto h
	}
	K = Fn15976(m, i, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto h
	}
	return 0
q:
	g = f
	goto r
h:
	return 1
t:
	i = h
	goto u
}
func Fn17122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, A, l, n, c, B, C, o, d, p, D, q, r, e int32
	var E, F, s, f, t, G, u, v, g, H, I, w, h, x, J, y int32
	var z, i, K, L int32
	if l1 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto b
	}
	b = l1
	k = j
i:
	A = Fn28015(m, 8827883, k)
	a = m.M
	if A == 0 {
		goto j
	}
	l = b + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		b = l
		k = n
		goto i
	}
b:
	c = 0
k:
	if c == 0 {
		goto l
	}
	B = Fn16002(m, c, 8615916)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		return 0
	}
l:
	if l1 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		goto c
	}
	d = l1
	p = o
m:
	D = Fn28015(m, 8670880, p)
	a = m.M
	if D == 0 {
		goto n
	}
	q = d + 20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		d = q
		p = r
		goto m
	}
c:
	e = 0
o:
	if e == 0 {
		goto d
	}
	E = Fn16002(m, e, 9189381)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	return 0
j:
	c = b
	goto k
a:
	return 0
d:
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		goto e
	}
	f = l1
	t = s
p:
	G = Fn28015(m, 8636118, t)
	a = m.M
	if G == 0 {
		goto q
	}
	u = f + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		f = u
		t = v
		goto p
	}
e:
	g = 0
r:
	if g == 0 {
		goto f
	}
	H = Fn16002(m, g, 9189381)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto f
	}
	return 0
n:
	e = d
	goto o
f:
	if l1 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto g
	}
	h = l1
	x = w
s:
	J = Fn28015(m, 8498271, x)
	a = m.M
	if J == 0 {
		goto t
	}
	y = h + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		h = y
		x = z
		goto s
	}
g:
	i = 0
u:
	if i == 0 {
		goto h
	}
	K = Fn15976(m, i, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto h
	}
	return 0
q:
	g = f
	goto r
h:
	return 1
t:
	i = h
	goto u
}
func Fn17311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = Fn17312(m, l0, l5)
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
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8976204, 91, 8474045)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 105, b, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = 0
		goto f
	}
a:
	return 0
}
func Fn17313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = Fn17312(m, l0, l5)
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
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8976204, 91, 8474045)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 105, b, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = 0
		goto f
	}
a:
	return 0
}
func Fn17476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, f, g, h, i, j, k, d, l, n, o, p, e, b, q int32
	c = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < c {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	if h != 3 {
		goto d
	}
	e = c
e:
	b = e
b:
	q = m.G0
	m.G0 = q + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l5 == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(l3) < uint32(l5) {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l4, l5)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = base.B2i32(o != 0)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = 1
	goto b
g:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8989628, 295, 8607760)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 106, d, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		b = 0
		goto b
	}
a:
	return 0
}
func Fn17477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, i, j, k, l, b, n, c, o, p, q, d, e, r int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if i&2 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+684))
	if j != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8989628, 337, 8718394)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 119, b, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
d:
	r = m.G0
	m.G0 = r + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = 0
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, c, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 < p {
		goto e
	}
	d = 0
f:
	e = d
	goto d
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+696)) = 3
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = 1
	goto f
}
func Fn17541(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(e)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(i)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[161]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(r)
	return
}
func Fn17950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, i, j, e int32
	_, _ = i, j
	b = Fn15906(m, 112, 8984233, 484)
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
	c = Fn15905(m, 216, 8984233, 490)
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
		i = Fn17779(m, b, l1, l2)
		a = m.M
		j = Fn17779(m, b, 23649248, 64-l2)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 112
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		e = 1
		goto c
	}
	Fn15908(m, b, 8984233, 491)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
}
func Fn18161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	n = Fn14309(m, l0, l, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, p, 8974017, 396)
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
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8974017, 391, 8635351)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524345, e, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = c
	goto c
}
func Fn18204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, j, b, e, k, l, n, o, p, f, g, d, q, r, s, h int32
	var t, i int32
	c = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if l4 != 0 {
		goto b
	}
	f = e
	g = c
c:
	d = Fn18459(m, l1, l2, g, f, l5, l6)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	h = c
e:
	Fn17069(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = h
f:
	m.G0 = b + 16
	return i
b:
	k = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	l = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, k, b+12, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		i = c
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = p
	g = o
	goto c
a:
	return 0
d:
	r = Fn14548(m, 10259, l0, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
	goto e
}
func Fn18472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, j, f, k, c, b, l, n, o, p, d, q, r, s, t, u int32
	var g, v, w, e, x, h int32
	_ = v
	if l3 != 0 {
		goto c
	}
	c = 0
	if l4&3 != 0 {
		goto d
	}
	h = c
e:
	return h
c:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8978737, 230, 8865618)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 524550, f, f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
d:
	b = Fn15661(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		e = c
		goto b
	}
	n = Fn15673(m, b, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		e = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	if l4&1 == 0 {
		goto f
	}
	t = Fn18119(m, d, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
g:
	v = Fn14297(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = g
b:
	Fn15665(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = e
	goto e
f:
	r = Fn18121(m, d, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto g
}
func Fn18475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, j, f, k, c, b, l, n, o, p, d, q, r, s, t, u int32
	var g, v, w, e, x, h int32
	_ = v
	if l3 != 0 {
		goto c
	}
	c = 0
	if l4&3 != 0 {
		goto d
	}
	h = c
e:
	return h
c:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8978737, 234, 8865600)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 524550, f, f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
d:
	b = Fn15661(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		e = c
		goto b
	}
	n = Fn15585(m, b, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		e = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17133(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	if l4&1 == 0 {
		goto f
	}
	t = Fn18119(m, d, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
g:
	v = Fn14297(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = g
b:
	Fn15665(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = e
	goto e
f:
	r = Fn18121(m, d, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto g
}
func Fn18547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, b, d, k, g, l, n, o, p, q, r, s, t, u, e int32
	var v, w, h, x, i, y, z, f int32
	c = 0
	if l1 == c {
		f = c
		goto a
	}
	if l0 == 0 {
		f = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = l1 + 8
	d = j + 8
	if b == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Fn14425(m, l, n)
	a = m.M
	if o != 0 {
		e = g
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = Fn14425(m, p, q)
	a = m.M
	if r != 0 {
		e = g
		goto b
	}
	if k == g {
		e = 1
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = Fn14425(m, s, t)
	a = m.M
	e = base.B2i32(u == 0)
b:
	if e != 0 {
		goto e
	}
d:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	Fn15027(m, 8984431, 168, 8531418)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	h = 0
	Fn15028(m, 57, 203, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	return 0
a:
	return f
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = i + 1
	if base.B2i32(0 < i) == 0 {
		f = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15243(m, y)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		f = 1
		goto a
	}
c:
	return 0
}
func Fn18589(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, i, d int32
	b = Fn15906(m, 104, 8990050, 954)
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
	Fn15026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8990050, 956, 8425049)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 786688, c, c)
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
func Fn18599(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, i, d int32
	b = Fn15906(m, 104, 8990050, 973)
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
	Fn15026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8990050, 975, 8425189)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 786688, c, c)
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
func Fn18617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, d, k, g, b, l, c, h, n, i, o, p, q, r, f int32
	e = 0
	j = m.G0
	d = j - 32
	m.G0 = d
	if l0 == e {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = k
d:
	b = Fn15906(m, 68, 8985719, 110)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	c = d + 12
	h = 0
	if l1 == h {
		i = h
		goto e
	}
	n = Fn28022(m, l1)
	a = m.M
	i = n
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8445663
	o = Fn17141(m, b+8, d+12, 0, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	f = b
b:
	m.G0 = d + 32
	return f
c:
	g = 0
	goto d
a:
	return 0
f:
	Fn18605(m, b, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15908(m, b, 8985719, 123)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = e
	goto b
}
func Fn18653(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, d, b, j, k, e, c, f, l, g, n, o, p, h int32
	i = m.G0
	d = i - 32
	m.G0 = d
	b = Fn15906(m, 48, 8990090, 108)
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
	f = 9203405
	l = Fn28022(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8445663
	g = b + 32
	n = Fn17141(m, g, d+12, 0, e)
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
	Fn17138(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18673(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, b, 8976763, 86)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn15079(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15908(m, f, 8976763, 97)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15910(m, h, i, 8976763, 99)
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
	Fn15908(m, l0, 8976763, 89)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
a:
	return
}
func Fn18693(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	var b int64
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
func Fn18765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, h, d, i, j, k, e, l, b, n, o, p, q, r, s int32
	var t, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn14868(m, f)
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
	b = Fn14379(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		c = e
		goto b
	}
	o = Fn14834(m, l1, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14383(m, b)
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
	s = Fn14851(m, l2, l4, r, l0)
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
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8981671, 523, 8695961)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15028(m, 57, 142, 8891739, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn18887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a = Fn15906(m, 80, 8977466, 996)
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
	g = Fn18861(m, a, l2)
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
	d = Fn15919(m, 9190779, 8977466, 1019)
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
	Fn18862(m, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
f:
	return a
}
func Fn18993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h, i, j, k int32
	var l, n, o, p, q, r, s, t int64
	if l2&3 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	n = *(*int64)(unsafe.Add(a, uint32(c)))
	f = 8
	o = *(*int64)(unsafe.Add(a, uint32(b+f)))
	p = *(*int64)(unsafe.Add(a, uint32(c+f)))
	g = 16
	q = *(*int64)(unsafe.Add(a, uint32(b+g)))
	r = *(*int64)(unsafe.Add(a, uint32(c+g)))
	h = 24
	s = *(*int64)(unsafe.Add(a, uint32(b+h)))
	t = *(*int64)(unsafe.Add(a, uint32(c+h)))
	k = base.B2i32(l^n|(o^p)|(q^r|(s^t)) == 0)
c:
	return k
b:
	return 1
a:
	i = 0
	j = base.B2i32(e != i)
	k = j ^ (j | base.B2i32(d == i))
	goto c
}
func Fn19046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn15906(m, 64, 8977511, 523)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
b:
	Fn15908(m, b, 8977511, 543)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto g
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	c = Fn14407(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c == 0 {
		goto c
	}
	h = Fn14415(m, c, 65537)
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
	j = Fn19047(m, b, l3)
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
	Fn14406(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, j, k, d, l, e, n, o, p, q, c, f, r int32
	b = 0
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < b {
		goto c
	}
	if l0 == 0 {
		c = b
		goto b
	}
	if l1 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = e + 1
	if base.B2i32(0 < e) == 0 {
		c = b
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15322(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l4
	p = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = base.B2i32(p != 0)
b:
	f = c
f:
	r = m.G0
	m.G0 = r + 32
	return f
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8985062, 297, 8473871)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 114, d, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		f = 0
		goto f
	}
a:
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
	k = Fn15092(m, g, b+16, b+12)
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
func Fn19313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, b, j, c, e, k, l, n, o, p, g, q, r, f int32
	var h, s, t int64
	d = 0
	i = m.G0
	b = i - 80
	m.G0 = b
	if l0 == d {
		f = d
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if j&1 != 0 {
		f = d
		goto a
	}
	c = b + 32
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = 8804236
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	s = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = t
	l = Fn19306(m, l0, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto c
	}
	g = 0
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	r = q | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(r)
	f = g
a:
	m.G0 = b + 80
	return f
b:
	return 0
c:
	o = Fn19307(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = o
	goto d
}
func Fn19325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, j, k, l, n, e, o, p, f, c, q, g, r, s, t, u int32
	var h, v, i, b int32
	d = 0
	j = Fn19301(m, l0, l1, 13505, l2, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		b = d
		goto b
	}
	l = Fn19318(m, l0, l3, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		b = d
		goto b
	}
	e = 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	p = o&252 | e
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(p)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if f != 0 {
		g = f
		goto c
	}
	c = Fn15082(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = c
	if c != 0 {
		g = c
		goto c
	}
	h = 0
d:
	Fn15083(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = i
	b = i
b:
	return b
a:
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	s = Fn15085(m, g, r, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	h = u
	goto d
}
func Fn19368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, j, k, d, l, e, n, o, p, q, c, f, r int32
	b = 0
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < b {
		goto c
	}
	if l0 == 0 {
		c = b
		goto b
	}
	if l1 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e + 1
	if base.B2i32(0 < e) == 0 {
		c = b
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn14824(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l4
	p = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = base.B2i32(p != 0)
b:
	f = c
f:
	r = m.G0
	m.G0 = r + 32
	return f
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8984915, 309, 8473869)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 114, d, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		f = 0
		goto f
	}
a:
	return 0
}
func Fn19378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn19370(m, l0, l1, l2, l3, b+16, h)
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
	k = Fn15092(m, g, b+16, b+12)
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
func Fn19392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, j, k, l, n, e, o, p, f, c, q, g, r, s, t, u int32
	var h, v, i, b int32
	d = 0
	j = Fn19368(m, l0, l1, 13567, l2, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		b = d
		goto b
	}
	l = Fn19385(m, l0, l3, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		b = d
		goto b
	}
	e = 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	p = o&252 | e
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(p)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if f != 0 {
		g = f
		goto c
	}
	c = Fn15082(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	if c != 0 {
		g = c
		goto c
	}
	h = 0
d:
	Fn15083(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = i
	b = i
b:
	return b
a:
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	s = Fn15085(m, g, r, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	h = u
	goto d
}
func Fn19439(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, d, i, e, f, j, k, g, l, n, o int32
	b = Fn15906(m, 532, 8984867, 794)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	f = 0
c:
	return f
d:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8984867, 802, 8415878)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 786691, g, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15439(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15908(m, b, 8984867, 783)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
b:
	base.MemoryCopy(m, b, l0, int32(532))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto e
	}
	e = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	f = b
	goto c
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d + 1
	if base.B2i32(0 < d) == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = i
	goto f
}
func Fn19522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, b, j, c, e, k, l, n, o, p, g, q, r, f int32
	var h, s, t int64
	d = 0
	i = m.G0
	b = i - 80
	m.G0 = b
	if l0 == d {
		f = d
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if j&1 != 0 {
		f = d
		goto a
	}
	c = b + 32
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = 8804236
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	s = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = t
	l = Fn19512(m, l0, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto c
	}
	g = 0
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	r = q | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(r)
	f = g
a:
	m.G0 = b + 80
	return f
b:
	return 0
c:
	o = Fn19513(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = o
	goto d
}
func Fn19673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, b, i, c, j, e, k, l, n, o, p, q, f, r, s, t int32
	var d, u, v, w, g int32
	_, _, _ = k, p, s
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn17133(m, i, l1)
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
	k = Fn15030(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn14545(m, c, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn15031(m)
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
	Fn14500(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
b:
	s = Fn14297(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = Fn19674(m, l0, d, d, d, u, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
	goto d
}
func Fn19738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, h, e, i, f, b, g int32
	var j, k int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(d) <= uint32(l3) {
		c = 0
		for {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			e = 1
			i = m.G0
			f = 16
			b = i - f
			m.G0 = b
			j = *(*int64)(unsafe.Add(a, uint32(l2+c)))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
			Fn17568(m, b+8, l0+128, int32(uint32(h)>>(uint(e)%32))&e)
			a = m.M
			k = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l1+c))) = k
			m.G0 = b + f
			g = c + d
			if uint32(g) <= uint32(l3-d) {
				c = g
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
	var c, h, i, x, f, j, k, y, b, l, n, z, A, g, o, p int32
	var q, d, e, r, B, C, s, D, E, t, F, G, u, v, w int32
	var H, I int64
	if 16 <= uint32(l3) {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		h = 0
		i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if base.B2i32(c == h)&base.B2i32(i != 2) == h {
			if i == 2 {
				x = 128
				*(*uint8)(unsafe.Add(a, uint32(l0+c)+4)) = uint8(x)
				f = c + 1
			} else {
				f = c
			}
			j = l0 + 4
			k = 8 - f
			if k != 0 {
				base.MemoryFill(m, f+j, int32(0), k)
			} else {
			}
			y = m.G0
			b = y - 144
			m.G0 = b
			l = l0 + 20
			n = l0 + 12
			z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
			A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
			g = 0
			o = z
			p = A
			for {
				q = j + g
				d = *(*int32)(unsafe.Add(a, uint32(q+4)))
				e = *(*int32)(unsafe.Add(a, uint32(q)))
				r = 159
				B = p&r | 64
				*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(B)
				C = o&r | 32
				*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(C)
				*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
				*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
				*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
				*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
				Fn17541(m, n)
				a = m.M
				Fn17542(m, n, b)
				a = m.M
				s = 1
				Fn17568(m, b+136, b, s)
				a = m.M
				Fn17541(m, l)
				a = m.M
				Fn17542(m, l, b)
				a = m.M
				Fn17568(m, b+128, b, s)
				a = m.M
				D = *(*int32)(unsafe.Add(a, uint32(b)+140))
				*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d ^ D
				E = *(*int32)(unsafe.Add(a, uint32(b)+128))
				t = e ^ E
				*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
				F = *(*int32)(unsafe.Add(a, uint32(b)+132))
				*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d ^ F
				G = *(*int32)(unsafe.Add(a, uint32(b)+136))
				u = e ^ G
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
				v = g + 8
				if uint32(v) < 8 {
					g = v
					o = t
					p = u
					continue
				}
				break
				break
			}
			m.G0 = b + 144
		} else {
		}
		H = *(*int64)(unsafe.Add(a, uint32(l0)+12))
		*(*int64)(unsafe.Add(a, uint32(l1))) = H
		I = *(*int64)(unsafe.Add(a, uint32(l0)+20))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = I
		*(*int32)(unsafe.Add(a, uint32(l2))) = 16
		w = 1
	} else {
		w = 0
	}
	return w
}
func Fn19907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, c, d, j, k, e, l, b, n, o, p, f, g, q int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(c) <= uint32(l3) {
		goto b
	}
c:
	g = 1
d:
	q = m.G0
	m.G0 = q + 32
	return g
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d != 0 {
		goto e
	}
	b = 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, l2+b, l1+b, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto g
	}
	f = b + c
	if uint32(f) <= uint32(l3-c) {
		b = f
		goto f
	}
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	e = 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, j, int32(uint32(k)>>(uint(e)%32))&e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		g = 1
		goto d
	}
g:
	return 0
}
func Fn19952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[162]))))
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
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[162]))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[162]))))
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
func Fn19992(m *base.Module, l0 int32, l1 int32) {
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
	Fn19989(m, b)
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
func Fn20057(m *base.Module, l0 int32) int64 {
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
			p = Fn20109(m, l, b+8, n, o)
			a = m.M
			i = *(*int64)(unsafe.Add(a, uint32(b)+8))
			m.G0 = b + g
			c = i
		}
	}
	return c
}
func Fn20087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, k, l, c, d, n, e, o, p, f, g, h, q, r, s int32
	var i int32
	if l0 != 0 {
		goto e
	}
	k = Fn20050(m, 23768744)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
b:
	o = Fn20050(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto f
	}
c:
	r = Fn19983(m, f, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = r
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	return o
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 25
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	Fn19992(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 23768744
	goto b
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b == 0 {
		goto d
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(j) <= uint32(l1) {
		goto d
	}
	e = b + l1*40
	goto b
a:
	return 0
f:
	h = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if q == h {
		i = h
		goto g
	}
	goto c
	goto c
}
func Fn20091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, c, i, g, j, h, b, k, d, l, n, o, p, q, r, e int32
	f = l1 - 1
	c = Fn20092(m, l0, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if 4294967293 < uint32(l4-1) {
		e = c
		goto b
	}
	m.T0[l4].(func(*base.Module, int32))(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = c
b:
	return e
a:
	return 0
c:
	if l2 == 0 {
		goto d
	}
	g = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	h = j + f*40
	b = Fn19988(m, h, l2, base.I64_extend_i32_s(l3), g, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(l)
	if b == 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b
	Fn19992(m, d, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn19983(m, o, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return p
d:
	return 0
}
func Fn20099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, g, h, x, i, d, n, o, j, b, k, c, p, l, q, r int32
	var e, f, s, t, y, u, z, A, B, v int32
	if l1 == 0 {
		goto a
	}
	w = Fn28022(m, l1)
	a = m.M
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if g == 0 {
		goto a
	}
	h = w & 1073741823
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = 2
d:
	d = g + i<<2
	n = d + 8
	if h == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if o == 0 {
		goto f
	}
	j = d + 9
	b = l1
	k = h - 1
	c = o
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c != p {
		e = b
		f = c
		goto b
	}
	if p == 0 {
		e = b
		f = c
		goto b
	}
	if k == 0 {
		e = b
		f = c
		goto b
	}
	l = 1
	q = b + l
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r != 0 {
		j = j + l
		b = q
		k = k - l
		c = r
		goto g
	}
	e = q
	f = 0
b:
	s = e
	t = f
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	u = t - y
i:
	if u != 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h+n))))
	if z != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	return A
a:
	return 0
c:
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	v = B + i
	if v < x {
		i = v
		goto d
	}
	goto a
e:
	u = 0
	goto i
f:
	s = l1
	t = 0
	goto h
}
func Fn20175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn20240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, i, f, j, d, b, k, l, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+220))
	f = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, l1, c+12, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if f == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(c)+12))
		b = *(*int32)(unsafe.Add(a, uint32(d)+8))
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if k != l1 {
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
			l = *(*int32)(unsafe.Add(a, uint32(d)+4))
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
			if l1 == 1 {
				g = 100
			} else {
				g = 0
			}
			*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(g)
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = b
	} else {
	}
	m.G0 = c + 16
	return f
}
func Fn20248(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, b, d, g, h, i, j, k, l, n, o, p, q, r int32
	_, _ = k, n
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto b
	}
c:
	r = m.G0
	m.G0 = r + 32
	return 0
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = c
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, _consts[163]))
	if g != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, _consts[164]))
	m.T0[p].(func(*base.Module, int32))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	if d != 0 {
		b = d
		goto d
	}
	goto c
e:
	h = *(*int32)(unsafe.Add(a, _consts[165]))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = 25704416
		l = *(*int32)(unsafe.Add(a, _consts[166]))
		*(*int32)(unsafe.Add(a, _consts[166])) = l - i
		n = 25704452
		o = *(*int32)(unsafe.Add(a, _consts[167]))
		*(*int32)(unsafe.Add(a, _consts[167])) = o - 1
		goto f
	}
g:
	return 0
}
func Fn20316(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, e, i, j, f, k, c, d int32
	var l int64
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	e = Fn20349(m, h, l, 0, b+12)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 91685
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	f = 11
	Fn19918(m, f, 9006668, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn20459(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn19943(m, l, base.I64_extend_i32_u(e))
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
func Fn20563(m *base.Module, l0 int32, l1 int32) {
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
		l = Fn20127(m, b, 102, l1, 1, e)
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
func Fn20570(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn19984(m, f, 8548740, b)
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
func Fn20572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	h = 8652067
d:
	Fn19984(m, l0, h, 0)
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
	h = 8894810
	goto d
}
func Fn20618(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, h, e, f, g, i, d, j int32
	if l0 == 0 {
		goto a
	}
	a = l0
b:
	c = *(*int32)(unsafe.Add(b, uint32(a)+4))
	if c&532480 != 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	d = i
d:
	if d == 176 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l1
	j = 176
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(j)
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(d)
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c & -8193
a:
	return
c:
	if c&524288 != 0 {
		goto e
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if e != 114 {
		d = e
		goto d
	}
	f = a + 12
f:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if g != 0 {
		a = g
		goto b
	}
	goto a
e:
	h = *(*int32)(unsafe.Add(b, uint32(a)+20))
	f = h + 8
	goto f
}
func Fn20676(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var g, b, h, e, i, j, c, k, f, l, n, o, d int32
	_, _ = i, l
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19943(m, g, 8)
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
	i = Fn20544(m, l0, 74, e, 1, e, b, -14)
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
	l = Fn20127(m, l0, 86, f, f, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
}
func Fn20697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn20562(m, l0, 9295672, a+16)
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
	Fn20562(m, l0, 9295847, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21115(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, b, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_, _ = n, p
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
	t = m.G0
	m.G0 = t + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto e
	}
	b = 8
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0+b)))
	m.T0[g].(func(*base.Module, int32))(m, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[163]))
	if i != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, _consts[164]))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	b = 24
	goto f
a:
	return
g:
	j = *(*int32)(unsafe.Add(a, _consts[165]))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 25704416
	o = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = o - k
	p = 25704452
	q = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = q - 1
	goto h
}
func Fn21260(m *base.Module, l0 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[163]))
	if g != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, _consts[164]))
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
	h = *(*int32)(unsafe.Add(a, _consts[165]))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 25704416
	l = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, _consts[166])) = l - i
	n = 25704452
	o = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = o - 1
	goto h
}
func Fn21436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, c, k, b, l, f, n, o, p, g, q, r, s, d, h int32
	var e int32
	i = l1
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	b = m.T0[k].(func(*base.Module, int32, int32) int32)(m, 1, 12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	f = Fn21369(m, c+12, 25520568, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = g
e:
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h != 0 {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	e = 0
b:
	m.G0 = c + 16
	return e
a:
	return 0
c:
	e = 27
	goto b
d:
	o = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[o].(func(*base.Module, int32))(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn21470(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, b, g, h, i, j, k, l, n, o int32
	c = l1 + 68
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	f = Fn28022(m, e)
	a = m.M
	b = Fn21551(m, l0, e, f+1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d != b {
		goto b
	}
	Fn21636(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = i & -8388609
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == 0 {
		goto d
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = n & -8388609
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o - 1
b:
	return
a:
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn21550(m, l0, b+20, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21515(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, d, r, s, f, i, j, b, c, g, t, k, l, n, o, u int32
	var v, w, x, p, h, e, y, z, A, B, C, D, E, F, G int32
	_, _, _ = w, C, F
	q = m.G0
	d = q - 16
	m.G0 = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if r&8 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if s != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	C = Fn27978(m, 23798976, 2, 1, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	F = Fn27978(m, l1, l2, 1, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
d:
	m.G0 = d + 16
	return
e:
	f = d + 8
	i = 0
	j = 16390
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(i)
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto a
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	if c == 0 {
		goto f
	}
	g = c << 1
g:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g+(b+84)))))
	if j == t {
		goto a
	}
	k = g - 2
	if k != 0 {
		g = k
		goto g
	}
	if 14 < uint32(c) {
		goto a
	}
	l = c
h:
	n = 1
	*(*uint16)(unsafe.Add(a, uint32(b+l<<(uint(n)%32))+86)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	o = c + n
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(o)
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, 0, l1, l2, u)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	p = d + 8
	h = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if h == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 764702 {
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	if uint32(z) < uint32(h) {
		goto b
	}
	A = h - 1
	*(*uint16)(unsafe.Add(a, uint32(e)+84)) = uint16(A)
b:
	goto d
f:
	l = i
	goto h
c:
	return
}
func Fn21519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn21518(m, l0, i, k, l, l2, l3)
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
func Fn21565(m *base.Module, l0 int32) int32 {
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
	j = Fn21888(m, c+12, l0, 23804460, 2)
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
	k = Fn21891(m, l0, t)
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
	Fn21889(m, l0, v)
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
	r = Fn28015(m, 8489656, q)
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
func Fn21601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, e, f, i, d, j, c int32
	b = 0
	g = Fn28008(m, l1, b, l2)
	a = m.M
	if g != 0 {
		d = 8616859
		goto b
	}
	if uint32(l2) < 3 {
		goto c
	}
	h = Fn28008(m, l1, 13, l2-2)
	a = m.M
	if h == 0 {
		goto c
	}
	d = 8616878
b:
	Fn21514(m, l0, d, 0)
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
	i = Fn28008(m, l1, 58, l2)
	a = m.M
	if i != 0 {
		c = b
		goto a
	}
	d = 8644979
	goto b
d:
	return 0
}
func Fn21633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn21653(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, d int32
	var c, e int64
	f = *(*int32)(unsafe.Add(a, _consts[170]))
	b = m.T0[f].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	d = 0
c:
	return d
a:
	return 0
b:
	c = 3255307777713450285
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	h = Fn21835(m, l0, b+36, 23)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		e = 0
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
		d = b
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn21803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[171]))))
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[171]))))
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
func Fn21994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, d, b, g, h, i, l, n, j, o, k int32
	e = l1 + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(e) < uint32(f) {
		goto a
	}
	c = f
b:
	if uint32(l1) < uint32(c) {
		goto c
	}
d:
	return
a:
	c = e
	goto b
c:
	d = l1
	b = l1 << 2
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g+b)))
	if h != 0 {
		goto f
	}
g:
	k = d + 1
	if c != k {
		d = k
		b = b + 4
		goto e
	}
	goto d
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		goto h
	}
	j = g
i:
	*(*int32)(unsafe.Add(a, uint32(j+b))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o - 1
	goto g
h:
	m.T0[i].(func(*base.Module, int32, int32))(m, d, h)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = n
		goto i
	}
	return
}
func Fn22069(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = 9357320
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if d != 0 {
		goto e
	}
	e = 8439155
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21514(m, l0, 8558680, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	goto b
e:
	e = 8390224
	goto f
g:
	return 0
c:
	f = 5
	goto d
}
func Fn22082(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var f, b, d, a, g, h, e, i, j, k int32
	_ = j
	f = m.G0
	b = f - 256
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, _consts[172]))
	if d == 0 {
		goto a
	}
	a = Fn28022(m, l1)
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
	j = Fn27971(m, b, d)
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
func Fn22243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, c, i, J, K, L, u, f, o, v, j, N, O, w int32
	var P, Q, g, p, x, k, R, S, y, T, U, h, z, l, V, W int32
	var A, X, B, Y, e, q, Z, aa, d, r, C, s, D, E, t, n int32
	var ab, F, ac, ad, G, ae, af, ag, ah int32
	H = m.G0
	b = H - 224
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if I&128 != 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if ad&4194304 != 0 {
		goto h
	}
	Fn22232(m, l0, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 224
	return
i:
	Fn22235(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	i = int32(uint32(c) >> 24)
	if base.B2i32(4294967238 <= uint32(i-123))&base.B2i32(5 < uint32(i-91)) == 0 {
		goto j
	}
	u = i
	f = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	o = int32(uint32(c) >> 16)
	v = o & 255
	if uint32(v-123) < 4294967238 {
		goto d
	}
	if uint32(v-91) < 6 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(o)
	g = f + 1
l:
	p = int32(uint32(c) >> 8)
	x = p & 255
	if uint32(x-123) < 4294967238 {
		goto e
	}
	if uint32(x-91) < 6 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(p)
	h = g + 1
m:
	z = c & 255
	if uint32(z-123) < 4294967238 {
		goto f
	}
	if uint32(z-91) < 6 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(c)
	e = h + 1
n:
	q = e + b
	if l1 == 0 {
		goto o
	}
	aa = 8250
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aa)
	d = -195
p:
	r = d + l1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r+195))))
	if C == 0 {
		goto q
	}
	s = d + q
	*(*uint8)(unsafe.Add(a, uint32(s+197))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r+196))))
	if D == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(s+198))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r+197))))
	if E == 0 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(s+199))) = uint8(E)
	t = d + 3
	if t != 0 {
		d = t
		goto p
	}
	n = t + e + 197
c:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(n+b))) = uint8(ab)
t:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if F == 0 {
		goto i
	}
	m.T0[F].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
j:
	J = 93
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>28))+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(L)
	u = 91
	f = 4
	goto k
d:
	j = b + f
	N = 91
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(N)
	O = 93
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(O)
	w = 15
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o&w)+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>20)&w)+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(Q)
	g = f + 4
	goto l
e:
	k = b + g
	R = 91
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(R)
	S = 93
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(S)
	y = 15
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p&y)+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>12)&y)+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(U)
	h = g + 4
	goto m
f:
	l = b + h
	V = 91
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(V)
	W = 93
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(W)
	A = 15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c&A)+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(X)
	B = 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(B)%32))&A)+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(Y)
	e = h + B
	goto n
o:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(Z)
	goto t
q:
	n = d + e + 197
	goto c
s:
	n = d + e + 199
	goto c
r:
	n = d + e + 198
	goto c
a:
	return
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if G != 0 {
		goto u
	}
	Fn22235(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
u:
	m.T0[G].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22392(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn22648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l, n, o, p int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if f == 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+16, b+60, c, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(o) < uint32(c) {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
b:
	p = m.G0
	m.G0 = p + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	goto e
a:
	return
}
func Fn22652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l, n, o, p int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if f == 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+16, b+60, c, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(o) < uint32(c) {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
b:
	p = m.G0
	m.G0 = p + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	goto e
a:
	return
}
func Fn22656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l, n, o, p int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if f == 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+16, b+60, c, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(o) < uint32(c) {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
b:
	p = m.G0
	m.G0 = p + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	goto e
a:
	return
}
func Fn22850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, f, l, n, o, p, d, g, q, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < i {
		c = e
	} else {
		j = int32(*(*int8)(unsafe.Add(a, uint32(l0+101))))
		k = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
		if k < j {
			f = 1
		} else {
			f = 19
		}
		if f == 19 {
			l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
			if l <= 0 {
				c = 1970
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
				c = n
			}
		} else {
			o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
			if o <= 0 {
				d = 2513
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				d = p
			}
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
			g = d + -543
			*(*int32)(unsafe.Add(a, uint32(b+12))) = g
			if 1^base.B2i32(g < d) != 0 {
				*(*int32)(unsafe.Add(a, uint32(l1))) = 1
				c = 0
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(b)+12))
				c = q
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn22903(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn23019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, c, h, i, e, j, k, l, n, f, o, p, q, r, b int32
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < g {
		b = d
		goto a
	}
	c = 1
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0+101))))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
	if i < h {
		goto c
	}
	e = 19
d:
	if e == 19 {
		goto e
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	if l <= 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch n {
	case 0:
		goto f
	case 1:
		goto b
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	b = 0
a:
	return b
c:
	e = c
	goto d
e:
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if j <= 0 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	return k
b:
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if q <= 0 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return r
f:
	f = 0
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if o <= f {
		b = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return 1 - p
}
func Fn23052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, h, c, i, j, k, l, f, d, n, o, p, q, g int32
	var r int64
	e = 0
	b = Fn23266(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23892944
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
func Fn23054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, i, j, f, k, l, n, o, p, d, q, r, s, t, u int32
	var e, v, w, x, y, z, A, B, c, g, C int32
	b = 0
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < b {
		goto c
	}
	if l0 == l1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	k = *(*int32)(unsafe.Add(a, uint32(j-f)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n-f)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if base.B2i32(l == p) == 0 {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if d == 0 {
		c = b
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, q)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e == 0 {
		c = b
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, e, v)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		c = b
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c = base.B2i32(A == B)
a:
	g = c
e:
	C = m.G0
	m.G0 = C + 32
	return g
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = 1
	goto e
b:
	return 0
}
func Fn23116(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, b, v, w, x, y, z int32
	_, _, _, _, _, _, _, _, _, _ = c, e, g, i, k, n, p, r, t, y
	c = Fn26714(m, l0+648)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn26714(m, l0+584)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn26714(m, l0+520)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn26714(m, l0+456)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn26714(m, l0+372)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26714(m, l0+300)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26714(m, l0+236)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn26714(m, l0+172)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn26714(m, l0+108)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b != 0 {
		goto c
	}
b:
	y = Fn23502(m, l0+12)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23156(m *base.Module, l0 int32, l1 int32) {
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
	Fn23113(m, l0, b+12)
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
func Fn23252(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, b, d, c, f, g int32
	var h int64
	var i float64
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e <= 0 {
		goto a
	}
b:
	return float64(0)
a:
	b = l0
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d != 6 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		goto e
	}
	f = Fn12170(m, c, 24309524, 23907604, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	if f != 0 {
		b = c + 8
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	goto b
d:
	switch d - 1 {
	case 0:
	case 1, 4:
		goto h
	default:
		goto g
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+8))
	return i
h:
	h = *(*int64)(unsafe.Add(a, uint32(b)+8))
	return base.F64_convert_i64_s(h)
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	return float64(0)
f:
	return float64(0)
}
func Fn23318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, c, i, j, k, l, n, o int32
	d = Fn24769(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn25586(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = Fn22871(m, l0, d, f, l6)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+248)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(b))) = 23898060
	Fn22892(m, b, 0, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn22892(m, b, 1, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn22892(m, b, 2, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn22892(m, b, 5, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn22892(m, b, 11, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn22892(m, b, 12, l5)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return b
	}
a:
	return 0
}
func Fn23350(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	B = Fn23349(m, g, b, l6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < C {
		goto b
	}
	D = Fn25788(m, g, 719162, c+12)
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j<<1+w<<24>>23)+uint32(_consts[174]))))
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
func Fn23396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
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
	l = Fn23394(m, k, l3)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = base.I64_extend_i32_s(l)
		goto a
	}
	return 0
}
func Fn23448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[175]))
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
func Fn23459(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	Fn26696(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	Fn26696(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn23460(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	Fn26696(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	Fn26696(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn23538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, c, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < e {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f != 4 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24309368
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	Fn23537(m, l0, c, c, i, c, h, b, l3, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	m.G0 = b + 16
	return l2
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
c:
	return 0
}
func Fn23613(m *base.Module, l0 int32, l1 int64) {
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
	Fn23608(m, l0, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn23606(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
e:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25474(m, f)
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
func Fn23678(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	p = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[176])))
	e = p + l
b:
	q = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[177])))
	d = q
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto g
	}
	r = Fn28022(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
h:
	z = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn23669(m, b+24, b+8, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn23670(m, l0, b+24, l2)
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
	x = Fn23438(m, b+36)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
j:
	m.G0 = b + 112
	return
d:
	Fn23495(m, l0, f, l2)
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
	i = 9357320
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
	Fn25474(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23912192
	Fn26696(m, l1)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn26696(m, l1 - -64)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn26696(m, l1+128)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn26696(m, l1+192)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn26696(m, l1+256)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn26696(m, l1+320)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn26696(m, l1+384)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn26696(m, l1+448)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn26696(m, l1+512)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn26696(m, l1+576)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn26696(m, l1+640)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn26696(m, l1+704)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l0
	}
a:
	return 0
}
func Fn23722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, i, j, e, d, f, k, g, l int32
	var n int64
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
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
	Fn26754(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	m.G0 = b + 16
	return l0
}
func Fn23778(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, i, j, c, k, l, n, d, o, p, q, e, r int32
	var s, t, u int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23912688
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
	u = m.G0
	m.G0 = u + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.T0[i].(func(*base.Module, int32))(m, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.T0[p].(func(*base.Module, int32))(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto i
j:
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
func Fn23789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, h, i, d, j, k, l, n, e, o, p int32
	_ = l
	f = m.G0
	b = f + -64
	m.G0 = b
	c = Fn23284(m, l1, l2, l0+4, l4)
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
	o = Fn23284(m, l1, l3+e, l0+136, l4)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	d = 0
	j = Fn23283(m, l1, l2+c, l3+c, b, d, d, d, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26714(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = j + c
	goto c
}
func Fn23873(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
		return
	}
	k = Fn26712(m, l0, l1+4, c, i-c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return
	}
	return
}
func Fn23924(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn25472(m, ak+1)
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
func Fn23925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, aj, N, ak, al, am, an, b, ao, O, c, d, P, Q, R, u int32
	var v, k, S, w, T, x, y, l, U, z, V, n, A, o, W, B int32
	var X, C, Y, e, f, g, j, ap, D, p, q, E, Z, F, aa, ab int32
	var G, r, s, H, ac, ad, ae, I, t, J, af, K, ag, ah, L, h int32
	var i int32
	if l0 == l1 {
		goto c
	}
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != 0 {
		goto i
	}
j:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if al == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < am {
		goto c
	}
	an = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	b = Fn25472(m, an+1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b == 0 {
		goto l
	}
	O = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(O)
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = O + 1
	if (b^c)&3 != 0 {
		goto m
	}
	P = 0
	Q = base.B2i32(d != P)
	if c&3 == P {
		goto n
	}
	if d == 0 {
		goto o
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	if R == 0 {
		goto p
	}
	u = 1
	v = b + u
	k = d - u
	S = 0
	w = c + u
	if w&3 == S {
		goto d
	}
	if k == 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(T)
	if T == 0 {
		h = k
		i = v
		goto a
	}
	x = 2
	y = b + x
	l = d - x
	U = 0
	z = c + x
	if z&3 == U {
		goto e
	}
	if l == 0 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(V)
	if V == 0 {
		h = l
		i = y
		goto a
	}
	n = 3
	A = b + n
	o = d - n
	W = 0
	B = c + n
	if B&n == W {
		goto f
	}
	if o == 0 {
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(X)
	if X == 0 {
		h = o
		i = A
		goto a
	}
	C = 4
	Y = d - C
	e = Y
	f = b + C
	g = c + C
	j = base.B2i32(Y != 0)
b:
	if j == 0 {
		L = f
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ap == 0 {
		goto q
	}
	if uint32(e) < 4 {
		r = e
		s = f
		H = g
		goto h
	}
	D = e
	p = f
	q = g
r:
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = -2139062144
	if (16843008-E|E)&Z != Z {
		ac = D
		ad = p
		ae = q
		goto s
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
		goto r
	}
	r = G
	s = aa
	H = ab
h:
	if r == 0 {
		L = s
		goto g
	}
	ac = r
	ad = s
	ae = H
s:
	I = ac
	t = ad
	J = ae
t:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(af)
	if af == 0 {
		goto u
	}
	K = 1
	ag = t + K
	ah = I - K
	if ah != 0 {
		I = ah
		t = ag
		J = J + K
		goto t
	}
	L = ag
g:
	h = 0
	i = L
a:
	if h != 0 {
		goto v
	}
c:
	return
i:
	Fn25474(m, N)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto j
	}
k:
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	return
m:
	r = d
	s = b
	H = c
	goto h
n:
	e = d
	f = b
	g = c
	j = Q
	goto b
o:
	e = d
	f = b
	g = c
	j = Q
	goto b
p:
	h = d
	i = b
	goto a
d:
	e = k
	f = v
	g = w
	j = base.B2i32(k != S)
	goto b
e:
	e = l
	f = y
	g = z
	j = base.B2i32(l != U)
	goto b
f:
	e = o
	f = A
	g = B
	j = base.B2i32(o != W)
	goto b
q:
	h = e
	i = f
	goto a
u:
	h = I
	i = t
	goto a
v:
	base.MemoryFill(m, i, int32(0), h)
	goto c
}
func Fn24184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, j, k, e, l, n, o, p, q, r, s, t, f, u, g int32
	var d, v, w, x, y, c, h, z int32
	b = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < b {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 4
	l = *(*int32)(unsafe.Add(a, uint32(k-e)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o-e)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if n != q {
		c = b
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r != s {
		c = b
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if base.B2i32(t == f) == base.B2i32(u != f) {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	c = x
a:
	h = c
e:
	z = m.G0
	m.G0 = z + 32
	return h
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = base.B2i32(g == 0)
	goto e
d:
	return 0
}
func Fn24196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var f, b, d, g, h, i, j, e, k, l, n, o, p, c int32
	var q, r float64
	_ = i
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		goto c
	}
	i = Fn24285(m, d, l1, l2, 0, l4, l6, l7, l8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	q = Fn23252(m, l8, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+44))
	r = m.T0[o].(func(*base.Module, int32, float64, float64) float64)(m, l0, q, l3)
	a = m.M
	Fn23254(m, l8, r)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = e
b:
	m.G0 = b + 16
	return c
c:
	g = Fn24188(m, l0, l1, l2, l3, l4, l5, l6, l7, l8)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto b
	}
a:
	return 0
}
func Fn24214(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var h, e, b, i, j, k, l, f, c, n, o, p, q, d, r, g int32
	var s, t, u, v int32
	var w, x int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if b == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+56))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		goto b
	}
	d = 1
d:
	if d != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(r)+88))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+136))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if u != 1 {
		goto e
	}
a:
	w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	return base.F64_floor(base.F64_div(l1, base.F64_convert_i64_s(w)))
e:
	x = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	return base.F64_div(l1, base.F64_convert_i64_s(x))
b:
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if c == f {
		d = f
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+56))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = p
		goto d
	}
c:
	return float64(0)
}
func Fn24318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, i, j, b, k, d, l, n, o, p, f, q, r, s, c int32
	var t, g int32
	_ = n
	e = Fn24317(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 0 {
		goto c
	}
	g = 0
d:
	return g
a:
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = Fn25472(m, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	n = Fn24307(m, b, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < p {
		c = b
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f <= 0 {
		c = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 0
b:
	Fn26018(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = c
	goto d
e:
	d = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < l {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	c = d
	goto b
}
func Fn24356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, c, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d <= 0 {
		goto a
	}
b:
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = c & -769
	switch l1 + 1 {
	case 0:
		goto c
	default:
	case 17:
		goto d
	case 25:
		goto e
	case 26:
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b | l2&768
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c | 768
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b | 512
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	return
}
func Fn24465(m *base.Module, l0 int32, l1 int32) int32 {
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
				s = Fn28009(m, k, j, c<<1)
				a = m.M
				b = base.B2i32(base.B2i32(s == 0) != 0)
			}
		}
	}
	return (b ^ -1) & 1
}
func Fn24552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, d, h, i, j, e, k, f, l, n, o int32
	_, _ = i, l
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g <= 0 {
		goto c
	}
d:
	return l1
c:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if b&1 != 0 {
		goto e
	}
	c = b & 30
f:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(c)
	d = l0 + 160
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	if uint32(h) <= 31 {
		goto g
	}
	e = l0 + 96
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+164)))
	if 32 <= uint32(k) {
		goto h
	}
a:
	l = Fn26708(m, l1, e, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	return l1
e:
	c = 2
	goto f
g:
	i = Fn26708(m, l1, d, 0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return l1
	}
b:
	return 0
i:
	Fn26024(m, f, d, e, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto d
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if f != 0 {
		goto i
	}
	goto a
	goto a
}
func Fn24625(m *base.Module, l0 int32) {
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
func Fn24726(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, b, h, i, j, k, l, n int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e <= 0 {
		goto f
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < f {
		goto a
	}
	if 2 < uint32(l1-258) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = Fn25406(m, l0+284, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = b
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i <= 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = 0
a:
	n = m.G0
	m.G0 = n + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l1&-256 != 256 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l1
	goto b
c:
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn24737(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, u, g, l, v, n, h, w, x, i, j, y, k, o, b int32
	var p, q, r, e, s, f, t int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if g < 0 {
		goto c
	}
	l = g >> 5
d:
	if uint32(l) <= uint32(d) {
		f = 65535
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&2 != 0 {
		goto e
	}
	n = v
f:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+n))))
	if h&64512 != 55296 {
		f = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w <= d+1 {
		f = h
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if i < 0 {
		goto g
	}
	j = i >> 5
h:
	if uint32(j) <= uint32(d) {
		e = 65535
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i&2 != 0 {
		goto i
	}
	k = y
j:
	o = k + d<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if b&63488 != 55296 {
		e = b
		goto a
	}
	if b&1024 == 0 {
		goto k
	}
	if d <= 0 {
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
	return s
b:
	if f&63488 == 55296 {
		goto m
	}
	t = f
n:
	return t
c:
	l = u
	goto d
e:
	n = c + 6
	goto f
g:
	j = x
	goto h
i:
	k = c + 6
	goto j
k:
	p = d + 1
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
m:
	t = -1
	goto n
}
func Fn24855(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, d, c, i, j, k, l, e, n, o, p int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23941628
	Fn26561(m, 25707456)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d <= 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d - 1
b:
	o = *(*int32)(unsafe.Add(a, _consts[178]))
	Fn27846(m, o)
	a = m.M
	p = m.G0
	m.G0 = p + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto e
	}
	e = b
f:
	Fn25474(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l
	goto f
}
func Fn24884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, g, h, i, j, e, k, l, n, o, p, f, q int32
	_ = h
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(c)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == c {
		goto e
	}
	e = d
f:
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < k {
		goto b
	}
	Fn27071(m, e, l1, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn27071(m, o, l2, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
e:
	b = Fn25472(m, 24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	e = b
	goto f
a:
	return
g:
	h = Fn27063(m, b, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto h
	}
d:
	return
h:
	m.T0[f].(func(*base.Module, int32))(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn24907(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, h, e, i, a, j, k, l, f, n, d int32
	var g int64
	c = 0
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c < h {
		d = c
		goto a
	}
	e = Fn25395(m)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	a = Fn25472(m, 124)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	if a == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+104)) = 32
	l = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+8)) = uint16(l)
	*(*int32)(unsafe.Add(b, uint32(a)+100)) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 24309316
	*(*int32)(unsafe.Add(b, uint32(a))) = 24330032
	f = 0
	*(*int32)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+112)) = f
	*(*int32)(unsafe.Add(b, uint32(a))) = 23941888
	n = *(*int32)(unsafe.Add(b, uint32(e)+4))
	*(*int32)(unsafe.Add(b, uint32(a)+108)) = n
	d = a
a:
	return d
b:
	return 0
c:
	if a == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+104)) = 32
	k = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+8)) = uint16(k)
	*(*int32)(unsafe.Add(b, uint32(a)+100)) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 24309316
	*(*int32)(unsafe.Add(b, uint32(a))) = 24330032
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+108)) = g
	*(*int32)(unsafe.Add(b, uint32(a))) = 23941888
	*(*int64)(unsafe.Add(b, uint32(a)+116)) = g
	return a
}
func Fn24913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, i, j, d, k, l int32
	e = m.G0
	b = e - 16
	m.G0 = b
	Fn26696(m, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn26561(m, 25707564)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = Fn24900(m, l0, l1, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, _consts[179]))
	Fn27846(m, j)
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
	Fn26706(m, l2, 1, b+8, -1)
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
func Fn25004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, f, g, n, o, h, i, d, p, q, j, k, e, r, b, s int32
	var c, t, u, v, w, x, y int32
	_ = t
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		goto e
	}
	f = l1 + 16
	g = 9357320
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	switch n {
	case 0:
		d = g
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return l1
i:
	if r == 0 {
		goto j
	}
	b = Fn25472(m, 56)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	Fn26018(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
c:
	r = Fn28015(m, d, e)
	a = m.M
	goto i
l:
	e = l0 + 19
	goto c
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch p {
	case 0:
		e = g
		goto c
	case 1:
		goto l
	case 2:
		goto m
	default:
		goto h
	}
f:
	d = l1 + 35
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)+28))
	h = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if h != 0 {
		goto n
	}
	i = 9357320
o:
	d = i
	goto b
n:
	i = h
	goto o
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if j != 0 {
		goto p
	}
	k = 9357320
q:
	e = k
	goto c
p:
	k = j
	goto q
j:
	return l1
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23930576
	c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	t = Fn25595(m, b+16, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	if c != 0 {
		goto r
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w + 1
	Fn26018(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return b
r:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v + 1
	goto d
	goto d
}
func Fn25065(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = l1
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
		return
	}
a:
	return
}
func Fn25103(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, h, i, e, j, k, f, l, n, o, p, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23944484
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
	Fn24939(m, b)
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
	Fn25474(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return l0
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, h)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto e
	}
a:
	return 0
f:
	Fn26423(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto g
h:
	l = Fn26607(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn24939(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25105(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, l1, l2, l3, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = Fn26714(m, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b - -64
		return e
	}
b:
	return 0
}
func Fn25223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, l1, l2, l3, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = Fn26714(m, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b - -64
		return e
	}
b:
	return 0
}
func Fn25428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c int64
	var d, g, e, b, h, f int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24044320
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23950776
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= d {
		goto a
	}
b:
	return l0
a:
	e = l0 + 8
	b = Fn25472(m, 56)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto b
c:
	return 0
d:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 9
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	return l0
}
func Fn25461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn25469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = Fn25463(m, l0, l1+b+d, l2+b+d, l4)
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
func Fn25495(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, d, e, i, j, k, f, l, c, n, o, p, q, r int32
	var s int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23951156
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d - e
	if d <= e {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if f != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if c != 0 {
		goto h
	}
b:
	q = Fn25409(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = m.G0
	m.G0 = s + 32
	return q
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto e
	}
a:
	return 0
f:
	Fn26994(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32))(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25522(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn24939(m, w)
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
	d = Fn25472(m, c)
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
	C = Fn26974(m, d, c, g, e+12)
	a = m.M
b:
	m.G0 = e + 16
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn24939(m, t)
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
	Fn26466(m, j<<1+r, d, g)
	a = m.M
	goto t
u:
	r = l0 + 6
	goto v
}
func Fn25534(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, i, j, k, l, n, d, e, f, o, b int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c < g {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[180]))
	if h == 2 {
		goto c
	}
	i = Fn26563(m, 25708164)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	Fn25527(m, 8772328, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[181])) = l
	Fn26564(m, 25708164)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[182]))
	if f == e {
		b = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	b = o
b:
	return b
c:
	d = *(*int32)(unsafe.Add(a, _consts[181]))
	if d <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto d
a:
	return 0
}
func Fn25600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, j, e, f, b, k, l, g, h, c, n int32
	d = 9357320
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
	n = Fn28015(m, b, c)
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
	f = 9357320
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
	h = 9357320
k:
	c = h
	goto b
j:
	h = g
	goto k
}
func Fn25619(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, o, b, f, g, h, i, c, p, j, k, l, n, d int32
	e = 9357320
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
	n = 9357320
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
	h = 9357320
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
func Fn25689(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, i, j, k, l, n, o, d, p, b, e int32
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
	g = *(*int32)(unsafe.Add(a, _consts[183]))
	if g == 2 {
		goto b
	}
	h = Fn26563(m, 25708484)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	j = Fn25688(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = j
	Fn26192(m, 15, 17567)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[184])) = n
	Fn26564(m, 25708484)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[185]))
	b = p
	goto e
b:
	d = *(*int32)(unsafe.Add(a, _consts[184]))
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
func Fn25690(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, i, j, k, l, n, o, d, p, b, e int32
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
	g = *(*int32)(unsafe.Add(a, _consts[183]))
	if g == 2 {
		goto b
	}
	h = Fn26563(m, 25708484)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	j = Fn25688(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = j
	Fn26192(m, 15, 17567)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[184])) = n
	Fn26564(m, 25708484)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[185]))
	b = p
	goto e
b:
	d = *(*int32)(unsafe.Add(a, _consts[184]))
	if d <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto c
a:
	return 0
f:
	e = b + 16
	goto g
}
func Fn25691(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, i, j, k, l, n, o, d, p, b, e int32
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
	g = *(*int32)(unsafe.Add(a, _consts[183]))
	if g == 2 {
		goto b
	}
	h = Fn26563(m, 25708484)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	j = Fn25688(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[185])) = j
	Fn26192(m, 15, 17567)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[184])) = n
	Fn26564(m, 25708484)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[185]))
	b = p
	goto e
b:
	d = *(*int32)(unsafe.Add(a, _consts[184]))
	if d <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto c
a:
	return 0
f:
	e = b + 24
	goto g
}
func Fn25774(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(h, uint32(c)+uint32(_consts[186]))))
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
func Fn25799(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24038472
	b = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	if b != 0 {
		goto c
	}
d:
	h = Fn26607(m, l0+612)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26607(m, l0+460)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26607(m, l0+308)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26607(m, l0+156)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24038436
	q = Fn26607(m, l0+4)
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
func Fn25800(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_, _, _, _, _ = h, j, l, o, q
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24038472
	b = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	if b != 0 {
		goto c
	}
d:
	h = Fn26607(m, l0+612)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26607(m, l0+460)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26607(m, l0+308)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26607(m, l0+156)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24038436
	q = Fn26607(m, l0+4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn24939(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = m.G0
	m.G0 = t + 32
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
func Fn25970(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn26696(m, l1)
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
	l = int32(*(*uint16)(unsafe.Add(a, _consts[187])))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(l)
	n = Fn26695(m, j, b+14, 0, 1)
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
	q = Fn26753(m, n, l0+200, c, e)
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
func Fn26064(m *base.Module, l0 int32) {
	a := m.M
	var b, i, c, j, d, k, e, l, f, n, g, o, h, p, q int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if e != 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f != 0 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g != 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if h != 0 {
		goto q
	}
b:
	Fn25474(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
e:
	Fn25474(m, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto f
	}
a:
	return
g:
	Fn25474(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto h
i:
	Fn25474(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto j
k:
	Fn25474(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto l
m:
	Fn25474(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto n
o:
	Fn25474(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto p
q:
	Fn25474(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 24309316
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
	d = Fn25472(m, 20)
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
	h = Fn27087(m, d, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = h
	return l0
}
func Fn26245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ah, f, ai, aj, ak, al, g, i, L, j, p, N, e, q, r, s int32
	var t, am, u, v, k, w, x, y, z, A, an, B, C, D, l, E int32
	var F, G, H, I, h, n, d, O, P, J, Q, K, ao, R, S, T int32
	var U, V, W, X, b, Y, c, ap, Z, aq, aa, ar, ab, as, o, at int32
	var ac, au, ad, av, ae, aw, af, ag int32
	if 2 < l4 {
		goto a
	}
	if l0 != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+62)))
	if ai != 1 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+66)))
	if aj == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ak {
		goto a
	}
	g = 24283276
i:
	i = 1
	L = l1 + 16
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = l1 + 24
	N = 0
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	if p == N {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto d
	}
	if uint32(e) < uint32(j) {
		goto j
	}
	F = g
	G = e
	H = i
	I = q
e:
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	h = F
	n = G
	d = H
b:
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	if 0 < d {
		goto k
	}
a:
	return
g:
	if l4 != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ah != 105 {
		goto a
	}
	goto h
c:
	al = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < al {
		goto a
	}
	g = 24283278
	goto i
j:
	x = g
	y = i
	z = e
	A = q
l:
	*(*int32)(unsafe.Add(a, uint32(A))) = N
	an = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(an)
	B = y - 1
	C = A + 4
	D = 2
	l = z + D
	E = x + D
	if uint32(y) < uint32(D) {
		F = E
		G = l
		H = B
		I = C
		goto e
	}
	if uint32(l) < uint32(j) {
		x = E
		y = B
		z = l
		A = C
		goto l
	}
	F = E
	G = l
	H = B
	I = C
	goto e
d:
	if uint32(j) <= uint32(e) {
		goto m
	}
	r = g
	s = i
	t = e
n:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(am)
	u = s - 1
	v = 2
	k = t + v
	w = r + v
	if uint32(s) < uint32(v) {
		h = w
		n = k
		d = u
		goto b
	}
	if uint32(k) < uint32(j) {
		r = w
		s = u
		t = k
		goto n
	}
	h = w
	n = k
	d = u
	goto b
m:
	h = g
	n = e
	d = i
	goto b
k:
	if f == 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+65)) = uint8(d)
	O = f + 116
	P = d & 7
	if P == 0 {
		goto o
	}
	J = h
	Q = P
	K = O
p:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(ao)
	R = 2
	S = K + R
	T = J + R
	U = Q - 1
	if U != 0 {
		J = T
		Q = U
		K = S
		goto p
	}
	V = T
	W = S
	X = d & -8
q:
	if uint32(d) < 8 {
		goto f
	}
	b = V
	Y = X + 8
	c = W
r:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ap)
	Z = 2
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b+Z))))
	*(*uint16)(unsafe.Add(a, uint32(c+Z))) = uint16(aq)
	aa = 4
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b+aa))))
	*(*uint16)(unsafe.Add(a, uint32(c+aa))) = uint16(ar)
	ab = 6
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b+ab))))
	*(*uint16)(unsafe.Add(a, uint32(c+ab))) = uint16(as)
	o = 8
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+o))))
	*(*uint16)(unsafe.Add(a, uint32(c+o))) = uint16(at)
	ac = 10
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b+ac))))
	*(*uint16)(unsafe.Add(a, uint32(c+ac))) = uint16(au)
	ad = 12
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b+ad))))
	*(*uint16)(unsafe.Add(a, uint32(c+ad))) = uint16(av)
	ae = 14
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b+ae))))
	*(*uint16)(unsafe.Add(a, uint32(c+ae))) = uint16(aw)
	af = 16
	ag = Y - o
	if o < ag {
		b = b + af
		Y = ag
		c = c + af
		goto r
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	goto a
o:
	V = h
	W = O
	X = d
	goto q
}
func Fn26336(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, h, i, j, c, d, e, f, g, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 <= l1 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 65535
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	j = 65534
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(j)
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(c)
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if l1 == 1 {
		goto b
	}
	e = c
	f = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(e)
b:
	return
a:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = h
	f = i
	goto c
}
func Fn26365(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn26460(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26461(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26558(m *base.Module) {
	a := m.M
	var b int64
	var c, d, e int32
	b = 0
	*(*int64)(unsafe.Add(a, _consts[188])) = b
	*(*int64)(unsafe.Add(a, _consts[189])) = b
	c = 25709932
	*(*int64)(unsafe.Add(a, _consts[190])) = b
	*(*int32)(unsafe.Add(a, _consts[191])) = c
	d = 25709956
	*(*int64)(unsafe.Add(a, _consts[192])) = b
	*(*int64)(unsafe.Add(a, _consts[193])) = b
	*(*int64)(unsafe.Add(a, _consts[194])) = b
	*(*int64)(unsafe.Add(a, _consts[195])) = b
	*(*int64)(unsafe.Add(a, _consts[196])) = b
	*(*int64)(unsafe.Add(a, _consts[197])) = b
	*(*int32)(unsafe.Add(a, _consts[198])) = d
	Fn26192(m, 28, 18064)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn26676(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, e, d, o, c, f, p, g, q, r, s, h int32
	var i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23990908
	Fn26675(m, l0, l1, b+4, 0, l2)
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
		q = Fn25774(m, c+f<<1, g-f)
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
func Fn26709(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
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
func Fn26735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn26744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = Fn26961(m, k, d, e+14, 1)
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
func Fn26784(m *base.Module) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, _consts[199]))
	Fn26423(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[199])) = 0
	e = *(*int32)(unsafe.Add(a, _consts[200]))
	Fn25474(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[200])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[201]))
	Fn25474(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[201])) = 0
	i = *(*int32)(unsafe.Add(a, _consts[202]))
	Fn25474(m, i)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		b = 0
		*(*int32)(unsafe.Add(a, _consts[203])) = b
		*(*int32)(unsafe.Add(a, _consts[202])) = b
		*(*int32)(unsafe.Add(a, _consts[204])) = b
		*(*int32)(unsafe.Add(a, _consts[205])) = b
		*(*int32)(unsafe.Add(a, _consts[206])) = b
		return 1
	}
a:
	return 0
}
func Fn26880(m *base.Module, l0 int32) {
	a := m.M
	var h, c, i, e, j, d, k, f, b, g, l, n int32
	Fn26886(m, l0+20)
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
	Fn25474(m, c)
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
	Fn25474(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
c:
	Fn25474(m, e)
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
func Fn26920(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, l, g, n, b, o, p, q, h, r, i, j, s, t int32
	var d, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto b
	}
	k = e
c:
	return k
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if f == 0 {
		goto d
	}
	b = f
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p&1 != 0 {
		goto f
	}
g:
	h = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if i < h {
		goto h
	}
	j = i >> 5
i:
	Fn26750(m, b, h, j, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = t
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	k = d
	goto c
d:
	c = Fn25472(m, 64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	b = c
	goto e
a:
	return 0
k:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	d = g
	goto j
f:
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(q)
	goto g
h:
	j = r
	goto i
}
func Fn26936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	d = Fn26935(m, l0, l1, l3, l4, l5, b+4, 0, l6, l7, l8)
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
func Fn26962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn26965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn27037(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[207]))))
	G = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+F<<1)+uint32(_consts[208]))))
	g = a&31 + G<<2
c:
	u = int32(*(*uint16)(unsafe.Add(b, uint32(g<<1)+uint32(_consts[208]))))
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
	D = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[208]))))
	g = a&31 + D<<2
	goto c
p:
	if uint32(a) < 56320 {
		goto v
	}
	t = 0
w:
	E = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+t)+uint32(_consts[208]))))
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
func Fn27121(m *base.Module, l0 int32) int32 {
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
	B = 9110675
	Fn27800(m)
	a = m.M
	aw = Fn28014(m, B, 61)
	a = m.M
	if B == aw {
		goto l
	}
	V = aw - B
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[209]))))
	if bd != 0 {
		r = A
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[82]))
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
	be = Fn28025(m, B, X, V)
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
	bj = Fn28022(m, K)
	a = m.M
	av = 1
k:
	m.G0 = j + 1056
	return av
j:
	bk = Fn12060(m)
	a = m.M
	aS = 1024
	bl = Fn12063(m, bk, j+1028, j, aS, j+aS)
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
	bp = Fn28022(m, U)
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
func Fn27202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, c, n, o, d, p, q, e, f int32
	var g int64
	h = m.G0
	b = h - 32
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = 4294967300
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	c = Fn27176(m, l0, l, b+28, b+24, b, 2)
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
	Fn27143(m, c)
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
func Fn27215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, b, p, i, j, k, l, d, q, n, r, s, t int32
	var u, v, o, w, x, e int32
	f = -1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+648))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	if g <= c {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+632))
	b = 0
c:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b+(h+c)))))
	if p != 0 {
		goto d
	}
	if l0 != 0 {
		goto e
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	s = Fn27257(m, l0, b)
	a = m.M
	if s != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+644)) = b + c + 1
	e = 0
a:
	return e
d:
	i = b + 1
	if g-c != i {
		b = i
		goto c
	}
	e = f
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 24332176 {
		goto h
	}
	l = 256
	d = Fn28044(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d == 0 {
		goto i
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
	n = l
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	goto b
h:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(k)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24332176
	n = 0
	goto j
f:
	if b != 0 {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = v + b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(w+o))) = uint8(x)
	goto g
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, t+u, h+r, b)
	goto l
}
func Fn27340(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27344(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.M
	var d, e, f, a, b, c, g, i, h int32
	if l2 == 0 {
		goto a
	}
	d = l0
	e = l1
	f = l2 - 1
c:
	a = int32(*(*uint8)(unsafe.Add(j, uint32(d))))
	b = int32(*(*uint8)(unsafe.Add(j, uint32(e))))
	if a == b {
		i = a
		goto b
	}
	if uint32((a-65)&255) < 26 {
		goto d
	}
	c = a
e:
	if uint32((b-65)&255) < 26 {
		goto f
	}
	g = b
g:
	if c == g {
		i = c
		goto b
	}
	return c - g
a:
	return 0
b:
	if i == 0 {
		goto a
	}
	h = 1
	if f != 0 {
		d = d + h
		e = e + h
		f = f - h
		goto c
	}
	goto a
d:
	c = a | 32
	goto e
f:
	g = b | 32
	goto g
}
func Fn27410(m *base.Module, l0 int32) {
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
func Fn27421(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = b
	*(*int64)(unsafe.Add(a, uint32(l0 - -64))) = b
	c = *(*int64)(unsafe.Add(a, _consts[210]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	f = *(*int64)(unsafe.Add(a, _consts[213]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	g = *(*int64)(unsafe.Add(a, _consts[214]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g
	h = *(*int64)(unsafe.Add(a, _consts[215]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = h
	i = *(*int64)(unsafe.Add(a, _consts[216]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = i
	j = *(*int64)(unsafe.Add(a, _consts[217]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = j
	return
}
func Fn27608(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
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
func Fn27626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	return 24458080
}
func Fn27677(m *base.Module, l0 int32) int32 {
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
	q = Fn27676(m, l0, 0, 0, 2)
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
	n = Fn27677(m, g)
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
func Fn27710(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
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
	f = Fn27676(m, l0, l1, l2, l3)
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
func Fn27797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn27799(m, l1, j+12, 25711556, 25711560, 1)
	a = m.M
	o = -1
	if n == o {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[123]))
	L = m.G0
	b = L + -64
	m.G0 = b
	p = -1
	q = Fn27785(m, n, (l3^p)&1, K, b)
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
	O = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[218]))))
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
	u = Fn27785(m, l0, (l3^t)&1, l1, c)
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
	R = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[218]))))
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
	*(*int32)(unsafe.Add(a, _consts[45])) = 44
	s = o
	goto g
f:
	*(*int32)(unsafe.Add(a, _consts[45])) = q
	k = p
	goto a
i:
	*(*int32)(unsafe.Add(a, _consts[45])) = u
	l = t
	goto b
}
func Fn27862(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if uint32(l0) <= 250 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(c, _consts[45])) = 28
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
	a = int32(*(*int16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[219]))))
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
func Fn27914(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b, c, d, e int64
	var f, g float64
	if base.F64_eq(l0, l0)&base.F64_eq(l1, l1) == 0 {
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	b = base.I64_reinterpret_f64(l1)
	if a != b {
		goto b
	}
	g = l1
c:
	return g
a:
	return base.F64_add(l0, l1)
b:
	c = 9223372036854775807
	d = b & c
	e = a & c
	if e == 0 {
		goto d
	}
	if base.B2i32(0 <= a^b)&base.B2i32(uint64(e) <= uint64(d)) == 0 {
		goto e
	}
	g = base.F64_reinterpret_i64(a + 1)
	goto c
d:
	if d == 0 {
		goto f
	}
	f = base.F64_copysign(float64(5e-324), l1)
g:
	return f
f:
	f = l1
	goto g
e:
	return base.F64_reinterpret_i64(a - 1)
}
func Fn27957(m *base.Module, l0 int32) int32 {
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
