//go:build !arm64 && !amd64

package p183

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p182"
	"math"
	"unsafe"
)

func Fn105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = Fn11572(m, l0, l1, l2, l3)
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
func Fn185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l, n, o, p, c, q int32
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn186(m, l, n)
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
func Fn285(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	n := m.M
	var b, c, a, k, d, g, h, e, i int64
	var j, f, l int32
	b = base.I64_rem_s(l0, int64(100))
	c = base.I64_rem_s(l0, int64(400))
	if l0&3 == 0 {
		goto b
	}
c:
	f = 9367408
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
	j = 9367344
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
func Fn369(m *base.Module) int32 {
	a := m.M
	var f, c, b, g, h, d, i, e, j, k, l, n int32
	f = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if f == 0 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = c
	*(*int32)(unsafe.Add(a, _consts[8])) = c
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	b = *(*int32)(unsafe.Add(a, _consts[10]))
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	if e != 0 {
		goto g
	}
h:
	Fn12270(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = 8798
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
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
	Fn9443(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	goto f
a:
	return 0
g:
	Fn11524(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn9443(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	goto h
}
func Fn444(m *base.Module, l0 int32) {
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
	i = Fn15826(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn15906(m, 164, 8976374, 486)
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
	p = Fn14709(m, d, e, e, 50)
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
	l = Fn15824(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = c
		goto e
	}
	Fn15908(m, c, 8976374, 489)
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
func Fn462(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, k, o, n, p, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
a:
	return
d:
	r = 1
	Fn9529(m, r, r)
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
func Fn510(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, c, o, f, p, q, g, r, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9565(m, i, 9053415, b)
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
	c = Fn547(m, e+16)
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
	Fn549(m, c)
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
	Fn9543(m, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	f = 0
	Fn8929(m, f, 2, 8696915, f)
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
func Fn511(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, c, n, f, o, p, q, d int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	i = Fn9565(m, h, 9053415, b)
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
	c = Fn547(m, e+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn549(m, c)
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
	Fn9543(m, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	f = 0
	Fn8929(m, f, 2, 8696915, f)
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
func Fn752(m *base.Module, l0 int32) {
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
	Fn11215(m, f)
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
c:
	Fn11320(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9487(m, h)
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
	Fn11523(m, k+40, l0-16, 368)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto f
g:
	Fn11600(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn11604(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
}
func Fn966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = 0
	Fn975(m, l0+48, l1, 604, i, i)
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
func Fn978(m *base.Module, l0 int32, l1 int32) {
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
	Fn975(m, l0+48, l1, 606, 1, 0)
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
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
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
	Fn975(m, l0+48, l1, 607, i, i)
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
func Fn980(m *base.Module, l0 int32, l1 int32) {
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
	Fn975(m, l0+48, l1, 608, i, i)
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
func Fn981(m *base.Module, l0 int32, l1 int32) {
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
	Fn975(m, l0+48, l1, 609, i, i)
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
func Fn983(m *base.Module, l0 int32, l1 int32) {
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
	Fn975(m, l0+48, l1, 611, j, j)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
b:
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
func Fn984(m *base.Module, l0 int32, l1 int32) {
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
	Fn975(m, l0+48, l1, 612, i, i)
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
func Fn1062(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[14]))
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
	Fn9530(m, k, o, n, p, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
a:
	return
d:
	r = 1
	Fn9529(m, r, r)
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
	F = *(*int32)(unsafe.Add(a, _consts[14]))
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
func Fn1074(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9660(m, n, o, 8827883, 4, 1, d)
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
	Fn9528(m)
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
func Fn1075(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9660(m, n, o, 8821760, 4, 1, d)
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
	Fn9528(m)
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
func Fn1076(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9660(m, n, o, 8823312, 8, 1, d)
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
	Fn9528(m)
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
func Fn1137(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, e, k, l, n, o, p, f, q, r int32
	var s int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = Fn12504(m, o, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	Fn1511(m, f, l1, d)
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
	Fn11878(m, 0, 9036108, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	Fn1206(m, 11, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, u, L, N, O, P, Q, v, w, l, b, n, c, o, R int32
	var S, p, x, y, z, g, h, T, U, V, A, B, q, d, r, e int32
	var s, W, X, t, C, D, E, i, j, Y, Z, aa, F, G, H, k int32
	var ab, ac, ad, ae, af, I, J, ag int32
	f = Fn12564(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	u = Fn12579(m, l0, 9159778)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn12575(m, f, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[16]))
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
	v = 9216723
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w != 0 {
		goto f
	}
	z = v
g:
	g = z
	h = 0
b:
	T = Fn27873(m, h)
	a = m.M
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	V = Fn27873(m, U)
	a = m.M
	if T-V == 0 {
		goto h
	}
	A = 9213817
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if B != 0 {
		goto i
	}
	E = A
j:
	i = E
	j = 0
c:
	Y = Fn27873(m, j)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aa = Fn27873(m, Z)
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
	ab = Fn11816(m, k, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto n
	}
	ae = Fn8910(m, k, l1)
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
	Fn12563(m, f)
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
	R = Fn27873(m, c)
	a = m.M
	S = Fn27873(m, o)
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
	W = Fn27873(m, e)
	a = m.M
	X = Fn27873(m, s)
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
	Fn12563(m, f)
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
func Fn1169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, e, k, l, n, o, p, f, q int32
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
	Fn11878(m, 0, 9036108, b)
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
func Fn1221(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn1561(m, b, 0, 8894451, q+16)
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
	Fn1206(m, 11, 1)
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
func Fn1228(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9565(m, i, 8580701, b+16)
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
	g = Fn1223(m, d, f, p, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c-12)))
	t = Fn1227(m, f, g, s)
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
	Fn11878(m, 0, 9036108, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1267(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn9565(m, v, 9041110, b+16)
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
	E = Fn11678(m, c+16, p, 8884569, p)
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
	Fn1268(m, l0, L, N)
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
	y = Fn11678(m, c+16, j, 8674942, j)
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
	A = Fn11678(m, c+16, k, 8674931, k)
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
	C = Fn11678(m, c+16, l, 8884912, l)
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
	t = 9909848
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	Fn1206(m, q, J)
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
	Fn11878(m, 0, 9036108, b)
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
func Fn1298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, h, i, d, j, k, l, b, n, e, o, p, q, r int32
	var s, t, u, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto c
	}
	u = Fn11546(m, l0, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
c:
	g = 25639280
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[18])) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, _consts[18]))
	j = *(*int32)(unsafe.Add(a, _consts[19]))
	if d == j {
		goto d
	}
	b = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 16
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = n + 16
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	o = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn11225(m, g)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, _consts[18]))
		b = l
		goto e
	}
a:
	return 0
b:
	s = Fn11544(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
}
func Fn1321(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[20]))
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
	V = Fn12692(m, U, p)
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
	F = 8709582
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
	u = *(*int32)(unsafe.Add(a, _consts[20]))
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
	aa = Fn12692(m, Z, u)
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
	N = 8949749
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
	Fn1544(m, b, l1, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto i
	}
	return 0
j:
	Fn1206(m, 11, 1)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return -1
	}
i:
	return 0
a:
	Fn1544(m, i, l1, l0)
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
func Fn1444(m *base.Module, l0 int32, l1 int32) {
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
	x = *(*int32)(unsafe.Add(a, uint32(w-16)))
	Fn1450(m, x, n, l1)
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
func Fn1493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, i, j, k, l, n, d, b, e, o, p, q, r, s int32
	var t, c, u int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto e
	}
	if l1 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	i = Fn1492(m, l0, l2, l1, l3, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 11 {
		goto g
	}
	Fn12477(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	c = 0
c:
	u = m.G0
	m.G0 = u + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	Fn1494(m, l0, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 1
	goto c
g:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[r].(func(*base.Module, int32))(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 0
	goto c
h:
	b = d
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn12516(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == 0 {
		goto k
	}
d:
	if e != 0 {
		b = e
		goto j
	}
	goto i
k:
	Fn12477(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1540(m *base.Module, l0 int32) int32 {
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
	e = Fn9490(m, (ai-int32(uint32(aj^-1)>>30)&1)<<4 - -64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	al = *(*int32)(unsafe.Add(a, _consts[21]))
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
	ap = 25535564
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == 0 {
		goto k
	}
	q = y
l:
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	as = *(*int32)(unsafe.Add(a, _consts[23]))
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
	av = Fn28009(m, j+16, d+16, B)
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
	Fn11602(m, F, l0)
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
	az = *(*int32)(unsafe.Add(a, _consts[24]))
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
func Fn1602(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn28022(m, c+o)
	a = m.M
	if t == u {
		goto b
	}
	d = b
	e = 9
	f = o
	g = 1
c:
	Fn9530(m, e, g, 0, f, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
b:
	w = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn11878(m, w, 8527809, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
d:
	j = 1
	Fn9529(m, j, j)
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
	l = Fn9547(m, b, k)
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
func Fn1608(m *base.Module, l0 int32, l1 int32) {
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
	Fn1589(m, c)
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
func Fn1621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var h, a, c, i, d, j, k, e, l, n, f, o, g, p int32
	h = m.G0
	a = h - 32
	m.G0 = a
	c = Fn9467(m)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	d = 0
	Fn11260(m, c, 8, d, d)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn1622(m, a+28, 8709409, 0, 8874834, 36)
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
	l = Fn1623(m, a+12, a+28, l2, 0, a+24, l3-e, l4)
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
	Fn1624(m, a+28)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1630(m *base.Module, l0 int32) {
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
	Fn9443(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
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
func Fn1633(m *base.Module, l0 int32) {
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
	Fn11320(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9443(m, d)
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
	Fn11320(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9487(m, b)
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
	Fn11320(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9443(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	Fn11320(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9487(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k, l, n, c, e, o, p int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if h == 8 {
		goto d
	}
	d = 0
e:
	j = Fn9566(m, g, d, 8719932, b)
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
	Fn11878(m, e, 8491083, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto c
}
func Fn1825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, f, d, g, h, i int32
	var c int64
	_ = h
	e = m.G0
	a = e - 256
	m.G0 = a
	base.MemoryFill(m, a+32, int32(0), int32(224))
	Fn1822(m, l0, l1)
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
	h = Fn1823(m, l0, a)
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
func Fn2316(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, c, d, n, e, f, o, p, q, r int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	j = Fn9565(m, h, 9042823, b)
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
	Fn9537(m, 1, 8435270, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2320(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, k, c, l, n, o, p, d, q, r, e int32
	var s int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	i = Fn9565(m, g, 9069318, b)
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
	Fn11878(m, e, 8740856, e)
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
	Fn9537(m, 1, 8435270, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, k, d, l, b, e, n, o, p, c, q, r, s, f int32
	var g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	j = Fn11261(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	if d != 0 {
		goto d
	}
e:
	return
c:
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn9596(m, l1, c)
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
func Fn2340(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, c, l, n, o, p, q int32
	d = m.G0
	b = d - 48
	m.G0 = b
	e = Fn9960(m, 9080930, 10)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9960(m, 9073021, 13)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn7601(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8446727
	Fn7603(m, 2, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8658081
	c = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + c
	Fn7603(m, 2, b+c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 8669534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 16
	Fn7603(m, 2, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9033(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn2421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, n, o, p, e, c int32
	var f float64
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[30]))
	if h != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[31]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 0 < j {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn11641(m, b)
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
func Fn2440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = 25639280
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[18])) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, _consts[18]))
	l = *(*int32)(unsafe.Add(a, _consts[19]))
	if d == l {
		goto d
	}
	b = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	p = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = p + 16
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	g = (q - e) >> 4
	goto c
d:
	Fn11225(m, i)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[18]))
		b = o
		goto e
	}
f:
	return 0
a:
	u = Fn11544(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	return u
}
func Fn2465(m *base.Module, l0 int32, l1 int32) {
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
	Fn2385(m, e-8)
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
	Fn9528(m)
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
	p = 9007263
s:
	c = p
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn2456(m, k, b, 8577432, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[33])))
	c = A
	goto a
l:
	B = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[34])))
	c = B
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[35])))
	c = C
	goto a
n:
	D = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[36])))
	c = D
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[37])))
	c = E
	goto a
p:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[38])))
	c = F
	goto a
q:
	G = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[39])))
	c = G
	goto a
r:
	H = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[40])))
	p = H
	goto s
}
func Fn2466(m *base.Module, l0 int32, l1 int32) {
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
	Fn2385(m, e-8)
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
	Fn9528(m)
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
	o = 9007263
s:
	c = o
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn2456(m, e-56, b, 8577432, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[33])))
	c = z
	goto a
l:
	A = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[34])))
	c = A
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[35])))
	c = B
	goto a
n:
	C = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[36])))
	c = C
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[37])))
	c = D
	goto a
p:
	E = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[38])))
	c = E
	goto a
q:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[39])))
	c = F
	goto a
r:
	G = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[40])))
	o = G
	goto s
}
func Fn2508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = Fn28022(m, l1)
	a = m.M
	c = Fn11258(m, l0, l1, n)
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
	p = Fn11852(m, b+12, j, 9262747, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2382(m, l2, 1, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, t)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		d = j
		goto a
	}
b:
	return 0
}
func Fn2557(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w int32
	_, _, _, _, _, _, _ = a, c, i, k, n, t, v
	a = Fn25590(m, l0+484)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn25590(m, l0+424)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn23928(m, l0+400)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn23928(m, l0+388)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn23811(m, l0+376)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn23921(m, l0+352)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn23502(m, l0+268)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn23502(m, l0+256)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn25590(m, l0+192)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn23928(m, l0+168)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn23928(m, l0+156)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn23811(m, l0+144)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn23921(m, l0+120)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn23502(m, l0+36)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn23502(m, l0+24)
	w = m.ExcPending
	if w == 0 {
		return l0
	}
a:
	return 0
}
func Fn2709(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, f, p, c, g, q, d, h, i, j, r, e, k, s int32
	var b, t int32
	var u int64
	Fn2376(m, 0)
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
	Fn2376(m, f-16)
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
	Fn9528(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
d:
	g = 0
	Fn11878(m, g, 8586326, g)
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
func Fn2747(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, d, h, b, i, f, j, k, l, e, n, o, p, q int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = Fn25472(m, 124)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	b = Fn25408(m, d, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b))) = 20842584
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if l0 == b {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k = Fn26992(m, 0, j, c+12)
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
func Fn3075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	e = Fn3113(m, l0)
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
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3119(m, k, l1, 18)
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
	b = Fn3535(m, d, g)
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
func Fn3481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn3322(m, X, Y, Z)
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
	A = Fn3359(m, l1, b+52, ad)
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
	w = Fn3532(m, l0, 181, e+12)
	a = m.M
	j = Fn3532(m, l0, 178, e+8)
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
func Fn3492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = c*40 + 20862240
g:
	b = -696
h:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if f != y {
		goto c
	}
	if 17 <= uint32(f) {
		goto i
	}
	g = d
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	u = Fn3126(m, x, A, f)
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
	D = Fn3478(m, l1)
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
	F = Fn3478(m, l1)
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
func Fn3563(m *base.Module, l0 int32) {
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
	Fn2997(m, l0+76, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2997(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto e
	}
a:
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2997(m, l0+16, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2997(m, l0+32, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto i
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2997(m, l0+40, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto k
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2997(m, l0+52, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto m
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2997(m, l0+68, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3710(m *base.Module, l0 int32) int32 {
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
func Fn3826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[57]))))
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
func Fn3894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3895(m *base.Module, l0 int32) int32 {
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
func Fn4106(m *base.Module, l0 int32) {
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
	Fn11805(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	Fn4137(m, e, o, 1)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, c, j, e, k, f, l, n, o, p, q, d, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[58]))
	c = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = Fn11291(m, l0, c, b)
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
	Fn28045(m, c)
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
	p = Fn9462(m)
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
	n = Fn9441(m, 8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto h
}
func Fn4149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, u, k, l, v, w, n, x, y, o, b, z, c, d, A, e int32
	var f, g, p, q, r, h, s, i, B, C, t int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto c
	}
	l = j
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, _consts[59]))
	n = w ^ l
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = base.I32_rem_u_s(n, x)
	o = *(*int32)(unsafe.Add(a, uint32(v+y<<2)))
	if o != 0 {
		goto e
	}
f:
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = Fn11775(m, l1+16, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	l = k
	goto d
e:
	b = o
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z != n {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 != c {
		goto h
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B != 1 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	return C
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 0 {
		b = t
		goto g
	}
	goto f
h:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != A {
		goto a
	}
	e = 0
	if d == e {
		i = e
		goto b
	}
	f = c + 16
	g = l1 + 16
	p = d
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q == r {
		goto l
	}
	i = q - r
b:
	if i != 0 {
		goto a
	}
	goto i
l:
	h = 1
	s = p - h
	if s != 0 {
		f = f + h
		g = g + h
		p = s
		goto k
	}
	i = e
	goto b
j:
	return b
}
func Fn4166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, e, f, g, n, o, c, h, p, q, i, j, r, s, b, t int32
	var u, v, w, x, y, d, k int32
	if 8 < uint32(l5) {
		goto d
	}
	if int32(1)<<(uint(l5)%32)&262 != 0 {
		l = Fn11424(m, l1)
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
	r = Fn11678(m, l1+16, j, 8673838, j)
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
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(d)
	k = d
k:
	return k
e:
	b = 0
	goto a
f:
	g = 4
	n = Fn11678(m, l1+16, g, 8780740, g)
	a = m.M
	if n != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		c = o
		goto g
	}
	b = 1
	goto a
b:
	s = Fn27994(m, l1+16)
	a = m.M
	b = base.B2i32(s != 0)
	goto a
h:
	h = 3
	p = Fn11678(m, l1+16, h, 8537989, h)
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
	Fn11872(m, 2, 9230607, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	return -1
l:
	u = *(*int32)(unsafe.Add(a, _consts[61]))
	v = Fn28015(m, u, 8730501)
	a = m.M
	if v == 0 {
		goto m
	}
	Fn4144(m, 2, 9230607, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	return -1
m:
	Fn4144(m, 2, 9138285, 0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return -1
	}
c:
	return 0
}
func Fn4277(m *base.Module, l0 int32, l1 int32) {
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
	Fn4277(m, l0, c+8)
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
func Fn4303(m *base.Module, l0 int32, l1 int32) {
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
f:
	l = 0
	Fn9530(m, j, k, l, l, i)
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
e:
	n = c
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn4304(m *base.Module, l0 int32, l1 int32) {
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
f:
	l = 0
	Fn9530(m, j, k, l, l, i)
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
e:
	n = c
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn4305(m *base.Module, l0 int32, l1 int32) {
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
f:
	l = 0
	Fn9530(m, j, k, l, l, i)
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
e:
	n = c
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn4354(m *base.Module, l0 int32) {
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
	Fn28045(m, d)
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
	Fn11320(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&128 != 0 {
		goto f
	}
	Fn9443(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
a:
	Fn11622(m, c, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	Fn28045(m, c)
	a = m.M
	return
d:
	Fn28045(m, f)
	a = m.M
	goto e
c:
	return
f:
	Fn28045(m, b)
	a = m.M
	goto a
}
func Fn4355(m *base.Module, l0 int32) {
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
	Fn9443(m, d)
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
	Fn11320(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p&128 != 0 {
		goto f
	}
	Fn9443(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	Fn11622(m, c, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
d:
	Fn9443(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto e
f:
	Fn28045(m, b)
	a = m.M
	goto b
}
func Fn4367(m *base.Module, l0 int32) {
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
	Fn9443(m, c)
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
	Fn9443(m, b)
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
	Fn11805(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto h
i:
	Fn11805(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4729(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = Fn4888(m, l0, e, d, 1)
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
	j = Fn4730(m, l0, f, 8709551, c, e, i, l1, c, c)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8884035
	l = Fn9101(m, 0, b+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn9102(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn8990(m, 9294347, 81)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn8990(m, 9140810, 31)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
}
func Fn4734(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn9565(m, g, 8720081, b+16)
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
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = Fn4842(m, k, b+40)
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
	o = *(*int32)(unsafe.Add(a, _consts[62]))
	p = Fn10008(m, o, 0, 8580673, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9443(m, r)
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
func Fn4759(m *base.Module, l0 int32, l1 int32) {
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
	b = Fn28022(m, g)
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
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[63]))
	f = 0
	o = Fn10008(m, n, f, 8490653, f)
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
func Fn4794(m *base.Module, l0 int32, l1 int32) {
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
	Fn4818(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	return
d:
	Fn9528(m)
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
	Fn9443(m, b)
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
	Fn9443(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto g
}
func Fn4937(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn9553(m, e, c+12, j)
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
	Fn9530(m, n, k, o, o, l)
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
	*(*int32)(unsafe.Add(a, _consts[64])) = 28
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
	Fn9529(m, h, h)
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
	d = int32(*(*int16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[65]))))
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
func Fn4951(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn11261(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(b))) = 23161624
	j = Fn11308(m, d, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn11261(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = Fn11308(m, o, b)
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
	x = Fn9987(m, e, 8927152, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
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
}
func Fn4957(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4999(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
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
	o = *(*int32)(unsafe.Add(a, _consts[30]))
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
func Fn5004(m *base.Module, l0 int32, l1 int32) {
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = Fn11286(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	v = *(*int64)(unsafe.Add(a, uint32(q-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn7195(m, b+8, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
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
func Fn5317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	l = Fn5476(m, l1, l5, l3, l2, 8534330, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = l
	c = 0
	goto c
}
func Fn5322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	f = Fn9565(m, e, 8711172, a+16)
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
	l = Fn5476(m, l1, l5, l3, l2, 8711475, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = l
	c = 0
	goto c
}
func Fn5442(m *base.Module, l0 int32) {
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
	Fn9443(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto g
i:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn5483(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = Fn11655(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn5446(m, l0, c+16, r)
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
	Fn9443(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	h = Fn5477(m, l2, l1, b+8, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5446(m, l0, d, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	Fn9443(m, d)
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
	Fn5446(m, l0, e+16, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, h, c, i, f, j, d, e, k, g, l int32
	b = Fn11258(m, l0, l1, l2)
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
func Fn6100(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto a
	}
c:
	return
e:
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	Fn11878(m, e, 8491231, e)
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
	Fn6059(m, b+8, l1, 1)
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
func Fn6102(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto a
	}
c:
	return
e:
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	Fn11878(m, e, 8491231, e)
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
	Fn6059(m, b+8, l1, 1)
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
func Fn6280(m *base.Module, l0 int32, l1 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
h:
	return
a:
	d = 0
	Fn11878(m, d, 8908910, d)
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
func Fn6343(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, i, c, j, b, k, e, l, n, o, p, d, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[68]))
	if h != 2 {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if i != 10 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[70]))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if j != 7 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(k) < 2 {
		goto f
	}
	e = Fn11286(m, b)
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
	Fn11323(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	d = b
	goto c
}
func Fn6425(m *base.Module, l0 int32, l1 int32) {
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
	Fn11878(m, d, 8895068, d)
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
	Fn9528(m)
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
	k = Fn6406(m, b, j, e)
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
	p = Fn6406(m, b, w, 0)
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[71]))))
	u = *(*int32)(unsafe.Add(a, uint32(c+t)))
	j = u
	goto h
}
func Fn6565(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, q, d, c, r, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9565(m, g, 8580701, b)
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
	r = Fn27502(m, c, p)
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
	j = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn6481(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	n = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn9541(m, n, 1, 8747351, 0)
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
func Fn6680(m *base.Module, l0 int32, l1 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, _consts[73]))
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
	ak = Fn6652(m, l0, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto n
	}
	return ak
f:
	Fn6651(m, l1, l0)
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
func Fn6827(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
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
	Fn10039(m, f, c, l, b, d, d, d, d)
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
	q = Fn11642(m, b, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = q
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11805(m, b)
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
func Fn6829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, c, l, d, e, f, n, o, p, g int32
	_ = o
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
	n = *(*int32)(unsafe.Add(a, _consts[74]))
	o = Fn9987(m, n, 8677776, 0)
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
func Fn6867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, f, c, l, n, o, p, q, d, r, s, t int32
	var g, e int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9565(m, i, 8389974, b)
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
	o = Fn6868(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[30]))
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
func Fn6894(m *base.Module, l0 int32, l1 int32) {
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
	f = 9224885
e:
	n = *(*int32)(unsafe.Add(a, _consts[74]))
	o = Fn9987(m, n, f, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
b:
	c = 1
	Fn9529(m, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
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
	Fn6895(m, d, g, l0+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
c:
	f = 9224305
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	goto g
}
func Fn6910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, b, j, d, g, k, l, n, o, p, q, r, s, t, e int32
	var h, u, v, w, c int32
	_ = n
	f = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[30]))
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
	n = Fn11440(m, d, l, g, 8807779, 7, b, 2, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	if p != 0 {
		c = f
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q == 4 {
		goto d
	}
	s = Fn11642(m, b, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = s
e:
	h = 0
	Fn11805(m, b)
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
	v = Fn11685(m, l0, l1)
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
func Fn6913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, b, j, d, g, k, l, n, o, p, q, r, s, t, e int32
	var h, u, v, w, c int32
	_ = n
	f = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[30]))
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
	n = Fn11440(m, d, l, g, 8807779, 7, b, 2, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	if p != 0 {
		c = f
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q == 4 {
		goto d
	}
	s = Fn11642(m, b, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = s
e:
	h = 0
	Fn11805(m, b)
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
	v = Fn11685(m, l1, l0)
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
func Fn6947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, s, c, t, u, v, w, x, k, y, d, b, z, l, A, i int32
	var j, n, o, p, e, q, f, r, B, C, D, E, F, g int32
	_, _ = u, D
	h = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)+244))
	u = Fn11440(m, l2, l1, t, 8585365, 11, l0, h, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[30]))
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
	C = *(*int32)(unsafe.Add(a, _consts[75]))
	D = Fn10008(m, C, 0, 8838775, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11805(m, l0)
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
	b = *(*int32)(unsafe.Add(a, _consts[76]))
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
func Fn6988(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn11440(m, l, n, d, 8685120, 11, b, d, d, d)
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
	Fn9634(m, c-40, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	u = Fn9575(m, l1, t, 2, b, 0)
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
	Fn11805(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 32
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
	e = 0
	Fn11878(m, e, 8923822, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7037(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[78]))
	d = 0
	s = Fn9575(m, f, r, d, d, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[78]))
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
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, _consts[77]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	p = Fn10008(m, o, 0, 8872639, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7049(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[30]))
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
	x = Fn11308(m, w, c)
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
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	if p != 0 {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn9599(m, q, b, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11805(m, b)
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
func Fn7057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = Fn11583(m, l0, l1, l2)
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
	I = Fn28009(m, c+16, l1+16, u)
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
	D = Fn11774(m, l1)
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
func Fn7494(m *base.Module, l0 int32) {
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
	Fn9443(m, f)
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
	Fn9443(m, d)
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
	Fn9443(m, e)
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
	Fn28045(m, f)
	a = m.M
	goto b
f:
	Fn28045(m, d)
	a = m.M
	goto c
g:
	Fn28045(m, e)
	a = m.M
	goto h
}
func Fn7623(m *base.Module, l0 int32) {
	a := m.M
	var b, e, j, k, c, f, l, d, n, g, h, o, i, p, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e != 0 {
		goto c
	}
d:
	Fn11320(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if q&1 != 0 {
		goto e
	}
	Fn9443(m, b)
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
	Fn7624(m, h, d)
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
	Fn28045(m, b)
	a = m.M
	return
}
func Fn7642(m *base.Module, l0 int32, l1 int32) {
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
	Fn11805(m, f)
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
	Fn9529(m, e, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn9530(m, 1, b, b, b, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[79]))
	n = Fn9987(m, l, 8608183, 0)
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
func Fn7745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, i, d, j, k, l, c int32
	var n, o int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	b = Fn9107(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[80]))
	if h != -1 {
		goto c
	}
d:
	if b != 0 {
		goto e
	}
	j = Fn12060(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[80])) = j
	k = Fn12061(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[81])) = k
f:
	l = *(*int32)(unsafe.Add(a, _consts[82]))
	c = l
g:
	if c < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return
a:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
b:
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[81]))
	if i != -1 {
		goto f
	}
	goto d
e:
	n = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, _consts[80])) = n
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[82])) = d
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, _consts[83])) = o
	c = d
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7751(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9577(m, l0, 8439335, 4, f)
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
func Fn7769(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, i, j, 0, g, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, _consts[84]))
	r = Fn11510(m, p, 8511909, q)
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
	Fn9529(m, d, d)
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
	*(*int32)(unsafe.Add(a, _consts[85])) = 1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11507(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	v = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto f
}
func Fn7814(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, j, h, 0, k, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, _consts[87]))
	c = Fn11510(m, r, 8599923, s)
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
	Fn9529(m, e, e)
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
	u = Fn9161(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11507(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn9162(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto f
g:
	l = 0
	Fn8929(m, l, 2, 8752149, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn8017(m *base.Module) int32 {
	a := m.M
	var i, d, b, j, e, k, l, n, f, g, h int32
	var c int64
	i = *(*int32)(unsafe.Add(a, _consts[88]))
	if i == 0 {
		goto a
	}
b:
	b = Fn9482(m, 4112)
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
	k = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int32)(unsafe.Add(a, _consts[88]))
	if l != 0 {
		h = b
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = b
	f = b
	g = 1
e:
	*(*int32)(unsafe.Add(a, _consts[89])) = g
	h = f
d:
	return h
f:
	n = *(*int32)(unsafe.Add(a, _consts[90]))
	f = n
	g = d + 1
	goto e
a:
	d = *(*int32)(unsafe.Add(a, _consts[89]))
	if d != 0 {
		goto f
	}
	goto b
c:
	return 0
}
func Fn8046(m *base.Module, l0 int32, l1 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[92]))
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
	q = 140
	goto h
}
func Fn8092(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[93]))
	k = Fn9978(m, j, 4)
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
	Fn9528(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	q = Fn9978(m, p, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
	goto b
d:
	d = *(*int32)(unsafe.Add(a, _consts[93]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if s != 0 {
		goto f
	}
	v = Fn9978(m, d, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = v
	goto b
f:
	t = Fn9978(m, d, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = t
	goto b
}
func Fn8166(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = Fn9547(m, c, h)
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
	Fn9530(m, j, l, 0, n, k)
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
	Fn8167(m, l0, l1, l2, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
c:
	g = 1
	Fn9529(m, g, g)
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
func Fn8194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, l, c, d, n, f, o, g, p, q int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[94]))
	j = Fn3576(m, l0, l1, b+8, i, 1, e)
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
	p = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn2997(m, b+8, p)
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
	d = Fn9490(m, c&-8+24)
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
func Fn8360(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn28022(m, l1)
	a = m.M
	e = 0
	if e < d {
		goto f
	}
	f = e
g:
	b = f
h:
	c = Fn9490(m, b+8)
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
	p = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(p)
	q = int32(*(*uint16)(unsafe.Add(a, _consts[96])))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, r, c, h)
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
func Fn8364(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	R = 25634988
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto k
	}
	n = z
l:
	o = *(*int32)(unsafe.Add(a, _consts[97]))
	U = *(*int32)(unsafe.Add(a, _consts[98]))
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
	X = Fn28009(m, g+16, l1+16, C)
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
	Fn11573(m, l0, l1, l2)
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
	Fn11878(m, 0, 9033578, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto g
	}
	goto p
j:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G != 25634988 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Q == 0 {
		goto f
	}
	goto b
q:
	H = 25634988
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto r
	}
	h = t
s:
	i = *(*int32)(unsafe.Add(a, _consts[97]))
	K = *(*int32)(unsafe.Add(a, _consts[98]))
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
	O = Fn28009(m, d+16, l1+16, w)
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
	*(*int32)(unsafe.Add(a, uint32(l2))) = 25634988
	goto b
r:
	I = Fn11774(m, l1)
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
	S = Fn11774(m, l1)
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
func Fn8482(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, f, d, g, h, i, j, k int32
	c = m.G0
	b = c + -64
	m.G0 = b
	Fn7601(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8629818
	Fn7603(m, 2, c+-16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 9184458
	g = Fn28015(m, d, d)
	a = m.M
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9184458
	*(*int32)(unsafe.Add(a, uint32(b))) = 8669782
	Fn7603(m, 2, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	Fn7604(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b - -64
		return
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9184458
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8669674
	Fn7603(m, 2, c+-32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9184458
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8669556
	Fn7603(m, 2, c+-48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8520(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, d, k, l, n, e, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	h = Fn9565(m, g, 8702573, b)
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
	Fn11882(m, 8491047, 0)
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
func Fn8556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn27720(m, r, base.I64_extend_i32_s(l1), l2)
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
	i = Fn27692(m, h)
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
	p = Fn27725(m, x)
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
	l = Fn27692(m, k)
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
func Fn8561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, i, j, b, f, g, h int32
	var k, l int64
	c = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if c != 0 {
		goto b
	}
	e = l1
c:
	d = Fn9498(m, l0, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	j = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if j != 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[101]))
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
func Fn8565(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, i, j, b, f int32
	var k, g, h, l, n int64
	c = 0
	d = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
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
	Fn9443(m, l0+e)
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
	j = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if j != 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[101]))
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
func Fn8567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, l, n, o, p, b, h, i, j, q, d, e, r, k int32
	var s int64
	c = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if c != 0 {
		goto b
	}
	f = 1
c:
	g = f + l1
	if l2 != 0 {
		goto d
	}
	o = Fn9490(m, g)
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if q != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[101]))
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
	l = Fn9441(m, g)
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
func Fn8587(m *base.Module, l0 int32) int32 {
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
func Fn8633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, h, i, j, k, c, e, l, n, o, p, q, f, r int32
	var s int64
	_ = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = Fn11264(m, h)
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
	l = Fn9116(m, b+16, 25, 8429447, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	Fn9582(m, l1, o, p, b+16)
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
func Fn8667(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8789(m *base.Module, l0 int32) int32 {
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
func Fn8944(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn9269(m, l0+g, 8992232, 65705, l1, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if f == 0 {
		c = b
		goto a
	}
	k = Fn9143(m, f, -1073741824, d+12, 8)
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
	n = Fn9235(m, f, 3)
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
	Fn9443(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = b
	goto a
}
func Fn8961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[104]))
	if k == 0 {
		goto a
	}
	l = Fn8912(m, l1+16)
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
func Fn9020(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, d, b, j, c, k, e, l, n, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[105]))
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	Fn9528(m)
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
	n = *(*int32)(unsafe.Add(a, _consts[106]))
	f = n
	g = 6
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = Fn9490(m, b&-8+24)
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
func Fn9109(m *base.Module) float64 {
	a := m.M
	var l, b, e, n, o, p, c, q, r int32
	var f, s, g, d float64
	var h, i, j, k, t, u int64
	_ = q
	l = m.G0
	b = l - 16
	m.G0 = b
	f = *(*float64)(unsafe.Add(a, _consts[107]))
	if base.F64_ne(f, float64(0)) != 0 {
		d = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[108]))
	if e == 0 {
		goto b
	}
	n = m.T0[e].(func(*base.Module, int32) int32)(m, 25636640)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n == -1 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, _consts[107]))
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
	*(*float64)(unsafe.Add(a, _consts[107])) = g
	d = g
	goto a
c:
	return float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	q = Fn27780(m, 0, 1000, c+8)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(c)+8))
	j = 1000000000
	k = base.I64_div_u_s(i, j)
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	r = base.I32_div_u_s(base.I32_wrap_i64(i-k*j), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(r)
	goto e
}
func Fn9162(m *base.Module, l0 int32) {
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
	Fn9443(m, l0)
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
	Fn11505(m, f)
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
	Fn28045(m, l0)
	a = m.M
	goto k
}
func Fn9184(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, g, j, k, d, l, n, e, o, f, p, b, q, r, h int32
	var s, t int32
	c = Fn9498(m, 1, 40)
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
	d = Fn9233(m, 23127568, c, 0, 8994876)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = n | 2
	e = Fn9463(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	p = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	b = Fn9233(m, 23127532, e, f, 8994876)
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
	j = Fn9499(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	goto c
}
func Fn9185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, g, h, f, d, l, n, e, o, i, p, b, q, r, j int32
	var s, t int32
	c = Fn9498(m, 1, 40)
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
	h = 8994876
c:
	if l0 == 1 {
		goto d
	}
	f = h
e:
	d = Fn9233(m, 23127568, c, g, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = n | 2
	e = Fn9463(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	p = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	b = Fn9233(m, 23127532, e, i, f)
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
	h = 8994884
	goto c
d:
	f = 8992232
	goto e
}
func Fn9187(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn28014(m, l0, g)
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
	k = Fn28014(m, l0, j)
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
func Fn9449(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, o, g, p, h, i, A, q, B, c, r, j, s, d int32
	var k, C, t, e, D, E, F, G, u, l, H, f, I, J, K, n int32
	var v, L, N, w, x, O, P, Q, R int32
	_ = Q
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[109]))
	if z != 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if I == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[111]))
	K = *(*int32)(unsafe.Add(a, _consts[112]))
	n = J
	v = K
g:
	if n != 0 {
		w = n
		x = v
		goto h
	}
f:
	L = *(*int32)(unsafe.Add(a, _consts[113]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+44))
	w = N
	x = 0
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, _consts[114]))
	Q = Fn27967(m, P, 9326862, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
	Fn27787(m, 137)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = *(*int32)(unsafe.Add(a, _consts[115]))
	if o != 0 {
		c = o
		goto a
	}
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[109]))
	if p == g {
		c = g
		goto a
	}
	h = p
j:
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if q != 0 {
		h = q
		goto j
	}
	c = g
a:
	r = *(*int32)(unsafe.Add(a, _consts[116]))
	if r != -1 {
		f = r
		goto b
	}
	j = 0
	s = *(*int32)(unsafe.Add(a, _consts[109]))
	if s == j {
		f = j
		goto b
	}
	d = s
m:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		goto n
	}
o:
	t = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if t != 0 {
		d = t
		goto m
	}
	f = j
b:
	n = c
	v = f
	goto g
p:
	B = *(*int32)(unsafe.Add(a, uint32(i)+104))
	c = B
	goto a
k:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if A != 1 {
		goto p
	}
	goto l
q:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, _consts[30]))
	if E == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if F != 149 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if G != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[117]))
	if u != 0 {
		l = u
		goto d
	}
c:
	l = e
d:
	H = *(*int32)(unsafe.Add(a, uint32(l)+20))
	f = H
	goto b
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if C != 1 {
		goto q
	}
	goto o
r:
	D = *(*int32)(unsafe.Add(a, uint32(k)+68))
	l = D
	goto d
i:
	return
}
func Fn9515(m *base.Module) int32 {
	a := m.M
	var c, b, j, k, l, n, o, p, d, e, f, g, h, q, r, i int32
	c = 0
	b = *(*int32)(unsafe.Add(a, _consts[92]))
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
	q = Fn9444(m, b)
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
func Fn9601(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, b, i, d, e, f, j, k, l, n, o, p, g, q int32
	_ = l
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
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
func Fn9627(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[118]))
	j = Fn11318(m, i, l0, l1)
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
	Fn11872(m, 2, 9253915, b)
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
func Fn9645(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, j, b, c, k, f, g, l, h, i, n, d, o, p int32
	_ = o
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	c = Fn9490(m, l2&-8+24)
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
	l = *(*int32)(unsafe.Add(a, _consts[109]))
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
	o = Fn9636(m, l0, b, d)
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
func Fn9653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, b, h, c, d, i, j, k, l, n, e, o int32
	_ = f
	f = 25638380
	g = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = l0
	b = Fn9490(m, l3&-8+24)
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
	Fn9443(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[119])) = g
	return
a:
	return
c:
	base.MemoryCopy(m, c, l2, l3)
	goto d
}
func Fn9724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, t, b, j, u, c, v, k, w, d, e, f, l, n, o, g int32
	var p, h, q, r, s int32
	if l0 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = t
	j = i << 4
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if u == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v != l3+1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if w != l2 {
		goto a
	}
	d = 0
	if l2 == d {
		h = d
		goto c
	}
	e = k + 16
	f = l1
	l = l2
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n == o {
		goto f
	}
	h = n - o
c:
	if h == 0 {
		s = c
		goto g
	}
a:
	q = 16
	r = j - q
	if r != 0 {
		b = b + q
		j = r
		goto d
	}
b:
	s = 0
g:
	return s
f:
	g = 1
	p = l - g
	if p != 0 {
		e = e + g
		f = f + g
		l = p
		goto e
	}
	h = d
	goto c
}
func Fn9899(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = Fn9899(m, l0, l1)
	a = m.M
	if E == 0 {
		d = c
		goto b
	}
	goto c
	goto c
}
func Fn9921(m *base.Module, l0 int32) int32 {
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
	x = Fn9921(m, w)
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
func Fn9988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, i, d, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	_ = g
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[120]))
	if l0 != 0 {
		goto c
	}
	c = f
d:
	g = Fn9574(m, b+16, c)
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
	Fn9982(m, s)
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
	k = *(*int32)(unsafe.Add(a, _consts[113]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+112))
	Fn9650(m, c, j, l, b)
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
	p = *(*int32)(unsafe.Add(a, _consts[113]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+108))
	Fn9650(m, c, o, q, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10032(m *base.Module) int32 {
	a := m.M
	var h, e, i, b, f, l, j, c, n, o, p, q, k, g, r, d int32
	h = *(*int32)(unsafe.Add(a, _consts[116]))
	if h != -1 {
		d = h
		goto a
	}
	e = 0
	i = *(*int32)(unsafe.Add(a, _consts[109]))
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
	o = *(*int32)(unsafe.Add(a, _consts[30]))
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
	k = *(*int32)(unsafe.Add(a, _consts[117]))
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
func Fn10086(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, c, d, l, e, n, f, o int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = Fn10083(m, h, 0, b+12)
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
	Fn11872(m, d, 9031818, b)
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
	Fn9443(m, c)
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
	Fn28045(m, c)
	a = m.M
	goto a
}
func Fn10391(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9486(m, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
	return 0
}
func Fn10392(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = h
	goto d
}
func Fn10498(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn10124(m, l0+4, j, c+12, k+l)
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
func Fn10528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, i, d, j, k, l, n, o, b, p, q, r, s, e int32
	var t, f, u, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = Fn11264(m, int32(uint32(h)>>2))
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
	p = Fn11308(m, n, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	Fn10094(m)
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
	Fn11804(m, u)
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
	Fn11272(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10572(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10099(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto a
	}
e:
	return 0
}
func Fn10749(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn9465(m)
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
	Fn11872(m, 8, 8871703, e)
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
func Fn10762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, b, h, i, e, j, f, k, l, n, o int32
	var p int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11872(m, 8, 8871748, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = Fn9465(m)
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
	Fn10763(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn10491(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
}
func Fn10930(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11805(m, f)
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
	Fn11215(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto e
f:
	Fn11600(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10958(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[30])) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+68))
	s = base.I32_div_s(l1-r, int32(28))
	t = Fn10911(m, l0, l1, p, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return t
a:
	g = 25493620
	h = *(*int32)(unsafe.Add(a, _consts[121]))
	d = h - 1
	*(*int32)(unsafe.Add(a, _consts[121])) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if d == 0 {
		goto c
	}
d:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if k == 1 {
		goto e
	}
	e = 28
	return j + c*e + e
c:
	*(*int32)(unsafe.Add(a, _consts[121])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto d
e:
	l = Fn10127(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
b:
	return 0
}
func Fn11011(m *base.Module, l0 int32, l1 int32) int32 {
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
		n = 8710982
	}
u:
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11880(m, 8679792, d)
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
	n = 8705109
	goto u
g:
	b = 8780740
	goto a
f:
	b = 8800673
	goto a
n:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	b = 8493992
	goto a
r:
	b = 8896023
	goto a
q:
	b = 8891287
	goto a
k:
	b = 8414685
	goto a
p:
	b = 8839066
	goto a
o:
	b = 8839331
	goto a
m:
	b = 8869551
	goto a
j:
	b = 8758555
	goto a
i:
	b = 8494133
	goto a
h:
	b = 8459864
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
func Fn11013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, k, l, d, n, o, b, p, q, e, r int32
	var s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto a
	}
	Fn11872(m, 8192, 8910924, 0)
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
	r = *(*int32)(unsafe.Add(a, _consts[30]))
	if r != 0 {
		goto e
	}
	return l1 + 28
a:
	c = 0
	Fn11878(m, c, 8513898, c)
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
func Fn11252(m *base.Module, l0 int32) int32 {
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
	s = Fn11234(m, b)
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
func Fn11332(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11335(m *base.Module, l0 int32, l1 int32) {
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
func Fn11378(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, c, h, i, u, j, v, w, b, k, x, y, z, l, A, n int32
	var B, o, p, d, C, D, q, f, e, E, g, F, r, G, H, I int32
	var J, K, s int32
	_ = I
	t = m.G0
	c = t - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[123]))
	if h != 0 {
		goto e
	}
	i = Fn9467(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = i
	j = 0
	Fn11260(m, i, j, 8491, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[123]))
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
	g = Fn9467(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 0
	Fn11260(m, g, r, 8492, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	I = Fn11307(m, H, l0, c)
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
func Fn11434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, b, i, d, j, c, k, e, l, f, n, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn11426(m, l1, 0, b+12)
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
	Fn11872(m, 2, 9038118, b)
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
	Fn9443(m, c)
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
	Fn28045(m, c)
	a = m.M
	goto a
d:
	g = -1
	goto e
}
func Fn11455(m *base.Module, l0 int32, l1 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	return
f:
	e = 0
	Fn11878(m, e, 8895155, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11490(m *base.Module) int32 {
	a := m.M
	var d, i, b, j, k, e, l, n, c, f, o, g, p, q, r, s int32
	var t, u, v, h int32
	_, _, _ = j, r, u
	d = 0
	i = m.G0
	b = i - 288
	m.G0 = b
	j = 25642792
	k = *(*int32)(unsafe.Add(a, _consts[124]))
	if base.B2i32(k == d) == 0 {
		goto c
	}
	h = d
d:
	m.G0 = b + 288
	return h
c:
	e = *(*int32)(unsafe.Add(a, _consts[124]))
	if e <= 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[125]))
	n = *(*int32)(unsafe.Add(a, _consts[126]))
	c = l + n*(e-1)
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	g = Fn27984(m, b+32, 256, 9269165, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[112]))
	if q != f {
		goto g
	}
b:
	t = *(*int32)(unsafe.Add(a, _consts[127]))
	u = Fn9987(m, t, b+32, 0)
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
	r = Fn27984(m, b+32+g, 256-g, 8958762, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11523(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9443(m, b)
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
	Fn28045(m, b)
	a = m.M
	goto l
}
func Fn11566(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11872(m, 8192, 8913781, b+16)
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
	Fn11600(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[30]))
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn11878(m, 0, 9033537, b)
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
func Fn11809(m *base.Module, l0 int32) {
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
	c = Fn9490(m, b&-8+24)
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
	k = Fn11286(m, j)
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
func Fn11824(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, c, l, b, d, n, e, o, p, q, f, r, s, g, h int32
	var i, t int32
	j = 25639280
	k = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[18])) = k
	c = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if c != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	t = *(*int32)(unsafe.Add(a, _consts[18]))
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
	e = *(*int32)(unsafe.Add(a, _consts[18]))
	o = *(*int32)(unsafe.Add(a, _consts[19]))
	if e == o {
		goto f
	}
	f = e
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 13
	s = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = s + 16
	goto e
f:
	Fn11225(m, j)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[18]))
		f = q
		goto g
	}
	return
}
func Fn11833(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, f, i, j, z, k, l, A, B, c, n, d int32
	var o, C, D, E, p, F, q, G, r, s, e, H, I, t, g, h int32
	var u, J int32
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	x = Fn9565(m, w, 8389974, b)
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
	Fn11819(m, n, c|u, u)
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
	Fn11880(m, 8491535, 0)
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
func Fn12013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, d, o, f, g, h, p, e, b, q, r, i, s, j, k, t int32
	var u, l, c int32
	n = m.G0
	d = n - 160
	m.G0 = d
	if l0 < 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[128]))
	if o <= l0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[129]))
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
	*(*int32)(unsafe.Add(a, _consts[64])) = 8
	e = -1
c:
	b = e
b:
	if b < 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[130]))
	if b < q {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[64])) = 57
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
	k = Fn12014(m, l1, l2, d)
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
	*(*int32)(unsafe.Add(a, _consts[64])) = l
	c = j
	goto a
h:
	r = *(*int32)(unsafe.Add(a, _consts[131]))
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
func Fn12029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, e, f, g, q, c, b, r, s, t, u, h, i, j, k, l int32
	var n, o, d int32
	if l0 < 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[128]))
	if p <= l0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, _consts[129]))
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
	*(*int32)(unsafe.Add(a, _consts[64])) = 8
	c = -1
c:
	b = c
a:
	if b < 0 {
		d = -1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[130]))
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
	*(*int32)(unsafe.Add(a, _consts[64])) = o
	d = -1
	goto b
h:
	s = *(*int32)(unsafe.Add(a, _consts[131]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+b*12))))
	if t != 0 {
		goto k
	}
	goto i
d:
	*(*int32)(unsafe.Add(a, _consts[64])) = i
	j = -1
	goto j
l:
	l = k
	goto m
n:
	n = 1
	goto o
}
func Fn12046(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var i, j, c, d, e, k, b, l, f, g, h int32
	i = base.B2i32(l0 < 0)
	if l0 < 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[128]))
	if j <= l0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[129]))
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
	*(*int32)(unsafe.Add(a, _consts[64])) = 8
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
	*(*int32)(unsafe.Add(a, _consts[64])) = g
	h = -1
	goto f
e:
	g = 28
	goto c
}
func Fn12190(m *base.Module, l0 int32) {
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
func Fn12194(m *base.Module, l0 int32) {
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
func Fn12259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn12382(m *base.Module, l0 int32, l1 int32) {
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
				*(*int32)(unsafe.Add(a, uint32(j)+72)) = 8834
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
func Fn12396(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		j = 8783152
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
	j = 8849150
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
	Fn12393(m, l0, e, l1, d, l2, h, h, h, 9313836, b+16)
	c = m.M
	p = m.ExcPending
	if p != 0 {
		goto bn
	}
bo:
	m.G0 = b + 32
	return
bj:
	a = 8705372
	goto a
bi:
	a = 8403390
	goto a
bh:
	a = 8797792
	goto a
bg:
	a = 8797866
	goto a
bf:
	a = 8720747
	goto a
be:
	a = 8914424
	goto a
bd:
	a = 8908609
	goto a
bc:
	a = 8484656
	goto a
bb:
	a = 8591578
	goto a
ba:
	a = 8711045
	goto a
a9:
	a = 8436836
	goto a
a8:
	a = 8591656
	goto a
a7:
	a = 8591383
	goto a
a6:
	a = 8589915
	goto a
a5:
	a = 8392765
	goto a
a4:
	a = 8722360
	goto a
a3:
	a = 8438022
	goto a
a2:
	a = 8511833
	goto a
a1:
	a = 8723254
	goto a
a0:
	a = 8698931
	goto a
aZ:
	a = 8844622
	goto a
aY:
	a = 8817127
	goto a
aX:
	a = 8899119
	goto a
aW:
	a = 8510796
	goto a
aV:
	a = 8660561
	goto a
aU:
	a = 8903238
	goto a
aT:
	a = 8391061
	goto a
aS:
	a = 8396221
	goto a
aR:
	a = 8905222
	goto a
aQ:
	a = 8873814
	goto a
aP:
	a = 8875556
	goto a
aO:
	a = 8839939
	goto a
aN:
	a = 8589450
	goto a
aM:
	a = 8395835
	goto a
aL:
	a = 8873838
	goto a
aK:
	a = 8698858
	goto a
aJ:
	a = 8751694
	goto a
aI:
	a = 8736943
	goto a
aH:
	a = 8533830
	goto a
aG:
	a = 8547924
	goto a
aF:
	a = 8396347
	goto a
aE:
	a = 8589069
	goto a
aD:
	a = 8712721
	goto a
aC:
	a = 8510709
	goto a
aB:
	a = 8845017
	goto a
aA:
	a = 8510917
	goto a
az:
	a = 8501176
	goto a
ay:
	a = 8590756
	goto a
ax:
	a = 8935961
	goto a
aw:
	a = 8543838
	goto a
av:
	a = 8929153
	goto a
au:
	a = 8394606
	goto a
at:
	a = 8849449
	goto a
as:
	a = 8583321
	goto a
ar:
	a = 8839376
	goto a
aq:
	a = 8931064
	goto a
ap:
	a = 8592838
	goto a
k:
	a = 8602389
	goto a
s:
	a = 8763428
	goto a
an:
	a = 8392796
	goto a
am:
	a = 8552143
	goto a
b:
	a = 8464349
	goto a
al:
	a = 8936248
	goto a
Z:
	a = 8763089
	goto a
ak:
	a = 8751793
	goto a
aj:
	a = 8670256
	goto a
ae:
	a = 8721832
	goto a
ad:
	a = 8937337
	goto a
g:
	a = 8464831
	goto a
f:
	a = 8391081
	goto a
W:
	a = 9266922
	goto a
X:
	a = 8827326
	goto a
t:
	a = 9287843
	goto a
u:
	a = 9272893
	goto a
V:
	a = 9270200
	goto a
U:
	a = 8881637
	goto a
M:
	a = 8908880
	goto a
p:
	a = 9270217
	goto a
aa:
	a = 8818044
	goto a
J:
	a = 8908325
	goto a
I:
	a = 8918549
	goto a
K:
	a = 8916617
	goto a
ai:
	a = 8907959
	goto a
L:
	a = 8481290
	goto a
ao:
	a = 8481430
	goto a
ab:
	a = 8908250
	goto a
T:
	a = 9270187
	goto a
o:
	a = 8481369
	goto a
H:
	a = 8908404
	goto a
G:
	a = 8908442
	goto a
Q:
	a = 8908287
	goto a
F:
	a = 8908364
	goto a
E:
	a = 8661045
	goto a
P:
	a = 8661005
	goto a
D:
	a = 8660963
	goto a
ah:
	a = 8896529
	goto a
ac:
	a = 8918363
	goto a
C:
	a = 8661506
	goto a
B:
	a = 8807457
	goto a
O:
	a = 8827872
	goto a
A:
	a = 8826295
	goto a
Y:
	a = 9236958
	goto a
S:
	a = 8753954
	goto a
R:
	a = 8754105
	goto a
N:
	a = 8460419
	goto a
z:
	a = 8908507
	goto a
y:
	a = 8908477
	goto a
w:
	a = 8539076
	goto a
x:
	a = 8908583
	goto a
af:
	a = 8481327
	goto a
v:
	a = 8908554
	goto a
ag:
	a = 8626875
	goto a
r:
	a = 9270242
	goto a
q:
	a = 8826919
	goto a
n:
	a = 8746451
	goto a
m:
	a = 8746413
	goto a
l:
	a = 8464776
	goto a
d:
	a = 8591181
	goto a
j:
	a = 8784159
	goto a
i:
	a = 8783187
	goto a
bk:
	k = 2
	goto bl
bm:
	*(*int32)(unsafe.Add(c, uint32(b))) = a
	f = 0
	Fn12393(m, l0, e, l1, d, f, f, f, f, 9315432, b)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		goto bo
	}
bn:
	return
}
func Fn12464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn28022(m, l0)
	a = m.M
	d = Fn28022(m, l1)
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
	k = *(*int32)(unsafe.Add(a, _consts[132]))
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
func Fn12499(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, h, d, i, j, k, l, n int32
	var c int64
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[132]))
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
	i = *(*int32)(unsafe.Add(a, _consts[133]))
	if i == d {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[134]))
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[134]))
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
func Fn12528(m *base.Module) int32 {
	a := m.M
	var i, b, j, d, k, e, l, f, n, o, g, p, q, r, s, h int32
	var c int64
	i = *(*int32)(unsafe.Add(a, _consts[132]))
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
	d = Fn12689(m, 8874834)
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
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[p].(func(*base.Module, int32))(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[r].(func(*base.Module, int32))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	goto d
e:
	e = Fn12689(m, 8709409)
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
	n = *(*int32)(unsafe.Add(a, _consts[16]))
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
func Fn12584(m *base.Module, l0 int32) int32 {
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
func Fn12618(m *base.Module, l0 int32, l1 int32) {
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
	y = *(*int32)(unsafe.Add(a, _consts[16]))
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
	A = *(*int32)(unsafe.Add(a, _consts[16]))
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
	u = *(*int32)(unsafe.Add(a, _consts[16]))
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
func Fn12713(m *base.Module, l0 int32) {
	a := m.M
	var b, d, h, e, i, j, k, f, l, g, n, o, p, q, r, s int32
	var t int32
	var c int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b != 0 {
		goto b
	}
c:
	s = *(*int32)(unsafe.Add(a, _consts[16]))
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
	q = *(*int32)(unsafe.Add(a, _consts[16]))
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
	j = *(*int32)(unsafe.Add(a, _consts[16]))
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
	o = *(*int32)(unsafe.Add(a, _consts[16]))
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
func Fn12800(m *base.Module, l0 int32, l1 int32) {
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
func Fn12857(m *base.Module, l0 int32, l1 int32) {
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
	Fn12857(m, l0, v)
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
func Fn13125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, d, l, e, n, c, o, f, p, q int32
	_ = i
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	i = Fn13005(m, b+12, l2, h)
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
	c = 8593507
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn13013(m, l0, k, l1, 2, d, c, 0, 9343317, b)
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
	n = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[135])))
	c = n
	goto d
e:
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[p].(func(*base.Module, int32))(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13163(m *base.Module, l0 int32) int32 {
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
	d = Fn12689(m, l0)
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
func Fn13199(m *base.Module, l0 int32) int32 {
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
	j = Fn12685(m, u, 9156401)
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
	Fn12592(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	b = n
	goto a
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn12653(m, s, 1, l0+28)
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
	l = Fn12685(m, x, 9356698)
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
func Fn13251(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = 8709409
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
		j = 8874834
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
	as = Fn28015(m, ah, l1)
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
func Fn13360(m *base.Module, l0 int32) int32 {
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
func Fn13391(m *base.Module, l0 int32) {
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
	Fn14027(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn13414(m, g)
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
	Fn14027(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn13414(m, h)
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
func Fn13395(m *base.Module, l0 int32) int32 {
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
	l = Fn14304(m, j, 47, k, k)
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
	v = Fn14322(m, i)
	a = m.M
	j = v
	goto g
a:
	return 0
h:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8989043, 372, 8691365)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = -1
	o = 0
	Fn13998(m, l0, n, 312, o, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = n
	goto i
}
func Fn13450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn16360(m, r, l2, 32, 0)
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
	k = Fn27780(m, 0, g, b+8)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = base.I64_div_u_s(u, g)
	m.G0 = b + 16
	c = base.I32_wrap_i64(v)
	f = 8
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(f)%32)) ^ base.I32_rotr(c, f)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = Fn16360(m, n, l2+4, 28, 0)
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
func Fn13493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn15145(m, l, 9082591, n)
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
func Fn13569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn15922(m, l1, l2, 8988676, 3948)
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
	Fn15908(m, p, 8988676, h)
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
func Fn13614(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn28014(m, l1, v)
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
	L = Fn13537(m, z, 92, 0, l1)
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
	e = 8969819
k:
	A = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = Fn15868(m, A)
	a = m.M
	B = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	l = Fn15868(m, B)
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
	g = 8969820
m:
	D = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	h = Fn15868(m, D)
	a = m.M
	E = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	p = Fn15868(m, E)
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
	H = Fn28015(m, l1, 8632298)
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
	J = Fn13565(m, y, 92, 0, l1)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		i = J
		goto b
	}
j:
	return 0
}
func Fn13616(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn13499(m, g, l1)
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
	r = Fn13500(m, b+1008, l1)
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
	v = Fn16510(m, c)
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
	A = Fn13501(m, y, f, b+1004, z)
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
func Fn13709(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23323702
	return 1
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23323700
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23323700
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
func Fn13820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, g, h, i, j, k, l, n, e, o, p, f, b, q, r, s int32
	var t, u, c int32
	var v int64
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
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	j = Fn15949(m, l1, v, 2)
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
	q = Fn15935(m, l1, b, l4)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1578, 8472262)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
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
	o = Fn15934(m, l1, e, 0)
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
func Fn13851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	if j == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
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
	o = Fn13850(m, l0, c, l1, l2, l3, l4)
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
func Fn13860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn15027(m, 8978550, 1385, 8509340)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = 0
	Fn13998(m, l0, 47, 157, f, f)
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
func Fn13892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = Fn13848(m, l0, l1)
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
	k = Fn15949(m, l1, 1, 2)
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
	e = 1
	w = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2252)))
	p = Fn15949(m, l1, w, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	r = Fn15939(m, l1)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8976935, 148, 8686340)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 80, 786691, b, b)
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
func Fn13900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	e = Fn13848(m, l0, l1)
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
	o = Fn15949(m, l1, 13172, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto g
	}
d:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8976935, 551, 8643162)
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
	q = Fn15949(m, l1, 0, 2)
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
func Fn13946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8979220, 191, 8686374)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 50, 110, b, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8979220, 198, 8686374)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 47, 232, f, f)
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
func Fn14050(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, i, j, k, c, l, n, o, p, q, r, d, s int32
	var t, u, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2636))
	if f != 0 {
		goto b
	}
	g = Fn13426(m, l0, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	b = Fn15082(m)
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
	o = Fn15097(m, b, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8988631, 2828, 9004833)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 80, 786691, d, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2636))
	Fn15083(m, t)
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
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8988631, 2823, 9004833)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn13998(m, l0, 80, 786691, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
e:
	return 1
}
func Fn14111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, i, j, k, e, l, n, c, o, p, f, q, r, d int32
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = h
	i = Fn14142(m, a+12, a+8, a+4, a, l2)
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
	Fn15026(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8978111, 242, 9030613)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 13, e, c, c)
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
	f = Fn14112(m, l0, a+12, p)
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
func Fn14241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, d, l, n, o, p, q, r int32
	c = Fn16134(m, l0)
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
	b = Fn14198(m, 23330696)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	Fn14193(m, b, 23330696)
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
	Fn14113(m, n)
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
	Fn14135(m, p, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return b
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14113(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14223(m, i)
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
	d = Fn14198(m, 23330376)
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
func Fn14281(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, c, d, j, k, e, f, l, n, o, p, g, h int32
	b = Fn15906(m, 32, 8985425, 47)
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
	d = Fn15905(m, c, 8985425, 52)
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
	f = Fn15905(m, e, 8985425, 58)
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
	Fn15908(m, b, 8985425, 54)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, n, 8985425, 60)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15908(m, b, 8985425, 61)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
}
func Fn14356(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn14296(m, 23331388)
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
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8981483, 90, 8768733)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 32, 786690, e, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	k = Fn28022(m, l0)
	a = m.M
	d = k
	goto d
e:
	return 0
}
func Fn14548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn15905(m, b, 8980270, 44)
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
	i = Fn14309(m, l1, c, b)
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
	Fn15908(m, c, 8980270, 62)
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
	n = Fn14309(m, l1, c+l, g)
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
func Fn14603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn15027(m, 8983455, 59, 8893839)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = 0
	Fn15028(m, 46, 181, d, d)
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
func Fn14662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, j, e, c, k, f, l, d, n, g, o, h, p, q, r int32
	var s int32
	b = 0
	i = Fn14304(m, l0, 128, b, b)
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
	d = Fn15907(m, l, f, 8987065, 965)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	g = Fn14306(m, l0, d+c, 10240)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g <= 0 {
		goto b
	}
	h = g + c
	p = Fn14315(m, l0)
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
	Fn15908(m, r, 8987065, 980)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto d
}
func Fn14701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn28006(m, l0, b+12, 10)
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
	n = Fn14174(m, l2, f)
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
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8981327, g, 8994512)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 13, h, i, i)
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
func Fn14772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, w, x, y, j, z, b, A, k, g, d, B, c, l, n, o int32
	var C, D, h, i, p, q, r, s, t, e, f, E, F, u, G, H int32
	var I, J, K, L, N int32
	_ = A
	v = Fn14875(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = 23346280
	if b == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto g
	}
	d = 1
h:
	B = *(*int32)(unsafe.Add(a, _consts[138]))
	if g != B {
		e = d
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, _consts[139]))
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
	D = *(*int32)(unsafe.Add(a, _consts[140]))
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
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8982648, 326, 8543156)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 16, 106, j, j)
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
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8982648, 331, 8543156)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 16, 786689, u, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = Fn14411(m, l2, H)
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
	L = Fn14411(m, l3, K)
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
func Fn14779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	E = Fn14875(m, l0, l1)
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
	g = Fn14380(m)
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
	Fn14384(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = Fn14386(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = Fn14386(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if h == 0 {
		c = d
		goto b
	}
	K = Fn14874(m, l0, l1, t, h, b)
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
	O = Fn14411(m, N, t)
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
	R = Fn14411(m, Q, h)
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
	U = Fn14415(m, T, 1)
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
	Fn14383(m, s)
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
func Fn14800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, d, k, l, b, n, o, p, e, q, f, r, s, t, c int32
	var u, g, v, h int32
	if l0 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn14795(m, l, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	f = Fn14188(m, b, l1, 23371288)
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
	Fn14193(m, b, 23371288)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = g
f:
	return h
b:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8990280, 1094, 8517618)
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
		return 0
	}
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8990280, 915, 8517567)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 16, 120, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	goto f
d:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8990280, 919, 8517567)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 16, 121, c, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = c
	goto e
}
func Fn14822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn14821(m, p, l1, l2)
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
	Fn14824(m, g)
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
	s = Fn14798(m, b+4, b+12, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8987195, 833, 9162015)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 16, 142, f, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = x
	goto g
}
func Fn15159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, g, h, n, d, o, e, p, i, q, f, r, j, s, k, t int32
	var l, u, v, w, x, c int32
	b = 0
	if l3 == b {
		e = b
		goto c
	}
	g = 58
	h = Fn28014(m, l3, g)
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
	i = Fn15854(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if i == 0 {
		c = b
		goto a
	}
	f = Fn15859(m, i, l3, e)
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
	w = Fn16297(m, l, l2, j+f<<8, l4, l1, u, v)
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
	o = Fn28022(m, l3)
	a = m.M
	e = o
	goto c
b:
	return 0
g:
	s = *(*int32)(unsafe.Add(a, uint32(l5)))
	k = Fn15829(m, s, 0)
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
func Fn15174(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 8686214
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = l
	i = -1
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	q = Fn15489(m, o, p, d+-48)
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
	s = Fn15974(m, d+-48, j)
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
func Fn15205(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = Fn16528(m, o)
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
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8983933, 625, 8531089)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 59, 786690, l, l)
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
func Fn15265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, k, l, e, n, b, c, o, f, g, p, d, q, r, s, h int32
	var i int32
	if l2 != 0 {
		goto d
	}
e:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8981371, 122, 8734144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 13, 219, e, e)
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
	c = Fn14407(m)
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
	g = Fn14416(m, l1, l2, f)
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
	Fn14406(m, d)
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
	Fn14404(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, c, i, b, j, f, k, l, n, o, p, q, r, s, t, h int32
	var d, u, g int32
	var v int64
	e = l4
	c = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(j)
	v = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	if 255 < uint32(e) {
		g = c
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(base.B2i32(l2 != 0))
	f = Fn15101(m, l0, 9169352, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		g = c
		goto c
	}
	l = Fn15089(m, l1, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = c
		goto b
	}
	o = Fn15090(m, l1, b+16, 8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		d = c
		goto b
	}
	q = Fn15090(m, l1, b+14, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = c
		goto b
	}
	s = Fn15090(m, l1, l3, e)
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
	Fn15079(m, f)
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
func Fn15463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b = Fn15956(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+72))
	q = Fn15965(m, b, 8991905, c+9, p)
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
	i = Fn15966(m, b)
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
	Fn15957(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn16014(m, d)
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
	t = Fn15965(m, b, 8426841, g, s)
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
func Fn15553(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, k, e, l, f, c, n, o, p, q, r, s, g int32
	var t, u, d, v int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	b = Fn15906(m, 8, 8988887, 24)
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
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8988887, 31, 8425354)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 524294, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15908(m, b, 8988887, 32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn15651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, c, i, d, j, k, e, l, n, o, p, q, r, s int32
	var t, u, f, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	g = Fn15676(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 408 {
		goto c
	}
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8986034, 1859, 8851307)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 224, f, f)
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
	c = Fn15588(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8986034, 1852, 8851307)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 6, 163, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
f:
	n = Fn14868(m, d)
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
	r = Fn15590(m, l0, l1, l2)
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
func Fn15660(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, b, k, l, c, n, d, e, f, o, g, p, q, r int32
	var s, t int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	Fn15517(m, l0)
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
	c = Fn15479(m, l)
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
	Fn15534(m, g, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn15528(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto k
}
func Fn15869(m *base.Module, l0 int32) int32 {
	d := m.M
	var e, f, a, b, c int32
	_ = e
	switch l0 {
	case 0:
		c = 9173917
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
	c = 8839837
a:
	return c
f:
	return 9137698
j:
	return 8921915
i:
	e = Fn16111(m, 25698928, 10112)
	d = m.M
	f = m.ExcPending
	if f != 0 {
		goto k
	}
	a = int32(*(*uint8)(unsafe.Add(d, _consts[143])))
	if a == 0 {
	}
	if a != 0 {
		goto l
	}
	b = 9137714
m:
	return b
h:
	return 9274704
e:
	return 9283721
d:
	return 9193203
b:
	return 23448720
c:
	return 9127273
g:
	return 9189381
k:
	return 0
l:
	b = 25698672
	goto m
}
func Fn15902(m *base.Module) {
	a := m.M
	var d, j, e, b, k, l, f, n, g, h, o, p, q, r, s, t int32
	var i, c int32
	d = Fn15906(m, 8, 8987696, 61)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = d
	e = 0
	if d == e {
		c = e
		goto b
	}
	b = Fn16511(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	f = Fn16108(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto f
	}
c:
	Fn16515(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[144]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn16110(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[144]))
	Fn15908(m, s, 8987696, 70)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = i
	c = i
b:
	*(*int32)(unsafe.Add(a, _consts[145])) = c
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10129
	goto e
f:
	if f != 0 {
		c = 1
		goto b
	}
	goto c
	goto c
}
func Fn15959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, i, j, k, l, d, n, o int32
	b = Fn15906(m, 40, 8987332, 55)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
b:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8987332, 80, 8691437)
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
	h = Fn16524(m, g, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if 0 < h {
		goto d
	}
	Fn15908(m, b, 8987332, 68)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn15026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1422, 8717538)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 15, 129, b, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1429, 8717538)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 15, 116, d, d)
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
func Fn16009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1676, 8717336)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 15, 786690, c, c)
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
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1684, 8717336)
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
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	goto h
}
func Fn16076(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn16364(m, k)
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
	Fn15915(m, l1, l2, 8987513, 71)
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
func Fn16082(m *base.Module, l0 int32) {
	a := m.M
	var s, d, t, u, v, j, w, x, y, k, z, h, b, i, f, A int32
	var B, C, e, D, c, g, E, l, n, o, p, q, F, G, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = Fn15829(m, s, 1)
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
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8986368, 335, 8806453)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 15, 786691, j, j)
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
	Fn15908(m, e, 8986368, 2230)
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
func Fn16100(m *base.Module, l0 int32) {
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
	Fn15908(m, l0, 8980838, 202)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
e:
	Fn16093(m, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto f
	}
a:
	return
g:
	Fn16093(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto h
i:
	Fn16093(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto j
k:
	Fn16093(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto l
m:
	Fn16093(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto n
o:
	Fn16093(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto p
q:
	Fn16093(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto r
s:
	Fn16093(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto t
u:
	Fn16093(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16119(m *base.Module) {
	a := m.M
	var e, f, j, b, k, l, n, c, g, o, d, p, h, i int32
	e = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = e
	f = Fn16108(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = f
	if f != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[146]))
	c = e
	g = n
c:
	if g != 0 {
		goto d
	}
	Fn16110(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = d
	p = *(*int32)(unsafe.Add(a, _consts[146]))
	h = base.B2i32(p != d)
	i = d
e:
	*(*int32)(unsafe.Add(a, _consts[148])) = base.B2i32(i != 0) & h
	return
a:
	return
b:
	b = Fn15799(m, 10209, 10210)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[146])) = b
	l = *(*int32)(unsafe.Add(a, _consts[147]))
	c = l
	g = b
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10214
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10213
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10211
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10212
	goto g
d:
	h = 1
	i = c
	goto e
}
func Fn16127(m *base.Module, l0 int32) {
	a := m.M
	var d, f, g, h, i, j, e, k, b, l, n, o, c int32
	_ = g
	d = *(*int32)(unsafe.Add(a, _consts[146]))
	if d != 0 {
		goto b
	}
c:
	return
b:
	*(*int32)(unsafe.Add(a, _consts[149])) = l0
	f = *(*int32)(unsafe.Add(a, uint32(d)+48))
	g = 25701648
	h = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[146]))
	Fn15806(m, i, 10220)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[146]))
	if l0 < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = f
	goto c
a:
	return
d:
	Fn15801(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[150]))
	if b != 0 {
		goto e
	}
f:
	Fn16527(m, b, 10222)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[147]))
	Fn16110(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[150])) = c
	*(*int32)(unsafe.Add(a, _consts[146])) = c
	*(*int32)(unsafe.Add(a, _consts[147])) = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10221
	goto f
}
func Fn16346(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8790066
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
func Fn16363(m *base.Module, l0 int32) {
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
	Fn16110(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn16342(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16342(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15908(m, h, 8988845, 493)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15908(m, j, 8988845, 495)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15908(m, l, 8988845, 496)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15908(m, o, 8988845, 497)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15908(m, q, 8988845, 498)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15908(m, s, 8988845, 499)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn15908(m, u, 8988845, 500)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15908(m, l0, 8988845, 502)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto c
	}
a:
	return
}
func Fn16370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, h, c, e, f, d, j, k, l, n, g, o int32
	b = Fn15906(m, 36, 8982718, 24)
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
	l = Fn15906(m, d, 8982718, 39)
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
	Fn15908(m, b, 8982718, 49)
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
	j = Fn15906(m, d, 8982718, 37)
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
func Fn16381(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, W, x, aT, y, X, z, A, aU, Y, aV, Z, i, b, aW int32
	var n, o, aa, B, aX, C, ab, D, E, aY, ac, aZ, ad, j, c, a0 int32
	var a1, a2, ae, af, ag, F, ah, ai, aj, G, ak, H, al, I, am, an int32
	var e, g, p, ao, ap, aq, J, ar, as, K, q, at, L, r, s, N int32
	var au, av, aw, ax, a3, a4, a5, ay, a6, a7, a8, a9, az, aA, aB, O int32
	var aC, aD, aE, P, aF, Q, aG, R, aH, aI, f, h, t, aJ, aK, aL int32
	var S, aM, aN, T, u, aO, U, v, w, V, aP, aQ, aR, aS, k int32
	d = 0
	l = 9113855
	Fn27800(m)
	a = m.M
	W = Fn28014(m, l, 61)
	a = m.M
	if l == W {
		goto j
	}
	x = W - l
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[151]))))
	if aT != 0 {
		i = d
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[152]))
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
	aU = Fn28025(m, l, z, x)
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
	n = 9110675
	o = 0
	Fn27800(m)
	a = m.M
	aa = Fn28014(m, n, 61)
	a = m.M
	if n == aa {
		goto q
	}
	B = aa - n
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[153]))))
	if aX != 0 {
		j = o
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[152]))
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
	aY = Fn28025(m, n, D, B)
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
	a1 = Fn28022(m, c)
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
	a3 = Fn28022(m, l0)
	a = m.M
	a4 = 47
	*(*uint16)(unsafe.Add(a, uint32(a3+l0))) = uint16(a4)
	a5 = Fn28022(m, l0)
	a = m.M
	ay = a5 + l0
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	*(*uint8)(unsafe.Add(a, uint32(ay)+4)) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7
	return l0
a:
	return k
B:
	a8 = Fn28022(m, b)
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
func Fn16385(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn16417(m, 0, b+12, o)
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
	r = Fn16430(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
h:
	Fn16445(m, c)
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
	y = Fn15670(m, l0, x, c)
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
func Fn16675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, j, d, k, l, h, b, n, g, o, p, i, c int32
	e = 0
	f = Fn16674(m, l0, l1, l2)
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
	b = Fn16511(m)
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
		g = 10523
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10522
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
	g = 10524
	goto d
}
func Fn16753(m *base.Module, l0 int32) int32 {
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
	g = Fn16144(m, k)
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
	n = Fn16146(m, c+-60, 23560048, 73, 4, 10611)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if n != 0 {
		goto f
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[156]))
	if p == o {
		b = o
		goto b
	}
	Fn16531(m, p)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[156]))
	h = Fn16522(m, v, c+-56)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[156]))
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
func Fn16754(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn16134(m, 82)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = Fn16134(m, 90)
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
	A = Fn28009(m, y, z, f)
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
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8988973, 157, 8671951)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	Fn15028(m, 11, 146, 8672257, d)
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
	E = Fn28009(m, C, D, g)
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
func Fn16847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = Fn14100(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	switch q - 5 {
	case 0:
		g = 23563808
		goto c
	default:
	case 12:
		goto i
	}
	Fn16860(m, 0, d, b+12)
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
	u = Fn16853(m, 0, t, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto j
i:
	g = 23563816
	goto c
b:
	return 0
k:
	i = -1
	goto l
}
func Fn16869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn16929(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn17053(m, l1, e)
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
	g = Fn15850(m, o, b+8)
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
func Fn16967(m *base.Module, l0 int32) {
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
	Fn16515(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn16527(m, h, 10727)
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
	Fn16527(m, c, 10724)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15908(m, u, 8986819, 646)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15908(m, l0, 8986819, 647)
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
	Fn17095(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn16527(m, o, 10728)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn16961(m, q)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10729
	goto g
}
func Fn17008(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn16527(m, f, 10515)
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
	Fn16527(m, b, 10743)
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
	Fn16527(m, c, 10743)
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
	Fn16527(m, d, 10743)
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
	Fn16527(m, e, 10743)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn15908(m, l, 8981416, 375)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15908(m, l0, 8981416, 376)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10742
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10742
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10742
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 10742
	goto k
}
func Fn17057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, c, j, d, k, e, f, l, n, g, o, p, q, r, h int32
	b = Fn15906(m, 20, 8986585, 92)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = Fn16511(m)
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
	d = Fn14499(m)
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
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8986585, f, 8424945)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 13, e, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16515(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15908(m, b, 8986585, 111)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10759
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
func Fn17149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn17146(m, l1, l3, d+12)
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
	Fn16445(m, j)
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
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8987892, 130, 8474934)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786691, f, f)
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
	n = Fn17157(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
	goto b
}
func Fn17550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, j, f, k, r, l, n, g, e, o, s, b, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, c int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var d, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, h, au, i int32
	p = Fn17616(m, l0, l1)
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
	r = Fn28015(m, 8406217, k)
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
	t = Fn16356(m, s, b, e, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(K)
	if uint32(e) < 16 {
		i = o
		goto b
	}
	c = b + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ab)
	if uint32(e) < 24 {
		i = o
		goto b
	}
	d = b + 16
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[157]))))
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
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8980783, 161, 8530443)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 121, h, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	i = h
	goto b
}
func Fn17784(m *base.Module, l0 int32) int32 {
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
func Fn17785(m *base.Module, l0 int32) int32 {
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
func Fn17975(m *base.Module, l0 int32) {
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
	Fn15915(m, d, 64, 8981648, 1630)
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
	Fn15915(m, e, k, 8981648, 1632)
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
	Fn15908(m, h, 8981648, 1642)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Fn15915(m, g, o, 8981648, 1641)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = q
	goto i
}
func Fn18112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	c = Fn17133(m, k, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	n = Fn14545(m, c, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn14297(m, c)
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
	Fn15908(m, d, 8983586, 111)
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
	u = Fn18109(m, g, r, l3, l4, l5, l6, i, l0+4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15908(m, g, 8983586, 116)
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
func Fn18217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, h, i, j, d, k, e, l, n, o, p, c, q, r, f, s int32
	var t, g int32
	b = Fn14150(m)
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
	o = Fn15271(m, l0, e)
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
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8974017, 467, 8531398)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 524301, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
c:
	l = Fn15273(m, l0, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
	goto d
e:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 477, 8531398)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 524301, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14151(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
}
func Fn18458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, h, b, c, i, e, j, k, l, n, o, p, q, r, f, s int32
	var t, u, v, g int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = Fn14198(m, 23329804)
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
	k = Fn16134(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = Fn14171(m, c, k, l3, l2, n, e)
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
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 107, 8636648)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 524301, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14170(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, u, 8974017, 109)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		g = d
		goto c
	}
a:
	return 0
}
func Fn18459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, h, b, c, i, e, j, k, l, n, o, p, q, r, f, s int32
	var t, u, v, g int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	c = Fn14198(m, 23567048)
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
	k = Fn16134(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = Fn17077(m, c, k, l3, l2, n, e)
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
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 171, 8406654)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 524299, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn17069(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, u, 8974017, 173)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		g = d
		goto c
	}
a:
	return 0
}
func Fn18471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8978737, 229, 8865421)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 524550, f, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
d:
	d = Fn15661(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		c = b
		goto b
	}
	o = Fn15673(m, d, l2)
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
	e = Fn17133(m, t, l1)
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
	w = Fn18127(m, e, d, v, l0+8, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn14297(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = w
b:
	Fn15665(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = c
	goto e
f:
	q = Fn16019(m, l0+8, l5, l6)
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
func Fn18474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8978737, 233, 8865406)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 524550, f, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
d:
	d = Fn15661(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		c = b
		goto b
	}
	o = Fn15585(m, d, l2)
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
	e = Fn17133(m, t, l1)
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
	w = Fn18127(m, e, d, v, l0+8, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn14297(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = w
b:
	Fn15665(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = c
	goto e
f:
	q = Fn16019(m, l0+8, l5, l6)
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
func Fn18710(m *base.Module, l0 int32) {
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
	Fn15554(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn17138(m, l0+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, g, h, 8985518, 374)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, j, k, 8985518, 375)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15910(m, n, o, 8985518, 376)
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
	Fn15908(m, l0, 8985518, 387)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto c
	}
a:
	return
}
func Fn18825(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn18826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = Fn14425(m, ad, ae)
	a = m.M
	if af != 0 {
		w = V
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ai = Fn14425(m, ag, ah)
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
func Fn18840(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = Fn28015(m, 8490193, k)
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
	t = Fn16001(m, g, b+12, 0)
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
	w = Fn15822(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn15822(m, e)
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
	B = Fn15321(m, e)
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
func Fn18851(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn18852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = Fn14425(m, ad, ae)
	a = m.M
	if af != 0 {
		w = V
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ai = Fn14425(m, ag, ah)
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
func Fn18910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn15956(m)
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
	l = Fn15969(m, c, 0, 8991905, l0+9, k)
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
	p = Fn15969(m, c, 0, 8426841, g, o)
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
	f = Fn15966(m, c)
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
	Fn16015(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = s
c:
	Fn15957(m, c)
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
func Fn18966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn19057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn19073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn19253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	l = Fn19254(m, l0, 0, l1, l2, l3, l4, l5, l6)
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
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8988118, 131, 8474797)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 150, d, d)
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
	o = Fn19254(m, l0, 1, l1, l2, l3, l4, l5, l6)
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
func Fn19309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, p, q, r, b, d, s, e, t, h, i, u, j, v, w, x int32
	var y, k, f, z, l, A, B, C, D, n, E, o, c int32
	g = 0
	p = Fn19301(m, l0, l2, 13504, l3, l4)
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if k != 0 {
		l = k
		goto d
	}
	f = Fn15082(m)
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
	Fn15083(m, n)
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
	e = Fn15868(m, s)
	a = m.M
	t = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	h = Fn15868(m, t)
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
	B = Fn15085(m, l, A, l3)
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
func Fn19376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, p, q, r, b, d, s, e, t, h, i, u, j, v, w, x int32
	var y, k, f, z, l, A, B, C, D, n, E, o, c int32
	g = 0
	p = Fn19368(m, l0, l2, 13566, l3, l4)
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
	v = Fn19385(m, l0, l1, 0)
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
	f = Fn15082(m)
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
	Fn15083(m, n)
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
	e = Fn15868(m, s)
	a = m.M
	t = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	h = Fn15868(m, t)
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
	B = Fn15085(m, l, A, l3)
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
func Fn19508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn19509(m, l0, l1, l2, l3, b+16, g)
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
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	Fn15027(m, 8984821, 867, 8718245)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = 0
	Fn15028(m, 57, 237, f, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = c
		goto a
	}
b:
	return 0
d:
	n = Fn15092(m, e, b+16, b+12)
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
func Fn19513(m *base.Module, l0 int32) int32 {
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
	l = Fn15092(m, e, b+16, b+12)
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
	t = Fn19514(m, l0, q, r, b+16, s)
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
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	Fn15027(m, 8984821, 1171, 8718190)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	f = 0
	Fn15028(m, 57, 237, f, f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = c
		goto a
	}
b:
	return 0
}
func Fn19518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, p, q, r, b, d, s, e, t, h, i, u, j, v, w, x int32
	var y, z, k, f, A, l, B, C, D, E, n, F, o, c int32
	g = 0
	p = Fn19506(m, l0, l2, 13694, l3, l4)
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
	w = Fn19528(m, l0, l1, v)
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
	f = Fn15082(m)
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
	Fn15083(m, n)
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
	e = Fn15868(m, s)
	a = m.M
	t = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	h = Fn15868(m, t)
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
	C = Fn15085(m, l, B, l3)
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
func Fn19875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	d = Fn15906(m, l4, 8990345, 306)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	i = Fn19869(m, l0, d, l4, l5)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 8539875
	l = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l2, 2, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15908(m, d, 8990345, 318)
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
	Fn15908(m, d, 8990345, 310)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = c
	goto b
}
func Fn19877(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, d, e, c, f, t int32
	var u, g, v, h, w, x, y, z, A, B, C, D int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19876(m, i)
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
	n = Fn17145(m, k, l, b+12, b+16)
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
	r = Fn17145(m, p, q, b+4, b+8)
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
	Fn17138(m, b+20)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, x, 8985639, 62)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15910(m, z, A, 8985639, 63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15911(m, b, 28)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15908(m, b, 8985639, 73)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
e:
	t = Fn15087(m, f)
	a = m.M
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(c)+4))
		g = u
		goto f
	}
	h = 0
	goto g
}
func Fn19914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn19832(m, g, e, i, v, l0+32, int32(uint32(w)>>(uint(q)%32))&q, x)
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
func Fn19915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn19830(m, g, e, i, v, l0+32, c+12, int32(uint32(w)>>(uint(q)%32))&q, x)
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
func Fn20078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, o, g, p, c, q, d, h, r, e int32
	f = Fn20339(m, l0)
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
	h = Fn20355(m, l0, int32(uint32((d^base.I32_rotr(d, int32(16)))&-16711936)>>(uint(c)%32))^base.I32_rotr(d, c))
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
func Fn20174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[158]))))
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
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[158]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[158]))))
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
func Fn20189(m *base.Module, l0 int64) int32 {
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
	t = int32(*(*uint16)(unsafe.Add(u, uint32(base.I32_wrap_i64(g)&7<<1)+uint32(_consts[159]))))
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
func Fn20227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn19948(m, 9240249, b)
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
func Fn20308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, d, h, i, c, j, k, l int32
	e = m.G0
	b = e - 144
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if g == 0 {
		c = 9357320
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if d == 0 {
		c = 9299309
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + 3
	h = Fn19949(m, 100, b+32, 9299299, b+16)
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
	Fn19918(m, l1, 9006711, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 144
		return
	}
b:
	return
}
func Fn20594(m *base.Module, l0 int32, l1 int32) {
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
	Fn20594(m, l0, D)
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
func Fn20611(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14120
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14119
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14124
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
	n = Fn20528(m, b+4, i)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = p
		goto d
	}
	return
}
func Fn20746(m *base.Module, l0 int32) {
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
	Fn20746(m, z)
	a = m.M
	goto p
}
func Fn20760(m *base.Module, l0 int32, l1 int32) {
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
	Fn20744(m, k, i, p, 64)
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
func Fn20770(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn20527(m, l0, l1)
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
	n = Fn20718(m, 0, l1, f, -1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 1 < uint32(n) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn20153(m, g, f)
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
	if r != 14070 {
		goto b
	}
	return 1
f:
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(u)
	return 2
}
func Fn20913(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, i, c, e, j, k, l, b, n, o, p, q int32
	var r, s, d, f float64
	var t int64
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = Fn20107(m, g)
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
	s = Fn19936(m, c)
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
	Fn19989(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20918(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, j, c, e, k, d, l, n, o int32
	var p, q, b, g float64
	var r, f int64
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = Fn20107(m, h)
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
	q = Fn19936(m, c)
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
	Fn19987(m, d, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
}
func Fn20934(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn20991(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, c, j, d, k, l, n, o, e, p, q, r, f int32
	var s, t, u, v, w int32
	_, _ = q, t
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = Fn20981(m, l0, g, 1)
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
	c = Fn20981(m, l0, i, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	Fn20477(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
e:
	d = 0
	k = Fn20992(m, b, d, c, d, d)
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
	t = Fn19988(m, s, 9070346, -1, f, -1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	Fn20477(m, c)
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
	q = Fn19988(m, p, 8630351, -1, e, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
h:
	Fn20064(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	Fn20982(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21020(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn21021(m, l1)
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
func Fn21052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, h, l, n, i, o, p, g, b, q, c, r, d, e int32
	var s, j int64
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = Fn21053(m, l0)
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
	o = Fn19928(m)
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
	b = Fn19930(m, base.I64_extend_i32_u(g))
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
func Fn21105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[158]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[158]))))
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
	*(*int32)(unsafe.Add(a, uint32(l3))) = 14185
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
func Fn21167(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn21155(m, l0, l1)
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
	an = Fn21152(m, i, h+8)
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
func Fn21299(m *base.Module, l0 int32) int32 {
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
	f = Fn19982(m, b)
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
	o = Fn19983(m, c, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	Fn21300(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn21297(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
d:
	Fn19981(m, c, b)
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
func Fn21403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn21489(m *base.Module, l0 int32) {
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
	Fn21636(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = *(*int32)(unsafe.Add(a, _consts[160]))
	m.T0[j].(func(*base.Module, int32))(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = *(*int32)(unsafe.Add(a, _consts[160]))
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = *(*int32)(unsafe.Add(a, _consts[160]))
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	t = *(*int32)(unsafe.Add(a, _consts[160]))
	m.T0[t].(func(*base.Module, int32))(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[160]))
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
func Fn21493(m *base.Module) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[161]))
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
	Fn21547(m, b+128, 23, 14623, 14624, 14814)
	a = m.M
	d = Fn21536(m)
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
	Fn21494(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	goto e
}
func Fn21510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn21393(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
	q = Fn21865(m, l1, l2, c, 2, 1)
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
	o = Fn21865(m, l1, l2, c, 1, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = o
	goto b
g:
	l = Fn21865(m, l1, l2, c, 2, 1)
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
func Fn21511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn21535(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	n = Fn28022(m, b)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	d = Fn28022(m, c)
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[162]))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[162]))))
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[162]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[162]))))
	l = base.B2i32(H == J)
c:
	if l == 0 {
		goto a
	}
	Fn21636(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[160]))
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
func Fn21560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[161]))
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
	Fn21636(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[160]))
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
func Fn21812(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[163]))
	if k <= 0 {
		goto a
	}
c:
	f = 2
	l = *(*int32)(unsafe.Add(a, uint32(c<<(uint(f)%32))+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(d<<(uint(f)%32))+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn21526(m, l0, 9006936, b)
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
	j = *(*int32)(unsafe.Add(a, _consts[163]))
	if 0 < j {
		goto c
	}
	goto a
d:
	return
}
func Fn21991(m *base.Module, l0 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[160]))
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
func Fn22083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, c, l, n, h, f, o, g, p, q, b, e, r, s, i int32
	var d, t, u int32
	j = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	l = Fn15869(m, 6)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 9079843
	h = l2 - 2
	f = Fn21683(m, l1, l2, 8562068, c)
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
	Fn15022(m, l0, b, e)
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
	i = 8590050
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
	i = 8590163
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
func Fn22126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	e = Fn22125(m, l0, l1, d, d, b+15)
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
func Fn22386(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn22384(m, l0, b)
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
func Fn22468(m *base.Module, l0 int32) {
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
func Fn22499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22630(m *base.Module, l0 int32) int32 {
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
	v = Fn22631(m, l0, b)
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
func Fn22784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	b = Fn22789(m, l0, f, 128)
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
func Fn22785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	b = Fn22789(m, l0, f, 128)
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
func Fn22833(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn22836(m, l0, i)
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
	Fn22837(m, l0, b+212, int32(uint32(q)>>(uint(o)%32))&1)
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
func Fn22960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn26561(m, 25705332)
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
	Fn24990(m, 11, 15620)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn25472(m, 8)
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
	w = *(*int32)(unsafe.Add(a, _consts[165]))
	Fn27846(m, w)
	a = m.M
	h = g
	goto e
a:
	return 0
b:
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = Fn26443(m, t, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23888880
	n = Fn26435(m, 15621, 15622, 0, 32, l2)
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
func Fn22961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, c, g, b, h, i, j, k, l, n, o, d, p, q, r int32
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e <= 0 {
		goto d
	}
e:
	return
d:
	Fn26561(m, 25705332)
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
	Fn24990(m, 11, 15620)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = Fn25472(m, 8)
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
	r = *(*int32)(unsafe.Add(a, _consts[165]))
	Fn27846(m, r)
	a = m.M
	goto e
a:
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn26450(m, p, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23888880
	i = Fn26435(m, 15621, 15622, 0, 32, l3)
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
func Fn23149(m *base.Module, l0 int32, l1 int32) {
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
	Fn23104(m, f, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn23113(m, l0, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	b = Fn25472(m, 20)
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
	Fn23103(m, b, l1)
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
func Fn23496(m *base.Module, l0 int32, l1 int32) {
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
	Fn24939(m, k)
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
	Fn24939(m, b)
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
	Fn24939(m, i)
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
	Fn25474(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23737(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, i, j, k, l, b, e, f, d, n, o, p, q int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23911988
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23911964
	c = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if c != 0 {
		goto d
	}
e:
	Fn23652(m, l0+24)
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
	Fn24939(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	d = f<<6 + b + -64
i:
	n = Fn26714(m, d)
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
func Fn23738(m *base.Module, l0 int32) {
	a := m.M
	var g, h, c, i, j, k, l, b, e, f, d, n, o, p, q, r int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23911988
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23911964
	c = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if c != 0 {
		goto d
	}
e:
	Fn23652(m, l0+24)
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
	Fn24939(m, l0)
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
	Fn24939(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	d = f<<6 + b + -64
i:
	n = Fn26714(m, d)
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
func Fn23897(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn23997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		l = 9357320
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
	o = Fn25594(m, f+h, n, g, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = Fn23984(m, o, 1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn25590(m, o)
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
	b = Fn25472(m, 20)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23917484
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
	k = 9357320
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
func Fn24049(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _, _, _, _, _, _, _, _, _ = e, g, i, k, n, p, r, t, v, x, z, B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23918136
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+792)))
	if b != 0 {
		goto b
	}
c:
	e = Fn26714(m, l0+720)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn26714(m, l0+656)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn26714(m, l0+592)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn26714(m, l0+528)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26714(m, l0+464)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26714(m, l0+400)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn26714(m, l0+336)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn26714(m, l0+272)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26714(m, l0+208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26714(m, l0+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26714(m, l0+76)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn26714(m, l0+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return l0
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	Fn25474(m, c)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto c
	}
a:
	return 0
}
func Fn24061(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn23254(m, l1, math.Float64frombits(uint64(0x8000000000000000)))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
d:
	Fn23254(m, l1, math.Float64frombits(uint64(0x7ff8000000000000)))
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
	Fn23254(m, l1, math.Float64frombits(uint64(0x7ff0000000000000)))
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return
f:
	Fn23254(m, l1, math.Float64frombits(uint64(0xfff0000000000000)))
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
b:
	c = Fn25472(m, 64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
c:
	Fn23262(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
g:
	k = Fn23599(m, c, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24191(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn24201(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn24206(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn24348(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23930492
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	Fn24349(m, l0, l1, c+12)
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
func Fn24376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn25592(m, b+12)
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
	d = Fn25002(m, c, l3)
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
	Fn26018(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = g
e:
	A = Fn25590(m, c)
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
	x = Fn24568(m, f, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
	goto f
c:
	f = Fn25472(m, 64)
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
func Fn24494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[166]))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+y<<1)+uint32(_consts[167]))))
	e = b&31 + z<<2
c:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[167]))))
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
	w = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[167]))))
	e = b&31 + w<<2
	goto c
o:
	if uint32(b) < 56320 {
		goto r
	}
	o = 0
s:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+o)+uint32(_consts[167]))))
	e = b&31 + x<<2
	goto c
r:
	o = 640
	goto s
d:
	Fn26775(m, l2, p, l0+128, 768)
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
func Fn24545(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23935776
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
	Fn25474(m, n)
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
	s = Fn25590(m, l0+232)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26714(m, l0+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26714(m, l0+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn23053(m, l0)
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
	j = Fn26020(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn24939(m, j)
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
func Fn24589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = Fn24590(m, l0, d, h, f, j, l3)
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
func Fn24642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, g, h, i, j, k, l, n, e, f, b, o, c int32
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < g {
		goto a
	}
	Fn26561(m, 25706724)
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
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	Fn27846(m, k)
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
	Fn24639(m, l0, l4)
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
func Fn24709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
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
	K = Fn26940(m, o+l1<<1, u-l1, q, w, x, c+8, c+4, c+12)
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
	Fn22892(m, l4, 2, k*3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	C = l1 + s
t:
	S = Fn26714(m, e)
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
func Fn24745(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = Fn26618(m, l1, l)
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
func Fn24763(m *base.Module, l0 int32, l1 int32) int32 {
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
					A = Fn28009(m, n, l, d<<1)
					a = m.M
					b = base.B2i32(base.B2i32(A == 0) != 0)
				}
			}
		}
	}
	return b & 1
}
func Fn24933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, i, d, j, k, c, e, f, l, n int32
	g = m.G0
	b = g - 16
	m.G0 = b
	Fn26696(m, l3)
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
	d = Fn24934(m, l1, b+12)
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
	Fn26706(m, l3, 1, b+8, -1)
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
func Fn24964(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	au = Fn23349(m, base.I32_trunc_sat_f64_s(H), u+14, t)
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
	bt = Fn23347(m, b, Q, e)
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
	bx = Fn23347(m, c, af, f)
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
	aK = int32(*(*int8)(unsafe.Add(a, uint32(x+(aH+23898864)))))
	bs = Fn23347(m, b, L, aK)
	a = m.M
	j = 1
	r = base.F64_add(base.F64_convert_i32_s(w*O+O), base.F64_convert_i64_s(bs))
	goto g
n:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	bq = Fn23347(m, b, aC, aE)
	a = m.M
	ap = base.F64_convert_i64_s(bq)
	goto D
ab:
	N = 7
	br = Fn23347(m, b, L, 1)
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
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(D+(a5+23898864)))))
	bw = Fn23347(m, c, ab, a8)
	a = m.M
	o = 1
	s = base.F64_add(base.F64_convert_i32_s(C*ad+ad), base.F64_convert_i64_s(bw))
	goto h
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	bu = Fn23347(m, c, a0, a2)
	a = m.M
	aq = base.F64_convert_i64_s(bu)
	goto Y
ae:
	ac = 7
	bv = Fn23347(m, c, ab, 1)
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
func Fn24965(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	au = Fn23349(m, base.I32_trunc_sat_f64_s(H), u+14, t)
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
	bt = Fn23347(m, b, Q, e)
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
	bx = Fn23347(m, c, af, f)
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
	aK = int32(*(*int8)(unsafe.Add(a, uint32(x+(aH+23898864)))))
	bs = Fn23347(m, b, L, aK)
	a = m.M
	j = 1
	r = base.F64_add(base.F64_convert_i32_s(w*O+O), base.F64_convert_i64_s(bs))
	goto g
n:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	bq = Fn23347(m, b, aC, aE)
	a = m.M
	ap = base.F64_convert_i64_s(bq)
	goto D
ab:
	N = 7
	br = Fn23347(m, b, L, 1)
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
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(D+(a5+23898864)))))
	bw = Fn23347(m, c, ab, a8)
	a = m.M
	o = 1
	s = base.F64_add(base.F64_convert_i32_s(C*ad+ad), base.F64_convert_i64_s(bw))
	goto h
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	bu = Fn23347(m, c, a0, a2)
	a = m.M
	aq = base.F64_convert_i64_s(bu)
	goto Y
ae:
	ac = 7
	bv = Fn23347(m, c, ab, 1)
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
func Fn24978(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn25063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn12170(m, l0, 23917656, 23894368, 0)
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
	Fn26969(m, d, k, b)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	h = B
b:
	C = Fn26973(m, h, l3, b, l4)
	a = m.M
	p = C
	goto n
p:
	k = n + 10
	goto q
}
func Fn25064(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if o != 23936248 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	b = c + 16
	i = int32(uint32(l2) >> 31)
	p = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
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
	k = Fn24611(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	if k == 0 {
		goto n
	}
o:
	x = Fn26714(m, b)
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
	t = Fn26959(m, f)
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
func Fn25121(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn25177(m *base.Module, l0 int32) {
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
	Fn24939(m, l0)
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
func Fn25279(m *base.Module, l0 int32) {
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
	r = Fn28009(m, j, i, c<<1)
	a = m.M
	if r == 0 {
		goto b
	}
a:
	s = Fn26720(m, b, l0+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(base.B2i32(u != 0))
	Fn25280(m, l0)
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
func Fn25439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn25480(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn25528(m *base.Module) int32 {
	a := m.M
	var b, h, i, j, c, d, k, l, n, e, f, o, p, q, g, r int32
	var s int32
	b = *(*int32)(unsafe.Add(a, _consts[169]))
	if b != 0 {
		goto c
	}
d:
	c = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = c
	*(*int32)(unsafe.Add(a, _consts[169])) = c
	d = *(*int32)(unsafe.Add(a, _consts[171]))
	if d != 0 {
		goto e
	}
f:
	e = 0
	*(*int32)(unsafe.Add(a, _consts[172])) = e
	*(*int32)(unsafe.Add(a, _consts[171])) = e
	f = *(*int32)(unsafe.Add(a, _consts[173]))
	if f != 0 {
		goto g
	}
b:
	g = 0
	*(*int32)(unsafe.Add(a, _consts[174])) = g
	*(*int32)(unsafe.Add(a, _consts[173])) = g
	r = *(*int32)(unsafe.Add(a, _consts[175]))
	Fn26438(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = 0
	return 1
c:
	h = Fn25686(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24939(m, h)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto d
	}
a:
	return 0
e:
	k = Fn25686(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn24939(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto f
g:
	o = Fn25686(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn24939(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25650(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, z, A, L, N, n, o, B, p, C, D, O, d, q, r, s int32
	var an, P, Q, R, S, e, T, E, U, V, ao, W, h, i, F, X int32
	var t, u, G, v, H, I, Y, f, w, x, y, ap, Z, aa, ab, ac int32
	var g, ad, J, ae, af, aq, ag, j, k, ah, ai, b, ar, c, as, at int32
	var au, aj, ak, al, av, l, am int32
	K = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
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
	aq = Fn25425(m, l0, af, ae, G)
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
	z = 9357321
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
	ao = Fn25425(m, l0, V, U, B)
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
func Fn25665(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23953792
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= c {
		goto a
	}
b:
	return l0
a:
	b = Fn25472(m, 524)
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
func Fn25700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, c, j, k, l, d, n, e, f, o, p, q, r, s int32
	var g int32
	_ = o
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn25759(m, i, l1, b+24, b+20)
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
	Fn26706(m, l2, 0, b+16, q)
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
	o = Fn26711(m, l2, d, f, b+24, 0, j)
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
func Fn25718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn25764(m, n, d, d+i<<1, o, b+12)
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
func Fn25754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	x = Fn25737(m, b+12, q, l5)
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
	z = Fn25753(m, l0, l1, l2, b+12, l5)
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
func Fn25775(m *base.Module, l0 int32) int32 {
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
	o = int32(*(*uint8)(unsafe.Add(d, uint32(e)+uint32(_consts[177]))))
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
func Fn25811(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24039112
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
	o = Fn26607(m, l0+460)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26607(m, l0+308)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn26607(m, l0+156)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24038436
	u = Fn26607(m, l0+4)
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
	Fn26438(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25856(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn21858(m, f+4)
	a = m.M
	n = Fn26992(m, l0+112, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24041052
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
func Fn25994(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, c, b, g, h, i, j, k, l, n, o, p, q, r, e int32
	d = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	b = Fn25472(m, 144)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b))) = 24330032
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 24043432
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	j = Fn27066(m, b+116, 15819, 0, c+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn25952(m, l, j, c+12)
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
func Fn26037(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26059(m *base.Module, l0 int32, l1 int32) {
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
func Fn26060(m *base.Module, l0 int32, l1 int32) {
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
func Fn26156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn26151(m, l0, c+10, e)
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
func Fn26157(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn26151(m, l0, b+10, f)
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
func Fn26340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn26506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	q = Fn25585(m)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 23950668
	if h < l2 {
		goto h
	}
	j = h
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	t = Fn28022(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	e = 0
	Fn26497(m, b+8, e, e, c, e, e, l3)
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
func Fn26511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = Fn25585(m)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 23950668
	if g < l2 {
		goto h
	}
	i = g
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	s = Fn28022(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn26507(m, b+8, c, 1, l3)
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
func Fn26535(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, r, e, b, f, k, s, l, t, u, g, n, o, v, h int32
	var c, p, w, x, y, q, d int32
	i = 45
	j = Fn28014(m, l0, i)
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
	w = Fn28022(m, c)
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
	o = Fn28014(m, g, n)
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
	s = Fn28022(m, b)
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
func Fn26555(m *base.Module, l0 int32) {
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
	u = Fn28033(m, b, e, 0)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v == e {
		goto c
	}
	goto a
	goto a
}
func Fn26621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn26736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn26834(m *base.Module, l0 int32) {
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
	Fn25474(m, c)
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
	Fn25474(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	return
e:
	Fn26561(m, 25711268)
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
	j = *(*int32)(unsafe.Add(a, _consts[178]))
	Fn27846(m, j)
	a = m.M
	goto f
a:
	return
g:
	Fn25474(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn26991(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26994(m *base.Module, l0 int32) {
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
	Fn25474(m, l0)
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
	Fn25474(m, o)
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
func Fn26998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn26993(m, l0, 64, l2)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24330568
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
func Fn27205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, e, j, k, l, n, o, c, p, q, f, r, s, g, d int32
	var h int64
	i = m.G0
	b = i - 48
	m.G0 = b
	e = -1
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
	c = Fn27177(m, l0, o, l2, l3, b+12, 0, b+16, 2)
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
	Fn27143(m, c)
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
	Fn27228(m, l0, 8845599, 0)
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
func Fn27330(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27425(m *base.Module, l0 int32, l1 int32) {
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
	H = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, _consts[183]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, _consts[184]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, _consts[185]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, _consts[186]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn27422(m, b, l1, 32)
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
			base.MemoryCopy(m, r, int32(24424480), s)
		} else {
		}
		Fn27423(m, b, g, f, f+640)
		a = m.M
		base.MemoryFill(m, g, int32(0), int32(112))
	} else {
		t = 112 - h
		if t == 0 {
		} else {
			base.MemoryCopy(m, r, int32(24424480), t)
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
	Fn27423(m, b, g, f, f+640)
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
	Fn27550(m, f, v)
	a = m.M
	Fn27550(m, b, 208)
	a = m.M
	m.G0 = f + v
	m.G0 = b + 208
	return
}
func Fn27524(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32) int32 {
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
func Fn27554(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn27629(m *base.Module, l0 int32) int32 {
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
	Fn28045(m, k)
	b = m.M
	Fn28045(m, a)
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
func Fn27675(m *base.Module, l0 int32) {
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
				Fn28045(m, l)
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
		Fn28045(m, n)
		a = m.M
		o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn28045(m, o)
		a = m.M
		Fn28045(m, l0)
		a = m.M
	} else {
	}
	return
}
func Fn27685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn13358(m, h, 2)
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
	l = Fn13348(m, h, k<<2&4)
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
func Fn27723(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn27723(m, g, l1)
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
	i = Fn27692(m, h)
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
	x = Fn27676(m, l0, l1, 64, 3)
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
func Fn27829(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, o, g, h, i, j, c, b, p, q, r, k, d, l, n, e int32
	_ = q
	f = -1
	o = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if o != 0 {
		e = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[188]))
	if g == 0 {
		goto c
	}
	i = g
d:
	j = *(*int32)(unsafe.Add(a, _consts[189]))
	if j == 32 {
		goto e
	}
	k = i
	d = j
f:
	*(*int32)(unsafe.Add(a, _consts[189])) = d + 1
	l = k + d<<2
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l+132))) = n
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l0
	e = n
b:
	return e
c:
	h = 25711612
	*(*int32)(unsafe.Add(a, _consts[188])) = h
	i = h
	goto d
e:
	c = base.I32_wrap_i64(base.I64_extend_i32_u(int32(260)) * base.I64_extend_i32_u(int32(1)))
	b = Fn28044(m, c)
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
	q = 25711600
	r = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, _consts[188])) = b
	k = b
	d = 0
	goto f
}
func Fn27839(m *base.Module, l0 int32, l1 int32) {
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
func Fn27848(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[190])))
	if z != 0 {
		goto l
	}
	A = 9130494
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
	H = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[190])))
	if H != 0 {
		goto o
	}
	I = 9130494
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
	ad = Fn27984(m, l1, 26, 9327231, b)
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
	R = *(*int32)(unsafe.Add(a, _consts[190]))
	if R != 0 {
		goto s
	}
	x = 9090212
t:
	s = x
	goto f
s:
	x = 9165880
	goto t
e:
	g = 9357320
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
	U = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[190])))
	V = Fn27883(m, l, U)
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
	k = 24601536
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
	k = 24601216
	goto c
u:
	if 1 < uint32(e) {
		c = g
		goto a
	}
	k = 24601204
	goto c
y:
	q = k
	B = e
A:
	S = Fn28022(m, q)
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
	X = *(*int32)(unsafe.Add(a, _consts[190]))
	if X != 0 {
		goto B
	}
	F = 9090212
C:
	w = F
	goto h
B:
	F = 9165880
	goto C
g:
	h = 9357320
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
	aa = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[190])))
	ab = Fn27883(m, o, aa)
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
	n = 24601536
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
	n = 24601216
	goto d
D:
	if 1 < uint32(f) {
		d = h
		goto b
	}
	n = 24601204
	goto d
H:
	u = n
	J = f
J:
	Y = Fn28022(m, u)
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
func Fn27896(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var a, c, b float64
	a = base.F64_mul(l0, l0)
	c = base.F64_add(base.F64_mul(base.F64_mul(a, base.F64_mul(a, a)), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))
	b = base.F64_mul(l0, a)
	if l2 == 0 {
		return base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(a, c), float64(-0.16666666666666632))), l0)
	}
	return base.F64_sub(l0, base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(l1, float64(0.5)), base.F64_mul(b, c))), l1), base.F64_mul(b, float64(0.16666666666666632))))
}
func Fn27908(m *base.Module, l0 float64, l1 int32) float64 {
	a := m.M
	var n, o, g, c, p, q, h, d, r, s, t, u int32
	var i, j int64
	var b, v, k, e, l, f float64
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto c
	}
	i = base.I64_reinterpret_f64(l0)
	g = 2047
	c = base.I32_wrap_i64(int64(uint64(i)>>52)) & g
	if c != g {
		goto d
	}
	l = l0
e:
	f = l
a:
	u = m.G0
	m.G0 = u + 32
	return f
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = c - 1022
		l = base.F64_reinterpret_i64(i&-9218868437227405313 | 4602678819172646912)
		goto e
	}
	if base.F64_eq(l0, float64(0)) != 0 {
		goto f
	}
	b = base.F64_mul(l0, float64(1.8446744073709552e+19))
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto g
	}
	j = base.I64_reinterpret_f64(b)
	h = 2047
	d = base.I32_wrap_i64(int64(uint64(j)>>52)) & h
	if d != h {
		goto h
	}
	k = b
i:
	e = k
b:
	s = m.G0
	m.G0 = s + 32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + -64
	f = e
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	f = l0
	goto a
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = d - 1022
		k = base.F64_reinterpret_i64(j&-9218868437227405313 | 4602678819172646912)
		goto i
	}
	if base.F64_eq(b, float64(0)) == 0 {
		v = Fn27908(m, base.F64_mul(b, float64(1.8446744073709552e+19)), l1)
		a = m.M
		r = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = r + -64
		e = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	e = b
	goto b
}
func Fn27917(m *base.Module, l0 float64) float64 {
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
