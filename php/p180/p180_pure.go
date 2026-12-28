//go:build !arm64 && !amd64

package p180

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p179"
	"math"
	"unsafe"
)

func Fn82(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, f, v, w, g, x, y, z, A, h, c, d, i, B, C int32
	var D, E, F, G, b, H, I, J, K, e, j, k, l, n, o int32
	var p, q, r, s int64
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t != 8 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u != 8 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+96))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+96))
	if w == y {
		goto c
	}
b:
	z = Fn11582(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
c:
	h = f - 8
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c != 0 {
		goto d
	}
e:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn11869(m, B, 8491762, 0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return 1
	}
a:
	return 0
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if D == 0 {
		goto g
	}
	b = i
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if H == 0 {
		goto i
	}
	e = b
j:
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int64)(unsafe.Add(a, uint32(j)+176))
	q = *(*int64)(unsafe.Add(a, uint32(e)+176))
	if p == q {
		goto k
	}
	if p < q {
		goto l
	}
	l = 1
m:
	n = l
n:
	o = n
o:
	return o
d:
	d = g - 8
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 0 {
		goto f
	}
	goto e
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn338(m, c, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	b = G
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn338(m, b, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	e = K
	goto j
k:
	r = *(*int64)(unsafe.Add(a, uint32(j)+48))
	s = *(*int64)(unsafe.Add(a, uint32(e)+48))
	if r == s {
		n = 0
		goto n
	}
	if r < s {
		goto p
	}
	k = 1
q:
	o = k
	goto o
p:
	k = -1
	goto q
l:
	l = -1
	goto m
}
func Fn146(m *base.Module, l0 int32) {
	a := m.M
	var h, b, i, c, d, e, f, g, j, k, l, n, o, p int32
	h = m.G0
	b = h - 48
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if i != 1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn11869(m, o, 8583228, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	c = l0
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto e
	}
	if d == 2 {
		c = e
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn11869(m, g, 8583334, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn11869(m, g, 8583457, b+32)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
}
func Fn169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, d, j, k, l, n, o, p, q, r, c, s int32
	var e int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	if h == 8 {
		goto b
	}
	d = 0
c:
	j = Fn9561(m, g, d, 8556645, b)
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
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = Fn170(m, l, n, o, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
	e = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	e = 776
	goto g
}
func Fn201(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, k, b, l, n, f, o, c, d, p, q, r, e, s int32
	var t, u, v, g, w, x int32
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)+56))
	f = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = Fn11250(m, f, 8808426, 13)
	a = m.M
	if c == 0 {
		goto a
	}
	d = Fn11250(m, f, 8816709, 8)
	a = m.M
	if d == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(q-4) < 4294967293 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = Fn27955(m, e+16)
	a = m.M
	if s != t {
		goto a
	}
	u = Fn198(m, b-24, e, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto c
	}
a:
	g = 0
	Fn11869(m, g, 8491567, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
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
		goto c
	}
b:
	return
}
func Fn248(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, c, k, l, n, o, b, g, p, q, r, e, h, s, i int32
	var t, u, v, j, w int32
	_ = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(f-24)))
	c = l0 + 72
	Fn11796(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f-28)))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	b = l
c:
	if b == o {
		goto b
	}
	if b == n {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		b = g
		goto c
	}
b:
	p = Fn9569(m, c, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = r - 8
	h = Fn319(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	base.MemoryCopy(m, h, d, int32(224))
	i = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if i != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if j != 0 {
		goto f
	}
g:
	return c
a:
	return 0
d:
	t = Fn9494(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(v)+60)) = t
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = j
	goto g
}
func Fn384(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, b, n, o, p, c, q, r int32
	var s, t, u int32
	_ = e
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	e = Fn9569(m, l0, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn9595(m, l0, 8713665, 5, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn9595(m, l0, 8866045, 4, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn9595(m, l0, 8673505, 6, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn9597(m, l0, 8848424, 7, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn9597(m, l0, 8833270, 4, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn9595(m, l0, 8818335, 4, t)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return
	}
a:
	return
c:
	Fn9598(m, l0, 8848424, 7, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	Fn9598(m, l0, 8833270, 4, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, h, e, f, g, i, c, j, k, d, l int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == l1 {
		goto a
	}
	f = h - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f != 0 {
		goto b
	}
	if e != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto f
	}
g:
	Fn9438(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 0 {
		goto h
	}
	d = Fn9458(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto g
c:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j + 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	return
}
func Fn406(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var a, c, b, d, e int32
	if l1 == 0 {
		goto c
	}
	a = l0
	c = l1
d:
	b = int32(*(*uint8)(unsafe.Add(f, uint32(a))))
	switch b - 33 {
	case 0, 2, 3, 4, 5, 6, 9, 10, 12, 13, 61, 62, 63, 91, 93:
		goto a
	default:
	}
	if uint32((b-48)&255) < 10 {
		goto a
	}
	if uint32((b&223-65)&255) <= 25 {
		goto a
	}
	return 1
c:
	return 1
b:
	return 0
a:
	d = 1
	e = c - d
	if e != 0 {
		a = a + d
		c = e
		goto d
	}
	goto b
	goto b
}
func Fn495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, l, n, o, p, q, r, f, s, g, h, t, b, i, u, e int32
	var v, w, j, x, k, y, c int32
	d = 0
	if l2 != 6 {
		c = d
		goto b
	}
	if l3 == -2 {
		c = d
		goto b
	}
	l = Fn15609(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 6 {
		goto c
	}
d:
	q = Fn16400(m, l0, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if 0 < q {
		c = d
		goto b
	}
	f = Fn14949(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
f:
	k = 0
	Fn8924(m, k, 2, 8735812, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = -1
b:
	return c
a:
	return 0
c:
	o = Fn15609(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 912 {
		c = d
		goto b
	}
	goto d
e:
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	if g == 0 {
		goto g
	}
	b = g
h:
	i = f
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = base.I32_rem_s(u+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == e {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+e<<2))) = i
	j = Fn14949(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j != 0 {
		i = j
		goto i
	}
	goto f
g:
	h = Fn9514(m, 1, 72)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = h
	b = h
	goto h
j:
	w = base.I32_rem_s(base.I32_extend8_s(e+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto k
}
func Fn508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, d, e, f, o, g, p, c int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch i - 6 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
a:
	d = -1
	if l5 == 8 {
		c = d
		goto b
	}
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = l1 + e
	if l5 == e {
		goto f
	}
	f = 1
g:
	Fn8924(m, 0, f, 8881306, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	c = d
b:
	m.G0 = b + 16
	return c
c:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[6])) = p
	c = 0
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if l^1953723747|(n^28015) != 0 {
		goto a
	}
	g = 25526384
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l1+19)))
	if j^1634100580|(k^1953264993) != 0 {
		goto a
	}
	g = 25526380
	goto c
f:
	f = 2
	goto g
h:
	return 0
}
func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, c, d, l, e, i, f, n, g, o, p, q, h, r, s, t int32
	var j, u, v, b int32
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	d = 1
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	e = Fn15808(m, l0+24, l)
	a = m.M
	if e == 0 {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i == 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if f == 0 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if n == 0 {
		b = d
		goto a
	}
	g = 0
	o = Fn585(m, e, f+24, l1, l2, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		b = g
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q != 1 {
		goto c
	}
d:
	b = 1
a:
	m.G0 = c + 16
	return b
b:
	return 0
c:
	h = Fn413(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = Fn586(m, l0, h+16, t, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	Fn11796(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if j == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	goto d
e:
	Fn11796(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = g
	goto a
}
func Fn700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, d, e, f, k, l, g, n, b, c, o, h, p, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-68)))
	if e == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d-72))))
	if l == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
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
	f = 0
	Fn11869(m, f, 8915167, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
d:
	g = Fn19928(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = Fn27955(m, g)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(p)
	return
e:
	base.MemoryCopy(m, h, g, b)
	goto f
}
func Fn768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, n, o, p, d, q, e, f, r, g, h, c, s int32
	var t, u, v, w, i int32
	_ = v
	j = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(j)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 23
	n = Fn9560(m, l, 8989352, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto b
	}
c:
	m.G0 = b + 32
	return
a:
	return
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	if p != 0 {
		goto d
	}
	d = 8
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	if e == 0 {
		goto f
	}
	g = e
g:
	h = 0
	c = Fn812(m, h, q, 8990680, d, h, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	i = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto c
d:
	d = 9
	goto e
f:
	f = Fn9266(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = f
	g = f
	goto g
h:
	t = Fn9251(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn9230(m, c, 3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	i = 4
	goto i
}
func Fn799(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k int32
	c = m.G0
	b = c - 80
	m.G0 = b
	Fn7596(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8447448
	Fn7598(m, 2, b - -64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9214088
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8602601
	Fn7598(m, 2, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8790818
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8599527
	Fn7598(m, 2, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9195003
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8670784
	Fn7598(m, 2, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9195003
	*(*int32)(unsafe.Add(a, uint32(b))) = 8670801
	Fn7598(m, 2, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9028(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
}
func Fn831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, d, l, e, f, n, o, g, p, c, q, r, h int32
	var s, t, u, v, w, x, y int32
	_, _ = u, x
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn11536(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn11278(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = l0 - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto b
	}
	c = f
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	h = 262
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+92))
	u = Fn11285(m, d, t, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	w = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = Fn11292(m, d, 8840876, 5, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 16
		return d
	}
a:
	return 0
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	o = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	g = Fn896(m, n, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	c = g
	goto c
d:
	h = 6
	goto e
}
func Fn956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var a, d, e, f, g, h, i, b, t, j, k, l, n, o, p, u int32
	var q, r, s int32
	a = 0
	if 3758128430 <= uint32(l0-536838867) {
		d = l0<<2 + 128179
		e = 146097
		f = base.I32_div_u_s(d, e)
		g = d - f*e | 3
		h = 1461
		i = base.I32_div_u_s(g, h)
		b = g - i*h
		t = base.B2i32(1223 < uint32(b))
		j = i + f*100 + t
		if uint32(j) < 4801 {
			k = -4801
		} else {
			k = -4800
		}
		l = 2
		n = int32(uint32(b)>>(uint(l)%32))*5 + l
		o = base.I32_div_u_s(n&65535, int32(153))
		if 1223 < uint32(b) {
			p = -9
		} else {
			p = 3
		}
		u = base.I32_div_u_s((n-o*153)&255, int32(5))
		q = k + j
		r = o + p
		s = u + 1
	} else {
		q = a
		r = a
		s = a
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = q
	*(*int32)(unsafe.Add(c, uint32(l2))) = r
	*(*int32)(unsafe.Add(c, uint32(l3))) = s
	return
}
func Fn1075(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, d, i, j, e, t, f, k, u, v, w int32
	var l, x, y, c, g, n, z, h, A, B int32
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	q = Fn9560(m, p, 8495951, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d == 0 {
		goto f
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = base.B2i32(t&255 != 0)
c:
	k = f
g:
	if k != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = Fn12423(m, 0, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l == 0 {
		goto i
	}
	c = s - 16
	g = 0
	if c == g {
		h = g
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		h = g
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	h = z
d:
	if h != 0 {
		goto j
	}
e:
	Fn392(m, c, l, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
f:
	k = -1
	goto g
h:
	Fn1201(m, 5, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	Fn1201(m, 11, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	Fn397(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, n, b, o, g, p, h, q, r, i, j, c, d, s, k int32
	var l int32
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
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	b = n
a:
	if b == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if p != 2 {
		goto b
	}
	h = Fn1361(m, b, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r&64 != 0 {
		goto e
	}
	i = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	return 0
d:
	Fn1201(m, 11, 1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return -1
	}
c:
	return 0
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = Fn27955(m, j)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(l)
	return l
e:
	i = 6
	goto f
g:
	base.MemoryCopy(m, k, j, c)
	goto h
}
func Fn1080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, l, b, n, o, p, q, c, h, i, r, f, j, d, s int32
	var k, t, u, v, w, x, y, z, A, B int32
	_ = y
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
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o == 2 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1555(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if t != 2 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = Fn12435(m, u, d+16, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn12447(m, b, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
d:
	Fn1201(m, 11, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return -1
	}
a:
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn12556(m, p, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = 2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if r == i {
		goto i
	}
	f = 3
j:
	if uint32(f) < uint32(h) {
		goto k
	}
	j = f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	goto h
i:
	f = i
	goto j
k:
	j = h
	goto l
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn12474(m, b, d+16, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
}
func Fn1105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, e, g, n, d, o, f, b, c, p, h, i int32
	j = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if j != 0 {
		goto c
	}
	Fn11863(m, 8192, 8911665, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	if l != 0 {
		return -1
	}
c:
	e = 0
	if l0 == e {
		d = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	d = n
b:
	if d == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
a:
	return 0
d:
	Fn1201(m, 11, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return -1
e:
	b = Fn27955(m, f)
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
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(i)
	return i
f:
	base.MemoryCopy(m, h, f, b)
	goto g
}
func Fn1148(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, e, p, q, r, f, b, g, s, h, t, u, i, c, j int32
	var v, k, w, x, l, n int32
	_, _, _ = p, t, w
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if f == 0 {
		goto a
	}
	b = f
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n != 0 {
		b = n
		goto e
	}
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = o + 1
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = Fn395(m, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
		goto d
	}
b:
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = s + 1
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = Fn395(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	goto g
h:
	c = i
j:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 0 {
		goto k
	}
l:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if l != 0 {
		c = l
		goto j
	}
	goto i
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = v + 1
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	w = Fn395(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l1
	goto l
}
func Fn1221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, c, d, e, n, o, p, f, q, r, g, s int32
	var t, u, v, h int32
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	k = Fn9560(m, j, 8580241, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = c - 16
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = Fn1218(m, d, f, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c-12)))
	u = Fn1222(m, f, g, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto e
	}
	h = 2
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = b + 32
	return
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	Fn11869(m, 0, 9034556, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	h = 3
	goto f
}
func Fn1272(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn12456(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	b = Fn27955(m, e)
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
	i = c + 16
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b+i))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	s = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn1201(m, 11, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = -1
		goto c
	}
a:
	return 0
f:
	Fn1201(m, 11, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = -1
	goto c
g:
	base.MemoryCopy(m, i, e, b)
	goto h
}
func Fn1295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, f, c, g, p, d, q, e, r, s, t int32
	var u, v, h, w, i, x, y, z, A, B int32
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9164328
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	l = Fn9560(m, k, 8623632, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = 0
	if f == c {
		d = c
		goto c
	}
	g = Fn2989(m, 20864784, o, f)
	a = m.M
	if g == 0 {
		d = c
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = p
c:
	if d == 0 {
		goto d
	}
	e = Fn1563(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	Fn1201(m, 11, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	Fn9533(m, 1, 8762013, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = Fn12622(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = t
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	h = Fn1540(m, l1, v, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 9927344
	x = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(x)
	y = Fn1566(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	goto b
}
func Fn1342(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, b, i, f, j, c, k, l, n, g, o, p, d int32
	var q, r, s int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	b = Fn9462(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 120259084288
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(f)
	q = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	c = Fn1343(m, l0, f, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if l&64 != 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		d = c
		goto a
	}
	Fn9438(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = p
a:
	return d
b:
	return 0
}
func Fn1379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, l, b, n, h, i, f, c, d, o, j, k int32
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
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f == 0 {
		goto a
	}
	c = Fn27955(m, f)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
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
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(k)
	return k
c:
	Fn1201(m, 11, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return -1
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
e:
	base.MemoryCopy(m, j, f, c)
	goto f
}
func Fn1384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, f, h, l, b, n, o, e, p, c, d, q, i, r, s int32
	var t, g, u int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto d
	}
	f = 0
	if l0 == f {
		b = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		b = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	b = l
b:
	if b == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = Fn12472(m, o, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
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
	Fn1201(m, 11, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = -1
		goto c
	}
a:
	return 0
f:
	c = Fn27955(m, e)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[s].(func(*base.Module, int32))(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	goto c
g:
	base.MemoryCopy(m, i, e, c)
	goto h
}
func Fn1501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, y, l, b, z, n, o, A, B, g, h, C, p, i, q, c int32
	var d, D, r, E, F, s, j, t, k, e, G, f, H, u, I, J int32
	var K, v, L, N, w, O int32
	_ = A
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto g
	}
	l = l0 - 8
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if z != b {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if n != 0 {
		u = n
		goto h
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto i
	}
	g = o
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h+(C|g)<<2)))
	if p == -1 {
		goto k
	}
	i = p + h
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if q == l1 {
		k = i
		goto d
	}
	c = i
	d = q
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D != g {
		goto a
	}
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != E {
		goto a
	}
	F = Fn27942(m, d+16, l1+16, r)
	a = m.M
	if F == 0 {
		k = c
		goto d
	}
a:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == -1 {
		goto m
	}
	j = s + h
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t != l1 {
		c = j
		d = t
		goto l
	}
	k = j
d:
	e = k
e:
	if e != 0 {
		goto n
	}
	f = 0
o:
	if l3 != 0 {
		goto p
	}
q:
	if f == 0 {
		goto b
	}
	u = f
h:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0-16, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if J != 0 {
		goto r
	}
	v = l4
s:
	w = v
t:
	O = m.G0
	m.G0 = O + 32
	return w
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = Fn11550(m, l0, l1, l2, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	w = L
	goto t
i:
	A = Fn11765(m, l1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = B
	goto j
k:
	e = 0
	goto e
m:
	e = 0
	goto e
n:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	f = G
	goto o
p:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = H
	goto q
f:
	return 0
r:
	v = 25636024
	goto s
}
func Fn1519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, j, e, k, l, n, d, o, p, q, r, s, f, t int32
	var g, u, v, w, c int32
	h = m.G0
	b = h - 32
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l == 10 {
		goto d
	}
	d = l1
e:
	o = Fn1537(m, d, b+28)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f < 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+36))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, g, f, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = l3
b:
	m.G0 = b + 32
	return c
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	e = 0
	Fn11869(m, e, 8480405, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = e
		goto b
	}
a:
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = n + 8
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn1446(m, q, r, 0, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = l3
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483647
	Fn11873(m, 8958312, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn1622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, i, j, k, l, e, d, n, f, o, p, q, r, s, t int32
	var u, v, w, g, x, y, b int32
	c = -1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn12618(m, l0, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		b = c
		goto b
	}
	k = Fn12586(m, l0, 2, 9284093)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		b = c
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto d
	}
e:
	x = Fn12586(m, l0, 1, 9286291)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = x
b:
	return b
a:
	return 0
d:
	d = e
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch n - 3 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g != 0 {
		d = g
		goto f
	}
	goto e
h:
	q = Fn12586(m, l0, 1, 9272114)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		b = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = Fn1621(m, l0, s, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		b = c
		goto b
	}
	v = Fn12586(m, l0, 1, 9156674)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v < 0 {
		b = c
		goto b
	}
	goto c
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if f == 0 {
		goto c
	}
	o = Fn1621(m, l0, f, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= o {
		goto c
	}
	b = c
	goto b
}
func Fn1623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, h, i, f, j, k, g, l, e, d, n, o, p, q int32
	_ = p
	c = m.G0
	b = c + -64
	m.G0 = b
	h = 29550
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(h)
b:
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	f = Fn9111(m, c+-48|2, 30, 8433155, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = k + 1
	g = f + 2
	l = Fn11250(m, l1, c+-48, g)
	a = m.M
	if l != 0 {
		goto b
	}
	e = f + 3
	d = Fn9485(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
d:
	Fn1617(m, l0, d, 1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	p = Fn11290(m, l1, d, g, c+-16)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = b - -64
		return d
	}
a:
	return 0
c:
	base.MemoryCopy(m, d, c+-48, e)
	goto d
}
func Fn1646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, x, y, z, j, k, A, d, l, B, C, b, n, D, o, E int32
	var F, G, p, q, H, e, r, I, J, c, s, K, t, u, f, g int32
	var L, v, h, w, N int32
	i = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < i {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch z - 7 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		h = i
	}
c:
	w = h
i:
	N = m.G0
	m.G0 = N + 32
	return w
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = 0
	goto c
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b = C
	n = l
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if D != 0 {
		goto k
	}
l:
	v = n - 1
	if v != 0 {
		b = b + (B<<1&8 ^ 24)
		n = v
		goto j
	}
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j-12)))
	if k == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if A != l1 {
		goto a
	}
	w = j - 16
	goto i
k:
	o = 0
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < o {
		goto m
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch G - 7 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		f = o
	}
d:
	g = f
p:
	L = m.G0
	m.G0 = L + 32
	if g != 0 {
		h = g
		goto c
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = 0
	goto d
n:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = J
	s = r
q:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if K != 0 {
		goto r
	}
e:
	u = s - 1
	if u != 0 {
		c = c + (I<<1&8 ^ 24)
		s = u
		goto q
	}
	goto b
o:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(p-12)))
	if q == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H != l1 {
		goto b
	}
	g = p - 16
	goto p
r:
	t = Fn1646(m, c, l1)
	a = m.M
	if t != 0 {
		f = t
		goto d
	}
	goto e
	goto e
}
func Fn1721(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	b := m.M
	var f, c, g, d, h, i int32
	var e, a int64
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if g&8 != 0 {
		a = l2
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+6)))
	switch d - 1 {
	case 0:
		goto b
	case 1, 6, 9:
		goto c
	case 2, 4, 12, 16, 17, 18, 19, 23, 24, 25, 26, 27, 28, 29, 30, 31, 35, 36, 37, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 60:
		a = l2
		goto a
	case 3, 5, 7, 8, 10, 11, 13, 14, 15, 20, 21, 22, 32, 33, 34, 54, 55, 56, 57, 58, 59:
		goto d
	default:
	}
	e = 4294967295
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+40)))
	if h&64 == 0 {
		a = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	Fn1771(m, 9324716, c)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto e
	}
	a = e
a:
	m.G0 = c + 16
	return a
d:
	a = base.I64_extend32_s(l2)
	goto a
c:
	a = base.I64_extend16_s(l2)
	goto a
b:
	a = base.I64_extend8_s(l2)
	goto a
e:
	return 0
}
func Fn1835(m *base.Module, l0 int32) int32 {
	c := m.M
	var i, g, j, a, k, h, d, p, e, q, l, f, n, o, b int32
	i = 0
	g = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if g == i {
		goto c
	}
	j = l0 + 16
	a = j
	k = i
d:
	h = 1
	d = int32(*(*int8)(unsafe.Add(c, uint32(a))))
	if uint32((d-48)&255) < 10 {
		f = h
		goto b
	}
	if uint32((d|32-97)&255) < 26 {
		f = h
		goto b
	}
	p = Fn27941(m, 9158064, d, 17)
	c = m.M
	if p != 0 {
		f = h
		goto b
	}
	e = 0
	if uint32(g-3) < uint32(k) {
		b = e
		goto a
	}
	if d != 37 {
		b = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(c, uint32(a)+1)))
	if 9 < uint32((q-48)&255) {
		b = e
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(c, uint32(a)+2)))
	if base.B2i32(uint32(l-48) < 10)|base.B2i32(uint32(l|32-97) < 6) == 0 {
		b = e
		goto a
	}
	f = 3
b:
	n = a + f
	o = n - j
	if uint32(o) < uint32(g) {
		a = n
		k = o
		goto d
	}
	b = 1
a:
	return b
c:
	return 1
}
func Fn1854(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, n, w, c, x, d, b, y, h, e, z, o, A, i, j, p int32
	var q, r, f, s, g, t, B, k, C, D, u, E, l, F, G, H int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[19]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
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
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if z&1 != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	k = B
c:
	C = *(*int32)(unsafe.Add(a, uint32(k-8)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	if D != 0 {
		goto l
	}
	u = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	return
k:
	E = *(*int32)(unsafe.Add(a, _consts[19]))
	l = E
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = A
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
	u = 3
	goto m
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
}
func Fn1856(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, n, w, c, x, d, b, y, h, e, z, o, A, i, j, p int32
	var q, r, f, s, g, t, B, k, C, D, E, u, F, l, G, H int32
	var I int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[19]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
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
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if z&1 != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	k = B
c:
	C = *(*int32)(unsafe.Add(a, uint32(k-8)))
	D = Fn2139(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto l
	}
	u = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	return
k:
	F = *(*int32)(unsafe.Add(a, _consts[19]))
	l = F
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = A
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
	u = 3
	goto m
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
}
func Fn2027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, g, d, e, h, i, j int32
	c = Fn9497(m, 36)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1369
	*(*int32)(unsafe.Add(a, uint32(c))) = 1370
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1371
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1372
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1373
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1374
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1375
	return c
a:
	return 0
c:
	b = Fn9497(m, 24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	Fn9438(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto d
e:
	if l1 != 0 {
		goto g
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	e = Fn9497(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn9438(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	goto b
}
func Fn2110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, k, b, d, e, l, h, f, c, i, j int32
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	if k != g {
		return l2<<8 + l1<<16 + l3
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < b {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 1
	f = b
c:
	c = l0 + f<<2
	*(*int32)(unsafe.Add(a, uint32(c+1040))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+2064))) = l3
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = i
	*(*int32)(unsafe.Add(a, uint32(c+3088))) = i
	j = f
d:
	return j
a:
	d = l0 + 3088
	e = g
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != 0 {
		goto f
	}
	h = e + 1
	if b != h {
		d = d + 4
		e = h
		goto e
	}
	if b == 256 {
		j = -1
		goto d
	}
	goto b
f:
	f = e
	goto c
}
func Fn2111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, j, b, d, e, k, h, f, c, i int32
	g = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	if j != g {
		return l2<<8 + l1<<16 + l3 + l4<<24
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < b {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 1
	f = b
c:
	c = l0 + f<<2
	*(*int32)(unsafe.Add(a, uint32(c+1040))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+2064))) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+3088))) = 0
	i = f
d:
	return i
a:
	d = l0 + 3088
	e = g
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		goto f
	}
	h = e + 1
	if b != h {
		d = d + 4
		e = h
		goto e
	}
	if b == 256 {
		i = -1
		goto d
	}
	goto b
f:
	f = e
	goto c
}
func Fn2300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, v, b, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, d, u int32
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[22]))))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = f & (b - 1)
	if g != 0 {
		h = b - g
	} else {
		h = e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + f
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(b) < uint32(i) {
		j = i
	} else {
		j = b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	k = c + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 9 < uint32((l-48)&255) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = k
		return 1
	}
	n = l
	o = e
	p = k
	for {
		q = 10
		r = 255
		s = 48
		t = o*q + n&r - s
		d = p + 1
		u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		if uint32((u-s)&r) < uint32(q) {
			n = u
			o = t
			p = d
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return t
}
func Fn2490(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, b, i, j, k, l, e, n, o, p, f, q, d, g, r int32
	var s, t, u, v int32
	c = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn2371(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 31
	if k == 8 {
		goto c
	}
	e = 0
d:
	n = Fn9561(m, j, e, 8993276, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn2371(m, f-32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f-24)))
	if d == 0 {
		goto e
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(b)+31)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+52))
	m.T0[u].(func(*base.Module, int32, int32))(m, d, s)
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
	e = l0 + 16
	goto d
e:
	g = 0
	Fn11869(m, g, 8597651, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2495(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, h, b, i, j, k, l, e, n, o, p, c, q, r, f, s int32
	var g int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2371(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	n = Fn9561(m, j, e, 9067766, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn2371(m, c-32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c-24)))
	if r == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c-12)))
	if g == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
b:
	m.G0 = b + 16
	return
a:
	return
c:
	e = l0 + 16
	goto d
e:
	f = 0
	Fn11869(m, f, 8597651, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2583(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, h, b, i, j, k, l, e, n, o, p, f, q, c, g, r int32
	var s, t, u, v int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2371(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	n = Fn9561(m, j, e, 9067766, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn2371(m, f-16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+32))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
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
	g = 0
	Fn11869(m, g, 8817516, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2586(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, h, b, i, j, k, l, e, n, o, p, f, q, c, g, r int32
	var s, t, u, v int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2371(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	n = Fn9561(m, j, e, 9067766, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn2371(m, f-16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+52))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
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
	g = 0
	Fn11869(m, g, 8817516, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2685(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, b, i, j, k, l, d, n, o, p, e, f, q, r, g int32
	var s, t, u, v int32
	c = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn2371(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if k == 8 {
		goto c
	}
	d = 0
d:
	n = Fn9561(m, j, d, 8556645, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	f = e - 32
	Fn2371(m, f)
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2686(m, f, t, u, l1)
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
	d = l0 + 16
	goto d
e:
	g = 0
	Fn11869(m, g, 8597791, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2734(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, c, f, q, d, g, r, s, t, u, v, h int32
	var w, i, e, x, y, z, A, j, k, B, C int32
	_ = B
	l = m.G0
	b = l + -64
	m.G0 = b
	Fn2371(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = c - 40
	Fn2371(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-32)))
	if d == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+96))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = Fn26640(m, b, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = c - 36
	e = Fn2391(m, h, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		goto f
	}
	j = 262
g:
	k = j
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	B = Fn26647(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
c:
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	g = 0
	Fn11869(m, g, 8586021, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn2377(m, f, y, 8757275)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 2
	goto h
f:
	j = 6
	goto g
}
func Fn3365(m *base.Module, l0 int32) {
	a := m.M
	var c, g, b, i, d, j, h, k, l, n, o, p, q, r, e, f int32
	var s, t int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g == b {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = g
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i != j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn3114(m, k, l, 9)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b == o {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b == q {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f != 0 {
		goto i
	}
j:
	if e != 0 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn3351(m, b, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b != h {
		d = h
		goto c
	}
	goto a
b:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = e
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	goto l
}
func Fn3381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, e, c, h, i, p, q, r, f, j, k, b, l, s, t int32
	var u, v, w, n, x, y, z, A, B, o, C, D int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = l2 - l1
	if d != 0 {
		goto a
	}
b:
	k = g + d
c:
	b = k
d:
	if b == 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	return l2
a:
	e = l1
	c = g
	h = d
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i == 0 {
		k = c
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[26]))))
	if p != r {
		goto h
	}
	f = 1
	j = h - f
	if j != 0 {
		e = e + f
		c = c + f
		h = j
		goto g
	}
	goto b
h:
	b = 0
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l)+28))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn3353(m, l, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, v, l1, 19)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2533
		n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		x = *(*int32)(unsafe.Add(a, uint32(n)+44))
		*(*int32)(unsafe.Add(a, uint32(n)+44)) = x | 4
		return l1
	}
i:
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = *(*int32)(unsafe.Add(a, uint32(z)+28))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = l1 + (b - B)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2531
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 20861536
	return o + 1
}
func Fn3382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, e, c, h, i, p, q, r, f, j, k, b, l, s, t int32
	var u, v, w, n, x, y, z, A, B, o, C, D int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = l2 - l1
	if d != 0 {
		goto a
	}
b:
	k = g + d
c:
	b = k
d:
	if b == 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	return l2
a:
	e = l1
	c = g
	h = d
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i == 0 {
		k = c
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[26]))))
	if p != r {
		goto h
	}
	f = 1
	j = h - f
	if j != 0 {
		e = e + f
		c = c + f
		h = j
		goto g
	}
	goto b
h:
	b = 0
	goto d
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l)+28))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn3353(m, l, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, v, l1, 19)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2533
		n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		x = *(*int32)(unsafe.Add(a, uint32(n)+44))
		*(*int32)(unsafe.Add(a, uint32(n)+44)) = x | 4
		return l1
	}
i:
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = *(*int32)(unsafe.Add(a, uint32(z)+28))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = l1 + (b - B)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2532
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 20861896
	return o + 1
}
func Fn3398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, f, n, b, g, h, d, i, c, o, e, p int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[27])))
	if k == 255 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f + (n ^ -1)
	b = f
	g = 2546
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(h) < uint32(b+1) {
		goto c
	}
	e = b
d:
	p = 47
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e + 1
	return l1
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = l
	g = 2543
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	i = h - d + 4097
	c = Fn3530(m, d, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c + i
	e = c + (b - d)
	goto d
f:
	return 0
}
func Fn3403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, f, n, b, g, h, d, i, c, o, e, p int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[27])))
	if k == 255 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f + (n ^ -1)
	b = f
	g = 2553
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(h) < uint32(b+1) {
		goto c
	}
	e = b
d:
	p = 47
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e + 1
	return l1
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = l
	g = 2549
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	i = h - d + 4097
	c = Fn3530(m, d, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c + i
	e = c + (b - d)
	goto d
f:
	return 0
}
func Fn3415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, f, n, b, g, h, d, i, c, o, e, p int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[27])))
	if k == 255 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f + (n ^ -1)
	b = f
	g = 2566
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(h) < uint32(b+1) {
		goto c
	}
	e = b
d:
	p = 47
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e + 1
	return l1
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = l
	g = 2562
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	i = h - d + 4097
	c = Fn3530(m, d, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c + i
	e = c + (b - d)
	goto d
f:
	return 0
}
func Fn3581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var j, k, l, n, o, p, a, e, q, c, d, f, g, r, s, h int32
	var i, t, u int32
	_ = t
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 2 <= uint32(j-1) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	p = m.G0
	a = p - 4112
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = 24
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = a + 4096
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = a
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = a
	e = Fn3540(m, l0, n, o, 2638, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	h = e
e:
	i = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	if a != i {
		goto f
	}
b:
	m.G0 = a + 4112
	return h
c:
	k = Fn3582(m, l1, l2)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
d:
	c = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	d = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	if uint32(d) < uint32(c) {
		goto g
	}
	g = c
h:
	r = Fn8205(m, d, g-d, l2)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
	goto e
g:
	f = c - 1
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = f
	g = f
	goto h
f:
	t = Fn3532(m, i)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3782(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var d, b, v, w, x, y, e, z, A, B, C int32
	_, _, _, _, _ = j, o, s, x, A
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c&65280 != 0 {
		goto e
	}
	d = c
f:
	if d&255 != 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(b != 35)&base.B2i32(9 < uint32(b-48)) != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto g
	}
c:
	C = m.G0
	m.G0 = C + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, 27, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 40, l)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, 66, q)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
		d = u
		goto f
	}
a:
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = m.T0[e].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3792(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, j, e, k, l, n, o, d, p, q, r, s, t, u, v int32
	var w, x, y, z, A, c, f, B, C, D, b, g, E int32
	_ = C
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	e = j << 8
	if e == 0 {
		goto c
	}
	if e == 1280 {
		goto e
	}
	d = -1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, 27, p)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 0 {
		b = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, 40, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v < 0 {
		b = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, 66, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		b = d
		goto b
	}
c:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == c {
		b = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = m.T0[f].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = c
b:
	g = b
f:
	E = m.G0
	m.G0 = E + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 15, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 <= n {
		goto c
	}
	g = -1
	goto f
a:
	return 0
}
func Fn4124(m *base.Module, l0 int32) {
	a := m.M
	var d, c, o, e, b, p, f, q, g, r, s, t, h, u, i, v int32
	var w, j, x, k, l, n, y, z int32
	d = l0 - 8
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto e
	}
	n = c
f:
	Fn9438(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	Fn11595(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e != 0 {
		goto g
	}
h:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == k {
		goto b
	}
	n = l
	goto f
g:
	b = e
i:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if t == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9438(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j != 0 {
		b = j
		goto i
	}
	goto h
a:
	return
}
func Fn4155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, b, q, c, d, r, e, f, g, j, k, l, h, n, i int32
	var s, t, u, v, w, x, y, z int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, _consts[32]))
	if b == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if q == 0 {
		goto b
	}
	c = Fn27955(m, b)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[33]))
	if d == 0 {
		goto c
	}
	r = Fn27955(m, d)
	a = m.M
	if uint32(r) < uint32(c) {
		goto c
	}
	e = 0
	if c == e {
		i = e
		goto d
	}
	f = d
	g = b
	j = c
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k == l {
		goto h
	}
	i = k - l
d:
	if i == 0 {
		goto b
	}
c:
	Fn11863(m, 2, 8775334, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
a:
	return
b:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if t != 1 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if u&1 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[36]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+80)))
	if w != 0 {
		goto i
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
h:
	h = 1
	n = j - h
	if n != 0 {
		f = f + h
		g = g + h
		j = n
		goto g
	}
	i = e
	goto d
i:
	Fn4229(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn4237(m, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn4228(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn4210(m *base.Module, l0 int32) {
	a := m.M
	var n, o, p, c, q, r, s, d, e, t, H, u, I, v, f, w int32
	var g, J, K, b, x, y, L, z, A, B, h, i, C, N, D, O int32
	var E, j, F, k, P, Q, l, R, S, G, T int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+260))
	c = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if n == c {
		goto g
	}
	b = n
	x = o
h:
	y = *(*int32)(unsafe.Add(a, uint32(x)+264))
	L = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if L == b {
		goto i
	}
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if P&352 != 320 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[37]))
	l = Fn11304(m, Q, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if S != 1 {
		goto a
	}
k:
	G = Fn11877(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if uint32(G) < 3 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l))) = G
a:
	return
g:
	q = 16
	r = l0 + q
	s = p + q
	if r == s {
		goto l
	}
	if c == 0 {
		goto c
	}
	d = r
	e = s
	t = c
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[38]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[38]))))
	if u == v {
		goto n
	}
	g = u - v
d:
	if g == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = K
	x = J
	goto h
l:
	g = 0
	goto d
c:
	g = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto d
n:
	f = 1
	w = t - f
	if w != 0 {
		d = d + f
		e = e + f
		t = w
		goto m
	}
	goto c
i:
	z = 16
	A = l0 + z
	B = y + z
	if A == B {
		goto o
	}
	if b == 0 {
		goto e
	}
	h = A
	i = B
	C = b
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[38]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[38]))))
	if D == E {
		goto q
	}
	k = D - E
f:
	if k == 0 {
		goto a
	}
	goto j
o:
	k = 0
	goto f
e:
	k = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto f
q:
	j = 1
	F = C - j
	if F != 0 {
		h = h + j
		i = i + j
		C = F
		goto p
	}
	goto e
b:
	return
}
func Fn4305(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, c, g, d, e, h, i int32
	var j, k, l, n, o int64
	b = *(*int32)(unsafe.Add(a, _consts[39]))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[39])) = f
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	j = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	g = *(*int32)(unsafe.Add(a, _consts[40]))
	if g == c {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[41]))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
c:
	e = 1
	*(*uint8)(unsafe.Add(a, _consts[42])) = uint8(e)
	*(*int32)(unsafe.Add(a, _consts[41])) = b
	h = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if h != e {
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(i)
a:
	return
b:
	*(*int32)(unsafe.Add(a, _consts[40])) = b
	goto c
}
func Fn4387(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, f, d, h, b, n, o, i, p, q, c, j, r, k, s int32
	var t, u, l, v, w, x, y, z int32
	_ = y
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	l = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	y = Fn4357(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	return base.B2i32(l != 0)
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 0 < g {
		goto g
	}
	k = e
h:
	Fn9438(m, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
g:
	f = e
	d = g
	h = 0
i:
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
		c = d
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 != 0 {
		c = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	i = o - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		c = d
		goto b
	}
	Fn9438(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = q
b:
	j = h + 1
	if j < c {
		f = f + 12
		d = c
		h = j
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = r
	goto h
a:
	return 0
e:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	x = w & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(x)
	goto f
}
func Fn4406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, i, j, g, d, k, l, n, o, p, b, q, e, r, s, t int32
	var h, u, c int32
	if l1 == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch j - 4 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	b = Fn11641(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	e = Fn4401(m, l0, b, l2, 0, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if s&64 != 0 {
		c = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		c = e
		goto b
	}
	Fn9438(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = e
b:
	return c
c:
	f = 0
	Fn11869(m, f, 8480374, f)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
a:
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Fn4401(m, l0, n, l2, 0, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return o
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < 0 {
		c = l3
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if k <= d {
		c = l3
		goto b
	}
	Fn4368(m, g, l3, d, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return l3
f:
	return 0
}
func Fn4442(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, k, e, l, n, o, p, f, q, r, g, s, c, t, u int32
	var v, w, x, h, y, z, A, B, i, C, D, E int32
	var j, F int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+856))
	n = *(*int32)(unsafe.Add(a, uint32(l)+124))
	j = m.T0[n].(func(*base.Module, int32) int64)(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	*(*uint32)(unsafe.Add(a, uint32(l0)+72)) = uint32(j)
	return 1
a:
	return 0
b:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+856))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if r&4 != 0 {
		goto c
	}
	g = 24
d:
	s = *(*int32)(unsafe.Add(a, uint32(q+g)))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+56))
	F = m.T0[w].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*uint32)(unsafe.Add(a, uint32(l0)+72)) = uint32(F)
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(h)+60))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn4358(m, l0, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(i)+88))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	return 1
c:
	g = 28
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4423(m, u, l0, 8975526, 142)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
}
func Fn4481(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, q, j, b, f, r, g, h, s, c, k, t, l, u, v, n int32
	var d, o, w, x, y, e, z, p, A int32
	i = Fn4480(m, 9026118, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	o = 4
	if d == 0 {
		e = o
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if w != 0 {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if x != 0 {
		e = 1
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+264))
	e = y
a:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if e != 0 {
		goto f
	}
	p = 0
g:
	A = z&239 | p
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(A)
b:
	return i
c:
	return 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = r << 1 & 8
	h = 24
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = s + ((h-g)*f + g) - h
	k = f
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if t == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if u < 0 {
		goto d
	}
	Fn11499(m, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
d:
	n = k - 1
	if n != 0 {
		c = c + (g - h)
		k = n
		goto h
	}
	goto b
f:
	p = 16
	goto g
}
func Fn4560(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, k, b, l, e, f, n, o, p, g, q, r, h, s, t int32
	var u, c, v, w, x, y, z, A, i int32
	_ = v
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = *(*int32)(unsafe.Add(a, _consts[45]))
	if j == k {
		goto c
	}
	i = 0
d:
	return i
c:
	b = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if b == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+236))
	e = l
f:
	if e == 3460 {
		goto g
	}
h:
	n = Fn27124(m, b, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto i
	}
j:
	g = Fn27096(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		goto k
	}
	h = 4
	if b == 0 {
		c = h
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if s != 0 {
		c = h
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if t != 0 {
		c = 1
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+264))
	c = u
b:
	if c == 0 {
		goto l
	}
	v = 25544705
	w = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(x)
	y = Fn27097(m, b, 9155546)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn27076(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(w)
	i = 0
	goto d
e:
	e = 0
	goto f
g:
	f = 0
	if b == f {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 3460
m:
	goto h
a:
	return 0
i:
	Fn8924(m, 8703525, 8, 8853225, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return -1
k:
	Fn27076(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto j
l:
	return 0
}
func Fn4832(m *base.Module, l0 int32) {
	a := m.M
	var S, g, T, j, k, u, v, l, w, f, h, x, n, y, b, z int32
	var A, B, U, V, W, X, Y, Z, aa, ab, e, C, D, E, o, c int32
	var F, d, ac, p, G, ad, q, H, ae, r, I, af, s, J, ag, t int32
	var K, ah, L, N, ai, O, aj, i, P, ak, Q, R int32
	S = m.G0
	g = S - 4096
	m.G0 = g
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	if j != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if P != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Q = Fn11766(m, i+16, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	R = Q
i:
	*(*uint16)(unsafe.Add(a, uint32(l0)+104)) = uint16(R)
j:
	m.G0 = g + 4096
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = 4096
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = k + l
	if uint32(u) <= uint32(w) {
		goto k
	}
	f = w
l:
	if uint32(k) < uint32(f) {
		goto m
	}
	h = f
n:
	if h != 0 {
		goto o
	}
p:
	x = f - h
	if uint32(x) < uint32(l) {
		goto q
	}
	n = l
r:
	if n != 0 {
		goto s
	}
t:
	y = 5381
	if 8 <= uint32(f) {
		goto u
	}
	c = g
	F = f
	d = y
v:
	switch F - 1 {
	case 0:
		L = c
		N = d
		goto a
	case 1:
		t = c
		K = d
		goto b
	case 2:
		s = c
		J = d
		goto c
	case 3:
		r = c
		I = d
		goto d
	case 4:
		q = c
		H = d
		goto e
	case 5:
		p = c
		G = d
		goto f
	case 6:
		goto w
	default:
		O = d
	}
x:
	aj = O | -2147483648
	*(*uint16)(unsafe.Add(a, uint32(l0)+104)) = uint16(aj)
	goto j
k:
	f = u
	goto l
m:
	h = k
	goto n
o:
	base.MemoryCopy(m, g, j+16, h)
	goto p
q:
	n = x
	goto r
s:
	base.MemoryCopy(m, h+g, v, n)
	goto t
u:
	b = g
	z = f
	A = y
y:
	B = 7
	U = int32(*(*int8)(unsafe.Add(a, uint32(b+B))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	C = U + (V+(W+(X+(Y+(Z+(aa+(ab+A*e)*e)*e)*e)*e)*e)*e)*e
	D = 8
	E = b + D
	o = z - D
	if uint32(B) < uint32(o) {
		b = E
		z = o
		A = C
		goto y
	}
	c = E
	F = o
	d = C
	goto v
a:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	O = ai + N*33
	goto x
b:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	L = t + 1
	N = ah + K*33
	goto a
c:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	t = s + 1
	K = ag + J*33
	goto b
d:
	af = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	s = r + 1
	J = af + I*33
	goto c
e:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	r = q + 1
	I = ae + H*33
	goto d
f:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = p + 1
	H = ad + G*33
	goto e
w:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	p = c + 1
	G = ac + d*33
	goto f
h:
	R = P
	goto i
}
func Fn4903(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, d, l, e, n, c, o, p, f, q, r, g, h, i, j int32
	var s, t int32
	k = m.G0
	b = k - 16
	m.G0 = b
	d = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != d {
		goto c
	}
	c = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o == 4 {
		goto d
	}
	f = 1
	q = Fn9548(m, c, b+12, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	g = f
	h = c
	i = 9
e:
	j = 0
	Fn9525(m, i, g, j, j, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, _consts[47])) = 63
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	t = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[48])) = t
	goto f
c:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = 0
		h = 0
		i = d
		goto e
	}
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	goto b
}
func Fn4914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, e, D, f, o, p, q, j, r, s, k, g, t int32
	var l, h, i, n, u, v, w, x, y, E, c, d, F, z, G int32
	A = m.G0
	b = A - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto c
	}
	if b != 0 {
		goto d
	}
	y = 25492676
e:
	if y == 0 {
		goto f
	}
	c = Fn27955(m, b)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	z = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c+z))) = uint8(G)
a:
	m.G0 = b + 32
	return
c:
	Fn9523(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
g:
	return
d:
	e = 25492676
	if (e^b)&3 != 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, _consts[49]))
	o = -2139062144
	if (16843008-f|f)&o != o {
		l = e
		h = f
		i = b
		goto b
	}
	p = e
	q = f
	j = b
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	r = 4
	s = j + r
	k = p + r
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	t = -2139062144
	if (16843008-g|g)&t == t {
		p = k
		q = g
		j = s
		goto k
	}
	l = k
	h = g
	i = s
b:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(h)
	if h&255 == 0 {
		goto l
	}
	n = l + 1
	u = i
m:
	v = 1
	w = u + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	if x != 0 {
		n = n + v
		u = w
		goto m
	}
l:
	y = b
	goto e
j:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	l = e
	h = D
	i = b
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[48])) = E
	goto a
h:
	base.MemoryCopy(m, z, b, c)
	goto i
}
func Fn4916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, c, n, e, f, o, p, g, h, q, r, s, t int32
	var u, i, v, w, x, d int32
	_ = v
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[50]))
	l = *(*int32)(unsafe.Add(a, _consts[51]))
	c = Fn11504(m, l0, 8701267, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	e = 536870915
	f = 0
	o = Fn9138(m, c, e, f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		i = e
		goto b
	}
	g = 536870913
	h = 0
	q = Fn9138(m, c, g, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		i = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn8924(m, 0, 2, 9263873, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = -1
c:
	m.G0 = b + 16
	return d
a:
	return 0
d:
	d = -1
	goto c
b:
	v = Fn9138(m, c, i, b+12, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	d = 0
	goto c
}
func Fn4942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, ah, d, y, z, ai, aj, ak, A, al, B, am, C, D, h, an int32
	var ao, E, n, e, ap, o, aq, F, G, ar, H, i, p, I, q, r int32
	var J, K, L, N, s, O, P, Q, as, t, R, j, S, u, T, at int32
	var au, U, av, V, aw, W, X, k, ax, ay, Y, v, f, az, Z, w int32
	var aa, aA, aB, ab, aC, ac, aD, ad, ae, l, aE, aF, af, x, g, aG int32
	var ag, c int32
	b = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ah != 626 {
		c = b
		goto a
	}
	d = b
	y = l0 + 4
m:
	z = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ai&4 != 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B+(am|d)<<2)))
	if C == -1 {
		n = z
		goto b
	}
	D = C
o:
	h = D + B
	an = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if an != d {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ao != 0 {
		goto f
	}
	e = h
g:
	if e == 0 {
		c = b
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ap != 6 {
		c = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aq != 8 {
		c = b
		goto a
	}
	F = y + 4
	G = 1
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	H = int32(uint32(ar) >> (uint(G) % 32))
	if H == 0 {
		j = G
		goto c
	}
	i = o + 17
	p = F
	I = H
p:
	q = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i-1))))
	J = r & 223
	K = J - 65 ^ (J - 71)
	L = 31
	if int32(uint32(K)>>(uint(L)%32))|(r^48-10)>>(uint(L)%32) == q {
		j = q
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = N & 223
	O = s - 65 ^ (s - 71)
	P = 31
	if int32(uint32(O)>>(uint(P)%32))|(N^48-10)>>(uint(P)%32) == 0 {
		j = q
		goto c
	}
	Q = 31
	as = s + O>>(uint(Q)%32)&217 - 16 | (K>>(uint(Q)%32)&9+r)<<4
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(as)
	t = 1
	R = I - t
	if R != 0 {
		i = i + 2
		p = p + t
		I = R
		goto p
	}
	j = t
c:
	if j == 0 {
		c = b
		goto a
	}
	S = d + 1
	if S != 624 {
		d = S
		y = F
		goto m
	}
	u = 624
	T = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if at&4 != 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V+(aw|u)<<2)))
	if W == -1 {
		v = T
		goto d
	}
	X = W
r:
	k = X + V
	ax = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ax != u {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ay != 0 {
		goto h
	}
	f = k
i:
	if f == 0 {
		c = b
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if az != 4 {
		c = b
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	if 624 < uint32(Z) {
		c = b
		goto a
	}
	w = 625
	aa = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aA&4 != 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+(aD|w)<<2)))
	if ad == -1 {
		x = aa
		goto e
	}
	ae = ad
t:
	l = ae + ac
	aE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aE != w {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aF != 0 {
		goto j
	}
	g = l
k:
	if g == 0 {
		c = b
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aG != 4 {
		c = b
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	c = base.B2i32(uint32(ag) < 2)
a:
	return c
b:
	e = n
	goto g
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(d) < uint32(aj) {
		goto u
	}
v:
	e = 0
	goto g
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = ak + d<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if al != 0 {
		n = A
		goto b
	}
	goto v
w:
	n = z
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E != -1 {
		D = E
		goto o
	}
	goto w
d:
	f = v
	goto i
q:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(u) < uint32(au) {
		goto x
	}
y:
	f = 0
	goto i
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[52]))))
	if av != 0 {
		v = U + 9984
		goto d
	}
	goto y
z:
	v = T
	goto d
h:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if Y != -1 {
		X = Y
		goto r
	}
	goto z
e:
	g = x
	goto k
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(w) < uint32(aB) {
		goto A
	}
B:
	g = 0
	goto k
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[53]))))
	if aC != 0 {
		x = ab + 10000
		goto e
	}
	goto B
l:
	x = aa
	goto e
j:
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if af != -1 {
		ae = af
		goto t
	}
	goto l
	goto l
}
func Fn5010(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k int32
	c = m.G0
	b = c - 80
	m.G0 = b
	Fn7596(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8447221
	Fn7597(m, 2, b - -64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9210400
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8670626
	Fn7598(m, 2, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9210684
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8670699
	Fn7598(m, 2, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9272344
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8672350
	Fn7598(m, 2, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8643446
	*(*int32)(unsafe.Add(a, uint32(b))) = 8515894
	Fn7598(m, 2, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9028(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
}
func Fn5013(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, r, g, h, i, j, k, l, n, o, s, t, b, u int32
	var c, p, v, w, x int32
	var q float64
	_ = w
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(d) {
		goto d
	}
	g = 0
	if d == g {
		b = g
		goto a
	}
	h = l0 + 48
	i = 7
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j == i {
		goto e
	}
	if j == 1 {
		b = 0
		goto a
	}
	k = 9
	l = h
	n = i
	o = 1
f:
	Fn9525(m, k, o, 0, n, l)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = float64(0)
	c = 0
	p = Fn5544(m, 9205271, 9, 6379, q, q, c, c, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u-8))) = p
	if b != 0 {
		goto g
	}
c:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	b = t
	goto a
d:
	e = 1
	f = 0
	Fn9524(m, f, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		k = e
		l = f
		n = 0
		o = 0
		goto f
	}
b:
	return
g:
	w = Fn5542(m, p, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, i, b, d, e, f, g, h, j, k, l, n, o, p, q, r int32
	var s, t int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c < l6 {
		goto c
	}
	d = c
d:
	if l1 != 0 {
		goto e
	}
	e = 1
f:
	f = 0
	if f < l7 {
		goto g
	}
	g = f
h:
	h = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[54])))
	j = Fn27955(m, h)
	a = m.M
	Fn5440(m, b, d+e+g, h, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l1 != 0 {
		goto i
	}
j:
	Fn5477(m, b, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l7 != 0 {
		goto k
	}
l:
	if l6 != 0 {
		goto m
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.G0 = b + 16
	return t
c:
	d = 2
	goto d
e:
	e = 2
	goto f
g:
	g = 2
	goto h
a:
	return 0
i:
	Fn5441(m, b, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto j
k:
	Fn5441(m, b, 9022587, 5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn5476(m, b, l7)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto l
m:
	Fn5441(m, b, 9092845, 5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn5441(m, b, l5, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5445(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, g, e, h, c, i, f, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if b != 0 {
		goto d
	}
e:
	if l1 == 0 {
		goto b
	}
	if l2 <= 0 {
		goto b
	}
	c = Fn9485(m, l2&2147483640+24)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	if l2 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = c
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+f))) = uint8(j)
b:
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	e = g - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto h
	}
	Fn9438(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto e
h:
	Fn27978(m, b)
	a = m.M
	goto a
c:
	return
f:
	base.MemoryCopy(m, f, l1, l2)
	goto g
}
func Fn5452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, j, f, b, k, c, l, d, n, o, p, q, r, s, t int32
	var u, v, h, w, g int32
	_ = t
	e = 0
	if l1 == -1 {
		g = e
		goto b
	}
	i = Fn5443(m, l0, 1, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		g = e
		goto b
	}
	f = l1 + 2
	b = Fn9485(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if -1 <= l1 {
		goto e
	}
f:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(w)
	g = b
b:
	return g
a:
	return 0
e:
	c = e
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn9235(m, l, c+b, f-c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d <= 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = r + d
c:
	h = c + d
	if h < f {
		c = h
		goto g
	}
	goto f
d:
	s = *(*int32)(unsafe.Add(a, _consts[55]))
	t = Fn9980(m, s, 8484470, 0)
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
	return 0
h:
	if d < 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn9237(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn5981(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var k, b, e, l, n, c, f, g, o, d, p, q, r, s, t, h int32
	var i, j int32
	var u int64
	k = m.G0
	b = k - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if e != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3
	m.G0 = b + 32
	return 0
b:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = n
	f = e
d:
	g = c + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if o != 0 {
		goto e
	}
f:
	j = f - 1
	if j != 0 {
		c = c + (l<<1&8 ^ 24)
		f = j
		goto d
	}
	goto c
e:
	d = Fn5458(m, l0, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	h = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	i = h
h:
	u = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	goto f
a:
	return 0
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5459(m, l0, d, q, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = t
	goto h
}
func Fn6339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, n, o, p, q, d int32
	_ = p
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[56]))
	if h != 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	j = *(*int32)(unsafe.Add(a, _consts[57]))
	if j == 0 {
		goto f
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[58]))
	n = *(*int32)(unsafe.Add(a, _consts[59]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, 25549620, l, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= d {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = b + 16
	return
d:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
c:
	return
e:
	c = 0
	Fn8924(m, c, 2, 8665364, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto a
f:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if k&1 == 0 {
		goto h
	}
	goto b
	goto b
}
func Fn6580(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, c, n, o int32
	var p, q int64
	d = m.G0
	b = d - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	f = Fn9560(m, e, 8580241, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = Fn27479(m, b+16, h, i)
	a = m.M
	if j != 0 {
		goto c
	}
	c = Fn9461(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
b:
	m.G0 = b + 48
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn9536(m, k, 1, 8510771, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6649(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, b, j, d, k, l, e, f, n, o, g, h, p, q int32
	c = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	k = Fn9560(m, d, 9125450, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(f) {
		goto c
	}
	g = f
d:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn6650(m, l0+16, e-56, p, h, base.B2i32(g == 1))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
b:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(e-4))) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = o
	goto d
}
func Fn6723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, d, i, f, j, k, c, l, n, o, p, e, q, r int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = b - 4168
	i = *(*int32)(unsafe.Add(a, uint32(b-4144)))
	f = i & 240
	if f != 0 {
		goto d
	}
	o = Fn6721(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	e = 0
	Fn6724(m, e, d, e, e, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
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
b:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	goto b
d:
	if f != 32 {
		goto e
	}
	j = Fn6721(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b-4152)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if l&64 == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, c, j, k, l, d, n, e, o, f, p, q, r int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = Fn11253(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c-4060))))
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c-4059))))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	e = *(*int32)(unsafe.Add(a, uint32(c-4056)))
	if e != -1 {
		goto c
	}
	f = d
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(f)
	Fn9592(m, l1, b+14)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9592(m, l1, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9592(m, l1, b+10)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
b:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto e
	}
a:
	return
c:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(o)
	f = e
	goto d
}
func Fn6812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, f, b, c, j, g, k, l, n, e, o, p, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i&3840 == 256 {
		goto b
	}
	l = Fn6721(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&64 != 0 {
		h = 6
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
e:
	h = 262
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
c:
	return
b:
	f = d - -64
	b = Fn27955(m, f)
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
	g = c + 16
	if b != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(k)
	goto e
a:
	return
f:
	base.MemoryCopy(m, g, f, b)
	goto g
}
func Fn6897(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, c, d, e, f, g, h, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	_, _ = n, s
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	c = 16
	d = l0 + c
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(e-c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if g&1 != 0 {
		goto d
	}
	if g&2 == 0 {
		goto e
	}
	h = 9223333
f:
	l = *(*int32)(unsafe.Add(a, _consts[63]))
	n = Fn9980(m, l, h, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
e:
	p = Fn6892(m, f, b, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(e-12)))
	Fn6898(m, l1, b, u)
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
	Fn11796(m, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	h = 9222753
	goto f
g:
	r = *(*int32)(unsafe.Add(a, _consts[63]))
	s = Fn9980(m, r, 8630738, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, g, o, A, B, p, C, D, q, E, h, F, G, r, s int32
	var H, I, i, j, J, t, k, u, c, d, K, v, L, N, w, l int32
	var x, n, e, y, O, P, Q, R, S, T, f int32
	_ = H
	z = m.G0
	b = z - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(g-88)))
	if o == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(g-84)))
	q = Fn11575(m, l0, l1, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if q != 0 {
		f = q
		goto a
	}
	h = o + D*40
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	r = G + 44
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto g
	}
	i = s
h:
	j = *(*int32)(unsafe.Add(a, uint32(r)+16))
	J = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j+(J|i)<<2)))
	if t == -1 {
		goto i
	}
	k = t + j
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == l1 {
		n = k
		goto d
	}
	c = k
	d = u
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if K != i {
		goto b
	}
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if v != L {
		goto b
	}
	N = Fn27942(m, d+16, l1+16, v)
	a = m.M
	if N == 0 {
		n = c
		goto d
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == -1 {
		goto k
	}
	l = w + j
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x != l1 {
		c = l
		d = x
		goto j
	}
	n = l
d:
	e = n
e:
	if e == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	f = S
a:
	m.G0 = b + 16
	return f
f:
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	p = 0
	Fn11869(m, p, 8401251, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		f = p
		goto a
	}
c:
	return 0
g:
	H = Fn11765(m, l1)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = I
	goto h
i:
	e = 0
	goto e
k:
	e = 0
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	O = *(*int32)(unsafe.Add(a, uint32(y)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+60))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	f = Q
	goto a
}
func Fn7121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, l, n, g, o, b, d, p, q, h, r, c, e, i, s, t int32
	var u, v, w, j, x, y, z, k, A int32
	f = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l == 6 {
		goto d
	}
	g = Fn11646(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = g
	d = g
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 6 {
		goto f
	}
	h = Fn11646(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = h
	e = h
g:
	i = 16
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = Fn7940(m, d+i, s, e+i, t, l2)
	a = m.M
	if b == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if v&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	if c == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	k = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	return u
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = f
	d = n
	goto e
a:
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = f
	e = q
	goto g
}
func Fn7313(m *base.Module) {
	a := m.M
	var g, r, b, h, i, j, s, t, u, c, k, d, l, v, w, x int32
	var n, o, e, p, q, y, f, z int32
	var A int64
	_ = t
	g = 0
	r = m.G0
	b = r - 192
	m.G0 = b
	h = -1
	i = g
	j = g
b:
	if h != 1 {
		goto c
	}
	d = j
	l = i
d:
	if l == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[64])) = d
g:
	m.G0 = b + 192
	return
c:
	s = *(*int32)(unsafe.Add(a, _consts[65]))
	if s == 0 {
		goto g
	}
	t = 25636280
	u = *(*int32)(unsafe.Add(a, _consts[64]))
	c = b + 16
	*(*int32)(unsafe.Add(a, _consts[64])) = c
	k = b + 12
	if k != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		d = u
		l = 0
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn11317(m, v, 5666)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto f
	}
	x = int32(m.ExcTag)
	A = int64(m.ExcVals[0])
	m.ExcPending = 0
	if x == 0 {
		goto h
	}
	m.ExcPending = 1
i:
	return
h:
	n = int32(A)
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	p = b + 12
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q == 0 {
		goto a
	}
	if p == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == p {
		goto j
	}
	f = 0
k:
	if f == 0 {
		goto l
	}
	h = f
	i = o
	j = d
	goto b
a:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = q
	goto k
l:
	Fn12098(m, e, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7345(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, t, G, u, H, c, I, v, w, J, x, d, y, K, L, h int32
	var i, j, k, N, b, l, z, O, P, n, o, Q, A, p, B, e int32
	var f, R, C, S, T, D, q, E, r, s, F int32
	_ = O
	g = 0
	t = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != t {
		goto g
	}
	c = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 6 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 0 {
		d = x
		goto c
	}
	b = 0
i:
	l = *(*int32)(unsafe.Add(a, _consts[66]))
	if l == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 0 {
		goto k
	}
	n = z
l:
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = *(*int32)(unsafe.Add(a, uint32(o+(Q|n)<<2)))
	if A == -1 {
		goto m
	}
	p = A + o
	B = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if B == b {
		r = p
		goto d
	}
	e = p
	f = B
n:
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if R != n {
		goto a
	}
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != S {
		goto a
	}
	T = Fn27942(m, f+16, b+16, C)
	a = m.M
	if T == 0 {
		r = e
		goto d
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D == -1 {
		goto o
	}
	q = D + o
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if E != b {
		e = q
		f = E
		goto n
	}
	r = q
d:
	s = r
e:
	if s != 0 {
		goto p
	}
	F = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	return
b:
	Fn9525(m, i, k, 0, j, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	return
g:
	u = 1
	Fn9524(m, u, u)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		h = g
		i = t
		j = g
		k = g
		goto b
	}
f:
	return
c:
	y = 16
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = Fn27955(m, d+y)
	a = m.M
	if K == L {
		b = d
		goto i
	}
	h = c
	i = 9
	j = y
	k = 1
	goto b
h:
	v = 1
	w = Fn9542(m, c, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	if w != 0 {
		d = w
		goto c
	}
	h = c
	i = 9
	j = 16
	k = v
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
k:
	O = Fn11765(m, b)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = P
	goto l
m:
	s = 0
	goto e
o:
	s = 0
	goto e
p:
	F = 3
	goto q
}
func Fn7370(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, i, A, j, B, C, k, D, c, d, e, l, n int32
	var E, F, G, o, H, f, p, q, r, s, I, g, t, J, u, K int32
	var v, L, h, N, w, O int32
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+56)))
	if A != 9 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[50]))
	k = *(*int32)(unsafe.Add(a, uint32(i)+48))
	D = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if C != D {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+84)))
	if K&64 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(u)+88))
	Fn11499(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[67]))
	if h != w {
		goto b
	}
	if h != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
b:
	m.G0 = b + 16
	return
f:
	Fn9523(m)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	return
g:
	j = 0
	Fn11869(m, j, 8918136, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[68]))
	if d == c {
		g = c
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l == 1 {
		s = e
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if E&252 == 204 {
		goto k
	}
	f = e
	p = l
l:
	switch p - 1 {
	case 0:
		s = f
		goto e
	case 1:
		goto m
	default:
		g = c
	}
d:
	t = g
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn11871(m, 8915547, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
e:
	I = *(*int32)(unsafe.Add(a, uint32(s)+8))
	g = I + 16
	goto d
m:
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q != 0 {
		goto o
	}
	r = 8675452
p:
	t = r
	goto n
k:
	F = *(*int32)(unsafe.Add(a, _consts[69]))
	G = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = *(*int32)(unsafe.Add(a, uint32(F+G<<2)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	f = o
	p = H
	goto l
o:
	r = q + 16
	goto p
i:
	v = 0
	Fn11869(m, v, 8918136, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	Fn11497(m, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, q, d, r, e, f, s, t, b, u, v, w, x, g, h, i int32
	var j, k, l, n, y, o, z, A, B, p, C int32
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
	g = *(*int32)(unsafe.Add(a, _consts[11]))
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
	k = h
	l = f
	n = 1
j:
	Fn9525(m, k, n, 0, j, l)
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
	A = Fn9237(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto k
	}
	p = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	Fn9211(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
c:
	d = 1
	Fn9524(m, d, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = 0
		j = e
		k = c
		l = 0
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
	h = 1
	goto g
h:
	i = 0
	goto i
k:
	p = 3
	goto l
}
func Fn7418(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, q, d, r, e, f, s, t, b, u, v, w, x, g, h, i int32
	var j, k, l, n, y, o, z, A, B, C, p int32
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
	g = *(*int32)(unsafe.Add(a, _consts[11]))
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
	A = Fn9246(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn9211(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		goto k
	}
	p = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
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
	h = 1
	goto g
h:
	i = 0
	goto i
k:
	p = 2
	goto l
}
func Fn7575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, n, o, p, q, h, r, i, f, s, d, j, g, t, e, k int32
	var l, b int32
	a = 0
	n = Fn9248(m, l0, a, a)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		b = a
		goto a
	}
	p = Fn9241(m, l0)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		b = a
		goto a
	}
c:
	h = Fn9241(m, l0)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h < 0 {
		b = a
		goto a
	}
	if h&128 != 0 {
		goto c
	}
	i = a
d:
	f = Fn9241(m, l0)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if f < 0 {
		b = a
		goto a
	}
	d = f&127 | i<<7
	if 2048 < uint32(d) {
		b = a
		goto a
	}
	if f&128 != 0 {
		i = d
		goto d
	}
	j = a
e:
	g = Fn9241(m, l0)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if g < 0 {
		b = a
		goto a
	}
	e = g&127 | j<<7
	if 2048 < uint32(e) {
		b = a
		goto a
	}
	if g&128 != 0 {
		j = e
		goto e
	}
	if d == 0 {
		b = a
		goto a
	}
	if e == 0 {
		b = a
		goto a
	}
	k = 15
	if l2 != 0 {
		b = k
		goto a
	}
	l = *(*int32)(unsafe.Add(c, uint32(l1)))
	*(*int32)(unsafe.Add(c, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(c, uint32(l))) = d
	b = k
a:
	return b
b:
	return 0
}
func Fn7829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, t, e, u, b, v, w, f, g, x, h, c, y, z, i, j int32
	var A, k, l, n, o, p, q, B, r, s, C, D int32
	d = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto c
	}
	b = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto d
	}
	f = 1
	g = Fn9542(m, b, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		k = b
		l = f
		goto e
	}
	h = g
f:
	c = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y == 6 {
		goto g
	}
	i = 2
	j = Fn9542(m, c, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 0 {
		r = j
		goto b
	}
	k = c
	l = i
e:
	n = 4
	o = k
	p = l
	q = 9
h:
	Fn9525(m, q, p, 0, n, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
b:
	s = 16
	C = *(*int32)(unsafe.Add(a, _consts[70]))
	if C == 0 {
		goto i
	}
j:
	D = Fn27948(m, h+s, r+s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	return
c:
	e = 2
	Fn9524(m, e, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		o = d
		p = d
		q = 1
		goto h
	}
a:
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	h = w
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	r = z
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[70])) = 25709480
	goto j
}
func Fn7993(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, i, j, d, e, k, l, q, n, g, o, p, h, r int32
	if l1 != 0 {
		goto b
	}
	h = l0
c:
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(r)
	return h - l0
b:
	f = l1
	c = l0
	a = l0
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
		f = g
		c = p
		a = n + o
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
func Fn8009(m *base.Module, l0 int32) {
	a := m.M
	var h, c, i, b, j, d, k, l, e, n, o, p, f, q, g, r int32
	var s, t int32
	_ = o
	h = m.G0
	c = h - 16
	m.G0 = c
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if i != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	return
c:
	b = Fn9459(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(d)
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = l
	e = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = Fn10034(m, n, b, c, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto e
	}
	Fn9438(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	Fn11796(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11796(m, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto d
	}
a:
	return
e:
	Fn27978(m, b)
	a = m.M
	goto b
}
func Fn8040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, s, c, t, u, g, h, v, d, w, i, x, j, k int32
	var l, n, o, p, q, y, z, r, A int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-3) <= 4294967293 {
		goto d
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 6 {
		goto e
	}
	g = 1
	h = Fn9542(m, c, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	j = c
	k = g
	l = 4
f:
	n = 9
	o = l
	p = j
	q = k
g:
	Fn9525(m, n, q, 0, o, p)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
c:
	Fn8039(m, l1, d+16, w, r, 8773973)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
h:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	r = z
	goto c
d:
	f = 1
	Fn9524(m, f, 2)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		n = f
		o = b
		p = b
		q = b
		goto g
	}
a:
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 1 {
		r = 0
		goto c
	}
	i = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == 7 {
		goto h
	}
	j = i
	k = 2
	l = 6
	goto f
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	d = u
	goto b
}
func Fn8163(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, s, b, h, t, i, u, c, j, d, k, v, l, n, o, p int32
	var w, q, e, x, r, f, y int32
	g = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	h = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != h {
		goto d
	}
	c = l0 + 48
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j == 6 {
		goto e
	}
	d = 1
	if j == d {
		f = d
		goto a
	}
	k = Fn9542(m, c, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if k != 0 {
		e = k
		goto c
	}
	l = 9
	n = c
	o = d
	p = 5
f:
	Fn9525(m, l, o, 0, p, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
g:
	m.G0 = b + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	Fn8162(m, l0, l1, l2, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		goto h
	}
	r = 262
i:
	f = r
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != 0 {
		e = q
		goto c
	}
	f = 1
	goto a
d:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = h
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
func Fn8207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, e, c, j, f, k, l, n, o, d, p, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 1 {
		goto c
	}
	c = Fn9488(m, b, 1, 24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	if b != 0 {
		goto e
	}
f:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(k)
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		goto g
	}
	g = 262
h:
	h = g
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	return 0
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[73])))
	d = o
	goto a
j:
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	d = l
	goto a
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i != 0 {
		goto j
	}
	h = 1
	goto i
d:
	return 0
e:
	base.MemoryCopy(m, f, e, b)
	goto f
g:
	g = 6
	goto h
}
func Fn8208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, e, c, j, f, k, l, n, o, d, p, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b|i != 0 {
		goto b
	}
	h = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 2 <= uint32(b) {
		goto d
	}
	if b == 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[73])))
	d = o
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		goto f
	}
	g = 262
g:
	h = g
	goto c
d:
	c = Fn9488(m, b, 1, 24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	if b != 0 {
		goto i
	}
j:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(k)
	d = c
	goto a
h:
	return 0
i:
	base.MemoryCopy(m, f, e, b)
	goto j
e:
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	d = l
	goto a
f:
	g = 6
	goto g
}
func Fn8233(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g int32
	switch l0 {
	case 0:
		g = 48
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
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	default:
	}
	if l1 == 1 {
		goto p
	}
	f = 102
q:
	g = f
a:
	return g
o:
	if l1 == 1 {
		goto r
	}
	e = 101
s:
	return e
n:
	if l1 == 1 {
		goto t
	}
	d = 100
u:
	return d
m:
	if l1 == 1 {
		goto v
	}
	c = 99
w:
	return c
l:
	if l1 == 1 {
		goto x
	}
	b = 98
y:
	return b
k:
	if l1 == 1 {
		goto z
	}
	a = 97
A:
	return a
j:
	return 57
i:
	return 56
h:
	return 55
g:
	return 54
f:
	return 53
e:
	return 52
d:
	return 51
c:
	return 50
b:
	return 49
z:
	a = 65
	goto A
x:
	b = 66
	goto y
v:
	c = 67
	goto w
t:
	d = 68
	goto u
r:
	e = 69
	goto s
p:
	f = 70
	goto q
}
func Fn8265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, p, h, i, b, q, j, r, k, l, s, d, n, o int32
	var c int32
	if uint32(l2) <= uint32(l1) {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e != 63 {
		goto d
	}
	h = l1 + 1
	i = 0
	b = Fn8273(m, l0, h, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		c = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = h
	if uint32(l2) <= uint32(b) {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if r != 35 {
		goto f
	}
	k = b + 1
	l = Fn8273(m, l0, k, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l == 0 {
		c = i
		goto b
	}
	d = l
	n = k
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = n
	c = d
b:
	return c
c:
	return l2
d:
	if e != 35 {
		c = l1
		goto b
	}
	f = l1 + 1
	g = Fn8273(m, l0, f, l2, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g != 0 {
		d = g
		n = f
		goto g
	}
	return 0
a:
	return 0
e:
	return l2
f:
	return b
}
func Fn8281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, s, d, t, u, v, w, x, c, q, y, z, A, h, e int32
	var B, f, C, g, D, i, E, j, r, k, l, n, F, G, b int32
	_ = s
	o = 2
	if l0 == 0 {
		b = o
		goto a
	}
	p = 0
	if base.B2i32(l1 == p) == base.B2i32(l2 != p) {
		b = o
		goto a
	}
	s = 23095016
	d = 0
	t = *(*int32)(unsafe.Add(a, _consts[74]))
	if t == 0 {
		c = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[75]))
	if u == 0 {
		c = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[76]))
	if v == 0 {
		c = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[77]))
	if w == 0 {
		c = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[78]))
	c = base.B2i32(x != 0)
b:
	if c != 1 {
		b = 10
		goto a
	}
	if uint32(l1) < uint32(l2) {
		goto e
	}
	q = 0
f:
	if q == 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if A == 91 {
		goto h
	}
	g = 0
	D = m.G0
	i = D - 16
	m.G0 = i
	if l1 == g {
		j = g
		goto c
	}
	if l2 == 0 {
		j = g
		goto c
	}
	E = Fn8241(m, i+12, l1, l2)
	a = m.M
	j = base.B2i32(E == 0)
c:
	m.G0 = i + 16
	if j != 0 {
		goto i
	}
	r = 3
j:
	k = l1
	l = l2
	n = r
d:
	F = Fn8282(m, l0, n, k, l, 23095016)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto k
	}
	b = F
a:
	return b
e:
	q = l1
	goto f
g:
	y = Fn8282(m, l0, 3, l1, l2, 23095016)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return y
	}
k:
	return 0
h:
	h = 1
	if l2-l1 < 2 {
		b = h
		goto a
	}
	e = l2 - 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if B != 93 {
		b = h
		goto a
	}
	f = l1 + 1
	if uint32(e) <= uint32(f) {
		b = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C|32 == 118 {
		k = f
		l = e
		n = 2
		goto d
	}
	k = f
	l = e
	n = 1
	goto d
i:
	r = g
	goto j
}
func Fn8405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, d, g, h, i, c, j int32
	e = m.G0
	b = e - 336
	m.G0 = b
	f = 25633004
	base.MemoryCopy(m, f, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[79])) = 6621
	*(*int32)(unsafe.Add(a, _consts[80])) = 8
	d = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = d
	base.MemoryFill(m, b+4, d, int32(332))
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, 8599675, 9, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 23102224
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	c = Fn9617(m, b+4, 0, 536870912)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, _consts[83])) = c
		*(*int32)(unsafe.Add(a, uint32(c)+252)) = 6622
		*(*int32)(unsafe.Add(a, uint32(c)+240)) = 25633004
		m.G0 = b + 336
		return 0
	}
a:
	return 0
}
func Fn8510(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, c, d, l, e, n, o, p, f int32
	var q int64
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9560(m, h, 8701671, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(k-32)))
	if c != 0 {
		goto c
	}
d:
	Fn11873(m, 8490889, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn27593(m, d, e+16, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = base.I32_wrap_i64(q)
	if 0 <= f {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto e
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto a
}
func Fn8735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, c, h, d, e, i, j, k, l, n int32
	var o float32
	var f, p float64
	_, _ = i, k
	g = m.G0
	b = g - 272
	m.G0 = b
	if uint32(l2-1) <= 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*float32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = d + 4
	f = base.F64_promote_f32(o)
	e = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if 31 <= uint32(e) {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	k = Fn9111(m, b+16, 255, 9100457, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	p = Fn11780(m, b+16, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
e:
	m.G0 = b + 272
	return
c:
	c = 0
	Fn8924(m, c, 2, 8485387, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 0
		goto e
	}
a:
	return
d:
	i = Fn11793(m, f, 6, 46, 101, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, c, k, f, g, d, l, h, n, o, p, q, r int32
	var s, t int64
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	b = 61
f:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if e != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[85]))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == k {
		goto b
	}
	f = c + b<<3
	s = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = s + 1
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+780))
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == l {
		goto a
	}
	h = d + b<<3
	t = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = t + 1
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = m.G0
	m.G0 = r + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = 62
	goto f
c:
	return 0
}
func Fn8832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, l, d, e, n, f, o, p, q, r, s int32
	var t, u, v, c int32
	var w, x, y int64
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+68))
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, l0, l3, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+92))
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	d = 1
	e = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+24, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	f = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+16, l2, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+100))
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	m.T0[u].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+8, l3, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 32
	return c
a:
	return 0
}
func Fn8936(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, g, b, e, c, k, d, l, h, n, o, p, q, i int32
	_ = p
	f = 0
	j = m.G0
	g = 16
	b = j - g
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = Fn9264(m, e+g, 8990680, 65673, b+12, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 7097
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7098
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 7099
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	h = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(h)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	o = n | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(o)
	p = Fn9238(m, c, h, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = f
c:
	m.G0 = b + 16
	return i
a:
	return 0
b:
	i = -1
	goto c
}
func Fn8950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, i, b, d, j, k, v, w, f, l, x, y, g, n, z, A int32
	var o, p, B, C, q, D, r, s, c, t, h, E, F, G, e, H int32
	var I, J, K, L, N, O, P, Q, R int32
	_, _, _, _, _ = H, J, L, O, Q
	if l1 == 1 {
		goto e
	}
f:
	i = 20
g:
	b = *(*int32)(unsafe.Add(a, uint32(i+l0)))
	d = 1
	if b == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == 2 {
		goto h
	}
	f = j
i:
	if f == 3 {
		goto j
	}
	g = f
k:
	if g == 4 {
		goto l
	}
	o = g
m:
	if o != 6 {
		goto c
	}
	p = 6
	B = Fn11669(m, b+16, p, 8581761, p)
	a = m.M
	if B == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != 6 {
		goto c
	}
	q = 6
	D = Fn11669(m, b+16, q, 8437788, q)
	a = m.M
	if D == 0 {
		c = d
		goto a
	}
c:
	r = Fn27927(m, b+16)
	a = m.M
	if 2 < uint32(r&255) {
		goto o
	}
	s = r
p:
	c = s
a:
	t = 1
	h = *(*int32)(unsafe.Add(a, _consts[86]))
	E = Fn27948(m, h, 8728803)
	a = m.M
	if E == 0 {
		e = t
		goto d
	}
	F = Fn27948(m, h, 8729602)
	a = m.M
	if F == 0 {
		e = t
		goto d
	}
	G = Fn27948(m, h, 8766484)
	a = m.M
	e = base.B2i32(G == 0)
d:
	switch c&255 - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	Q = Fn8985(m, 8770718, 3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	return
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if u != 0 {
		i = 24
		goto g
	}
	goto f
h:
	k = 2
	v = Fn11669(m, b+16, k, 8673057, k)
	a = m.M
	if v == 0 {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = w
	goto i
j:
	l = 3
	x = Fn11669(m, b+16, l, 8537793, l)
	a = m.M
	if x == 0 {
		c = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = y
	goto k
l:
	n = 4
	z = Fn11669(m, b+16, n, 8779819, n)
	a = m.M
	if z == 0 {
		c = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = A
	goto m
n:
	c = 2
	goto a
o:
	s = 1
	goto p
q:
	if e != 0 {
		goto s
	}
	O = Fn8985(m, 8689213, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	return
r:
	if e != 0 {
		goto t
	}
	J = Fn8985(m, 8689213, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	return
t:
	H = Fn8985(m, 9053446, 6)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		return
	}
b:
	return
s:
	L = Fn8985(m, 9018675, 6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	return
}
func Fn9057(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, b, d, i, f, j, k, l, n, e, o, g, p int32
	h = m.G0
	c = h - 16
	m.G0 = c
	b = Fn27955(m, l1)
	a = m.M
	if 2 <= uint32(b) {
		goto c
	}
	if b == 0 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	n = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[73])))
	e = n
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&64 != 0 {
		goto e
	}
	g = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	Fn9058(m, l0, c, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.G0 = c + 16
	return
c:
	d = Fn9488(m, b, 1, 24)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if b != 0 {
		goto g
	}
h:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(j)
	e = d
	goto a
b:
	return
g:
	base.MemoryCopy(m, f, l1, b)
	goto h
d:
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	e = k
	goto a
e:
	g = 6
	goto f
}
func Fn9073(m *base.Module, l0 int32) {
	a := m.M
	var s, b, t, f, g, n, i, u, j, o, k, l, v, p, w, q int32
	var c, h, x, y, d, e, z, r, A, B, C int32
	_, _ = x, B
	s = m.G0
	b = s - 16
	m.G0 = b
	t = Fn11250(m, l0, 9006824, 10)
	a = m.M
	if t == 0 {
		goto b
	}
	f = 9006824
	g = 0
	Fn27733(m)
	a = m.M
	n = Fn27947(m, f, 61)
	a = m.M
	if f == n {
		goto d
	}
	i = n - f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[87]))))
	if u != 0 {
		c = g
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[88]))
	if j == 0 {
		c = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if o == 0 {
		c = g
		goto a
	}
	k = o
	l = j + 4
e:
	v = Fn27958(m, f, k, i)
	a = m.M
	if v == 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if q != 0 {
		k = q
		l = l + 4
		goto e
	}
	c = g
a:
	h = c
h:
	if h == 0 {
		goto i
	}
	d = Fn27955(m, h)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	r = e + 16
	if d != 0 {
		goto j
	}
k:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	B = Fn11292(m, l0, 9006824, 10, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
b:
	m.G0 = b + 16
	return
d:
	h = 0
	goto h
l:
	c = p + 1
	goto a
f:
	p = k + i
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if w == 61 {
		goto l
	}
	goto g
i:
	x = Fn11310(m, l0, 9006824, 10)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto b
	}
c:
	return
j:
	base.MemoryCopy(m, r, h, d)
	goto k
}
func Fn9287(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, i, b, j, d, k, l, n, o, p, q, f, r, g, s int32
	var t, u, e, v int32
	var w int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn9460(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(d)
	w = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	k = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	n = Fn10034(m, l, b, c, d, d)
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
	Fn9438(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = -1
	if n != 0 {
		e = g
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s == 0 {
		e = g
		goto c
	}
	t = Fn11659(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t - 1
c:
	Fn11796(m, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = c + 16
		return e
	}
a:
	return 0
}
func Fn9337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, h, H, I, e, b, n, J, K, o, i, L, N, O, P, p int32
	var q, Q, R, r, f, S, T, U, c, s, V, W, t, j, X, Y int32
	var Z, aa, u, v, ab, ac, w, ad, k, x, g, ae, af, ag, d, y int32
	var ah, ai, z, l, aj, ak, al, am, A, B, an, ao, C, D, E, F int32
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(h)+68))
	I = base.I32_div_s(l1-H, int32(7))
	e = *(*int32)(unsafe.Add(a, uint32(G+I)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 <= n {
		J = *(*int32)(unsafe.Add(a, uint32(b)+36))
		K = base.I32_div_s(l2-J, int32(36))
		Fn9424(m, b, K, n)
		a = m.M
		o = -1
		*(*int32)(unsafe.Add(a, uint32(l2)+32)) = o
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = o
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 <= i {
		L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		if L != i {
			N = *(*int32)(unsafe.Add(a, uint32(b)+36))
			O = base.I32_div_s(l2-N, int32(36))
			Fn9424(m, b, O, i)
			a = m.M
		} else {
			P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
			*(*int32)(unsafe.Add(a, uint32(l2)+28)) = P
		}
		p = -1
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = p
		*(*int32)(unsafe.Add(a, uint32(l2))) = p
	} else {
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 0 <= q {
		Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
		R = base.I32_div_s(l2-Q, int32(36))
		Fn9424(m, b, R, q)
		a = m.M
		r = -1
		*(*int32)(unsafe.Add(a, uint32(l2)+28)) = r
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -1
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = *(*int32)(unsafe.Add(a, uint32(h)+68))
	U = base.I32_div_s(f-T, int32(28))
	c = S + U*36
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 <= s {
		V = *(*int32)(unsafe.Add(a, uint32(b)+36))
		W = base.I32_div_s(c-V, int32(36))
		Fn9424(m, b, W, s)
		a = m.M
		t = -1
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= j {
		X = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if X != j {
			Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
			Z = base.I32_div_s(c-Y, int32(36))
			Fn9424(m, b, Z, j)
			a = m.M
		} else {
			aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
			*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
		}
		u = -1
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
		*(*int32)(unsafe.Add(a, uint32(c))) = u
	} else {
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 <= v {
		ab = *(*int32)(unsafe.Add(a, uint32(b)+36))
		ac = base.I32_div_s(c-ab, int32(36))
		Fn9424(m, b, ac, v)
		a = m.M
		w = -1
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -1
	ad = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ad != 0 {
		k = e + 36
		x = 0
		for {
			g = *(*int32)(unsafe.Add(a, uint32(k)))
			ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
			af = *(*int32)(unsafe.Add(a, uint32(h)+68))
			ag = base.I32_div_s(g-af, int32(28))
			d = ae + ag*36
			y = *(*int32)(unsafe.Add(a, uint32(d)+8))
			if 0 <= y {
				ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
				ai = base.I32_div_s(d-ah, int32(36))
				Fn9424(m, b, ai, y)
				a = m.M
				z = -1
				*(*int32)(unsafe.Add(a, uint32(d)+32)) = z
				*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
			} else {
			}
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			if 0 <= l {
				aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if aj != l {
					ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
					al = base.I32_div_s(d-ak, int32(36))
					Fn9424(m, b, al, l)
					a = m.M
				} else {
					am = *(*int32)(unsafe.Add(a, uint32(d)+24))
					*(*int32)(unsafe.Add(a, uint32(d)+28)) = am
				}
				A = -1
				*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
				*(*int32)(unsafe.Add(a, uint32(d))) = A
			} else {
			}
			B = *(*int32)(unsafe.Add(a, uint32(d)+4))
			if 0 <= B {
				an = *(*int32)(unsafe.Add(a, uint32(b)+36))
				ao = base.I32_div_s(d-an, int32(36))
				Fn9424(m, b, ao, B)
				a = m.M
				C = -1
				*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
			*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
			*(*int64)(unsafe.Add(a, uint32(g)+8)) = -1
			D = x + 1
			E = *(*int32)(unsafe.Add(a, uint32(e)+32))
			if uint32(D) < uint32(E) {
				k = k + 4
				x = D
				continue
			}
			break
			break
		}
		F = E + 2
	} else {
		F = 2
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	return F
}
func Fn9425(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, k, e, au, D, E, o, f, av, F, r, aw, ax, G, H, ay int32
	var az, I, s, aA, aB, J, K, aC, L, t, aD, aE, N, O, aF, u int32
	var aG, aH, P, Q, aI, R, b, aJ, l, g, aK, S, T, p, h, aL int32
	var U, v, aM, aN, V, W, aO, aP, X, w, aQ, aR, Y, Z, aS, aa int32
	var x, aT, aU, ab, ac, aV, y, aW, aX, ad, ae, aY, aZ, af, d, n int32
	var i, a0, ag, ah, q, j, a1, ai, z, a2, a3, aj, ak, a4, a5, al int32
	var A, a6, a7, am, an, a8, ao, B, a9, ba, ap, aq, bb, C, bc, bd int32
	var ar, as, be, at int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 <= c {
		goto g
	}
h:
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 <= b {
		goto i
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 0 <= d {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -1
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = base.I32_div_s(l2-k, int32(36))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	D = au + c<<5
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if e != E {
		goto m
	}
	u = k + e*36
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if c != aG {
		goto n
	}
	Q = 24
o:
	aI = *(*int32)(unsafe.Add(a, uint32(u+Q)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aI
a:
	R = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = R
	goto h
m:
	o = E
b:
	f = k + o*36
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c == av {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == az {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if L != e {
		o = L
		goto b
	}
	t = k + e*36
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if c != aD {
		goto r
	}
	O = 24
s:
	aF = *(*int32)(unsafe.Add(a, uint32(t+O)))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aF
	goto a
p:
	F = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if F != e {
		o = F
		goto b
	}
	r = k + e*36
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if c != aw {
		goto t
	}
	H = 24
u:
	ay = *(*int32)(unsafe.Add(a, uint32(r+H)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ay
	goto a
t:
	ax = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ax == c {
		goto v
	}
	G = 32
w:
	H = G
	goto u
v:
	G = 28
	goto w
q:
	I = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if I != e {
		o = I
		goto b
	}
	s = k + e*36
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if c != aA {
		goto x
	}
	K = 24
y:
	aC = *(*int32)(unsafe.Add(a, uint32(s+K)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aC
	goto a
x:
	aB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aB == c {
		goto z
	}
	J = 32
A:
	K = J
	goto y
z:
	J = 28
	goto A
r:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aE == c {
		goto B
	}
	N = 32
C:
	O = N
	goto s
B:
	N = 28
	goto C
n:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aH == c {
		goto D
	}
	P = 32
E:
	Q = P
	goto o
D:
	P = 28
	goto E
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aJ != b {
		goto F
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = aZ
G:
	af = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	goto j
F:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = base.I32_div_s(l2-l, int32(36))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = aK + b<<5
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if g != T {
		goto H
	}
	y = l + g*36
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if b != aW {
		goto I
	}
	ae = 24
J:
	aY = *(*int32)(unsafe.Add(a, uint32(y+ae)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aY
c:
	goto G
H:
	p = T
d:
	h = l + p*36
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b == aL {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == aP {
		goto L
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if aa != g {
		p = aa
		goto d
	}
	x = l + g*36
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if b != aT {
		goto M
	}
	ac = 24
N:
	aV = *(*int32)(unsafe.Add(a, uint32(x+ac)))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aV
	goto c
K:
	U = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if U != g {
		p = U
		goto d
	}
	v = l + g*36
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if b != aM {
		goto O
	}
	W = 24
P:
	aO = *(*int32)(unsafe.Add(a, uint32(v+W)))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aO
	goto c
O:
	aN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aN == b {
		goto Q
	}
	V = 32
R:
	W = V
	goto P
Q:
	V = 28
	goto R
L:
	X = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if X != g {
		p = X
		goto d
	}
	w = l + g*36
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if b != aQ {
		goto S
	}
	Z = 24
T:
	aS = *(*int32)(unsafe.Add(a, uint32(w+Z)))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aS
	goto c
S:
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aR == b {
		goto U
	}
	Y = 32
V:
	Z = Y
	goto T
U:
	Y = 28
	goto V
M:
	aU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aU == b {
		goto W
	}
	ab = 32
X:
	ac = ab
	goto N
W:
	ab = 28
	goto X
I:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aX == b {
		goto Y
	}
	ad = 32
Z:
	ae = ad
	goto J
Y:
	ad = 28
	goto Z
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = base.I32_div_s(l2-n, int32(36))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = a0 + d<<5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if i != ah {
		goto aa
	}
	C = n + i*36
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if d != bc {
		goto ab
	}
	as = 24
ac:
	be = *(*int32)(unsafe.Add(a, uint32(C+as)))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = be
e:
	at = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = at
	goto l
aa:
	q = ah
f:
	j = n + q*36
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if d == a1 {
		goto ad
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == a5 {
		goto ae
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if ao != i {
		q = ao
		goto f
	}
	B = n + i*36
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if d != a9 {
		goto af
	}
	aq = 24
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(B+aq)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bb
	goto e
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ai != i {
		q = ai
		goto f
	}
	z = n + i*36
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if d != a2 {
		goto ah
	}
	ak = 24
ai:
	a4 = *(*int32)(unsafe.Add(a, uint32(z+ak)))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = a4
	goto e
ah:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a3 == d {
		goto aj
	}
	aj = 32
ak:
	ak = aj
	goto ai
aj:
	aj = 28
	goto ak
ae:
	al = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if al != i {
		q = al
		goto f
	}
	A = n + i*36
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if d != a6 {
		goto al
	}
	an = 24
am:
	a8 = *(*int32)(unsafe.Add(a, uint32(A+an)))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = a8
	goto e
al:
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if a7 == d {
		goto an
	}
	am = 32
ao:
	an = am
	goto am
an:
	am = 28
	goto ao
af:
	ba = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if ba == d {
		goto ap
	}
	ap = 32
aq:
	aq = ap
	goto ag
ap:
	ap = 28
	goto aq
ab:
	bd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bd == d {
		goto ar
	}
	ar = 32
as:
	as = ar
	goto ac
ar:
	ar = 28
	goto as
}
func Fn9481(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, h, i, j, k, c, l, d, n, o, p int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[91]))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if b == j {
		goto e
	}
	Fn9435(m, 8903246)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G0
	m.G0 = p + 32
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+212))
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	return
f:
	Fn9435(m, 9238065)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k - 32
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l0 == c {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l ^ (l0 + 28 ^ (int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(d)%32)) ^ base.I32_rotr(c, d)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	goto b
}
func Fn9522(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, b, x, y, c, d, z, A, e int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch f - 1 {
	case 0:
		goto a
	case 1, 2:
		goto b
	case 3:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	default:
		e = 0
	}
i:
	return e
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b = Fn11325(m, 25640828, w)
	a = m.M
	if b == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c = y
k:
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	if c != 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+192))
	e = A
	goto i
g:
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	return u
f:
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+184))
	return s
e:
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+120))
	return q
d:
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+180))
	return o
c:
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+176))
	return l
b:
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+172))
	return j
a:
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+168))
	return h
j:
	c = 0
	goto k
l:
	z = *(*int32)(unsafe.Add(a, uint32(d)+188))
	return z
}
func Fn9530(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, l, d, n, o, e, p, q, f, g, r, h, i, s, t int32
	var u, j, b, v, w int32
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	if l != 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l1&-2 == 16 {
		goto e
	}
	if 3 < uint32(l1-30) {
		goto c
	}
	if d != 6 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o + e
	p = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	Fn9532(m, l0, 8683373, c+e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
b:
	m.G0 = c + 32
	return
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if f == 10 {
		goto f
	}
	h = l2
	i = f
g:
	switch i&255 - 2 {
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
		j = 8710061
	}
w:
	b = j
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	v = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	Fn9532(m, l0, 8679582, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	goto b
e:
	if d != 6 {
		goto c
	}
	Fn9533(m, l0, 8540414, 0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
d:
	return
u:
	j = 8704188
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
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = u + 16
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	i = r
	goto g
}
func Fn9597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, j, d, b, k, e, f, g, l, n, o, p, q, r, h int32
	var s, t int32
	_ = o
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if j&64 != 0 {
		goto c
	}
	d = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	b = Fn9485(m, l2&-8+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	e = b + 16
	if l2 != 0 {
		goto e
	}
f:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+e))) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, b, c, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	Fn11796(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = c + 16
	return
c:
	d = 6
	goto d
a:
	return
e:
	base.MemoryCopy(m, e, l1, l2)
	goto f
}
func Fn9764(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, n, f, o, g, h, p, i, j, k, l, q, c, d, r, s int32
	var t, u, v, e, w, x int32
	b = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != b {
		goto c
	}
	h = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 8 {
		goto d
	}
	i = 18
	j = h
	k = 9
	l = 1
e:
	Fn9525(m, k, l, 0, i, j)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	d = Fn11537(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != 0 {
		e = b
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u != 23221520 {
		e = b
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	e = int32(uint32(v&32) >> 5)
b:
	w = Fn11343(m, d, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	return
c:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		g = 0
		i = g
		j = 0
		k = b
		l = g
		goto e
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	return
}
func Fn9780(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, g, A, B, C, o, p, h, q, i, j, D int32
	var r, E, c, s, k, t, d, l, F, u, e, G, H, I, J, v int32
	var n, K, f, L, N, O int32
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1024
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	y = Fn9560(m, x, 8701667, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.I32_popcnt(g) != 1 {
		goto h
	}
	switch base.I32_ctz(g) - 8 {
	case 0:
		goto i
	case 1, 2, 6:
		o = g
		goto f
	default:
	}
h:
	Fn9533(m, 2, 9122342, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	if p != 0 {
		c = p
		goto c
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[68]))
	if q == h {
		c = h
		goto c
	}
	i = q
j:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if r != 0 {
		i = r
		goto j
	}
	c = h
c:
	s = *(*int32)(unsafe.Add(a, _consts[94]))
	if s != -1 {
		f = s
		goto d
	}
	k = 0
	t = *(*int32)(unsafe.Add(a, _consts[68]))
	if t == k {
		f = k
		goto d
	}
	d = t
m:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l != 0 {
		goto n
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if u != 0 {
		d = u
		goto m
	}
	f = k
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11858(m, o, c, f, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	Fn11863(m, 8192, 8940547, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = C
	goto f
p:
	E = *(*int32)(unsafe.Add(a, uint32(j)+104))
	c = E
	goto c
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if D != 1 {
		goto p
	}
	goto l
q:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	if H == 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if I != 149 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if J != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[95]))
	if v != 0 {
		n = v
		goto g
	}
e:
	n = e
g:
	K = *(*int32)(unsafe.Add(a, uint32(n)+20))
	f = K
	goto d
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if F != 1 {
		goto q
	}
	goto o
r:
	G = *(*int32)(unsafe.Add(a, uint32(l)+68))
	n = G
	goto g
}
func Fn9793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, f, r, s, e, c, d, t, g int32
	var u, v, w, h, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	l = Fn9560(m, k, 8622652, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	f = Fn11325(m, 25640828, q)
	a = m.M
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	e = s
e:
	if e != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+44))
	h = w
	i = 6
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto c
d:
	e = 0
	goto e
f:
	c = Fn27955(m, e)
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
	g = d + 16
	if c != 0 {
		goto h
	}
i:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(u)
	h = d
	i = 262
	goto g
h:
	base.MemoryCopy(m, g, e, c)
	goto i
}
func Fn9796(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, d, r, c, e, s, t int32
	var u, v, f, g int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	k = Fn9560(m, j, 8989366, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = Fn11253(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if p == 1 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[97]))
	c = r
	e = d * 24
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if s != 0 {
		goto f
	}
c:
	f = 24
	g = e - f
	if g != 0 {
		c = c + f
		e = g
		goto e
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	Fn11520(m, 25639772, 7325, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	Fn9592(m, l1, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, e, o, p, q, c, r, f, s, g, h, i, t int32
	var u, d, v, w, b int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if j != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = g
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	i = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if t != 2 {
		b = i
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	if u&128 != 0 {
		b = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if d&1 == 0 {
		b = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[101]))
	w = *(*int32)(unsafe.Add(a, uint32(v+d)))
	b = w
a:
	return b
b:
	k = 25637248
	l = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[99])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	e = *(*int32)(unsafe.Add(a, _consts[99]))
	o = *(*int32)(unsafe.Add(a, _consts[100]))
	if e == o {
		goto d
	}
	c = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	r = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = r + 16
	f = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	s = *(*int32)(unsafe.Add(a, _consts[99]))
	h = (s - f) >> 4
	goto c
d:
	Fn11217(m, k)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[99]))
		c = q
		goto e
	}
	return 0
}
func Fn9853(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, u, d, v, w, x, e, f, y, V, z, W, A, g, B int32
	var h, X, Y, b, i, C, Z, D, E, F, j, k, G, aa, H, ab int32
	var I, l, J, n, ac, ad, c, K, L, ae, N, O, P, o, p, Q int32
	var af, R, ag, S, q, T, r, U int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+260))
	d = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if s == d {
		goto g
	}
	b = s
	i = t
h:
	C = *(*int32)(unsafe.Add(a, uint32(i)+264))
	Z = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if Z == b {
		goto i
	}
	c = b
	K = i
j:
	L = *(*int32)(unsafe.Add(a, uint32(K)+84))
	ae = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if ae != c {
		goto k
	}
	N = 16
	O = l0 + N
	P = L + N
	if O == P {
		goto l
	}
	if c == 0 {
		goto a
	}
	o = O
	p = P
	Q = c
m:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[38]))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[38]))))
	if R == S {
		goto n
	}
	r = R - S
b:
	if r != 0 {
		goto o
	}
	U = 3
p:
	return U
g:
	v = 16
	w = l0 + v
	x = u + v
	if w == x {
		goto q
	}
	if d == 0 {
		goto c
	}
	e = w
	f = x
	y = d
r:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[38]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[38]))))
	if z == A {
		goto s
	}
	h = z - A
d:
	if h == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Y
	i = X
	goto h
q:
	h = 0
	goto d
c:
	h = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto d
s:
	g = 1
	B = y - g
	if B != 0 {
		e = e + g
		f = f + g
		y = B
		goto r
	}
	goto c
t:
	return 1
i:
	D = 16
	E = l0 + D
	F = C + D
	if E == F {
		goto u
	}
	if b == 0 {
		goto e
	}
	j = E
	k = F
	G = b
v:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[38]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[38]))))
	if H == I {
		goto w
	}
	n = H - I
f:
	if n == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = ad
	K = ac
	goto j
u:
	n = 0
	goto f
e:
	n = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto f
w:
	l = 1
	J = G - l
	if J != 0 {
		j = j + l
		k = k + l
		G = J
		goto v
	}
	goto e
x:
	return 2
k:
	return 0
l:
	r = 0
	goto b
a:
	r = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto b
n:
	q = 1
	T = Q - q
	if T != 0 {
		o = o + q
		p = p + q
		Q = T
		goto m
	}
	goto a
o:
	U = 0
	goto p
}
func Fn9996(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, f, w, x, j, c, b, y, k, z, g, h, l, n, o, d int32
	var p, e, q, r, A, B, s, t, C, D, i, E, F, G, H, u int32
	var I, J, K int32
	v = m.G0
	f = v - 16
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b = *(*int32)(unsafe.Add(a, _consts[102]))
	if c != b {
		goto e
	}
	s = j
	t = b
f:
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+124))
	i = Fn9653(m, t, s, D, 1, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	if F != 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if G == 10 {
		goto g
	}
	u = i
h:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	J = Fn9995(m, I, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
c:
	m.G0 = f + 16
	return
d:
	Fn9523(m)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto c
	}
b:
	return
e:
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
	goto f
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
g:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	u = H + 8
	goto h
}
func Fn10070(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, j, k, l, c, n, d, o, e, p int32
	f = m.G0
	a = f - 48
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	Fn10056(m, l0, g-20, l1, a+44, a+40, a+36, a+32, a+28)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+28))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = i
	j = *(*int32)(unsafe.Add(b, uint32(a)+36))
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	k = *(*int32)(unsafe.Add(b, uint32(a)+40))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = k
	l = *(*int32)(unsafe.Add(b, uint32(a)+44))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l
	c = *(*int32)(unsafe.Add(b, uint32(a)+32))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	Fn11871(m, 8920327, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	e = o - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto b
	}
	if d&128 != 0 {
		goto c
	}
	Fn9438(m, c)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = a + 48
	return
a:
	return
c:
	Fn27978(m, c)
	b = m.M
	goto b
}
func Fn10085(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, b, o, p, e, q, c, f, g, r, h, i, s, j, k int32
	var l, t int32
	d = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	if l0 == d {
		c = d
	} else {
		if l1 == 0 {
			c = d
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			if uint32(o) < uint32(l1) {
				c = d
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				e = 20
				q = *(*int32)(unsafe.Add(a, uint32(p+l1*e-e)))
				c = q + 16
			}
		}
	}
	f = 9355702
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(g)+4))
		h = 9158084
		i = r + 16
	} else {
		h = f
		i = f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		j = 9258561
	} else {
		j = 9355702
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	if c != 0 {
		k = c
	} else {
		k = 9355702
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = k
	if c != 0 {
		l = 9272308
	} else {
		l = 9355702
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn11863(m, 2, 8681733, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn10123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, n, o, p, q, d, r, e, s, t int32
	var u, v, f, w, g, x, y, z int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto d
	}
	b = l2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto f
	}
	c = l3
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11647(m, l0+l, b, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if p&6 == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if q == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if u&6 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = w - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10091(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25636024
		goto e
	}
a:
	return 0
f:
	Fn10093(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25636024
	goto g
}
func Fn10129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, n, o, p, q, d, r, e, s, t int32
	var u, v, f, w, g, x, y, z int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto d
	}
	b = l2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto f
	}
	c = l3
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11651(m, l0+l, b, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if p&6 == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if q == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if u&6 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = w - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10091(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25636024
		goto e
	}
a:
	return 0
f:
	Fn10093(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25636024
	goto g
}
func Fn10134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, n, o, p, q, d, r, e, s, t int32
	var u, v, f, w, g, x, y, z int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto d
	}
	b = l2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto f
	}
	c = l3
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11652(m, l0+l, b, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if p&6 == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if q == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if u&6 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = w - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10091(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25636024
		goto e
	}
a:
	return 0
f:
	Fn10093(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25636024
	goto g
}
func Fn10147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, n, o, p, q, d, r, e, s, t int32
	var u, v, f, w, g, x, y, z int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto d
	}
	b = l2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto f
	}
	c = l3
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11657(m, l0+l, b, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if p&6 == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if q == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if u&6 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = w - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10091(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25636024
		goto e
	}
a:
	return 0
f:
	Fn10093(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25636024
	goto g
}
func Fn10153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, n, o, p, q, d, r, e, s, t int32
	var u, v, f, w, g, x, y, z int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto d
	}
	b = l2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto f
	}
	c = l3
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11666(m, l0+l, b, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if p&6 == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if q == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if u&6 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = w - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10091(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25636024
		goto e
	}
a:
	return 0
f:
	Fn10093(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25636024
	goto g
}
func Fn10158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, n, o, p, q, d, r, e, s, t int32
	var u, v, f, w, g, x, y, z int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto d
	}
	b = l2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto f
	}
	c = l3
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11667(m, l0+l, b, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if p&6 == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if q == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if u&6 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = w - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10091(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25636024
		goto e
	}
a:
	return 0
f:
	Fn10093(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25636024
	goto g
}
func Fn10171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, n, o, p, q, d, r, e, s, t int32
	var u, v, f, w, g, x, y, z int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto d
	}
	b = l2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto f
	}
	c = l3
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11663(m, l0+l, b, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if p&6 == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if q == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if u&6 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = w - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10091(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25636024
		goto e
	}
a:
	return 0
f:
	Fn10093(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25636024
	goto g
}
func Fn10175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, n, o, p, q, d, r, e, s, t int32
	var u, v, f, w, g, x, y, z int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto d
	}
	b = l2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto f
	}
	c = l3
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11664(m, l0+l, b, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if p&6 == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if q == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if u&6 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = w - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10091(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25636024
		goto e
	}
a:
	return 0
f:
	Fn10093(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25636024
	goto g
}
func Fn10179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, n, o, p, q, d, r, e, s, t int32
	var u, v, f, w, g, x, y, z int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto d
	}
	b = l2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto f
	}
	c = l3
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11665(m, l0+l, b, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if p&6 == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if q == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if u&6 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = w - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10091(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25636024
		goto e
	}
a:
	return 0
f:
	Fn10093(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25636024
	goto g
}
func Fn10417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, f, g, p, b, h, i, d, j, q, r, k, l, n, s int32
	var e, t, u int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f == 12 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
		b = g
		h = p
	} else {
		b = c
		h = f
	}
	if h&255 == 4 {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		d = i - 1
		if i <= d {
			j = 5
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
			*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
			k = 2097152
			l = -1042284544
			n = j
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			q = *(*int32)(unsafe.Add(a, uint32(b)+4))
			r = *(*int32)(unsafe.Add(a, uint32(b)+8))
			k = d
			l = q
			n = r
		}
		s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + s
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
		*(*int32)(unsafe.Add(a, uint32(e))) = k
		return l1 + 28
	}
	t = Fn10416(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		return 0
	}
	return t
}
func Fn10513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, c, j, d, k, l, b, n, e, o, p, q, r, s, t int32
	var u, f, v, g, w, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = Fn11256(m, int32(uint32(i)>>2))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = l0 + h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if k&2 != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if n != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	r = Fn11300(m, q, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	Fn10086(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if u == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	g = v - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return y + 28
a:
	return 0
c:
	Fn11264(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	goto f
}
func Fn10802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, b, g, h, c, i, n, j, o, p, q, r, d, e, s int32
	var k, t int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = f + l
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = g - 1
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(i) <= uint32(h) {
		goto b
	}
	j = h
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+j*20)+11)))
	if p&2 == 0 {
		goto a
	}
	q = Fn10801(m, l0, l1, g, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	return q
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if k&65280 != 0 {
		goto e
	}
f:
	return l1 + 28
b:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if n&64 == 0 {
		goto a
	}
	j = i
	goto c
d:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	goto f
}
func Fn10958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, c, j, k, d, e, l, n, o, f, g, p, q, r, h int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if 2 <= uint32(i) {
		goto a
	}
	h = l1 + 28
b:
	return h
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + k
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if e&65280 != 0 {
		goto c
	}
d:
	n = 25491588
	o = *(*int32)(unsafe.Add(a, _consts[103]))
	f = o - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		goto e
	}
f:
	p = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if p != 1 {
		h = g
		goto b
	}
	q = Fn10119(m, l0, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	return q
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto f
g:
	return 0
}
func Fn11007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, o, p, c, q, i, r, d, e, s, j, t, u, v int32
	var f, k, w, g, h int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if l == 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = 0
	Fn11869(m, j, 8513805, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	return v
a:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	return l1 + 28
b:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
	g = k
	h = 262
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 == 0 {
		f = c
		k = b
		goto b
	}
	g = b
	h = 6
	goto a
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + r
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 == 0 {
		f = e
		k = d
		goto b
	}
	g = d
	h = 6
	goto a
e:
	return 0
}
func Fn11009(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, e, o, p, q, r, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, f, F, G, g, b, H, h, c, I, J, K, i, j int32
	var L, d, N, k, O, l, P, Q, R int32
	var S int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch o - 1 {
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
		g = 0
	}
l:
	b = g
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + H
	if b != 0 {
		goto m
	}
	c = Fn9460(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(J)
	S = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	K = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	i = c
	j = 262
n:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if N == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	l = O - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	return R + 28
k:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = Fn11511(m, D)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	if E != 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+192))
	g = G
	goto l
j:
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	b = C
	goto a
i:
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+184))
	b = A
	goto a
h:
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+120))
	b = y
	goto a
g:
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+180))
	b = w
	goto a
f:
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+176))
	b = u
	goto a
e:
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+172))
	b = s
	goto a
d:
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+168))
	b = q
	goto a
o:
	F = *(*int32)(unsafe.Add(a, uint32(f)+188))
	b = F
	goto a
m:
	i = b
	j = 6
	goto n
b:
	return 0
}
func Fn11229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, o, p, q, r, s, d, e, c, f, g, h, i int32
	var t, u, v, w, j int32
	_ = u
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if p != 0 {
		goto a
	}
	Fn11227(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	s = r | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(s)
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if e == 0 {
		goto e
	}
	i = e
f:
	t = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if t != 0 {
		goto c
	}
	u = Fn11226(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if w != 0 {
		goto g
	}
	j = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	return
d:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
b:
	return
e:
	c = d
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if f != 0 {
		c = f
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if g != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	i = c
	goto f
j:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h
	goto k
g:
	j = 3
	goto h
}
func Fn11323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, y, z, A, d, e, B, q, f, r, b, c, C, g, D, h int32
	var i, j, s, t, u, k, v, l, w, n, x, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto d
	}
	d = p
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(e+(B|d)<<2)))
	if q == -1 {
		goto f
	}
	f = q + e
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if r == l1 {
		o = f
		goto b
	}
	b = f
	c = r
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if C != d {
		goto a
	}
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != D {
		goto a
	}
	h = 0
	if g == h {
		l = h
		goto c
	}
	i = c + 16
	j = l1 + 16
	s = g
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t == u {
		goto i
	}
	l = t - u
c:
	if l == 0 {
		o = b
		goto b
	}
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w == -1 {
		goto j
	}
	n = w + e
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != l1 {
		b = n
		c = x
		goto g
	}
	o = n
b:
	return o
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = Fn11766(m, l1+16, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = A
	goto e
f:
	return 0
i:
	k = 1
	v = s - k
	if v != 0 {
		i = i + k
		j = j + k
		s = v
		goto h
	}
	l = h
	goto c
j:
	return 0
}
func Fn11328(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, l, n, o, d, e, p, h, i, f, g, q, j, k, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if l&4 != 0 {
		goto b
	}
	if a == 0 {
		c = a
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = o + a*24 - 16
	g = 1 - a
c:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if q == 0 {
		goto d
	}
	c = 0 - g
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	return
e:
	d = n + a<<4 - 8
	e = 1 - a
f:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0 - e
	return
b:
	if a == 0 {
		c = a
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	goto e
g:
	h = 1
	i = e + h
	if i != h {
		d = d - 16
		e = i
		goto f
	}
	c = a
	goto a
d:
	j = 1
	k = g + j
	if k != j {
		f = f - 24
		g = k
		goto c
	}
	c = a
	goto a
}
func Fn11399(m *base.Module, l0 int32) {
	a := m.M
	var d, e, j, k, f, b, g, l, h, n, c, o, p, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if j&64 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto c
	}
	Fn27978(m, e)
	a = m.M
c:
	b = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if b == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	h = l - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		goto d
	}
	Fn9438(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
a:
	c = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	i = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	Fn27978(m, c)
	a = m.M
b:
	Fn27978(m, d)
	a = m.M
	return
d:
	Fn27978(m, b)
	a = m.M
	goto a
e:
	return
}
func Fn11436(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, j, k, f, l, n, o, b, g, p, q, d, e, r, h int32
	var s int32
	var t int64
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(i)+244))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Fn10032(m, k, f, l, l1, c, c, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o != 10 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g - 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if h&65280 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
b:
	return
a:
	return
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	Fn9481(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
}
func Fn11441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, n, b, g, h, i, d, o, p, j, q, r, s, t, u, k int32
	var v, e, w, x, l, y, z, f int32
	_ = y
	c = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	g = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = Fn11432(m, h, i, c, 8774114, 9, b+16, c, c, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch p {
	case 0:
		e = g
		goto c
	case 1:
		f = g
		goto b
	default:
		k = g
	case 6:
		goto d
	}
e:
	Fn11796(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = k
c:
	if e != -1 {
		f = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	if w != 0 {
		f = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	l = 0
	y = Fn10001(m, l, l, 9080768, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = -1
b:
	m.G0 = b + 32
	return f
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = Fn9495(m, j+16, q)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = r
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		u = *(*int32)(unsafe.Add(a, uint32(t)+12))
		*(*int32)(unsafe.Add(a, uint32(l2))) = u
		k = 0
		goto e
	}
a:
	return 0
}
func Fn11496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, h, n, H, I, o, p, i, d, q, J, K, L, r, N int32
	var s, O, t, u, e, P, Q, v, j, k, R, w, S, c, x, T int32
	var U, y, l, z, A, V, f, B, W, C, X, D, E, F, g int32
	_ = G
	G = 25636660
	b = l0
h:
	h = (l1 - b - 32) >> 4
	if h < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if H <= h {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+184))
	o = *(*int32)(unsafe.Add(a, uint32(I+h<<2)))
	if o == 0 {
		l = b
		goto d
	}
	g = o
a:
	return g
d:
	z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if A != 0 {
		goto i
	}
j:
	F = 0
k:
	g = F
	goto a
l:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+184))
	y = *(*int32)(unsafe.Add(a, uint32(U+(l1-c-32)>>2)))
	if y != 0 {
		g = y
		goto a
	}
	l = c
	goto d
c:
	p = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i < p {
		g = p
		goto a
	}
	if 1073741824 <= uint32(i) {
		goto m
	}
	c = b
	x = i
n:
	if x&1073741824 != 0 {
		b = c
		goto h
	}
	goto l
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = 0
	J = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if J&4 != 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, _consts[107]))
	O = *(*int32)(unsafe.Add(a, _consts[108]))
	t = *(*int32)(unsafe.Add(a, uint32(s+(O|d)<<2)))
	if t == -1 {
		j = q
		goto b
	}
	u = t
p:
	e = u + s
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if P != d {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if Q != 0 {
		goto e
	}
	k = e
f:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	w = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c = w
	x = S
	goto n
b:
	k = j
	goto f
o:
	K = *(*int32)(unsafe.Add(a, _consts[109]))
	if uint32(d) < uint32(K) {
		goto q
	}
r:
	k = 0
	goto f
q:
	L = *(*int32)(unsafe.Add(a, _consts[107]))
	r = L + d<<4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if N != 0 {
		j = r
		goto b
	}
	goto r
s:
	j = q
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != -1 {
		u = v
		goto p
	}
	goto s
i:
	V = *(*int32)(unsafe.Add(a, uint32(z)+104))
	f = V
	B = A * 24
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if W != 0 {
		goto u
	}
g:
	D = 24
	E = B - D
	if E != 0 {
		f = f + D
		B = E
		goto t
	}
	goto j
u:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if X == l1-l {
		F = C
		goto k
	}
	goto g
	goto g
}
func Fn11589(m *base.Module, l0 int32) {
	a := m.M
	var b, c, h, e, k, i, d, f, l, g, n, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if uint32(c) < 2 {
		} else {
			h = b + 4
			if c&1 == 0 {
				e = *(*int32)(unsafe.Add(a, uint32(h)))
				if e&1 == 0 {
					k = *(*int32)(unsafe.Add(a, uint32(e)+4))
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = k | 256
				} else {
				}
				i = b + 8
			} else {
				i = h
			}
			if c&1073741823 == 2 {
			} else {
				d = i
				for {
					f = *(*int32)(unsafe.Add(a, uint32(d)))
					if f&1 == 0 {
						l = *(*int32)(unsafe.Add(a, uint32(f)+4))
						*(*int32)(unsafe.Add(a, uint32(f)+4)) = l | 256
					} else {
					}
					g = *(*int32)(unsafe.Add(a, uint32(d+4)))
					if g&1 == 0 {
						n = *(*int32)(unsafe.Add(a, uint32(g)+4))
						*(*int32)(unsafe.Add(a, uint32(g)+4)) = n | 256
					} else {
					}
					j = d + 8
					if j != b+c<<2 {
						d = j
						continue
					}
					break
					break
				}
			}
		}
	}
	return
}
func Fn11673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, d, n, b, e, o, p, f, q, c, g, h, r, s, t int32
	var u, i, v, w, x, j, y int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k == 6 {
		goto d
	}
	d = Fn11646(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = d
	e = d
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o == 6 {
		goto f
	}
	f = Fn11646(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = f
	g = f
g:
	h = 16
	r = *(*int32)(unsafe.Add(a, _consts[70]))
	if r == 0 {
		goto h
	}
i:
	s = Fn27948(m, e+h, g+h)
	a = m.M
	if b == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if t&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	if c == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	return s
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 0
	e = l
	goto e
a:
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 0
	g = p
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[70])) = 25709480
	goto i
}
func Fn11751(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, i, d, b, j, k, l, n, e, c, o, p, q, r, f int32
	var s, t int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	switch l0 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
a:
	t = m.G0
	m.G0 = t + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = 0
g:
	o = *(*int32)(unsafe.Add(a, _consts[110]))
	p = *(*int32)(unsafe.Add(a, _consts[111]))
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o+p*c, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto a
	}
	f = c + 1
	s = *(*int32)(unsafe.Add(a, _consts[112]))
	if f < s {
		c = f
		goto g
	}
	goto a
d:
	d = *(*int32)(unsafe.Add(a, _consts[112]))
	if d <= 0 {
		goto a
	}
	b = d + 1
h:
	j = *(*int32)(unsafe.Add(a, _consts[110]))
	k = *(*int32)(unsafe.Add(a, _consts[111]))
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j+k*(b-2), l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto a
	}
	e = b - 1
	if 2 <= e {
		b = e
		goto h
	}
	goto a
e:
	i = *(*int32)(unsafe.Add(a, _consts[112]))
	if i <= 0 {
		goto a
	}
	goto f
b:
	return
}
func Fn11908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, F, b, i, c, G, r, s, H, I, j, d, t, f, g, u int32
	var v, w, e, h, x, y, z, J, A, K, k, l, B, L, C, D int32
	var N, n, O, P, o, p int32
	var E int64
	q = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[113]))
	if i == q {
		p = q
		goto a
	}
	c = l1
f:
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r = 0
	s = Fn12016(m, G, l0+l1-c, c, r)
	a = m.M
	if s < r {
		goto g
	}
	o = c - s
h:
	if 0 < o {
		c = o
		goto f
	}
	p = l1
a:
	m.G0 = b + 16
	return p
g:
	H = *(*int32)(unsafe.Add(a, _consts[47]))
	if H != 6 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	j = b + 8
	d = 1
	t = 10000
	f = j
	g = 1
i:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= u {
		goto j
	}
	if uint32(g) < uint32(d) {
		goto c
	}
k:
	N = Fn12024(m, j, d, t)
	a = m.M
	n = N
d:
	if n <= 0 {
		goto b
	}
	O = int32(*(*int16)(unsafe.Add(a, uint32(b)+14)))
	if 0 < O {
		o = c
		goto h
	}
b:
	Fn8945(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto l
	}
	p = l1 - c
	goto a
c:
	f = f + 8
	g = g + 1
	goto i
e:
	if v == w {
		goto k
	}
	e = Fn27977(m, 8)
	a = m.M
	if e != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 48
	n = -1
	goto d
j:
	v = Fn12031(m, u)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(d) <= uint32(g) {
		goto e
	}
	if v != w {
		goto e
	}
	goto c
m:
	h = 0
	x = d
n:
	y = h + e
	E = *(*int64)(unsafe.Add(a, uint32(j+h)))
	*(*int64)(unsafe.Add(a, uint32(y))) = E
	z = base.I32_wrap_i64(E)
	if 0 <= z {
		goto o
	}
p:
	A = x - 1
	if A != 0 {
		h = h + 8
		x = A
		goto n
	}
	K = Fn12024(m, e, d, t)
	a = m.M
	k = e + 6
	l = b + 14
	B = 1
q:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(L)
	C = 8
	D = B - 1
	if D != 0 {
		k = k + C
		l = l + C
		B = D
		goto q
	}
	Fn27978(m, e)
	a = m.M
	n = K
	goto d
o:
	J = Fn12031(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = J
	goto p
l:
	return 0
}
func Fn11959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, o, p, q, c, d, e, i, j, k, f, l, g, r, n int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+l3&127<<2)+uint32(_consts[114])))
	if h != 0 {
		goto c
	}
d:
	return 0
c:
	b = h
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o != l3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p != l2 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = 0
	if l2 == c {
		g = c
		goto b
	}
	d = q
	e = l1
	i = l2
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j == k {
		goto g
	}
	g = j - k
b:
	if g == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+16))
		return r
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n != 0 {
		b = n
		goto e
	}
	goto d
g:
	f = 1
	l = i - f
	if l != 0 {
		d = d + f
		e = e + f
		i = l
		goto f
	}
	g = c
	goto b
}
func Fn12008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, e, f, g, n, d, b, o, p, q, r, c, h, i, j, s int32
	var t, k, u, v int32
	if l0 < 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[115]))
	if l <= l0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[116]))
	if e == 0 {
		goto f
	}
	f = e + l0*20
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= g {
		d = g
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if n != 1 {
		d = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 8
	d = -1
b:
	b = d
a:
	if b < 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[117]))
	if b < o {
		goto h
	}
i:
	r = m.G0
	c = r - 16
	m.G0 = c
	h = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = Fn27722(m, b, 0, c+12)
	a = m.M
	if i != 0 {
		goto j
	}
	if l1 == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(s)
c:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = t
m:
	m.G0 = c + 16
	return k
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
n:
	u = Fn12009(m, b, l1, l2, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto o
	}
	return u
h:
	p = *(*int32)(unsafe.Add(a, _consts[118]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+b*12))))
	if q != 0 {
		goto n
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[47])) = i
	k = h
	goto m
k:
	base.MemoryFill(m, l1, int32(0), j)
	goto l
o:
	return 0
}
func Fn12011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, c, D, p, q, r, E, j, d, F, G, s, H, t, u, v int32
	var I, e, J, K, b, w, L, N, k, O, P, l, n, x, h, Q int32
	var R, S, y, T, z, U, V, A, W, X, g, B, o, i int32
	var f int64
	_, _ = V, X
	C = m.G0
	c = C - 176
	m.G0 = c
	if l0 < 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[115]))
	if D <= l0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[116]))
	if p == 0 {
		goto h
	}
	q = p + l0*20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 0 <= r {
		j = r
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if E != 1 {
		j = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 8
	j = -1
c:
	d = j
a:
	if d < 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, _consts[117]))
	if d < F {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[47])) = 57
	i = -1
b:
	m.G0 = c + 176
	return i
f:
	d = l0
	goto a
g:
	d = l0
	goto a
h:
	d = l0
	goto a
i:
	i = -1
	goto b
l:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	u = m.Gophper.Sock_name(m, d, t, c+16, int32(159), c+12)
	a = m.M
	if u != 0 {
		goto m
	}
	v = 0
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = c + 16
	*(*uint8)(unsafe.Add(a, uint32(I+e))) = uint8(v)
	J = *(*int32)(unsafe.Add(a, uint32(s)+4))
	K = m.G0
	b = K - 96
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	if J == 3 {
		goto n
	}
	k = Fn27961(m, e, 58)
	a = m.M
	if k == 0 {
		goto o
	}
	P = Fn27927(m, k+1)
	a = m.M
	l = k - e
	n = P
p:
	x = 47
	if uint32(x) <= uint32(l) {
		goto q
	}
	h = l
r:
	if h != 0 {
		goto s
	}
t:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R == 91 {
		goto u
	}
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(A)
	W = Fn1795(m, n&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(W)
	X = Fn27767(m, A, b, b+48|4)
	a = m.M
	g = 16
d:
	if l1 == 0 {
		goto e
	}
	if l2 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(g) < uint32(B) {
		goto v
	}
	o = B
w:
	if o != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
e:
	m.G0 = b + 96
	i = v
	goto b
j:
	G = *(*int32)(unsafe.Add(a, _consts[118]))
	s = G + d*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if H != 0 {
		goto l
	}
	goto k
m:
	*(*int32)(unsafe.Add(a, _consts[47])) = u
	i = -1
	goto b
n:
	w = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(w)
	L = Fn27959(m, b+48|2, e, 107)
	a = m.M
	N = Fn27955(m, L)
	a = m.M
	g = N + w
	goto d
o:
	O = Fn27955(m, e)
	a = m.M
	l = O
	n = 0
	goto p
q:
	h = x
	goto r
s:
	base.MemoryCopy(m, b, e, h)
	goto t
u:
	S = Fn27955(m, b)
	a = m.M
	y = 1
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(S+b-y))) = uint8(T)
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(z)
	U = Fn1795(m, n&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(U)
	V = Fn27767(m, z, b|y, b+48|8)
	a = m.M
	g = 32
	goto d
v:
	o = g
	goto w
x:
	base.MemoryCopy(m, l1, b+48, o)
	goto y
}
func Fn12012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, c, C, p, q, r, D, j, d, E, F, s, G, t, u, H int32
	var e, I, J, b, v, K, L, k, N, O, l, n, w, h, P, Q int32
	var R, x, S, y, T, U, z, V, W, g, A, o, i int32
	var f int64
	_, _ = U, W
	B = m.G0
	c = B - 176
	m.G0 = c
	if l0 < 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[115]))
	if C <= l0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[116]))
	if p == 0 {
		goto h
	}
	q = p + l0*20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 0 <= r {
		j = r
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if D != 1 {
		j = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 8
	j = -1
c:
	d = j
a:
	if d < 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, _consts[117]))
	if d < E {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[47])) = 57
	i = -1
b:
	m.G0 = c + 176
	return i
f:
	d = l0
	goto a
g:
	d = l0
	goto a
h:
	d = l0
	goto a
i:
	i = -1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	t = m.Gophper.Sock_name(m, d, int32(1), c+16, int32(159), c+12)
	a = m.M
	if t != 0 {
		goto m
	}
	u = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = c + 16
	*(*uint8)(unsafe.Add(a, uint32(H+e))) = uint8(u)
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	J = m.G0
	b = J - 96
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	if I == 3 {
		goto n
	}
	k = Fn27961(m, e, 58)
	a = m.M
	if k == 0 {
		goto o
	}
	O = Fn27927(m, k+1)
	a = m.M
	l = k - e
	n = O
p:
	w = 47
	if uint32(w) <= uint32(l) {
		goto q
	}
	h = l
r:
	if h != 0 {
		goto s
	}
t:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Q == 91 {
		goto u
	}
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(z)
	V = Fn1795(m, n&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(V)
	W = Fn27767(m, z, b, b+48|4)
	a = m.M
	g = 16
d:
	if l1 == 0 {
		goto e
	}
	if l2 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(g) < uint32(A) {
		goto v
	}
	o = A
w:
	if o != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
e:
	m.G0 = b + 96
	i = u
	goto b
j:
	F = *(*int32)(unsafe.Add(a, _consts[118]))
	s = F + d*12
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if G != 0 {
		goto l
	}
	goto k
m:
	*(*int32)(unsafe.Add(a, _consts[47])) = t
	i = -1
	goto b
n:
	v = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(v)
	K = Fn27959(m, b+48|2, e, 107)
	a = m.M
	L = Fn27955(m, K)
	a = m.M
	g = L + v
	goto d
o:
	N = Fn27955(m, e)
	a = m.M
	l = N
	n = 0
	goto p
q:
	h = w
	goto r
s:
	base.MemoryCopy(m, b, e, h)
	goto t
u:
	R = Fn27955(m, b)
	a = m.M
	x = 1
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(R+b-x))) = uint8(S)
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(y)
	T = Fn1795(m, n&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(T)
	U = Fn27767(m, y, b|x, b+48|8)
	a = m.M
	g = 32
	goto d
v:
	o = g
	goto w
x:
	base.MemoryCopy(m, l1, b+48, o)
	goto y
}
func Fn12066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, g, G, h, q, H, I, i, r, s, t, u, J, v, j int32
	var w, K, L, x, k, N, O, e, P, f, Q, l, n, y, R, S int32
	var c, z, o, A, T, p, B, d int32
	var C, D, E, U int64
	_ = N
	F = m.G0
	b = F - 8208
	m.G0 = b
	g = -1
	G = m.G0
	h = G - 16
	m.G0 = h
	q = Fn27732(m, l0, h+12, 25709156, 25709160, 1)
	a = m.M
	if q == g {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[119]))
	I = m.G0
	i = I - 96
	m.G0 = i
	r = Fn27718(m, q, 1, H, i+32)
	a = m.M
	if r != 0 {
		goto g
	}
	s = 0
h:
	m.G0 = i + 96
	t = s
i:
	m.G0 = h + 16
	if t != 0 {
		d = g
		goto a
	}
	u = 0
	if l1 == u {
		d = u
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J == 47 {
		e = l0
		goto c
	}
	v = b + 4112
	j = *(*int32)(unsafe.Add(a, _consts[120]))
	if v == 0 {
		goto j
	}
	K = Fn27955(m, j)
	a = m.M
	if 4096 < uint32(K+1) {
		goto k
	}
	L = Fn27949(m, v, j)
	a = m.M
	x = L
l:
	k = x
d:
	if k == 0 {
		e = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 4112
	N = Fn27917(m, b+16, 4096, 8561871, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto m
	}
	e = b + 16
c:
	P = Fn27955(m, e)
	a = m.M
	f = m.Gophper.Path_access(m, e, P, l1)
	a = m.M
	if f == 0 {
		d = f
		goto a
	}
	if f == 44 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = f
	d = -1
a:
	m.G0 = b + 8208
	return d
f:
	*(*int32)(unsafe.Add(a, _consts[47])) = 44
	t = g
	goto i
o:
	s = -1
	goto h
g:
	*(*int32)(unsafe.Add(a, _consts[47])) = r
	goto o
j:
	w = Fn27951(m, j)
	a = m.M
	if w != 0 {
		x = w
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 48
	k = 0
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[47])) = 68
	k = 0
	goto d
m:
	return 0
n:
	Q = m.G0
	l = Q - 16
	m.G0 = l
	n = Fn27732(m, l0, l+12, 25709156, 25709160, 1)
	a = m.M
	y = -1
	if n == y {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, _consts[119]))
	S = m.G0
	c = S - 96
	m.G0 = c
	if 7 < uint32(l1) {
		goto q
	}
	z = Fn27718(m, n, 1, R, c+32)
	a = m.M
	if z != 0 {
		goto r
	}
	o = 0
	if l1 == o {
		p = o
		goto e
	}
	A = Fn27714(m, n, c+8)
	a = m.M
	if A != 0 {
		goto s
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if T == 3 {
		goto t
	}
	C = 2
u:
	if 4 <= uint32(l1) {
		goto v
	}
	D = 0
w:
	E = base.I64_extend_i32_u(l1<<5&64) | D
	U = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if E&U == E {
		p = o
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 2
b:
	p = -1
e:
	m.G0 = c + 96
	B = p
x:
	m.G0 = l + 16
	d = B
	goto a
p:
	*(*int32)(unsafe.Add(a, _consts[47])) = 44
	B = y
	goto x
q:
	*(*int32)(unsafe.Add(a, _consts[47])) = 28
	goto b
r:
	*(*int32)(unsafe.Add(a, _consts[47])) = z
	goto b
s:
	*(*int32)(unsafe.Add(a, _consts[47])) = A
	goto b
t:
	C = 16384
	goto u
v:
	D = C
	goto w
}
func Fn12105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, g, h, i, b, j, k, l, n, o, c, d, p, q, r int32
	var s int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if g == i {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+28))
	m.T0[q].(func(*base.Module, int32, int32, int32, int32))(m, d, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
a:
	s = m.G0
	m.G0 = s + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if k != l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n != l2 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if o != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = j
	goto a
b:
	c = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = b + c
	goto a
e:
	return
}
func Fn12204(m *base.Module, l0 int32) {
	a := m.M
	var h, c, i, j, d, k, l, e, n, o, f, p, q, g, r, s int32
	var b int64
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
b:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	return
f:
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[n].(func(*base.Module, int32))(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[p].(func(*base.Module, int32))(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto k
l:
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[r].(func(*base.Module, int32))(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12268(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, d, b, j, k, l, n, o, p, f, q, r, s, g, t, c int32
	var u, v, w, x, h, y, z, e int32
	_ = n
	i = m.G0
	d = i - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if j&64 != 0 {
		f = b
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 249 < k-l {
		f = b
		goto c
	}
	n = Fn12331(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = p
c:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if r != 38 {
		e = 0
		goto b
	}
	Fn12334(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = Fn12252(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if x != 59 {
		goto e
	}
	Fn12334(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = g
b:
	m.G0 = d + 16
	return e
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = 9320638
	c = 0
	Fn12326(m, l0, 1, 68, 3, c, c, c, c, 8580213, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = c
	goto b
e:
	h = 0
	Fn12329(m, l0, 23, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = h
	goto b
}
func Fn12419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, i, j, k, l, e, n int32
	var c int64
	f = *(*int32)(unsafe.Add(a, _consts[121]))
	b = m.T0[f].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	e = 0
e:
	return e
f:
	Fn12410(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23247712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	if l1 != 0 {
		goto g
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[122]))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[123]))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[123]))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	e = b
	goto e
g:
	d = Fn12622(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if d == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn12436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, b, k, e, f, l, n, o, g, h, p, q, i int32
	var c int64
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[121]))
	b = m.T0[j].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	i = d
d:
	return i
a:
	return 0
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	if l1 == e {
		goto b
	}
	f = Fn12621(m, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	if f != 0 {
		goto b
	}
	g = d
	h = 25496368
e:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	m.T0[p].(func(*base.Module, int32))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = g
	goto d
b:
	n = *(*int32)(unsafe.Add(a, _consts[122]))
	if n == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[123]))
	if o == 0 {
		goto g
	}
	g = b
	h = 25695204
	goto e
f:
	return b
g:
	return b
}
func Fn12456(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, i, j, k, l, f, n, o, p, q, g, r, s, t int32
	var u, v, w, x, d, y, z, A, B, C, e int32
	b = 0
	if l0 == b {
		e = b
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch h - 1 {
	case 0, 1, 10, 16:
		goto d
	case 2, 3, 6, 7:
		goto e
	case 4, 8, 12:
		goto c
	default:
		e = b
	case 17:
		goto f
	}
b:
	return e
c:
	d = Fn12132(m, 50)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		e = b
		goto b
	}
	Fn12420(m, d, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn12134(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn12135(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = A
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = Fn12622(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g != 0 {
		goto g
	}
	t = Fn12622(m, 9355702)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return t
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 1 < uint32(k-3) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if l != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if f == 0 {
		goto i
	}
	p = Fn12622(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return p
h:
	i = Fn12622(m, 9355702)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
i:
	n = Fn12622(m, 9355702)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return n
g:
	r = Fn12622(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
}
func Fn12615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, c, f, o, p, g, d, q, h, r, s, i, t, u, j int32
	var k, l, v, w, x, b int32
	e = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	if l1 < e {
		b = e
		goto a
	}
	f = -1
	if l0 == 0 {
		b = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		b = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = Fn12145(m, v, l2, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		b = l1
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	b = -1
a:
	m.G0 = c + 16
	return b
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto e
	}
	h = g
f:
	r = Fn12145(m, h, l2, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto c
	}
	i = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	t = Fn12182(m, l0, c+12, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		b = i
		goto a
	}
	j = 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) <= uint32(k) {
		goto g
	}
	l = k
h:
	b = l
	goto a
e:
	d = Fn12132(m, 50)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	if d == 0 {
		goto c
	}
	h = d
	goto f
b:
	return 0
g:
	l = j
	goto h
}
func Fn12649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, d, c, j, e, k, l, n, o, p, q, r, s, t, u int32
	var v, w, f, g, x, y, z, h int32
	_, _, _, _, _ = l, q, t, v, y
	i = m.G0
	b = i - 16
	m.G0 = b
	if l1 != 0 {
		goto c
	}
	d = 0
d:
	if d == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != 0 {
		goto f
	}
	v = Fn12618(m, e, 9154973)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto h
	}
	y = Fn12618(m, f, 9286093)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	h = 1
i:
	m.G0 = b + 16
	return h
c:
	d = l0
	goto d
e:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn12644(m, l1, c, 115, c, 9303953, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		h = c
		goto i
	}
a:
	return 0
f:
	l = Fn12618(m, e, 9157049)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = Fn12618(m, o, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = Fn12618(m, s, 9155399)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
h:
	Fn12619(m, f, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, e, b, j, k, g, l, n, o, h, p, q, r, f, s int32
	var t, u, v, w, d int32
	_ = v
	i = m.G0
	c = i - 16
	m.G0 = c
	e = -1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j != 0 {
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if k != 0 {
		d = e
		goto b
	}
	g = Fn12179(m, l1, 1, c+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = Fn12183(m, b, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	Fn12703(m, b, g, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = e
	goto b
d:
	h = Fn12132(m, 4000)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
		u = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn12184(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	f = 0
	Fn12202(m, f, f, f, 7, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = e
	goto b
}
func Fn12828(m *base.Module, l0 int32) {
	a := m.M
	var d, k, l, e, n, b, f, o, g, p, c, h, q, r, s, i int32
	var t, u, j, v, w, x, y, z, A int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
b:
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
a:
	return
d:
	Fn12417(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto e
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
h:
	Fn12417(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < p {
		goto l
	}
	j = g
m:
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[v].(func(*base.Module, int32))(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto k
l:
	c = 0
	h = 0
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = *(*int32)(unsafe.Add(a, uint32(q+c)))
	Fn12829(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = h + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if i < t {
		c = c + 4
		h = i
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = u
	goto m
}
func Fn12923(m *base.Module, l0 int32) {
	a := m.M
	var b, e, k, l, n, o, c, f, p, q, r, s, g, t, h, d int32
	var i, u, v, j, w, x, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto g
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto i
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		goto k
	}
b:
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto l
	}
m:
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
l:
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[k].(func(*base.Module, int32))(m, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto m
	}
a:
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto n
	}
o:
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
n:
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[p].(func(*base.Module, int32))(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto o
g:
	Fn12220(m, g, 8880)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
i:
	d = h
p:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[u].(func(*base.Module, int32))(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto p
	}
	goto j
k:
	Fn12153(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13061(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, f, h, w, l, b, x, y, z, A, B, g, i, C, n int32
	var c, D, E, F, G, j, o, p, d, q, H, k, r, s, e, t int32
	var I int32
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto e
	}
	f = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		e = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		e = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l == 0 {
		e = f
		goto a
	}
	b = l
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	switch y - 2 {
	case 0, 12:
		goto g
	default:
	}
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto h
	}
	g = 1
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		d = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if C == 0 {
		d = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n == 0 {
		d = g
		goto b
	}
	c = n
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	switch E - 2 {
	case 0, 12:
		goto j
	default:
	}
	G = Fn13061(m, c)
	a = m.M
	j = base.B2i32(G == 0)
k:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if o == 7 {
		goto l
	}
	if j == 0 {
		goto d
	}
	d = 0
b:
	q = d
m:
	H = m.G0
	m.G0 = H + 32
	k = base.B2i32(q == 0)
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 7 {
		goto o
	}
	if k == 0 {
		goto c
	}
	e = 0
a:
	t = e
p:
	I = m.G0
	m.G0 = I + 32
	return t
e:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	t = base.B2i32(r != 7)
	goto p
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = base.B2i32(z != 0)
	goto n
h:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	q = base.B2i32(o != 7)
	goto m
j:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = base.B2i32(F != 0)
	goto k
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != 0 {
		c = p
		goto i
	}
	goto r
l:
	if j == 0 {
		d = g
		goto b
	}
	goto d
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 0 {
		b = s
		goto f
	}
	goto q
o:
	if k == 0 {
		e = f
		goto a
	}
	goto c
	goto c
}
func Fn13063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, c, i, j, b, k, l, n, d, o, p, e int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch g - 1 {
	case 0:
		goto e
	default:
	case 3:
		d = l1
		goto a
	}
f:
	if l1 == l2 {
		e = f
		goto b
	}
	c = l1
c:
	if uint32(l3) < 2 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if i&2 == 0 {
		goto d
	}
	return 1
b:
	return e
a:
	o = Fn13057(m, l0, d, l2, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto g
	}
	e = o
	goto b
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if h != 45 {
		d = l1
		goto a
	}
	goto f
h:
	d = b
	goto a
d:
	if l3&1 == 0 {
		goto i
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if j&4 != 0 {
		return 1
	}
i:
	b = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if b == l2 {
		e = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	switch k - 1 {
	case 0:
		goto j
	default:
	case 4:
		c = b
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 45 {
		c = b
		goto c
	}
	goto h
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l != 45 {
		d = b
		goto a
	}
	return 1
g:
	return 0
}
func Fn13104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, l, n, g, h, o, p, e, i, f, j, k, q, c int32
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	l = Fn27917(m, d+-48, 43, 9209766, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = g + 1
	o = Fn27948(m, h, 9210699)
	a = m.M
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+17))
	if p != 3157552 {
		goto b
	}
	c = 0
a:
	m.G0 = b - -64
	return c
c:
	return 0
b:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if e != i {
		goto d
	}
	if e == 45 {
		goto e
	}
	f = 1
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = l - 3
	if j != k {
		goto g
	}
	q = Fn27948(m, h, d+-48|1)
	a = m.M
	c = q * f
	goto a
d:
	c = i - e
	goto a
e:
	f = -1
	goto f
g:
	c = (j - k) * f
	goto a
}
func Fn13124(m *base.Module, l0 int32) {
	a := m.M
	var k, l, d, n, o, e, p, f, q, b, g, r, s, h, c, t int32
	var i, u, j, v, w, x, y, z int32
	_ = n
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	if l0 != 0 {
		goto e
	}
f:
	z = m.G0
	m.G0 = z + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto k
	}
l:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b != 0 {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j != 0 {
		goto q
	}
b:
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	n = Fn12596(m, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto h
	}
a:
	return
i:
	Fn12522(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto j
k:
	Fn12522(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto l
m:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		c = b
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r != 0 {
		c = b
		goto c
	}
	Fn12417(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	c = h
c:
	Fn12355(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto n
o:
	Fn12417(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto p
q:
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	m.T0[v].(func(*base.Module, int32))(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, d, e, j, q, f, r, s, g, t, n, k, l, o, u int32
	var p, h, v, w, x, y, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	if l1 != 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if d == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 20 < uint32(e) {
		b = c
		goto a
	}
	if int32(1)<<(uint(e)%32)&1823226 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if s != 1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t == 32 {
		b = c
		goto a
	}
	n = 8472867
	if g == n {
		goto f
	}
	if g == 0 {
		goto g
	}
	k = g
	l = n
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if o != u {
		goto i
	}
	p = 1
	if o != 0 {
		k = k + p
		l = l + p
		goto h
	}
	h = 1
b:
	if h != 0 {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	return x
a:
	return b
j:
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b = y
	goto a
c:
	if e == 2 {
		goto j
	}
	if e != 18 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto k
	}
l:
	return 0
k:
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if q != 18 {
		b = j
		goto a
	}
	goto l
d:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	return r
e:
	return f
f:
	h = 1
	goto b
g:
	h = 0
	goto b
i:
	h = 0
	goto b
}
func Fn13207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, q, i, r, d, j, s, e, t, f, u, n, k, l, o int32
	var v, p, g, w, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if r == l1 {
		goto d
	}
	if i == l1 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 20 < uint32(d) {
		b = c
		goto a
	}
	if int32(1)<<(uint(d)%32)&1823226 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e == 0 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t != 1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if u == 32 {
		b = c
		goto a
	}
	n = 8472867
	if f == n {
		goto g
	}
	if f == 0 {
		goto h
	}
	k = f
	l = n
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if o != v {
		goto j
	}
	p = 1
	if o != 0 {
		k = k + p
		l = l + p
		goto i
	}
	g = 1
b:
	if g != 0 {
		b = c
		goto a
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = w
a:
	return b
c:
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	return q
d:
	return i
e:
	if d == 2 {
		goto k
	}
	if d != 18 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 0 {
		goto l
	}
m:
	return 0
l:
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if s != 18 {
		b = j
		goto a
	}
	goto m
f:
	return e
g:
	g = 1
	goto b
h:
	g = 0
	goto b
j:
	g = 0
	goto b
}
func Fn13573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, d, n, o, p, e, q, r, f, s, t int32
	var u, v, w, x, g, c int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn13424(m, l1, b+12, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(o+p*20)))
	if e == 0 {
		goto c
	}
	q = Fn16836(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8987616, 138, 8405820)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 20, 247, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = d
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f + 1
	if base.B2i32(0 < f) == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(s+t*20)+4))
	Fn15598(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = w + x*20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	c = 1
	goto b
e:
	c = 0
	goto b
}
func Fn13646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, o, g, p, c, d, h, q, e, i, r, j, k, l, s int32
	var t, u, b int32
	_ = r
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto b
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if e == 2055 {
		b = 128
		goto a
	}
	i = 0
	r = base.B2i32(e == 2056)
	if e == 2056 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if k < 9 {
		b = i
		goto a
	}
	l = k - 9
	s = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	if s <= l {
		b = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	u = *(*int32)(unsafe.Add(a, uint32(t+l*60)+40))
	b = u
a:
	return b
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = o & 255
	if uint32(g) <= 14 {
		goto d
	}
	c = 0
e:
	if c == 0 {
		b = f
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = Fn15111(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	if h <= 0 {
		b = f
		goto a
	}
	if d != 4 {
		goto g
	}
	return 39
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0+g<<2)+840))
	c = p
	goto e
f:
	return 0
g:
	if d == 64 {
		goto h
	}
	if d != 114 {
		goto i
	}
	return 67
h:
	return d
i:
	return h << 2
c:
	if e == 2056 {
		goto j
	}
	j = 0
k:
	return j
j:
	j = 224
	goto k
}
func Fn13781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, d, f, i, e, g, j, k, l, b int32
	c = 0
	if l0 == c {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if h == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2392))
	if 30 < uint32(d) {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d*36)+uint32(_consts[124])))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if i == 1 {
		goto d
	}
	if l1 == 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2572))
	if j == 0 {
		b = c
		goto a
	}
	if int32(1)<<(uint(d)%32)&2047017474 != 0 {
		b = 2
		goto a
	}
	k = Fn13780(m, l0, f&65535, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	b = k
a:
	return b
b:
	return 2
c:
	return 2
d:
	if int32(1)<<(uint(d)%32)&100466173 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if 19 < uint32(e) {
		b = c
		goto a
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2388)) = e + g
	*(*uint16)(unsafe.Add(a, uint32(l0+e<<(uint(g)%32))+2348)) = uint16(f)
	return 2
f:
	return 2
e:
	return 0
}
func Fn13862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, c, i, j, b, f, k, l, g, n, o, p, d, q, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(e) < 2 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	b = i<<8 | j
	if e-2 != b {
		goto b
	}
	f = c + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	Fn15841(m, k, 8744584, 487)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2240)) = 0
	if b == 0 {
		h = 1
		goto c
	}
	g = Fn15855(m, f, b, 8744584, 496)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2240)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2244)) = b
	return 1
c:
	return h
b:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2331, 8842057)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	Fn13931(m, l0, 50, 159, d, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = d
		goto c
	}
a:
	return 0
}
func Fn13865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, j, c, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, d, y, e, f int32
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(b)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	if g == b {
		goto e
	}
	if l2 != 128 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if j != 0 {
		goto b
	}
	c = Fn13781(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if uint32(c) < 2 {
		f = c
		goto d
	}
b:
	l = Fn15882(m, l1, 19, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	o = Fn15871(m, l1, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	s = Fn15885(m, l1, q, r, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	u = Fn15872(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
c:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2466, 8807723)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	Fn13931(m, l0, 80, 786691, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
e:
	return 2
d:
	return f
a:
	return 0
f:
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(e)
	f = e
	goto d
}
func Fn13867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, j, c, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, d, y, e, f int32
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2283)) = uint8(b)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	if g == b {
		goto e
	}
	if l2 != 128 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if j != 0 {
		goto b
	}
	c = Fn13781(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if uint32(c) < 2 {
		f = c
		goto d
	}
b:
	l = Fn15882(m, l1, 20, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	o = Fn15871(m, l1, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	s = Fn15885(m, l1, q, r, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	u = Fn15872(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
c:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2521, 8807859)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	Fn13931(m, l0, 80, 786691, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
e:
	return 2
d:
	return f
a:
	return 0
f:
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2283)) = uint8(e)
	f = e
	goto d
}
func Fn13902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, g, n, o, p, c, d, h, q, r, i, s, t, j, u int32
	var v, w, x, k, y, z, A, B, C, D, E, F, e, G, f int32
	l = m.G0
	b = l - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if n&4 == 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2152))
	if p != 0 {
		goto g
	}
h:
	f = 2
c:
	m.G0 = b + 16
	return f
g:
	c = b + 12
	d = b + 8
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2144))
	if h != 0 {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2012)))
	if r&16 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23321599
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
d:
	u = Fn15882(m, l1, 11, 2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	w = Fn15871(m, l1, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	k = 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = Fn15885(m, l1, y, z, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = Fn15872(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		f = k
		goto c
	}
b:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1670, 8509202)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	Fn13931(m, l0, 80, 786691, e, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = e
	goto c
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if o&8 == 0 {
		goto h
	}
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2140))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23321596
	i = 3
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+18)))
	if t&i != 0 {
		goto k
	}
	j = i
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	goto d
k:
	j = 2
	goto l
a:
	return 0
}
func Fn13905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, f, k, g, l, n, o, p, h, q, r, i, s, t, u int32
	var v, d, w, x, e, y, b int32
	c = 2
	if l2 == 16384 {
		b = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2108))
	if j == 0 {
		b = c
		goto b
	}
	f = Fn14006(m, l0, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		b = c
		goto b
	}
	g = 1778
	l = Fn15882(m, l1, 5, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = g
		goto d
	}
	o = Fn15871(m, l1, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		d = g
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h)+116))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+40)))
	if r&8 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i < 772 {
		goto c
	}
	if i == 65536 {
		goto c
	}
	s = Fn14021(m, l0, f, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	return 0
b:
	return b
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8977694, d, 8443827)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	Fn13931(m, l0, 80, 786691, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = e
	goto b
c:
	u = Fn15872(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = 1793
		goto d
	}
	return 1
}
func Fn13906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, j, b, k, d, g, h, l, n, o, p, q, r, s, t, u int32
	var v, w, x, e, y, i, c int32
	f = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+904))
	*(*int32)(unsafe.Add(a, uint32(l0)+904)) = f
	d = 2
	if k == f {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+436))
	if h == 0 {
		c = d
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(g)+440))
	o = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, b+12, b+8, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = d
		goto b
	}
	q = Fn15882(m, l1, 13172, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
c:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1821, 8766238)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	Fn13931(m, l0, 80, 786691, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = e
b:
	m.G0 = b + 16
	return c
a:
	return 0
e:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+904)) = i
	c = i
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = Fn15885(m, l1, s, t, 2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto e
	}
	goto c
	goto c
}
func Fn13914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, i, f, j, k, l, n, o, p, q, d, r, c int32
	var s, t, u, v, g, w, e int64
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	s = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	f = 2
	j = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k&65534 != 128 {
		c = f
		goto b
	}
	g = 0
	if l0 == 0 {
		e = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		e = g
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	e = w
c:
	if e&2147483648 == 0 {
		c = f
		goto b
	}
	n = Fn15884(m, l1, b, 36)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = 1
		goto b
	}
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2232, 8744867)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	Fn13931(m, l0, 80, 786691, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 48
	return c
a:
	return 0
}
func Fn14002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, d, h int32
	var i, j, k, l, n, o, p, q int64
	c = l3 - -64
	b = Fn15838(m, c, 8987079, 2795)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l0)+276))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l0)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l0)+260))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l0)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l0)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l0)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l0)+252))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	if l3 != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return c
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8987079, 2798, 8555717)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn13931(m, l0, 80, 524303, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
c:
	base.MemoryCopy(m, b - -64, l2, l3)
	goto d
}
func Fn14071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, l, c, e, n, i, f, o, j, p, b, q, r, k, s, t int32
	var d, u, g int32
	h = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	e = Fn14092(m, l1, l0, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	if l2 != 0 {
		goto f
	}
	j = Fn14131(m, 23328344)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	b = j
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	switch q - 1 {
	case 0, 4:
		d = b
		goto e
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r == 0 {
		d = b
		goto e
	}
	k = 0
	Fn14129(m, c+12, k, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = t
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = 16
	g = b
b:
	m.G0 = c + 16
	return g
a:
	return 0
c:
	Fn14084(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i != 0 {
		b = i
		goto d
	}
	f = Fn14131(m, 23328344)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	b = f
	goto d
}
func Fn14179(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, d, q, r int32
	var s, t, u, v int32
	if l1 == 0 {
		goto b
	}
	e = Fn15101(m, l1, 9201853)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	b = Fn14131(m, 23328664)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn16067(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h&8 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == 0 {
		goto f
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14046(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14068(m, t, 5, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
b:
	return 1
h:
	Fn14126(m, b, 23328664)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return 0
	}
a:
	return 0
d:
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14046(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14156(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto g
f:
	d = Fn14131(m, 23328344)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d == 0 {
		goto h
	}
	goto c
	goto c
}
func Fn14280(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, i, j, d, k, l, n, o, p, e, q, f, r, s int32
	var g int32
	_ = l
	b = Fn15839(m, 48, 8978009, 279)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	g = 0
c:
	return g
a:
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 6322191875120
	c = Fn16041(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	d = Fn15838(m, 15408, 8978009, 37)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 15408
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	s = r | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(s)
	g = f
	goto c
d:
	Fn15841(m, b, 8978009, 290)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
e:
	l = Fn14275(m, l0)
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
	Fn14960(m, 8978009, 309, 8474149)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 32, 524320, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
}
func Fn14427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, d, g, s, t, h, u, e, i, v, w, j int64
	var a, k, l, c, n, o, p, q, r int32
	f = 0
	if l1 == 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if a <= 0 {
		goto b
	}
	d = base.I64_extend_i32_u(l1)
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a != 1 {
		goto c
	}
	r = a
	i = f
d:
	v = int64(*(*uint32)(unsafe.Add(b, uint32(k+r<<2-4))))
	w = base.I64_rem_u_s(v|i<<32, d)
	j = w
e:
	return base.I32_wrap_i64(j)
a:
	return -1
b:
	return 0
c:
	l = a & 2147483646
	c = a<<2 + k - 8
	n = a
	g = f
f:
	s = int64(*(*uint32)(unsafe.Add(b, uint32(c))))
	t = int64(*(*uint32)(unsafe.Add(b, uint32(c+4))))
	h = 32
	u = base.I64_rem_u_s(t|g<<(uint(h)%64), d)
	e = base.I64_rem_u_s(s|u<<(uint(h)%64), d)
	o = 2
	p = n - o
	q = l - o
	if q != 0 {
		l = q
		c = c - 8
		n = p
		g = e
		goto f
	}
	if a&1 == 0 {
		j = e
		goto e
	}
	r = p
	i = e
	goto d
}
func Fn14482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, q, b, d, r, g, h, s, i, e, j, k, t, f, l, u int32
	var n, v, w, x, y, o, z, p int32
	c = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = Fn14121(m, l2, b+12, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto b
	}
	h = Fn14242(m, l1, g, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d != h {
		goto d
	}
c:
	n = 1
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, v, 8978744, 107)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	p = n
f:
	m.G0 = b + 16
	return p
b:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8978744, 92, 8634849)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 13, 524301, o, o)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		p = c
		goto f
	}
a:
	return 0
d:
	i = d
	e = h
	j = c
g:
	if e <= 0 {
		n = c
		goto e
	}
	k = e + j
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = i - e
	l = Fn14242(m, l1, k+t, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l != f {
		i = f
		e = l
		j = k
		goto g
	}
	goto c
	goto c
}
func Fn14564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, d, q, r, e, s, f, t, c, u, v, g, w, h, x int32
	var i, y, j, z, A, B, C, D, k, l, E, F, G, n, H, o int32
	_ = u
	p = m.G0
	b = p - 16
	m.G0 = b
	d = b + 12
	if d != 0 {
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = Fn16077(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = Fn14254(m, l1, 520)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
e:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8986778, 472, 8415943)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 46, 131, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
f:
	m.G0 = b + 16
	return o
b:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	goto c
a:
	return 0
d:
	c = f
g:
	u = Fn14237(m, c, 120, 0, b+8)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	h = w
i:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if e != x {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = Fn15030(m, l0, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = B
	goto f
l:
	if c == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = D
n:
	l = Fn14254(m, k, 520)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto g
	}
	goto e
h:
	h = 0
	goto i
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = y
p:
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if e != z {
		goto l
	}
	goto k
o:
	j = 0
	goto p
m:
	k = 0
	goto n
}
func Fn14585(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, n, o, d, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn16077(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 22 {
		goto b
	}
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8985513, 30, 8921459)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 46, 108, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	return A
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	q = Fn16067(m, 21)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = q
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14046(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn16067(m, 22)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	goto b
c:
	b = Fn14131(m, 23344760)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	if b != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn14960(m, 8985513, 41, 8474755)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 46, 524301, c, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
a:
	return 0
}
func Fn14694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, p, q, r, s, t, u, v, w, x, y, z, A, j, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, d, f, Q, R int32
	var k, g, l, S, e, h, T, U, n, i, o, V, b int32
	c = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	r = Fn14344(m, p, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		b = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	v = Fn14344(m, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		b = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	z = Fn14344(m, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		b = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	B = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	H = base.I32_div_s(j+31, int32(32))
	I = Fn14345(m, G, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		b = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	N = base.I32_div_s(L+31, int32(32))
	O = Fn14345(m, K, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		b = c
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f < Q {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < T {
		goto f
	}
c:
	b = 1
b:
	return b
a:
	return 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	k = f
	g = R + f<<2
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	l = k + 1
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l < S {
		k = l
		g = g + 4
		goto g
	}
	goto e
f:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	n = h
	i = U + h<<2
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	o = n + 1
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o < V {
		n = o
		i = i + 4
		goto h
	}
	goto c
	goto c
}
func Fn14814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, B, C, D, r, E, F, G, i, H, b, s, I, c, J, K int32
	var L, N, O, P, Q, R, S, T, e, t, U, u, j, V, f, v int32
	var g, k, l, w, x, W, X, n, o, p, y, Y, Z, q, aa, ab int32
	var z, A, ac, h, ad int32
	d = 0
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < d {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(D)+204))
	if r != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if G == 0 {
		goto j
	}
	if l3 != 0 {
		b = l3
		s = 0
		goto d
	}
	i = Fn14315(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i != 0 {
		b = i
		s = i
		goto d
	}
	h = 0
b:
	ad = m.G0
	m.G0 = ad + 32
	return h
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	E = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		h = E
		goto b
	}
a:
	return 0
j:
	h = 0
	goto b
d:
	Fn14317(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = Fn14319(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c == 0 {
		e = d
		goto c
	}
	K = Fn14348(m, c, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		e = d
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = Fn14383(m, c, N, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		e = d
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	S = Fn14332(m, l1, l2, c, Q, b, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = base.B2i32(S != 0)
c:
	if b != 0 {
		goto k
	}
e:
	Fn14316(m, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = e
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if t != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = U - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(V+u<<2)))
	if uint32(j) <= uint32(f) {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = j - f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v - g
	k = 1
	l = (v - k) & 15
	if g&k == 0 {
		n = g
		o = l
		goto g
	}
	w = 1
	x = g - w
	if l != 0 {
		n = x
		o = l - w
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	n = x
	o = 15
g:
	if j == f+k {
		goto f
	}
	p = o
	y = n
m:
	if p == 0 {
		goto n
	}
	q = p - 1
o:
	if q != 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	z = 15
q:
	A = y - 2
	if A != 0 {
		p = z
		y = A
		goto m
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t - 1
	goto e
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	q = 15
	goto o
p:
	z = q - 1
	goto q
}
func Fn14871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, D, E, F, f, G, g, H, b, t, I, u, J, h, K, L int32
	var N, O, P, Q, R, S, i, T, c, v, U, w, j, V, d, x int32
	var e, k, l, y, z, W, X, n, o, p, A, Y, Z, q, aa, ab int32
	var B, C, ac, r int32
	s = 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if D != 0 {
		r = s
		goto c
	}
	E = Fn14808(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		r = s
		goto c
	}
	f = 0
	if l2 != 0 {
		b = l2
		t = 0
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	g = Fn14312(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g != 0 {
		b = g
		t = g
		goto d
	}
	return 0
c:
	return r
a:
	return 0
d:
	Fn14317(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = Fn14319(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = Fn14319(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		c = f
		goto b
	}
	L = Fn14807(m, l0, l1, u, h, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		c = f
		goto b
	}
	O = Fn14805(m, l0, l1, u, h, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		c = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if Q != 0 {
		c = 1
		goto b
	}
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8981101, 1193, 8818613)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 16, 786691, i, i)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = i
b:
	if b != 0 {
		goto h
	}
e:
	Fn14316(m, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = c
	goto c
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = U - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(V+w<<2)))
	if uint32(j) <= uint32(d) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = j - d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x - e
	k = 1
	l = (x - k) & 15
	if e&k == 0 {
		n = e
		o = l
		goto g
	}
	y = 1
	z = e - y
	if l != 0 {
		n = z
		o = l - y
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	n = z
	o = 15
g:
	if j == d+k {
		goto f
	}
	p = o
	A = n
j:
	if p == 0 {
		goto k
	}
	q = p - 1
l:
	if q != 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	B = 15
n:
	C = A - 2
	if C != 0 {
		p = B
		A = C
		goto j
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v - 1
	goto e
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	q = 15
	goto l
m:
	B = q - 1
	goto n
}
func Fn14925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, r, c, g, s, t, h, u, e, i, j, v, f, w, k, l int32
	var x, n, y, o, z, p, A, B, C, D, q, d int32
	b = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if g == b {
		goto d
	}
	n = g
e:
	if l0 != 0 {
		p = l0
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = Fn15762(m, y, 11)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto c
	}
	d = b
b:
	m.G0 = c + 16
	return d
d:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		d = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = Fn15787(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = 58
	j = Fn27947(m, e, i)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if v == i {
		goto f
	}
	f = 0
g:
	if f == 0 {
		goto h
	}
	k = f - e
i:
	if h == 0 {
		d = b
		goto b
	}
	l = Fn15792(m, h, e, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l == 0 {
		d = b
		goto b
	}
	n = l
	goto e
a:
	return 0
f:
	f = j
	goto g
h:
	w = Fn27955(m, e)
	a = m.M
	k = w
	goto i
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	B = Fn16240(m, p, n, A, l1, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B != 0 {
		goto j
	}
	q = 0
k:
	d = q
	goto b
j:
	q = D
	goto k
}
func Fn14936(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, b, j, k, c, l, d, n, o, p, q, r, e, f int32
	var s, t, u, v, w, x, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h == 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f != s {
		goto b
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = Fn16457(m, u, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < v {
		goto b
	}
	Fn15461(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(y)
b:
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn15787(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = Fn15786(m, b, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = Fn27948(m, d, 8411130)
	a = m.M
	if n != 0 {
		goto h
	}
e:
	p = Fn15786(m, b, 9190154)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = p
d:
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(r)
	goto g
a:
	return
h:
	o = Fn27948(m, d, 9204905)
	a = m.M
	if o != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn15141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, r, c, g, s, t, h, u, e, i, j, v, f, w, k, l int32
	var x, n, y, o, z, p, A, B, C, D, q, d int32
	b = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if g == b {
		goto d
	}
	n = g
e:
	if l0 != 0 {
		p = l0
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = Fn15762(m, y, 10)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto c
	}
	d = b
b:
	m.G0 = c + 16
	return d
d:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		d = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = Fn15787(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = 58
	j = Fn27947(m, e, i)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if v == i {
		goto f
	}
	f = 0
g:
	if f == 0 {
		goto h
	}
	k = f - e
i:
	if h == 0 {
		d = b
		goto b
	}
	l = Fn15792(m, h, e, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l == 0 {
		d = b
		goto b
	}
	n = l
	goto e
a:
	return 0
f:
	f = j
	goto g
h:
	w = Fn27955(m, e)
	a = m.M
	k = w
	goto i
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	B = Fn16240(m, p, n, A, l1, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B != 0 {
		goto j
	}
	q = 0
k:
	d = q
	goto b
j:
	q = D
	goto k
}
func Fn15328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, d, f, b, g, h, i, j, k, l, n, o, p, c int32
	var q, r, s, t int64
	e = l5
	d = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(g)
	q = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	h = Fn15022(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		c = d
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if 255 < uint32(e) {
		c = d
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(base.B2i32(l3 != 0))
	j = Fn15023(m, l0, f+-48, 32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		c = d
		goto a
	}
	l = Fn15023(m, l0, f+-50, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		c = d
		goto a
	}
	o = Fn15023(m, l0, l4, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = base.B2i32(o != 0)
a:
	m.G0 = b - -64
	return c
b:
	return 0
c:
	c = 1
	goto a
}
func Fn15375(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, i, j, k, l, n, o, p, e, q, r, s, t int32
	var u, v, w, x, y, z, d, A, b int32
	c = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	switch f {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
		b = c
	}
b:
	return b
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Fn15370(m, t, l0+9, u, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		b = c
		goto b
	}
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8985596, 47, 8787629)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 16, 166, d, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = d
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn15367(m, l0+9, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = Fn15339(m, i, l0+9, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		b = c
		goto b
	}
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8985596, 37, 8787629)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 16, 166, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn15340(m, l0+9, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 1
	}
a:
	return 0
}
func Fn15429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, d, j, k, l, n, e, o, b, p, q, f, r, s int32
	var g, t, u, v, w, x int32
	if l2 != 0 {
		goto b
	}
	c = 0
c:
	if c == 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if k&8 == 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if l1 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, l1, l2, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
b:
	c = l0
	goto c
d:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8985245, 455, 8778043)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 6, 786690, d, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return -1
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8985245, 460, 8778043)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 6, 151, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return -1
f:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8985245, 465, 8778043)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 150, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return -2
g:
	t = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, l1, l2, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return t
}
func Fn15531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, g, h, e, i, j, k, b, l, n, o, p, q, r, c int32
	_ = j
	d = Fn15524(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if d <= 0 {
		c = d
		goto a
	}
	switch l0 - 1 {
	case 0:
		goto f
	default:
	case 7:
		goto g
	}
c:
	b = Fn15523(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b <= 0 {
		c = b
		goto a
	}
	switch l0 - 2 {
	case 0:
		goto h
	default:
		c = b
	case 5:
		goto i
	}
a:
	return c
b:
	return 0
d:
	e = l2 + 40
	i = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	j = Fn16076(m, e, 50, i, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = e
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if h != 1 {
		goto c
	}
	goto d
f:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if g == 2 {
		goto d
	}
	goto c
e:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	q = Fn16071(m, p, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	c = b
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if o != 1 {
		c = b
		goto a
	}
	goto e
i:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if n == 2 {
		goto e
	}
	c = b
	goto a
}
func Fn15544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, r, k, s, t, e, l, b, u, i, v, w, n, f, o int32
	var c, x, y, p, z, A, d, B, C, q, D, E, g, F, G, H int32
	h = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	j = Fn15609(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if j != 408 {
		goto g
	}
	v = Fn15521(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if n == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if f == 0 {
		goto c
	}
	o = 0
	if f <= o {
		goto h
	}
	c = o
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	if x == f {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	if y == f {
		goto k
	}
	p = c + 16
	if p != 656 {
		c = p
		goto i
	}
	d = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = d
	g = d
e:
	if g == 0 {
		goto l
	}
	F = Fn27955(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = F
	G = Fn15523(m, l0, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	return G
c:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	g = E
	goto e
m:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	Fn14960(m, 8984482, 1547, 8824148)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	q = 0
	Fn14961(m, 6, 224, q, q)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return 0
	}
b:
	return 0
g:
	if j != 28 {
		goto m
	}
	k = Fn15607(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+36))
	e = t
o:
	if e == 0 {
		goto c
	}
	switch e - 1126 {
	case 0:
		l = 23445328
		goto f
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto t
	case 86:
		goto u
	case 87:
		goto v
	case 88:
		goto w
	case 89:
		goto x
	case 90:
		goto y
	case 91:
		goto z
	default:
	}
	switch e - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
t:
	b = 0
a:
	if b == 0 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	i = u
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = i
	g = i
	goto e
n:
	e = 0
	goto o
f:
	b = l
	goto a
C:
	l = 23445692
	goto f
B:
	b = 23445664
	goto a
A:
	b = 23445636
	goto a
z:
	b = 23445608
	goto a
y:
	b = 23445580
	goto a
x:
	b = 23445552
	goto a
w:
	b = 23445524
	goto a
v:
	b = 23445496
	goto a
u:
	b = 23445468
	goto a
s:
	b = 23445440
	goto a
r:
	b = 23445412
	goto a
q:
	b = 23445384
	goto a
p:
	b = 23445356
	goto a
D:
	i = 0
	goto E
h:
	d = 0
	goto d
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	d = A
	goto d
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	d = z
	goto d
l:
	return 1
}
func Fn15811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, k, c, l, d, h, n, o, p, i, q, r, s, e, f int32
	var t, u, j, v int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		c = g
		goto c
	}
	b = Fn16444(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	if b != 0 {
		c = b
		goto c
	}
	e = 524303
	f = 474
d:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8987578, f, 8995285)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 15, e, j, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
g:
	return 1
c:
	if c == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	d = l
i:
	if l1 < d {
		goto b
	}
	h = l1 - d + 1
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = Fn16457(m, n, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto k
	}
	e = 524303
	f = 481
	goto d
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10087
	goto f
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Fn16463(m, q, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == l2 {
		goto g
	}
	e = 524550
	f = 487
	goto d
h:
	d = -1
	goto i
k:
	i = h - 1
	if i != 0 {
		h = i
		goto j
	}
	goto b
	goto b
}
func Fn15857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, a, l, t, n, o, p, c, q, r, s, e, f, g, h, u int32
	var i, j, k, v int32
	b = 0
	if l2 == b {
		goto c
	}
	a = b
d:
	l = l0 + a
	t = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if t == 0 {
		goto e
	}
	n = a + 1
	if l2 != n {
		a = n
		goto d
	}
	i = l1
	j = l2
	k = b
a:
	v = Fn27955(m, i)
	d = m.M
	return v + (j + k)
c:
	i = l1
	j = b
	k = b
	goto a
e:
	if a == l2-1 {
		goto f
	}
	o = l0 + a
	p = a ^ -1 + l2
	c = 0
g:
	q = c + o
	r = l1 + c
	s = int32(*(*uint8)(unsafe.Add(d, uint32(r))))
	if s == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(d, uint32(q))) = uint8(s)
	e = c + 1
	if p != e {
		c = e
		goto g
	}
	f = l1 + e
	g = p
	h = e + o
b:
	u = 0
	*(*uint8)(unsafe.Add(d, uint32(h))) = uint8(u)
	i = f
	j = a
	k = g
	goto a
f:
	f = l1
	g = b
	h = l
	goto b
h:
	f = r
	g = c
	h = q
	goto b
}
func Fn15871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, e, h, i, b, j, k, f, l, n, o, p, d int32
	c = 0
	g = m.G0
	e = g - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == c {
		d = c
		goto a
	}
	if l1 != 0 {
		goto c
	}
d:
	b = Fn15839(m, 20, 8976472, 380)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if b == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + l1
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	l = Fn15868(m, l0, l1, e+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + l1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + l1
f:
	d = 1
a:
	m.G0 = e + 16
	return d
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if i&1 != 0 {
		d = c
		goto a
	}
	goto d
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto f
}
func Fn16236(m *base.Module, l0 int64, l1 int32, l2 int32) {
	a := m.M
	var l, n, y, g, h, i, j, b, e, z, A, B, c, C, D, d int32
	var f, E, o, p, q, r, s, F, G, H, I, J, k, t, u, v int32
	var w, K, x, L, N, O, P, Q int32
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == l {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	g = y
f:
	if g <= 0 {
		goto d
	}
	h = g + 1
	i = l
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = h - 2
	e = 0
	if j == e {
		c = e
		goto b
	}
	if b < 0 {
		c = e
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z <= b {
		c = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+b<<2)))
	c = B
b:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if C == D {
		goto h
	}
	k = i
i:
	t = 1
	u = h - t
	if uint32(t) < uint32(u) {
		h = u
		i = k
		goto g
	}
	if k <= 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)+52))
	x = K
k:
	L = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = L - x
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn15739(m, N, 10289)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn15735(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	return
e:
	g = -1
	goto f
h:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		goto c
	}
	if b < 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f <= b {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = E + b<<2
	if f-1 != b {
		goto l
	}
	r = f
	s = b
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(F != 0) | base.B2i32(r < 3)
c:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.T0[H].(func(*base.Module, int32))(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15841(m, c, 8972464, 224)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = i + 1
	goto i
l:
	p = (f + (b ^ -1)) << 2
	if p != 0 {
		goto n
	}
o:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = q
	s = q - 1
	goto m
n:
	base.MemoryCopy(m, o, o+4, p)
	goto o
a:
	return
j:
	x = 0
	goto k
}
func Fn16364(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, j, c, f, g, k, l, n, o, p, q, b, r, s, t, h int32
	var u, v, w, x, y, z, A, B, i, C, D, E, d int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	f = c + 12
	g = c + 4
	if f != 0 {
		goto d
	}
e:
	if g != 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = Fn16348(m, 0, c+12, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = Fn16363(m, b, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z & -61441
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	i = Fn16077(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 912 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E | 4096
b:
	d = b
c:
	m.G0 = c + 16
	return d
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = o
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	goto g
a:
	return 0
h:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8985666, 690, 9160486)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 4, 524292, h, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = e
	goto c
i:
	Fn16378(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = e
	goto c
j:
	if i != 6 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D | 0
	goto b
	goto b
}
func Fn16468(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto c
	}
	if l0 != 0 {
		goto d
	}
e:
	w = m.G0
	m.G0 = w + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch d - 1 {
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
	default:
	}
b:
	Fn15841(m, l0, 8987268, 889)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15665(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16973(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn17028(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15598(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15598(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15598(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, e, 8987268, 867)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15841(m, g, 8987268, 868)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	return
}
func Fn16582(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, e, f, g, h, i, j, k, l, n, d, o, p, q, r int32
	var s, t int32
	_, _, _, _, _, _ = f, i, k, o, q, s
	c = m.G0
	b = c + -64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	d = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2 + 2
	o = Fn14268(m, l0, 8558159, c+-48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn14057(m, l0, c+-20, 0, 8520479)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn14245(m, l0, 9355080)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	f = Fn14268(m, l0, 9337260, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = Fn16809(m, l0, h, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn14245(m, l0, 9355080)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
a:
	return
}
func Fn16609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, f, b, n, g, h, d, o, i, p, q, r, s, j, t int32
	var u, k, l, v, w int32
	e = 8
	c = base.I32_rem_s(l2, e)
	f = base.I32_div_s(l2+7, e)
	if l2 < 0 {
		goto a
	}
	if uint32(l3<<3) < uint32(l2) {
		goto a
	}
	b = Fn14131(m, 23553960)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == g {
		goto d
	}
	i = h
e:
	p = Fn14081(m, i, l1, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		goto c
	}
	if 0 < c {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = 8
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = (l-c)&7 | v&-16 | l
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 1
a:
	return 0
b:
	return 0
c:
	Fn14126(m, b, 23553960)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
d:
	d = Fn14086(m, 3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d == 0 {
		goto c
	}
	i = d
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	j = s + f - 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = t & (int32(-256) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(u)
	goto g
}
func Fn16809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, h, i, p, q, d, r, s, t, g, u, v, w, j int32
	var c, x, y, z, A, e, B, C, D, f, E, F, k, G, l int32
	_, _, _, _, _ = p, u, x, z, E
	n = m.G0
	b = n - 32
	m.G0 = b
	if l1 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = o
f:
	if h <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	i = l2 + 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	p = Fn14268(m, l0, 8558177, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	if l1 == d {
		g = d
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r <= d {
		g = d
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+0)))
	g = t
d:
	u = Fn16751(m, l0, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l1 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = w
h:
	if j < 2 {
		goto c
	}
	c = 1
i:
	x = Fn14245(m, l0, 9355080)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	z = Fn14268(m, l0, 8558177, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
	if l1 == e {
		f = e
		goto b
	}
	if c < 0 {
		f = e
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B <= c {
		f = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C+c<<2)))
	f = D
b:
	E = Fn16751(m, l0, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = c + 1
	if l1 == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = G
k:
	if k < l {
		c = k
		goto i
	}
c:
	m.G0 = b + 32
	return 1
e:
	h = -1
	goto f
a:
	return 0
g:
	j = -1
	goto h
j:
	l = -1
	goto k
}
func Fn16823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, w, x, y, z, A, b, B, c, k, l, n, d, e int32
	var f, o, p, q, g, r, h, i, s, j int32
	if l1 == 0 {
		goto f
	}
	if l0 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != 0 {
		goto h
	}
i:
	v = Fn16986(m, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto b
	}
	return -2
f:
	return base.B2i32(l0 != 0)
g:
	return -1
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x != 0 {
		goto j
	}
k:
	z = Fn16986(m, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 <= z {
		goto c
	}
	return -2
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto b
	}
	goto i
a:
	return 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = b - B
	if c|b == 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	i = c
n:
	s = 0
	j = base.B2i32(s < i) - base.B2i32(i < s)
d:
	return j
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == 0 {
		goto c
	}
	goto k
l:
	return 0
m:
	k = -2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		j = k
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == 0 {
		j = k
		goto d
	}
	d = 0
	if b == d {
		h = d
		goto e
	}
	e = l
	f = n
	o = b
o:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if p == q {
		goto p
	}
	h = p - q
e:
	i = h
	goto n
p:
	g = 1
	r = o - g
	if r != 0 {
		e = e + g
		f = f + g
		o = r
		goto o
	}
	h = d
	goto e
}
func Fn17548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, k, l, n, d, o, p, q, r, s, t int32
	var u, e, v, b, w int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if h&8 == 0 {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	r = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l5
	b = 1
b:
	w = m.G0
	m.G0 = w + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8979176, 540, 8607131)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 114, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = 0
		goto b
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8979176, 545, 8607131)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 106, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = 0
	goto b
f:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8979176, 550, 8607131)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 102, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn17562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, i, b, e, f, g, j, k, l, n, h, o, p, q, d int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	if l4 == c {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto e
	}
	p = Fn17560(m, l0, l1, l2, l4, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l5
f:
	d = 1
b:
	m.G0 = b + 16
	return d
d:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(e)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f&2 == e {
		d = c
		goto b
	}
	if f&4 == 0 {
		goto c
	}
	g = 9
	if f&g == g {
		goto c
	}
	j = Fn17560(m, l0, b+14, l2, b+15, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto f
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8980499, 320, 8607100)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 106, h, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = c
	goto b
}
func Fn17628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, cA, cX, cB, cH, cY, cZ, c0, c1, b, cI, cC, f, i, aq, ar int32
	var bC, bD, bE, bF, bG, bH, as, bI, at, bJ, bK, j, au, bL, bM, k int32
	var bN, l, bO, n, o, bP, bQ, p, q, r, s, bR, bS, t, u, v int32
	var w, bT, bU, av, x, y, bV, z, bW, A, bX, B, C, D, E, F int32
	var G, H, I, J, K, L, aw, bY, cJ, ax, ay, bZ, az, aA, b0, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, d, b1, aO, b2 int32
	var aP, b3, aQ, b4, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, cK, b5 int32
	var cL, cD, cM, cN, cO, cE, cP, c2, c3, c4, c5, c, cQ, cF, g, N int32
	var a1, a2, b6, b7, b8, b9, ca, cb, a3, cc, a4, cd, ce, O, a5, cf int32
	var cg, P, ch, Q, ci, R, S, cj, ck, T, U, V, W, cl, cm, X int32
	var Y, Z, aa, cn, co, a6, ab, ac, cp, ad, cq, ae, cr, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, a7, cs, cR, a8, a9, ct, ba, bb int32
	var cu, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, e, cv int32
	var bp, cw, bq, cx, br, cy, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var cS, cz, cT, cG, cU, cV, cW, c6, c7, c8, c9, da int32
	var db int64
	h = l1 + 24
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cX = 128
	*(*uint8)(unsafe.Add(a, uint32(h+cA))) = uint8(cX)
	cB = cA + 1
	if uint32(cB) < 57 {
		cE = cB
	} else {
		cH = 63 - cA
		if cH != 0 {
			base.MemoryFill(m, h+cB, int32(0), cH)
		} else {
		}
		cY = *(*int32)(unsafe.Add(a, uint32(l1)))
		cZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		c0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		c1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		b = h
		cI = 1
		cC = cY
		f = cZ
		i = c0
		aq = c1
		for {
			ar = 16
			bC = *(*int32)(unsafe.Add(a, uint32(b+ar)))
			bD = *(*int32)(unsafe.Add(a, uint32(b+32)))
			bE = *(*int32)(unsafe.Add(a, uint32(b+48)))
			bF = *(*int32)(unsafe.Add(a, uint32(b)))
			bG = *(*int32)(unsafe.Add(a, uint32(b+36)))
			bH = *(*int32)(unsafe.Add(a, uint32(b+52)))
			as = 4
			bI = *(*int32)(unsafe.Add(a, uint32(b+as)))
			at = 20
			bJ = *(*int32)(unsafe.Add(a, uint32(b+at)))
			bK = 7
			j = base.I32_rotl(bF+(cC+((i^aq)&f^aq))-680876936, bK) + f
			au = 12
			bL = *(*int32)(unsafe.Add(a, uint32(b+au)))
			bM = *(*int32)(unsafe.Add(a, uint32(b+8)))
			k = base.I32_rotl(aq+bI+(j&(f^i)^i)-389564586, au) + j
			bN = 17
			l = base.I32_rotl(i+bM+(k&(j^f)^f)+606105819, bN) + k
			bO = 22
			n = base.I32_rotl(f+bL+(l&(j^k)^j)-1044525330, bO) + l
			o = base.I32_rotl(bC+j+(n&(k^l)^k)-176418897, bK) + n
			bP = *(*int32)(unsafe.Add(a, uint32(b+28)))
			bQ = *(*int32)(unsafe.Add(a, uint32(b+24)))
			p = base.I32_rotl(k+bJ+(o&(n^l)^l)+1200080426, au) + o
			q = base.I32_rotl(bQ+l+(p&(n^o)^n)-1473231341, bN) + p
			r = base.I32_rotl(bP+n+(q&(p^o)^o)-45705983, bO) + q
			s = base.I32_rotl(bD+o+(r&(q^p)^p)+1770035416, bK) + r
			bR = *(*int32)(unsafe.Add(a, uint32(b+44)))
			bS = *(*int32)(unsafe.Add(a, uint32(b+40)))
			t = base.I32_rotl(p+bG+(s&(q^r)^q)-1958414417, au) + s
			u = base.I32_rotl(bS+q+(t&(r^s)^r)-42063, bN) + t
			v = base.I32_rotl(bR+r+(u&(t^s)^s)-1990404162, bO) + u
			w = base.I32_rotl(bE+s+(v&(t^u)^t)+1804603682, bK) + v
			bT = *(*int32)(unsafe.Add(a, uint32(b+60)))
			bU = *(*int32)(unsafe.Add(a, uint32(b+56)))
			av = base.I32_rotl(t+bH+(w&(u^v)^u)-40341101, au) + w
			x = base.I32_rotl(bU+u+(av&(v^w)^v)-1502002290, bN) + av
			y = base.I32_rotl(bT+v+(x&(w^av)^w)+1236535329, bO) + x
			bV = 5
			z = base.I32_rotl(bI+w+((y^x)&av^x)-165796510, bV) + y
			bW = 9
			A = base.I32_rotl(av+bQ+((y^z)&x^y)-1069501632, bW) + z
			bX = 14
			B = base.I32_rotl(x+bR+((A^z)&y^z)+643717713, bX) + A
			C = base.I32_rotl(y+bF+((B^A)&z^A)-373897302, at) + B
			D = base.I32_rotl(bJ+z+((C^B)&A^B)-701558691, bV) + C
			E = base.I32_rotl(A+bS+((C^D)&B^C)+38016083, bW) + D
			F = base.I32_rotl(B+bT+((E^D)&C^D)-660478335, bX) + E
			G = base.I32_rotl(C+bC+((F^E)&D^E)-405537848, at) + F
			H = base.I32_rotl(bG+D+((G^F)&E^F)+568446438, bV) + G
			I = base.I32_rotl(E+bU+((G^H)&F^G)-1019803690, bW) + H
			J = base.I32_rotl(F+bL+((I^H)&G^H)-187363961, bX) + I
			K = base.I32_rotl(G+bD+((J^I)&H^I)+1163531501, at) + J
			L = base.I32_rotl(bH+H+((K^J)&I^J)-1444681467, bV) + K
			aw = base.I32_rotl(I+bM+((K^L)&J^K)-51403784, bW) + L
			bY = base.I32_rotl(J+bP+((aw^L)&K^L)+1735328473, bX) + aw
			cJ = bY ^ aw
			ax = base.I32_rotl(K+bE+(cJ&L^aw)-1926607734, at) + bY
			ay = base.I32_rotl(bJ+L+(cJ^ax)-378558, as) + ax
			bZ = 11
			az = base.I32_rotl(aw+bD+(ax^bY^ay)-2022574463, bZ) + ay
			aA = base.I32_rotl(bY+bR+(az^(ax^ay))+1839030562, ar) + az
			b0 = 23
			aB = base.I32_rotl(ax+bU+(az^ay^aA)-35309556, b0) + aA
			aC = base.I32_rotl(bI+ay+(aA^az^aB)-1530992060, as) + aB
			aD = base.I32_rotl(az+bC+(aB^aA^aC)+1272893353, bZ) + aC
			aE = base.I32_rotl(aA+bP+(aD^(aB^aC))-155497632, ar) + aD
			aF = base.I32_rotl(aB+bS+(aD^aC^aE)-1094730640, b0) + aE
			aG = base.I32_rotl(bH+aC+(aE^aD^aF)+681279174, as) + aF
			aH = base.I32_rotl(aD+bF+(aF^aE^aG)-358537222, bZ) + aG
			aI = base.I32_rotl(aE+bL+(aH^(aF^aG))-722521979, ar) + aH
			aJ = base.I32_rotl(aF+bQ+(aH^aG^aI)+76029189, b0) + aI
			aK = base.I32_rotl(bG+aG+(aI^aH^aJ)-640364487, as) + aJ
			aL = base.I32_rotl(aH+bE+(aJ^aI^aK)-421815835, bZ) + aK
			aM = base.I32_rotl(aI+bT+(aJ^aK^aL)+530742520, ar) + aL
			aN = base.I32_rotl(aJ+bM+(aL^aK^aM)-995338651, b0) + aM
			d = -1
			b1 = 6
			aO = base.I32_rotl(bF+aK+(aN|(aL^d)^aM)-198630844, b1) + aN
			b2 = 10
			aP = base.I32_rotl(aL+bP+(aO|(aM^d)^aN)+1126891415, b2) + aO
			b3 = 15
			aQ = base.I32_rotl(aM+bU+(aP|(aN^d)^aO)-1416354905, b3) + aP
			b4 = 21
			aR = base.I32_rotl(aN+bJ+(aQ|(aO^d)^aP)-57434055, b4) + aQ
			aS = base.I32_rotl(bE+aO+(aR|(aP^d)^aQ)+1700485571, b1) + aR
			aT = base.I32_rotl(aP+bL+(aS|(aQ^d)^aR)-1894986606, b2) + aS
			aU = base.I32_rotl(aQ+bS+(aT|(aR^d)^aS)-1051523, b3) + aT
			aV = base.I32_rotl(aR+bI+(aU|(aS^d)^aT)-2054922799, b4) + aU
			aW = base.I32_rotl(bD+aS+(aV|(aT^d)^aU)+1873313359, b1) + aV
			aX = base.I32_rotl(aT+bT+(aW|(aU^d)^aV)-30611744, b2) + aW
			aY = base.I32_rotl(aU+bQ+(aX|(aV^d)^aW)-1560198380, b3) + aX
			aZ = base.I32_rotl(aV+bH+(aY|(aW^d)^aX)+1309151649, b4) + aY
			a0 = base.I32_rotl(bC+aW+(aZ|(aX^d)^aY)-145523070, b1) + aZ
			cK = cC + a0
			*(*int32)(unsafe.Add(a, uint32(l1))) = cK
			b5 = base.I32_rotl(aX+bR+(a0|(aY^d)^aZ)-1120210379, b2) + a0
			cL = b5 + aq
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cL
			cD = base.I32_rotl(aY+bM+(b5|(aZ^d)^a0)+718787259, b3) + b5
			cM = cD + i
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cM
			cN = cD + f + base.I32_rotl(aZ+bG+(cD|(a0^d)^b5)-343485551, b4)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cN
			cO = cI - 1
			if cO != 0 {
				b = b - -64
				cI = cO
				cC = cK
				f = cN
				i = cM
				aq = cL
				continue
			}
			break
			break
		}
		cE = 0
	}
	cP = 56 - cE
	if cP != 0 {
		base.MemoryFill(m, h+cE, int32(0), cP)
	} else {
	}
	db = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = db
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = h
	cQ = 1
	cF = c2
	g = c3
	N = c4
	a1 = c5
	for {
		a2 = 16
		b6 = *(*int32)(unsafe.Add(a, uint32(c+a2)))
		b7 = *(*int32)(unsafe.Add(a, uint32(c+32)))
		b8 = *(*int32)(unsafe.Add(a, uint32(c+48)))
		b9 = *(*int32)(unsafe.Add(a, uint32(c)))
		ca = *(*int32)(unsafe.Add(a, uint32(c+36)))
		cb = *(*int32)(unsafe.Add(a, uint32(c+52)))
		a3 = 4
		cc = *(*int32)(unsafe.Add(a, uint32(c+a3)))
		a4 = 20
		cd = *(*int32)(unsafe.Add(a, uint32(c+a4)))
		ce = 7
		O = base.I32_rotl(b9+(cF+((N^a1)&g^a1))-680876936, ce) + g
		a5 = 12
		cf = *(*int32)(unsafe.Add(a, uint32(c+a5)))
		cg = *(*int32)(unsafe.Add(a, uint32(c+8)))
		P = base.I32_rotl(a1+cc+(O&(g^N)^N)-389564586, a5) + O
		ch = 17
		Q = base.I32_rotl(N+cg+(P&(O^g)^g)+606105819, ch) + P
		ci = 22
		R = base.I32_rotl(g+cf+(Q&(O^P)^O)-1044525330, ci) + Q
		S = base.I32_rotl(b6+O+(R&(P^Q)^P)-176418897, ce) + R
		cj = *(*int32)(unsafe.Add(a, uint32(c+28)))
		ck = *(*int32)(unsafe.Add(a, uint32(c+24)))
		T = base.I32_rotl(P+cd+(S&(R^Q)^Q)+1200080426, a5) + S
		U = base.I32_rotl(ck+Q+(T&(R^S)^R)-1473231341, ch) + T
		V = base.I32_rotl(cj+R+(U&(T^S)^S)-45705983, ci) + U
		W = base.I32_rotl(b7+S+(V&(U^T)^T)+1770035416, ce) + V
		cl = *(*int32)(unsafe.Add(a, uint32(c+44)))
		cm = *(*int32)(unsafe.Add(a, uint32(c+40)))
		X = base.I32_rotl(T+ca+(W&(U^V)^U)-1958414417, a5) + W
		Y = base.I32_rotl(cm+U+(X&(V^W)^V)-42063, ch) + X
		Z = base.I32_rotl(cl+V+(Y&(X^W)^W)-1990404162, ci) + Y
		aa = base.I32_rotl(b8+W+(Z&(X^Y)^X)+1804603682, ce) + Z
		cn = *(*int32)(unsafe.Add(a, uint32(c+60)))
		co = *(*int32)(unsafe.Add(a, uint32(c+56)))
		a6 = base.I32_rotl(X+cb+(aa&(Y^Z)^Y)-40341101, a5) + aa
		ab = base.I32_rotl(co+Y+(a6&(Z^aa)^Z)-1502002290, ch) + a6
		ac = base.I32_rotl(cn+Z+(ab&(aa^a6)^aa)+1236535329, ci) + ab
		cp = 5
		ad = base.I32_rotl(cc+aa+((ac^ab)&a6^ab)-165796510, cp) + ac
		cq = 9
		ae = base.I32_rotl(a6+ck+((ac^ad)&ab^ac)-1069501632, cq) + ad
		cr = 14
		af = base.I32_rotl(ab+cl+((ae^ad)&ac^ad)+643717713, cr) + ae
		ag = base.I32_rotl(ac+b9+((af^ae)&ad^ae)-373897302, a4) + af
		ah = base.I32_rotl(cd+ad+((ag^af)&ae^af)-701558691, cp) + ag
		ai = base.I32_rotl(ae+cm+((ag^ah)&af^ag)+38016083, cq) + ah
		aj = base.I32_rotl(af+cn+((ai^ah)&ag^ah)-660478335, cr) + ai
		ak = base.I32_rotl(ag+b6+((aj^ai)&ah^ai)-405537848, a4) + aj
		al = base.I32_rotl(ca+ah+((ak^aj)&ai^aj)+568446438, cp) + ak
		am = base.I32_rotl(ai+co+((ak^al)&aj^ak)-1019803690, cq) + al
		an = base.I32_rotl(aj+cf+((am^al)&ak^al)-187363961, cr) + am
		ao = base.I32_rotl(ak+b7+((an^am)&al^am)+1163531501, a4) + an
		ap = base.I32_rotl(cb+al+((ao^an)&am^an)-1444681467, cp) + ao
		a7 = base.I32_rotl(am+cg+((ao^ap)&an^ao)-51403784, cq) + ap
		cs = base.I32_rotl(an+cj+((a7^ap)&ao^ap)+1735328473, cr) + a7
		cR = cs ^ a7
		a8 = base.I32_rotl(ao+b8+(cR&ap^a7)-1926607734, a4) + cs
		a9 = base.I32_rotl(cd+ap+(cR^a8)-378558, a3) + a8
		ct = 11
		ba = base.I32_rotl(a7+b7+(a8^cs^a9)-2022574463, ct) + a9
		bb = base.I32_rotl(cs+cl+(ba^(a8^a9))+1839030562, a2) + ba
		cu = 23
		bc = base.I32_rotl(a8+co+(ba^a9^bb)-35309556, cu) + bb
		bd = base.I32_rotl(cc+a9+(bb^ba^bc)-1530992060, a3) + bc
		be = base.I32_rotl(ba+b6+(bc^bb^bd)+1272893353, ct) + bd
		bf = base.I32_rotl(bb+cj+(be^(bc^bd))-155497632, a2) + be
		bg = base.I32_rotl(bc+cm+(be^bd^bf)-1094730640, cu) + bf
		bh = base.I32_rotl(cb+bd+(bf^be^bg)+681279174, a3) + bg
		bi = base.I32_rotl(be+b9+(bg^bf^bh)-358537222, ct) + bh
		bj = base.I32_rotl(bf+cf+(bi^(bg^bh))-722521979, a2) + bi
		bk = base.I32_rotl(bg+ck+(bi^bh^bj)+76029189, cu) + bj
		bl = base.I32_rotl(ca+bh+(bj^bi^bk)-640364487, a3) + bk
		bm = base.I32_rotl(bi+b8+(bk^bj^bl)-421815835, ct) + bl
		bn = base.I32_rotl(bj+cn+(bk^bl^bm)+530742520, a2) + bm
		bo = base.I32_rotl(bk+cg+(bm^bl^bn)-995338651, cu) + bn
		e = -1
		cv = 6
		bp = base.I32_rotl(b9+bl+(bo|(bm^e)^bn)-198630844, cv) + bo
		cw = 10
		bq = base.I32_rotl(bm+cj+(bp|(bn^e)^bo)+1126891415, cw) + bp
		cx = 15
		br = base.I32_rotl(bn+co+(bq|(bo^e)^bp)-1416354905, cx) + bq
		cy = 21
		bs = base.I32_rotl(bo+cd+(br|(bp^e)^bq)-57434055, cy) + br
		bt = base.I32_rotl(b8+bp+(bs|(bq^e)^br)+1700485571, cv) + bs
		bu = base.I32_rotl(bq+cf+(bt|(br^e)^bs)-1894986606, cw) + bt
		bv = base.I32_rotl(br+cm+(bu|(bs^e)^bt)-1051523, cx) + bu
		bw = base.I32_rotl(bs+cc+(bv|(bt^e)^bu)-2054922799, cy) + bv
		bx = base.I32_rotl(b7+bt+(bw|(bu^e)^bv)+1873313359, cv) + bw
		by = base.I32_rotl(bu+cn+(bx|(bv^e)^bw)-30611744, cw) + bx
		bz = base.I32_rotl(bv+ck+(by|(bw^e)^bx)-1560198380, cx) + by
		bA = base.I32_rotl(bw+cb+(bz|(bx^e)^by)+1309151649, cy) + bz
		bB = base.I32_rotl(b6+bx+(bA|(by^e)^bz)-145523070, cv) + bA
		cS = cF + bB
		*(*int32)(unsafe.Add(a, uint32(l1))) = cS
		cz = base.I32_rotl(by+cl+(bB|(bz^e)^bA)-1120210379, cw) + bB
		cT = cz + a1
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cT
		cG = base.I32_rotl(bz+cg+(cz|(bA^e)^bB)+718787259, cx) + cz
		cU = cG + N
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cU
		cV = cG + g + base.I32_rotl(bA+ca+(cG|(bB^e)^cz)-343485551, cy)
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cV
		cW = cQ - 1
		if cW != 0 {
			c = c - -64
			cQ = cW
			cF = cS
			g = cV
			N = cU
			a1 = cT
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	Fn15844(m, h, 64)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		return 0
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = da
	return 1
}
func Fn17915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, g, f, j, b, e, d int32
	var k, l, n, o, p, q, r, s int64
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if h != 0 {
		d = c
		goto a
	}
	if l1 != 64 {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if i != 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	if g == 0 {
		goto b
	}
	b = g
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = b + 32
	k = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	p = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	d = l2
a:
	return d
b:
	f = Fn15838(m, 64, 8980122, 1833)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+120)) = f
	if f == 0 {
		d = c
		goto a
	}
	b = f
	goto c
d:
	return 0
}
func Fn18027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, n, b, o, p, q, r, s, t, u, v, h, w, e int32
	var x, i, j, k, f, y, z, g int32
	c = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	b = Fn17007(m, d+12, l1, c, c, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		g = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 1034 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = Fn15421(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1034 {
		goto e
	}
	e = Fn15604(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
		goto f
	}
	k = i
g:
	f = k
c:
	Fn15598(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		g = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	g = f
b:
	m.G0 = d + 16
	return g
a:
	return 0
d:
	Fn15598(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = c
	goto b
e:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8986999, 876, 9009434)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 219, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	goto c
f:
	k = e
	goto g
}
func Fn18028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, n, b, o, p, q, r, s, t, u, v, h, w, e int32
	var x, i, j, k, f, y, z, g int32
	c = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	b = Fn17007(m, d+12, l1, c, c, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		g = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 1035 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = Fn15421(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1035 {
		goto e
	}
	e = Fn15604(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
		goto f
	}
	k = i
g:
	f = k
c:
	Fn15598(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		g = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	g = f
b:
	m.G0 = d + 16
	return g
a:
	return 0
d:
	Fn15598(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = c
	goto b
e:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8986999, 876, 9009434)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 219, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	goto c
f:
	k = e
	goto g
}
func Fn18030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, n, b, o, p, q, r, s, t, u, v, h, w, e int32
	var x, i, j, k, f, y, z, g int32
	c = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	b = Fn17007(m, d+12, l1, c, c, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		g = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 1088 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = Fn15421(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1088 {
		goto e
	}
	e = Fn15604(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
		goto f
	}
	k = i
g:
	f = k
c:
	Fn15598(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		g = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	g = f
b:
	m.G0 = d + 16
	return g
a:
	return 0
d:
	Fn15598(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = c
	goto b
e:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8986999, 876, 9009434)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 219, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	goto c
f:
	k = e
	goto g
}
func Fn18401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, c, i, d, g, h, j, p, k, e, l, n, q, r, s int32
	var t, u, f int32
	b = 0
	o = m.G0
	c = o - 16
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
	p = Fn27948(m, 8713470, g)
	a = m.M
	if p != 0 {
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
	q = Fn15907(m, e, l0+4)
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
	m.G0 = c + 16
	return f
f:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn14960(m, 8964969, 38, 8611407)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn14961(m, 57, 252, 8908320, c)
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
	k = h
	e = j
	goto g
b:
	return 0
}
func Fn18503(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, c, e, l, n, f, o, d, g, p, q, h, r, s int32
	var t, i, u int32
	var v int64
	b = Fn15839(m, 12, 8982786, 163)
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
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e + 1
	if 0 < e {
		goto b
	}
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8982786, 169, 8415806)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786691, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = 170
e:
	Fn15841(m, b, 8982786, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = g + 1
	if 0 < g {
		goto g
	}
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8982786, 175, 8415806)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 786691, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15372(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 177
	goto e
f:
	return b
g:
	return b
}
func Fn18530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, c, i, g, d, h, j, p, k, e, l, n, q, r, s int32
	var t, u, f int32
	b = 0
	o = m.G0
	c = o - 16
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
	g = i
	d = l1
	h = b
	j = b
d:
	p = Fn27948(m, 8773817, g)
	a = m.M
	if p != 0 {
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
		g = n
		d = l
		h = k
		j = e
		goto d
	}
	if e == 0 {
		goto a
	}
	q = Fn15914(m, e, -1)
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
	m.G0 = c + 16
	return f
f:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn14960(m, 8967355, 233, 8613923)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	f = 0
	goto c
a:
	f = -2
	goto c
e:
	k = h
	e = j
	goto g
b:
	return 0
}
func Fn18576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, c, i, d, h, e, n, o, b, j, k, p, q, r, s int32
	var t, f int32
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
	d = i
	h = l1
	e = g
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != 115 {
		b = e
		goto d
	}
	o = Fn27948(m, 8774342, d+1)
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
		d = k
		h = j
		e = b
		goto e
	}
	if b == 0 {
		goto a
	}
	p = Fn15914(m, b, -1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		goto a
	}
	f = 0
c:
	m.G0 = c + 16
	return f
f:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn14960(m, 8966629, 312, 8613323)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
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
func Fn18594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, c, i, d, h, e, n, o, b, j, k, p, q, r, s int32
	var t, f int32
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
	d = i
	h = l1
	e = g
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != 115 {
		b = e
		goto d
	}
	o = Fn27948(m, 8774342, d+1)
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
		d = k
		h = j
		e = b
		goto e
	}
	if b == 0 {
		goto a
	}
	p = Fn15914(m, b, -1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		goto a
	}
	f = 0
c:
	m.G0 = c + 16
	return f
f:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn14960(m, 8967397, 173, 8613980)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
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
func Fn18603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, c, i, g, d, h, j, p, k, e, l, n, q, r, s int32
	var t, u, f int32
	b = 0
	o = m.G0
	c = o - 16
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
	g = i
	d = l1
	h = b
	j = b
d:
	p = Fn27948(m, 8773817, g)
	a = m.M
	if p != 0 {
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
		g = n
		d = l
		h = k
		j = e
		goto d
	}
	if e == 0 {
		goto a
	}
	q = Fn15914(m, e, -1)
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
	m.G0 = c + 16
	return f
f:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn14960(m, 8966847, 157, 8614010)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn14961(m, 57, 252, 8908320, c)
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
	k = h
	e = j
	goto g
b:
	return 0
}
func Fn18613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, c, i, g, d, h, j, p, k, e, l, n, q, r, s int32
	var t, u, f int32
	b = 0
	o = m.G0
	c = o - 16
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
	g = i
	d = l1
	h = b
	j = b
d:
	p = Fn27948(m, 8773817, g)
	a = m.M
	if p != 0 {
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
		g = n
		d = l
		h = k
		j = e
		goto d
	}
	if e == 0 {
		goto a
	}
	q = Fn15914(m, e, -1)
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
	m.G0 = c + 16
	return f
f:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn14960(m, 8964253, 164, 8612828)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn14961(m, 57, 252, 8908320, c)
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
	k = h
	e = j
	goto g
b:
	return 0
}
func Fn18640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, c, i, d, h, e, n, o, b, j, k, p, q, r, s int32
	var t, f int32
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
	d = i
	h = l1
	e = g
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != 115 {
		b = e
		goto d
	}
	o = Fn27948(m, 8774342, d+1)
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
		d = k
		h = j
		e = b
		goto e
	}
	if b == 0 {
		goto a
	}
	p = Fn15914(m, b, -1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		goto a
	}
	f = 0
c:
	m.G0 = c + 16
	return f
f:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn14960(m, 8966547, 245, 8613293)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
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
func Fn18652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, i, j, k, b, l, n, o, p, c, q, d, r, s, e int32
	var t, u, v, w, x, y, z, f int32
	g = Fn18653(m, l0, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	f = 0
c:
	return f
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = Fn18647(m, d, u, v, w, x, 1, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
	goto c
d:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8983966, 579, 8777996)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 132, b, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
e:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8983966, 584, 8777996)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 136, c, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
f:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8983966, 591, 8777996)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 129, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
}
func Fn18666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, c, i, d, h, e, n, o, b, j, k, p, q, r, s int32
	var t, f int32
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
	d = i
	h = l1
	e = g
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != 115 {
		b = e
		goto d
	}
	o = Fn27948(m, 8774342, d+1)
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
		d = k
		h = j
		e = b
		goto e
	}
	if b == 0 {
		goto a
	}
	p = Fn15914(m, b, -1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		goto a
	}
	f = 0
c:
	m.G0 = c + 16
	return f
f:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn14960(m, 8966334, 237, 8613233)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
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
func Fn18774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_ = f
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = d
c:
	if l1&7 != 0 {
		goto d
	}
e:
	return 0
b:
	c = 0
	goto c
d:
	b = Fn15839(m, 60, 8976130, 458)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 962072676352
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 12884901887
	h = Fn18775(m, b, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn15841(m, j, 8976130, 713)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn15841(m, l, 8976130, 714)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15843(m, o, p, 8976130, 715)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15841(m, b, 8976130, 716)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto e
	}
a:
	return 0
f:
	f = Fn18775(m, 0, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
g:
	return b
}
func Fn18792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, r, b, s, g, k, h, l, t, n, o, i, u, v, c, d int32
	var w, x, y, z, A, B, C, D, E, p, q, F, e, G, H, f int32
	j = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if l0 == j {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = s
g:
	if l1 == 0 {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto d
	}
	h = l1
	l = k
h:
	t = Fn27948(m, 8490035, l)
	a = m.M
	if t == 0 {
		goto i
	}
	n = h + 20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		h = n
		l = o
		goto h
	}
d:
	i = 0
j:
	if i == 0 {
		goto b
	}
	u = Fn15934(m, i, b+12, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == 0 {
		e = c
		goto e
	}
	if c == 0 {
		e = c
		goto e
	}
	d = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = Fn14664(m, w, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		f = d
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+44))
	B = Fn15755(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn15755(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if B != D {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = q + 1
	if base.B2i32(0 < q) == 0 {
		f = d
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = F
e:
	if e != 0 {
		f = e
		goto c
	}
b:
	G = Fn14783(m, g, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = G
c:
	m.G0 = b + 16
	return f
f:
	g = 0
	goto g
i:
	i = h
	goto j
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
}
func Fn18795(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn15843(m, b, c, 8975940, 1387)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn14786(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn14339(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn14339(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn14339(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn14339(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14339(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, r, 8975940, 1394)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15841(m, t, 8975940, 1395)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15841(m, v, 8975940, 1396)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15841(m, x, 8975940, 1397)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn15841(m, z, 8975940, 1398)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15841(m, B, 8975940, 1399)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15841(m, l0, 8975940, 1400)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto c
	}
a:
	return
}
func Fn18866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, j, k, e, l, n, f, o, p, g, h, q, r, s, c, t int32
	var u, v, w, i, x, y, z, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto e
	}
	j = Fn15909(m, d, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		return 0
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == 0 {
		goto c
	}
	l = Fn15909(m, e, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		goto f
	}
	o = Fn15909(m, f, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		return 0
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	v = Fn15902(m, c, t, 8990353, l0+9, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		b = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if i != 0 {
		goto i
	}
d:
	b = 1
b:
	return b
g:
	h = 0
	q = Fn15909(m, g, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		b = h
		goto b
	}
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	y = Fn15902(m, 0, s, 8426733, i, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		b = c
		goto b
	}
	goto d
	goto d
}
func Fn18878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, j, d, k, e, C, l, q, f, g, r, s, D, t, E int32
	var u, F, G, n, o, p, v, H, I, w, x, b, y, z, J, A int32
	var B, K, L, N, O, h int32
	c = 0
	i = 1
	if l2&i == c {
		h = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto e
	}
	if j != 0 {
		k = j
		goto c
	}
	b = c
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto f
	}
	z = 0
	if b == z {
		h = z
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = J
	B = y
g:
	K = Fn15108(m, A)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	N = Fn15101(m, B, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	h = base.B2i32(N != 0)
b:
	return h
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != C {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto h
	}
	if l == 0 {
		b = c
		goto a
	}
	if d == 0 {
		A = l
		B = q
		goto g
	}
i:
	f = 0
	if e == f {
		goto j
	}
	if e != 1 {
		goto k
	}
	p = f
	v = f
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d+p))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k+p))))
	w = v | (H ^ I)
m:
	x = w
n:
	b = base.B2i32(x == 0)
	goto a
e:
	if j != 0 {
		b = c
		goto a
	}
	k = 0
	goto c
h:
	if l != 0 {
		b = c
		goto a
	}
	if d != 0 {
		goto i
	}
	h = i
	goto b
j:
	x = 0
	goto n
k:
	g = f
	r = f
o:
	s = d + g
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = k + g
	E = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s+u))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	n = r | (D ^ E) | (F ^ G)
	o = g + 2
	if e&-2 != o {
		g = o
		r = n
		goto o
	}
	if e&1 == 0 {
		w = n
		goto m
	}
	p = o
	v = n
	goto l
f:
	return b
d:
	return 0
}
func Fn19009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, j, k, c, l, n, o, g, h, p, i, q, r, s, t, u int32
	var v, w, x, y, f, z, A, B, C, d, D, e, E int32
	b = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < b {
		goto f
	}
	if l1&3 == 0 {
		e = b
		goto c
	}
	if l0 == 0 {
		e = b
		goto c
	}
	c = Fn15889(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		e = b
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if n == 0 {
		d = b
		goto b
	}
	if l1&1 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if o != 0 {
		goto g
	}
	g = 0
h:
	if g == 0 {
		goto d
	}
	h = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if p != 0 {
		goto i
	}
	i = h
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = Fn15902(m, c, h, 8426733, i, r<<2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		d = b
		goto b
	}
d:
	if l1&2 != 0 {
		goto k
	}
e:
	f = Fn15899(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		d = b
		goto b
	}
	A = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, f, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15948(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = A
b:
	Fn15890(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = d
c:
	E = m.G0
	m.G0 = E + 32
	return e
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	g = l0
	goto h
i:
	i = l0
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = Fn15902(m, c, 0, 8990353, u, w<<1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = b
		goto b
	}
	goto e
	goto e
}
func Fn19120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b int64
	var e, f, g, c int32
	d = *(*int64)(unsafe.Add(a, uint32(l1)))
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if l3 != 0 {
		e = l3
	} else {
		e = 4
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	if l2 != 0 {
		f = l2
	} else {
		f = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g != 0 {
		c = g
	} else {
		c = 16
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d ^ 8317987319222330741
	if c == 16 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b ^ 7237128888997146499
	} else {
	}
	return 1
}
func Fn19209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, j, k, c, d, l, b, n, o, p, e, q, f, r, s int32
	var t, u, v, g, w int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 1 {
		goto c
	}
	b = Fn16303(m, l3, 1, l2, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	f = Fn19229(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	s = Fn16312(m, b, l5, l6)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, l1, v, g)
b:
	Fn16304(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return base.B2i32(f != 0)
c:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8986164, 103, 8789378)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 2 {
		goto f
	}
	c = 193
g:
	d = 0
	Fn14961(m, 57, c, d, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
f:
	c = 192
	goto g
d:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8986164, 109, 8789378)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524324, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
e:
	Fn16304(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
}
func Fn19400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, k, l, f, n, o, p, q, c, g, r, s, t, h, i int32
	var u, v, w, x, y, j, z, A, B, C, d int32
	b = 0
	if l0 == b {
		d = b
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2|e == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	c = e
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g != 0 {
		goto f
	}
	h = 0
	i = c
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(i)+24))
	w = Fn17076(m, u, h, l1, v, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = b
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = Fn15490(m, y, z, A, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = base.B2i32(B != 0)
b:
	return d
c:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8983216, 140, 8474099)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 114, f, f)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn18870(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	c = l2
	goto e
f:
	r = Fn15108(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = r
	i = t
	goto g
}
func Fn19419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, l, n, c, o, p, q, r, g, s, t int32
	var f int32
	var d int64
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	if l1 == e {
		c = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if i != 0 {
		c = l0 + 268
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if j == 1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = Fn16289(m, k, b, 32, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l <= 0 {
		f = e
		goto c
	}
e:
	c = b
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	g = Fn17683(m, o, p, l4, l5, l0+8, q, c, r, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == l0+268 {
		f = g
		goto c
	}
	Fn15844(m, b, 32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = g
c:
	m.G0 = b + 32
	return f
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	goto e
a:
	return 0
}
func Fn19469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, k, l, n, o, p, f, q, r, s, c, t, u, g, d, v int32
	var h, w, x, y, z, i, A, j, b int32
	e = 0
	k = Fn19439(m, l0, l1, 13672, l2, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if n == 6 {
		goto d
	}
	r = Fn19461(m, l0, l3, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		b = e
		goto b
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	u = t&252 | c
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(u)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		h = g
		goto c
	}
	d = Fn15015(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	if d != 0 {
		h = d
		goto c
	}
	i = 0
e:
	Fn15016(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	b = j
b:
	return b
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8983269, 1913, 8473642)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 178, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = Fn15018(m, h, w, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		b = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = z
	goto e
}
func Fn19578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, c, j, k, l, n, o, p, q, r, s, e, t, u, v int32
	var f, g, w, x, y, z, h, d int32
	b = 0
	i = m.G0
	c = i - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	if l0 == b {
		d = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if j == 0 {
		d = b
		goto a
	}
	if l1 == 0 {
		goto c
	}
	o = Fn19577(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		d = b
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	r = Fn15025(m, q, c+16, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		d = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = Fn14741(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if uint32(l3) < uint32(u) {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if e != f {
		goto d
	}
	g = 0
e:
	if g != 0 {
		d = b
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = Fn19567(m, c+16, e, l1, c+92, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x <= 0 {
		d = b
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+92))
	h = z
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	d = 1
a:
	m.G0 = c + 96
	return d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn14741(m, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		h = l
		goto f
	}
b:
	return 0
d:
	g = f
	goto e
}
func Fn19673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, d, e, f, b, q, i, j, k, l, n, o, g, r, p int32
	var s int32
	c = l0 + 128
	h = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if h == 0 {
		if 1073741824 <= uint32(l3) {
			d = l1
			e = l2
			f = l3
			for {
				b = 1073741824
				q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
				i = 1
				Fn17505(m, e, d, b, c, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
				a = m.M
				j = d + b
				k = e + b
				l = f - b
				if f < b {
					d = j
					e = k
					f = l
					continue
				}
				break
				break
			}
			n = j
			o = k
			g = l
		} else {
			n = l1
			o = l2
			g = l3
		}
		if g != 0 {
			r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			p = 1
			Fn17505(m, o, n, g, c, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
			a = m.M
		} else {
		}
		return 1
	}
	m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, c, l0+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		return 0
	}
	return 1
}
func Fn19777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, r, s, d, t, P, b, u, v, Q, R, k, w, x, y, g int32
	var h, z, S, T, A, U, V, B, W, X, C, D, l, n, o, Y int32
	var c, E, F, Z, aa, p, G, H, I, i, j, J, ab, ac, K, ad int32
	var ae, L, af, ag, N, O, e, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
	l = l1
	n = l2
d:
	o = n & -8
	if o != 0 {
		goto e
	}
a:
	e = n & 7
	if e == 0 {
		goto f
	}
	if e == 0 {
		q = e
		goto b
	}
	base.MemoryCopy(m, l0+4, l+o, e)
	q = e
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
f:
	return 1
c:
	r = l0 + 4
	s = r + f
	d = 8 - f
	if uint32(l2) < uint32(d) {
		goto g
	}
	if d != 0 {
		goto h
	}
i:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	P = m.G0
	b = P - 144
	m.G0 = b
	u = l0 + 20
	v = l0 + 12
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	k = t
	w = Q
	x = R
j:
	y = r + k
	g = *(*int32)(unsafe.Add(a, uint32(y+4)))
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 159
	S = x&z | 64
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(S)
	T = w&z | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	Fn17474(m, v)
	a = m.M
	Fn17475(m, v, b)
	a = m.M
	A = 1
	Fn17501(m, b+136, b, A)
	a = m.M
	Fn17474(m, u)
	a = m.M
	Fn17475(m, u, b)
	a = m.M
	Fn17501(m, b+128, b, A)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g ^ U
	V = *(*int32)(unsafe.Add(a, uint32(b)+128))
	B = h ^ V
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	W = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g ^ W
	X = *(*int32)(unsafe.Add(a, uint32(b)+136))
	C = h ^ X
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	D = k + 8
	if uint32(D) < 8 {
		k = D
		w = B
		x = C
		goto j
	}
	m.G0 = b + 144
	l = l1 + d
	n = l2 - d
	goto d
g:
	if l2 != 0 {
		goto k
	}
l:
	q = l2 + f
	goto b
k:
	base.MemoryCopy(m, s, l1, l2)
	goto l
h:
	base.MemoryCopy(m, s, l1, d)
	goto i
e:
	Y = m.G0
	c = Y - 144
	m.G0 = c
	E = l0 + 20
	F = l0 + 12
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	p = 0
	G = Z
	H = aa
m:
	I = l + p
	i = *(*int32)(unsafe.Add(a, uint32(I+4)))
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 159
	ab = H&J | 64
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ab)
	ac = G&J | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i
	Fn17474(m, F)
	a = m.M
	Fn17475(m, F, c)
	a = m.M
	K = 1
	Fn17501(m, c+136, c, K)
	a = m.M
	Fn17474(m, E)
	a = m.M
	Fn17475(m, E, c)
	a = m.M
	Fn17501(m, c+128, c, K)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i ^ ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+128))
	L = j ^ ae
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	af = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i ^ af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+136))
	N = j ^ ag
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	O = p + 8
	if uint32(O) < uint32(o) {
		p = O
		G = L
		H = N
		goto m
	}
	m.G0 = c + 144
	goto a
	goto a
}
func Fn19806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, c, i, g, d, h, j, p, k, e, l, n, q, r, s int32
	var t, u, f int32
	b = 0
	o = m.G0
	c = o - 16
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
	g = i
	d = l1
	h = b
	j = b
d:
	p = Fn27948(m, 8773817, g)
	a = m.M
	if p != 0 {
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
		g = n
		d = l
		h = k
		j = e
		goto d
	}
	if e == 0 {
		goto a
	}
	q = Fn15914(m, e, -1)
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
	m.G0 = c + 16
	return f
f:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn14960(m, 8967439, 137, 8614040)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn14961(m, 57, 252, 8908320, c)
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
	k = h
	e = j
	goto g
b:
	return 0
}
func Fn19817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, c, i, g, d, h, j, p, k, e, l, n, q, r, s int32
	var t, u, f int32
	b = 0
	o = m.G0
	c = o - 16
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
	g = i
	d = l1
	h = b
	j = b
d:
	p = Fn27948(m, 8773817, g)
	a = m.M
	if p != 0 {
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
		g = n
		d = l
		h = k
		j = e
		goto d
	}
	if e == 0 {
		goto a
	}
	q = Fn15914(m, e, -1)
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
	m.G0 = c + 16
	return f
f:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn14960(m, 8966505, 124, 8613052)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn14961(m, 57, 252, 8908320, c)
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
	k = h
	e = j
	goto g
b:
	return 0
}
func Fn19888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, i, j, k, e, l, c, n, o, d, p, f, q int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	b = l0 + 1
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b-2))))
	if g != 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b-3))))
	if h != 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if i != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b-5))))
	if j == 0 {
		goto d
	}
b:
	b = b - 1
	goto c
a:
	return 0
d:
	k = Fn27955(m, b-1)
	a = m.M
	e = b + k&1073741823
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l == 0 {
		goto a
	}
	c = e
e:
	n = Fn27948(m, c, l1)
	a = m.M
	o = Fn27955(m, c)
	a = m.M
	d = c + o&1073741823 + 1
	if n == 0 {
		goto f
	}
	p = Fn27955(m, d)
	a = m.M
	f = d + p&1073741823
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if q != 0 {
		c = f + 1
		goto e
	}
	goto a
f:
	return d
}
func Fn19911(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, c, j, e, k, l, f, n, o, p, g, q, h, r, s int32
	var d int32
	var t int64
	i = m.G0
	b = i - 16
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto e
	}
	h = 21
	Fn19851(m, h, 8467776, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 93796
	*(*int32)(unsafe.Add(a, uint32(b))) = 8796037
	Fn19851(m, 21, 9005116, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = h
b:
	m.G0 = b + 16
	return d
d:
	d = 0
	goto b
e:
	t = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	if 0 < t {
		goto f
	}
g:
	e = Fn19915(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn19854(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
c:
	o = Fn19916(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
i:
	Fn19929(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = g
	goto b
f:
	Fn19914(m, c, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto g
	}
a:
	return 0
h:
	f = 0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if n == f {
		g = f
		goto i
	}
	goto c
	goto c
}
func Fn19974(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, h, i, j, d, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	_, _ = k, u
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	switch e {
	case 0:
		goto b
	case 1:
		goto c
	default:
	case 6:
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[143]))
	if b != 0 {
		goto e
	}
f:
	Fn19970(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[144]))
	if c == 0 {
		goto b
	}
	m.T0[c].(func(*base.Module))(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn20172(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
b:
	Fn20172(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if o != 4 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	t = 1024
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(t)
	u = Fn20170(m, l0, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = r
	goto b
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if j != 0 {
		goto b
	}
	d = 0
	k = Fn19963(m, l0, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn20172(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
e:
	m.T0[b].(func(*base.Module))(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto f
	}
a:
	return
}
func Fn20124(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_, _ = n, p
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(b) <= uint32(l1) {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(c) <= uint32(l1) {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(e) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
b:
	if l1 != 0 {
		goto e
	}
f:
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if g == 0 {
		goto b
	}
	Fn19856(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
a:
	return
e:
	i = *(*int32)(unsafe.Add(a, _consts[145]))
	if i != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[r].(func(*base.Module, int32))(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
g:
	j = *(*int32)(unsafe.Add(a, _consts[146]))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 25702016
	o = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = o - k
	p = 25702052
	q = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = q - 1
	goto h
}
func Fn20222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_, _ = n, p
	b = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(b) <= uint32(l1) {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(c) <= uint32(l1) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if !(uint32(l1) < uint32(e)) {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
		return
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if g != 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
f:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
d:
	Fn19856(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
e:
	i = *(*int32)(unsafe.Add(a, _consts[145]))
	if i != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[r].(func(*base.Module, int32))(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
g:
	j = *(*int32)(unsafe.Add(a, _consts[146]))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 25702016
	o = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = o - k
	p = 25702052
	q = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = q - 1
	goto h
}
func Fn20234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, n, b, o, f, g, h, p, q, i, r, s, t, u, v, w int32
	var e, j, k, x, y, l, c int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n != 2 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 != 2 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto c
	}
	g = 0
	h = Fn19968(m, f, g, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if h != 0 {
		c = h
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	i = Fn20189(m, q, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if i != 0 {
		c = i
		goto a
	}
	if 0 <= l2 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if s&16 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
d:
	t = Fn19942(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+56))
	e = *(*int32)(unsafe.Add(a, uint32(w)+28))
	j = 8
	k = int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(j)%32)) ^ base.I32_rotr(e, j)
	if k != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+28))
	l = y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	c = t
a:
	return c
b:
	return 0
e:
	l = k
	goto f
}
func Fn20278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, i, j, k, c, l, e, f, n, o, p, q, r, s int32
	var t, g int32
	d = Fn20272(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	switch d {
	case 0:
		goto c
	default:
		g = d
	case 16:
		goto d
	}
e:
	return g
b:
	g = 0
	goto e
f:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	r = q - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	t = s | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(t)
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	c = *(*int32)(unsafe.Add(a, uint32(j+k)+8))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(l)
	e = 8
	f = Fn20288(m, l0, int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(e)%32))^base.I32_rotr(c, e))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	p = o & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(p)
	return f
a:
	return 0
}
func Fn20452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, d, b, f, g, h, i, j, k, l, n, o, p, q, r int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn20451(m, d, 172, l2, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h - i
	if l1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if j <= l {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	Fn19917(m, l0, 9029842, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p | 8
	Fn20458(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l3 != 1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r | 4
b:
	m.G0 = c + 16
	return b
a:
	return 0
d:
	if l1 == 0 {
		goto b
	}
	Fn20066(m, d, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o, e, c, p, q, r, s int32
	var f, t int64
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k <= d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	e = l1 + d<<4
	f = 0
	*(*int64)(unsafe.Add(a, uint32(e+8))) = f
	*(*int64)(unsafe.Add(a, uint32(e+16))) = f
	c = l1
b:
	if base.B2i32(l3 == 0)&base.B2i32(l4 == -1) != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+181)))
	if q != 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(t, int64(32))
	Fn19917(m, l0, 9273387, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	Fn20435(m, l0, c, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = b + 16
	return c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn20442(m, h, 0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = i
		goto b
	}
a:
	return 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = Fn20508(m, l, l1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
	goto b
}
func Fn20599(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, f, d, g, r, s, e int32
	var c, t, u, v int32
	_, _ = k, p
	h = m.G0
	b = h - 32
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if i&128 != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		d = f
		goto b
	}
	e = f
	c = 0
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if t == 0 {
		goto g
	}
c:
	if c == 0 {
		goto d
	}
	Fn19857(m, e, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
b:
	g = 0
	r = Fn20498(m, d, l1, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = d
	c = r
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14044
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	j = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(j)
	if l1 == 0 {
		goto h
	}
	k = Fn20461(m, b+4, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = o
		goto b
	}
h:
	p = Fn20646(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto d
	}
a:
	return
g:
	Fn20479(m, l0, c, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20663(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, e, n, i, j, k, o, f, d, g, l, p, q, b, r int32
	h = 0
	c = l0
b:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 2 <= uint32(e-173) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c = r
	goto b
d:
	return b
c:
	if e == 176 {
		goto e
	}
	i = e
f:
	j = i & 255
	switch j - 154 {
	case 0, 1, 2:
		b = h
		goto a
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto g
	case 14:
		goto h
	default:
	}
	if j == 118 {
		b = h
		goto a
	}
g:
	b = 1
a:
	goto d
h:
	k = 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if o&32 != 0 {
		b = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if f == 0 {
		b = k
		goto a
	}
	d = 0
	g = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if g < d {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l == 0 {
		b = d
		goto a
	}
	p = int32(*(*int16)(unsafe.Add(a, uint32(f)+34)))
	if p <= g {
		b = d
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l+g*12)+4)))
	return base.B2i32(q&15 == 0)
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i = n
	goto f
}
func Fn20834(m *base.Module, l0 int32) {
	a := m.M
	var e, k, l, n, o, b, p, c, q, r, s, t int32
	var f, u int64
	var g, h, i, j, d float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(e)+16)))
	if 0 <= k {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = o
d:
	if b == 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if f <= 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if p != 0 {
		goto e
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+16))
	j = base.F64_convert_i64_s(u)
f:
	d = base.F64_div(j, base.F64_convert_i64_u(f))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if q&144 != 0 {
		goto g
	}
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(s)
b:
	if base.F64_ne(d, d) != 0 {
		goto a
	}
	t = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(t)
	*(*float64)(unsafe.Add(a, uint32(c))) = d
a:
	return
c:
	l = Fn20016(m, l0, 0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto d
	}
h:
	return
e:
	g = *(*float64)(unsafe.Add(a, uint32(b)))
	h = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if uint64(base.I64_reinterpret_f64(h)<<1) < 18437736874454810624 {
		goto i
	}
	i = g
j:
	j = i
	goto f
i:
	i = base.F64_add(g, h)
	goto j
g:
	Fn19922(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn20882(m *base.Module, l0 int32) {
	a := m.M
	var f, i, j, k, l, b, c, n, o, p, q, d, r, s, t int32
	var g, h int64
	var e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	if 0 <= i {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = l
e:
	if b == 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 2 <= h {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if r&144 != 0 {
		goto g
	}
b:
	t = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
a:
	return
d:
	j = Fn20016(m, l0, 24)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto e
	}
c:
	return
f:
	e = base.F64_div(base.F64_convert_i64_s(g), base.F64_convert_i64_u(h-1))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if n&144 != 0 {
		goto h
	}
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(p)
i:
	if base.F64_ne(e, e) != 0 {
		goto a
	}
	q = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(q)
	*(*float64)(unsafe.Add(a, uint32(c))) = e
	return
h:
	Fn19922(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto i
g:
	Fn19922(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn20899(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, A, B, g, h, C, D, i, j, d, k, E, F int32
	var G, l, n, H, o, p, I, q, J, K, L, N, O, r, s, P int32
	var Q, e, R, S, T, f, U, V, W int32
	var c, t, u, v, X, w int64
	var Y float64
	x = m.G0
	b = x - 48
	m.G0 = b
	y = Fn20897(m, l0, l1, l2, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if A != 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if B == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(h-10000) < 4294952583 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = h
	j = C
	d = D
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if k&1 == 0 {
		goto g
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(E)
h:
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if Q&4 != 0 {
		goto i
	}
	X = base.I64_div_s(v, int64(1000))
	w = X - 210866760000
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if U&144 != 0 {
		goto j
	}
	W = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(f))) = w
a:
	m.G0 = b + 48
	return
c:
	return
b:
	goto h
g:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(F)
	G = base.B2i32(d < 3)
	if d < 3 {
		goto k
	}
	l = d
l:
	n = 306001
	H = base.I32_div_s(l*n+n, int32(10000))
	o = i - G
	p = 100
	I = base.I32_div_u_s(o*36525+172251900, p)
	q = (o + 4800) & 65535
	J = base.I32_div_u_s(q, p)
	K = base.I32_div_u_s(q, int32(400))
	t = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(j+H+I-J+K+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if L == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+32))
	u = base.I64_extend_i32_s(N*60000+O*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(Y, float64(1000)), float64(0.5))) + t)
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r == 0 {
		goto b
	}
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+41)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	P = k&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(b))) = u - base.I64_extend_i32_s(r*60000)
	goto b
d:
	g = 1
	i = 2000
	j = g
	d = g
	goto f
k:
	l = d + 12
	goto l
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if R&144 != 0 {
		goto m
	}
n:
	T = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(T)
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_div(base.F64_convert_i64_s(v-210866760000000), float64(1000))
	goto a
m:
	Fn19922(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	goto n
j:
	Fn19920(m, f, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn20929(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, c, f, d, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	_, _, _ = h, o, q
	e = m.G0
	b = e - 16
	m.G0 = b
	if l1 <= 0 {
		goto b
	}
	if l1&1 == 0 {
		goto c
	}
	Fn20919(m, l0, l1, l2, 2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8874730
	c = Fn19881(m, 8503743, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn19921(m, g, c, -1, d, -1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	if j != 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[s].(func(*base.Module, int32))(m, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	return
d:
	k = *(*int32)(unsafe.Add(a, _consts[146]))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 25702016
	p = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = p - l
	q = 25702052
	r = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = r - 1
	goto e
}
func Fn21076(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var f, i, d, g, j, k, h, l int64
	var c, e, b, n, o, p, q, r, s, t, u int32
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if f < i {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if t == 0 {
		goto f
	}
c:
	return
d:
	d = f
g:
	b = *(*int32)(unsafe.Add(a, uint32(e+56+base.I32_wrap_i64(d)<<2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if n != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	j = *(*int64)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(g != j)&base.B2i32(l1 <= g) != 0 {
		goto a
	}
	Fn21077(m, c, b, 1, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if p != 0 {
		goto a
	}
h:
	k = *(*int64)(unsafe.Add(a, uint32(b)))
	if l1 <= k {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if q != 0 {
		goto a
	}
	Fn21077(m, c, b, 0, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if s == 0 {
		goto h
	}
a:
	h = d + 1
	l = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if h < l {
		d = h
		goto g
	}
	goto e
b:
	return
f:
	Fn21082(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn21224(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, c, v, w, x, y, z int32
	_, _, _, _ = h, o, q, x
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn21225(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = Fn19911(m, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	if j != 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = u - 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	if c != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	x = Fn20067(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = m.G0
	m.G0 = z + 32
	return 0
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	k = *(*int32)(unsafe.Add(a, _consts[146]))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 25702016
	p = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = p - l
	q = 25702052
	r = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = r - 1
	goto e
}
func Fn21257(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var d, k, f, c, g, b, e, h, l, n, o, p, q, r, s, t int32
	var i int32
	var u, j int64
	_ = n
	d = 0
	if l3 <= d {
		goto b
	}
	k = base.I32_rem_u_s(base.I32_wrap_i64(l1), int32(97))
	f = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)+112))
	if f == 0 {
		b = d
		goto c
	}
	c = f
d:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if l1 == u {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g != 0 {
		c = g
		goto d
	}
	b = d
c:
	e = l2
f:
	if e == b {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h != 0 {
		e = h
		goto f
	}
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = Fn21231(m, l0, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	p = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = p + 1
b:
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l3 != 0 {
		goto h
	}
	s = Fn21256(m, l0, l1, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = s
i:
	return i
e:
	b = c
	goto c
g:
	return 267
a:
	return 0
h:
	q = Fn21255(m, l0, l1, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = q
	goto i
}
func Fn21279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, d, b, c, p, i, e, j, k, q, f, l, r, n, g, s int32
	var t, o int32
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	if l2 == h {
		goto a
	}
	d = l1
	b = l2
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t != 0 {
		goto e
	}
	o = 81
f:
	return o
a:
	return 81
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p - i
	if e != 0 {
		goto g
	}
	n = d
	g = b
h:
	Fn21280(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	if g != 0 {
		d = n
		b = g
		goto b
	}
	goto d
g:
	j = c + i + 16
	if uint32(e) <= uint32(b) {
		goto j
	}
	if b != 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = b
	l = q + b
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = r + f
	n = d + f
	g = b - f
	goto h
j:
	if e != 0 {
		goto n
	}
o:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	f = e
	l = k
	goto m
n:
	base.MemoryCopy(m, d, j, e)
	goto o
k:
	base.MemoryCopy(m, d, j, b)
	goto l
i:
	return 0
e:
	o = 0
	goto f
}
func Fn21398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, e, c, A, k, g, l, d, h, B, C, i, n int32
	var o, p, j, D, E, q, F, f, r, s, t, G, u, H, I, v int32
	var J, w int32
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		goto c
	}
d:
	w = 0
e:
	m.G0 = b + 32
	return w
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(z)+144))
	c = b + 4
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(A)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(c))) = b + 20
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto f
	}
g:
	Fn21797(m, b+4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
f:
	g = k
h:
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = b + 4
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B != 0 {
		goto i
	}
	j = h
j:
	if j != 0 {
		goto k
	}
l:
	Fn21644(m, e, l, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = Fn21325(m, e, l, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+444))
	if r == 0 {
		goto b
	}
	s = r - 1
	*(*int32)(unsafe.Add(a, uint32(f)+444)) = s
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
b:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	if q == 0 {
		goto m
	}
	u = q
n:
	Fn21797(m, b+4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn21792(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	w = u
	goto e
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	i = C
	n = h
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	o = n + 1
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(o) < uint32(p) {
		i = i + 4
		n = o
		goto o
	}
	j = p
	goto j
k:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryFill(m, D, int32(0), j)
	goto l
a:
	return 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if v != 0 {
		g = v
		goto h
	}
	goto g
m:
	t = Fn21793(m, l1, b+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if t == 0 {
		goto p
	}
	u = t
	goto n
}
func Fn21515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, e, l, n, o, f, c, g, p, q, r, a, h, i, s, u int32
	var j, t, v, w, k int32
	d = 0
	if l1 == d {
		k = d
		goto a
	}
	if l2 == 0 {
		k = d
		goto a
	}
	e = Fn27941(m, l1, 58, l2)
	b = m.M
	if e == 0 {
		goto c
	}
	l = 1
	n = e + l
	o = e - l1
	f = o + l
	if uint32(l2) <= uint32(f) {
		a = n
		h = f
		goto b
	}
	c = n
	g = f
d:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(p != 32)&base.B2i32(p != 9) != 0 {
		a = c
		h = g
		goto b
	}
	q = 1
	r = g + q
	if l2 != r {
		c = c + q
		g = r
		goto d
	}
	a = l1 + l2
	h = l2
b:
	i = l2 - h
	s = Fn27941(m, a, 13, i)
	b = m.M
	if s == 0 {
		goto e
	}
	j = s
f:
	if j != 0 {
		goto g
	}
	t = i
h:
	v = Fn21513(m, l0, l1, o, a, t)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto i
	}
	k = v
a:
	return k
c:
	return 43
e:
	u = Fn27941(m, a, 10, i)
	b = m.M
	j = u
	goto f
g:
	t = j - a
	goto h
i:
	return 0
}
func Fn21573(m *base.Module, l0 int32) {
	a := m.M
	var b, c, h, f, d, i, j, k, l, g, n, o int32
	var e int64
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
d:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h & -5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b
	goto e
f:
	d = f
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	Fn21571(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		d = g
		goto h
	}
	goto g
a:
	return
}
func Fn21609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, l, f, n, g, o, p, q, h, r, c, s, t, u, v int32
	var i, j, e, k, w, x, y int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch l2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
g:
	return 0
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	y = x & 254
	*(*uint8)(unsafe.Add(a, uint32(d)+76)) = uint8(y)
	goto g
e:
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto h
	}
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if u == 268435457 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto a
	}
	e = j
k:
	Fn21610(m, e)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k != 0 {
		e = k
		goto k
	}
a:
	w = m.G0
	m.G0 = w + 32
	return 0
d:
	b = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = l << 1 & 4
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(f) < uint32(n) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	return h
b:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	Fn21447(m, l0, 8996421, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	return 65
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	p = m.T0[g].(func(*base.Module, int32, int64, int32) int32)(m, o, 0, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p != 0 {
		goto b
	}
	goto m
c:
	return 0
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = 1
	goto j
}
func Fn21720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, l, b, d, i, n, o, e, p, q, f, j, k, g, c int32
	var r, s int64
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == h {
		goto b
	}
	i = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = Fn21330(m, l0, i, n+o-d, d, i, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if e != 81 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = h
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != j {
		goto f
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	g = l0 + 1056
	Fn22133(m, g)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = s
	c = k
a:
	m.G0 = b + 16
	return c
b:
	c = 0
	goto a
c:
	return 0
d:
	if e != 0 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = q
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j - f
	c = 0
	goto a
}
func Fn21887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, i, l, q, r, s, n, j, k, c, o, d, e, f int32
	var t, u, v, p int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l2 == 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	g = l0 + 1
	h = l1
	i = l2
	l = b
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[151]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[151]))))
	if q != s {
		goto f
	}
	n = 1
	j = h + n
	k = i - n
	c = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c == 0 {
		d = j
		e = c
		f = k
		goto a
	}
	o = 1
	if i != o {
		g = g + o
		h = j
		i = k
		l = c
		goto e
	}
	d = j
	e = c
	f = k
a:
	if f == 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[151]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[151]))))
	return base.B2i32(t == v)
b:
	p = 0
	return base.B2i32(l0|l1 == p) & base.B2i32(l2 != p)
c:
	d = l1
	e = b
	f = l2
	goto a
d:
	d = l1
	e = b
	f = l2
	goto a
f:
	return 0
g:
	return 1
}
func Fn21991(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, j, e, f, d, g, k, l, h, n, o, p, q, i, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if j&8 == 0 {
		goto c
	}
	d = c + 128
f:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if c == g {
		goto d
	}
	if d != c+128 {
		goto d
	}
	Fn21431(m, l0, 3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = l - 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h == 0 {
		goto g
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto b
	}
	if d != i+128 {
		goto b
	}
	Fn21433(m, l0, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto h
	}
	f = 0
i:
	d = f
	goto f
h:
	f = e + 164
	goto i
a:
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn21359(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[p].(func(*base.Module, int32))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn22120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, o, b, c, i, d, p, j, k, e, f, l, n, q, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o != 34 {
		goto c
	}
	b = h
	c = 0
d:
	i = b + 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if d != 92 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if p == 0 {
		e = c
		f = i
		goto a
	}
	j = 1
	k = c + j
	if uint32(l2) < uint32(k) {
		g = j
		goto b
	}
	e = k
	f = b + 2
a:
	l = 1
	n = e + l
	if uint32(n) <= uint32(l2) {
		b = f
		c = n
		goto d
	}
	g = l
b:
	return g
c:
	return 3
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 2
	g = 0
	goto b
e:
	if d == 0 {
		goto g
	}
	if d == 34 {
		goto f
	}
	e = c
	f = i
	goto a
g:
	return 4
}
func Fn22125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, p, g int64
	var h, i, j, k, l, b, n, o, d int32
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = e
	h = 8
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((j-56)&255) < 248 {
		d = h
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[152]))))
	if k == 0 {
		d = h
		goto a
	}
	l = k
	b = i + 1
	c = e
b:
	f = base.I64_extend_i32_u(l) & 15
	p = base.I64_div_s(4294967295-f, int64(8))
	if p < c {
		goto c
	}
	g = c<<3 + f
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((n-56)&255) < 248 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[152]))))
	if o != 0 {
		l = o
		b = b + 1
		c = g
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int64)(unsafe.Add(a, uint32(l1))) = g
	d = 0
a:
	return d
c:
	return 7
}
func Fn22213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, c, d, k, e, l, n, f, o, p, q, r, g, s int32
	var t, u, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	if l0 != 0 {
		goto c
	}
d:
	f = 0
	o = Fn22194(m, l0, f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto e
	}
	h = 0
f:
	m.G0 = b + 16
	return h
c:
	Fn22187(m, l0, b+12, 4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	d = 768
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if k&32 != 0 {
		goto g
	}
	e = base.B2i32(c&2048 == 0)
h:
	if e == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	n = Fn13275(m, l, b+12, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = n
i:
	goto d
b:
	return 0
g:
	e = base.B2i32(c&d != d)
	goto h
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+43)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l1)+42)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(q)
	if g != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u | 131072
a:
	h = 3
	goto f
j:
	Fn22167(m, l0, 8505236)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn22216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, b, n, e, f, o, g, p, q, h, r, s, t, i, u int32
	var v, w, x, j, y, k, z, c int32
	d = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	if l0 != 0 {
		goto d
	}
e:
	h = 0
	r = Fn22194(m, l0, h, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = t << 24
	if i < 0 {
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	j = v | w<<16 | x<<8 | i
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y | 1
c:
	k = 3
	z = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if z != 0 {
		c = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = j
	c = k
b:
	m.G0 = b + 16
	return c
d:
	Fn22187(m, l0, b+12, 4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	f = 768
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if o&32 != 0 {
		goto g
	}
	g = base.B2i32(e&2048 == 0)
h:
	if g == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	q = Fn13275(m, p, b+12, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = q
i:
	goto e
a:
	return 0
g:
	g = base.B2i32(e&f != f)
	goto h
f:
	Fn22175(m, l0, 8891348)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn22365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, h, e, f, i, w, x, j, k, l, n, o, p, q, b, c int32
	var r, y, z, s, A, B, g, C, D, t, E, F, u, v int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	h = l3 & 3
	if h != 0 {
		e = l1
		f = l2
		i = h
		for {
			w = int32(*(*int16)(unsafe.Add(a, uint32(e))))
			x = w >> (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(x)
			j = 2
			k = f + j
			l = e + j
			n = i - 1
			if n != 0 {
				e = l
				f = k
				i = n
				continue
			}
			break
			break
		}
		o = l
		p = k
		q = l3 & -4
	} else {
		o = l1
		p = l2
		q = l3
	}
	if 3 <= uint32(l3-1) {
		b = o
		c = p
		r = q
		for {
			y = int32(*(*int16)(unsafe.Add(a, uint32(b))))
			z = y >> (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(z)
			s = 2
			A = int32(*(*int16)(unsafe.Add(a, uint32(b+s))))
			B = A >> (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c+s))) = uint16(B)
			g = 4
			C = int32(*(*int16)(unsafe.Add(a, uint32(b+g))))
			D = C >> (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c+g))) = uint16(D)
			t = 6
			E = int32(*(*int16)(unsafe.Add(a, uint32(b+t))))
			F = E >> (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c+t))) = uint16(F)
			u = 8
			v = r - g
			if v != 0 {
				b = b + u
				c = c + u
				r = v
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, h, e, f, i, w, x, j, k, l, n, o, p, q, b, c int32
	var r, y, z, s, A, B, g, C, D, t, E, F, u, v int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	h = l3 & 3
	if h != 0 {
		e = l1
		f = l2
		i = h
		for {
			w = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
			x = int32(uint32(w) >> (uint(d) % 32))
			*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(x)
			j = 2
			k = f + j
			l = e + j
			n = i - 1
			if n != 0 {
				e = l
				f = k
				i = n
				continue
			}
			break
			break
		}
		o = l
		p = k
		q = l3 & -4
	} else {
		o = l1
		p = l2
		q = l3
	}
	if 3 <= uint32(l3-1) {
		b = o
		c = p
		r = q
		for {
			y = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
			z = int32(uint32(y) >> (uint(d) % 32))
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(z)
			s = 2
			A = int32(*(*uint16)(unsafe.Add(a, uint32(b+s))))
			B = int32(uint32(A) >> (uint(d) % 32))
			*(*uint16)(unsafe.Add(a, uint32(c+s))) = uint16(B)
			g = 4
			C = int32(*(*uint16)(unsafe.Add(a, uint32(b+g))))
			D = int32(uint32(C) >> (uint(d) % 32))
			*(*uint16)(unsafe.Add(a, uint32(c+g))) = uint16(D)
			t = 6
			E = int32(*(*uint16)(unsafe.Add(a, uint32(b+t))))
			F = int32(uint32(E) >> (uint(d) % 32))
			*(*uint16)(unsafe.Add(a, uint32(c+t))) = uint16(F)
			u = 8
			v = r - g
			if v != 0 {
				b = b + u
				c = c + u
				r = v
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, j, k, l, n, o, p, q, c, e, r, s, t, f, u int32
	var v, g, h, w, i int32
	var x, y int64
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	k = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if l == d {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn22422(m, b, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if 0 < q {
		goto c
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(v))) = y
	g = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if g != 0 {
		goto e
	}
f:
	return 1
b:
	return 0
c:
	c = l1
	e = d
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = int32(*(*int16)(unsafe.Add(a, uint32(r))))
	Fn22423(m, b, s>>(uint(k)%32), 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = e + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if f < u {
		c = c + 4
		e = f
		goto g
	}
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = (w + 1) & 7
	i = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i - 1
	goto f
h:
	i = h
	goto i
}
func Fn22548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, h, e, f, i, t, u, j, k, l, n, o, p, b, c, q int32
	var v, w, g, x, y, r, z, A, B, C, s int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	h = l3 & 3
	if h != 0 {
		e = l1
		f = l2
		i = h
		for {
			t = *(*int32)(unsafe.Add(a, uint32(e)))
			u = t << (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(u)
			j = f + 2
			k = e + 4
			l = i - 1
			if l != 0 {
				e = k
				f = j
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
			v = *(*int32)(unsafe.Add(a, uint32(b)))
			w = v << (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(w)
			g = 4
			x = *(*int32)(unsafe.Add(a, uint32(b+g)))
			y = x << (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c+2))) = uint16(y)
			r = 8
			z = *(*int32)(unsafe.Add(a, uint32(b+r)))
			A = z << (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c+g))) = uint16(A)
			B = *(*int32)(unsafe.Add(a, uint32(b+12)))
			C = B << (uint(d) % 32)
			*(*uint16)(unsafe.Add(a, uint32(c+6))) = uint16(C)
			s = q - g
			if s != 0 {
				b = b + 16
				c = c + r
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
func Fn22787(m *base.Module) {
	a := m.M
	var e, r, c, j, s, b, t, u, v, w, x, k, d, y, f, z int32
	var l, n, A, B, h, C, D, E, F, G, H, I, J int32
	var K, L, o, N int64
	var g, p, q, i, O float64
	_, _, _ = u, y, I
	e = 0
	r = m.G0
	c = r - 304
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = e
	j = Fn25527(m, c+4, 8443265, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = Fn23249(m, c+40, j, c+300)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23882432
	u = Fn25523(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if w <= 0 {
		goto d
	}
e:
	I = Fn22805(m, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = c + 304
		return
	}
a:
	return
d:
	x = m.G0
	k = 16
	d = x - k
	m.G0 = d
	y = Fn27704(m, d)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(d)))
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	o = 1000
	N = base.I64_div_s(L, o)
	g = base.F64_convert_i64_s(K*o + N)
	f = c + 300
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z <= 0 {
		goto f
	}
b:
	Fn22840(m, b, 1, -80, c+300)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	O = Fn22818(m, b, c+300)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[153])) = O
	G = Fn22823(m, b, 1, c+300)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = G
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
f:
	p = float64(1.838821689216e+17)
	if base.F64_gt(g, p) != 0 {
		goto h
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(g, q) != 0 {
		goto i
	}
	A = Fn25718(m, g)
	a = m.M
	if A != 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	i = g
	h = B
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = i
	C = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(C)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(D)
	goto b
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if l&16 != 0 {
		i = p
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if n&16 != 0 {
		i = q
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
}
func Fn22845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, k, f, g, c, e, l, h, n, i, o, j, a int32
	b = 0
	k = *(*int32)(unsafe.Add(d, uint32(l2)))
	if b < k {
		a = b
		goto a
	}
	if uint32(l1-8) <= 4294967288 {
		goto c
	}
	f = int32(*(*uint16)(unsafe.Add(d, uint32(l0)+141)))
	g = 15
	c = int32(uint32(f)>>7) & g
	e = int32(uint32(f)>>11) & g
	if c == e {
		goto d
	}
	if uint32(c) < uint32(e) {
		goto e
	}
	if uint32(l1) <= uint32(e) {
		goto b
	}
	if uint32(l1) < uint32(c) {
		a = b
		goto a
	}
b:
	if l1 == c {
		goto f
	}
	if l1 != e {
		a = 1
		goto a
	}
	o = *(*int32)(unsafe.Add(d, uint32(l0)+148))
	if 86399999 < o {
		goto g
	}
	j = 3
h:
	a = j
a:
	return a
c:
	*(*int32)(unsafe.Add(d, uint32(l2))) = 1
	return 0
d:
	if l1 != c {
		a = b
		goto a
	}
	l = *(*int32)(unsafe.Add(d, uint32(l0)+144))
	if l != 0 {
		goto i
	}
	h = 1
j:
	return h
i:
	h = 2
	goto j
e:
	if uint32(l1) < uint32(c) {
		a = b
		goto a
	}
	if uint32(l1) <= uint32(e) {
		goto b
	}
	a = b
	goto a
f:
	n = *(*int32)(unsafe.Add(d, uint32(l0)+144))
	if n != 0 {
		goto k
	}
	i = 1
l:
	return i
k:
	i = 2
	goto l
g:
	j = 1
	goto h
}
func Fn22922(m *base.Module) {
	a := m.M
	var e, r, b, j, s, t, u, v, w, x, c, y, k, d, z, f int32
	var A, l, n, B, C, h, D, E, F, G, H, I, J, K int32
	var L, N, o, O int64
	var g, p, q, i, P float64
	_, _, _, _ = t, v, z, J
	e = 0
	r = m.G0
	b = r - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e
	j = Fn25527(m, b+4, 8799908, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn22900(m, b+40, j, b+284)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn25523(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if x <= 0 {
		goto d
	}
e:
	J = Fn22805(m, b+40)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 288
		return
	}
a:
	return
d:
	c = b + 40
	y = m.G0
	k = 16
	d = y - k
	m.G0 = d
	z = Fn27704(m, d)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	N = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	o = 1000
	O = base.I64_div_s(N, o)
	g = base.F64_convert_i64_s(L*o + O)
	f = b + 284
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A <= 0 {
		goto f
	}
b:
	Fn22840(m, b+40, 1, -80, b+284)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	P = Fn22818(m, b+40, b+284)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[155])) = P
	H = Fn22823(m, b+40, 1, b+284)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = H
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
f:
	p = float64(1.838821689216e+17)
	if base.F64_gt(g, p) != 0 {
		goto h
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(g, q) != 0 {
		goto i
	}
	B = Fn25718(m, g)
	a = m.M
	if B != 0 {
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	i = g
	h = C
c:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = i
	D = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(D)
	base.MemoryFill(m, b+44, int32(0), int32(120))
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(E)
	goto b
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if l&16 != 0 {
		i = p
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if n&16 != 0 {
		i = q
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
}
func Fn22954(m *base.Module) {
	a := m.M
	var e, r, c, j, s, b, t, u, v, w, x, k, d, y, f, z int32
	var l, n, A, B, h, C, D, E, F, G, H, I, J int32
	var K, L, o, N int64
	var g, p, q, i, O float64
	_, _, _ = u, y, I
	e = 0
	r = m.G0
	c = r - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = e
	j = Fn25527(m, c+12, 8967925, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = Fn22942(m, c+48, j, c+284)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23890028
	u = Fn25523(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if w <= 0 {
		goto d
	}
e:
	I = Fn22805(m, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = c + 288
		return
	}
a:
	return
d:
	x = m.G0
	k = 16
	d = x - k
	m.G0 = d
	y = Fn27704(m, d)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(d)))
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	o = 1000
	N = base.I64_div_s(L, o)
	g = base.F64_convert_i64_s(K*o + N)
	f = c + 284
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z <= 0 {
		goto f
	}
b:
	Fn22840(m, b, 1, -80, c+284)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	O = Fn22818(m, b, c+284)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[157])) = O
	G = Fn22823(m, b, 1, c+284)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = G
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
f:
	p = float64(1.838821689216e+17)
	if base.F64_gt(g, p) != 0 {
		goto h
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(g, q) != 0 {
		goto i
	}
	A = Fn25718(m, g)
	a = m.M
	if A != 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	i = g
	h = B
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = i
	C = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(C)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(D)
	goto b
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if l&16 != 0 {
		i = p
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if n&16 != 0 {
		i = q
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
}
func Fn23038(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, d, h, c, i, j, k, l, n, e, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < f {
		goto c
	}
	b = Fn25405(m, 56)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(0 < n) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 7
		return 0
	}
c:
	return 0
b:
	Fn24872(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto b
	}
	Fn26371(m, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return 0
e:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d < h {
		goto b
	}
	c = b + 4
	Fn26369(m, c, 15794, 15795, 0, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 15796
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 15797
	return b
}
func Fn23161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, c, j, d, k, l, g, n, o, p, q, r, s, t, u int32
	var e, h, v, b int32
	f = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < j {
		b = f
		goto a
	}
	d = 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0+101))))
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
	if l < k {
		goto b
	}
	g = 19
c:
	if g == 19 {
		goto d
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	if 0 < p {
		goto e
	}
f:
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if r <= 0 {
		b = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = s
a:
	m.G0 = c + 16
	return b
b:
	g = d
	goto c
d:
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if n <= 0 {
		b = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b = o
	goto a
g:
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if 0 < t {
		goto h
	}
	e = d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	h = e + -5500
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	if 1^base.B2i32(h < e) != 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = v
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != 1 {
		goto g
	}
	goto f
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = u
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	b = 0
	goto a
}
func Fn23163(m *base.Module) {
	a := m.M
	var e, r, c, j, s, b, t, u, v, w, x, k, d, y, f, z int32
	var l, n, A, B, h, C, D, E, F, G, H, I, J int32
	var K, L, o, N int64
	var g, p, q, i, O float64
	_, _, _ = u, y, I
	e = 0
	r = m.G0
	c = r - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = e
	j = Fn25527(m, c+12, 8968530, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = Fn22942(m, c+48, j, c+284)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23894904
	u = Fn25523(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if w <= 0 {
		goto d
	}
e:
	I = Fn22805(m, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = c + 288
		return
	}
a:
	return
d:
	x = m.G0
	k = 16
	d = x - k
	m.G0 = d
	y = Fn27704(m, d)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(d)))
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	o = 1000
	N = base.I64_div_s(L, o)
	g = base.F64_convert_i64_s(K*o + N)
	f = c + 284
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z <= 0 {
		goto f
	}
b:
	Fn22840(m, b, 1, -80, c+284)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	O = Fn22818(m, b, c+284)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[159])) = O
	G = Fn22823(m, b, 1, c+284)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = G
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
f:
	p = float64(1.838821689216e+17)
	if base.F64_gt(g, p) != 0 {
		goto h
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(g, q) != 0 {
		goto i
	}
	A = Fn25718(m, g)
	a = m.M
	if A != 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	i = g
	h = B
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = i
	C = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(C)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(D)
	goto b
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if l&16 != 0 {
		i = p
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if n&16 != 0 {
		i = q
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
}
func Fn23274(m *base.Module) {
	a := m.M
	var e, r, b, j, s, t, u, v, w, x, c, y, k, d, z, f int32
	var A, l, n, B, C, h, D, E, F, G, H, I, J, K int32
	var L, N, o, O int64
	var g, p, q, i, P float64
	_, _, _, _ = t, v, z, J
	e = 0
	r = m.G0
	b = r - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	j = Fn25527(m, b+4, 8398969, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn23249(m, b+40, j, b+300)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn25523(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if x <= 0 {
		goto d
	}
e:
	J = Fn22805(m, b+40)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 304
		return
	}
a:
	return
d:
	c = b + 40
	y = m.G0
	k = 16
	d = y - k
	m.G0 = d
	z = Fn27704(m, d)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	N = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	o = 1000
	O = base.I64_div_s(N, o)
	g = base.F64_convert_i64_s(L*o + O)
	f = b + 300
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A <= 0 {
		goto f
	}
b:
	Fn22840(m, b+40, 1, -80, b+300)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	P = Fn22818(m, b+40, b+300)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[161])) = P
	H = Fn22823(m, b+40, 1, b+300)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[162])) = H
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
f:
	p = float64(1.838821689216e+17)
	if base.F64_gt(g, p) != 0 {
		goto h
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(g, q) != 0 {
		goto i
	}
	B = Fn25718(m, g)
	a = m.M
	if B != 0 {
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	i = g
	h = C
c:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = i
	D = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(D)
	base.MemoryFill(m, b+44, int32(0), int32(120))
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(E)
	goto b
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if l&16 != 0 {
		i = p
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if n&16 != 0 {
		i = q
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
}
func Fn23318(m *base.Module) {
	a := m.M
	var e, r, b, j, s, t, u, v, w, c, x, k, d, y, f, z int32
	var l, n, A, B, h, C, D, E, F, G, H, I, J int32
	var K, L, o, N int64
	var g, p, q, i, O float64
	_, _, _ = u, y, I
	e = 0
	r = m.G0
	b = r - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e
	j = Fn25527(m, b+12, 8688317, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn23310(m, b+48, j, b+284)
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
		goto d
	}
e:
	I = Fn22805(m, b+48)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 288
		return
	}
a:
	return
d:
	c = b + 48
	x = m.G0
	k = 16
	d = x - k
	m.G0 = d
	y = Fn27704(m, d)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(d)))
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	o = 1000
	N = base.I64_div_s(L, o)
	g = base.F64_convert_i64_s(K*o + N)
	f = b + 284
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z <= 0 {
		goto f
	}
b:
	Fn22840(m, b+48, 1, -80, b+284)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	O = Fn22818(m, b+48, b+284)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[163])) = O
	G = Fn22823(m, b+48, 1, b+284)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = G
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
f:
	p = float64(1.838821689216e+17)
	if base.F64_gt(g, p) != 0 {
		goto h
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(g, q) != 0 {
		goto i
	}
	A = Fn25718(m, g)
	a = m.M
	if A != 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	i = g
	h = B
c:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = i
	C = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(C)
	base.MemoryFill(m, b+52, int32(0), int32(120))
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(D)
	goto b
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if l&16 != 0 {
		i = p
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if n&16 != 0 {
		i = q
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
}
func Fn23339(m *base.Module) {
	a := m.M
	var e, r, b, j, s, t, u, v, w, c, x, k, d, y, f, z int32
	var l, n, A, B, h, C, D, E, F, G, H, I, J int32
	var K, L, o, N int64
	var g, p, q, i, O float64
	_, _, _ = u, y, I
	e = 0
	r = m.G0
	b = r - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e
	j = Fn25527(m, b+12, 8712416, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn23324(m, b+48, j, b+284)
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
		goto d
	}
e:
	I = Fn22805(m, b+48)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 288
		return
	}
a:
	return
d:
	c = b + 48
	x = m.G0
	k = 16
	d = x - k
	m.G0 = d
	y = Fn27704(m, d)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(d)))
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	o = 1000
	N = base.I64_div_s(L, o)
	g = base.F64_convert_i64_s(K*o + N)
	f = b + 284
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z <= 0 {
		goto f
	}
b:
	Fn22840(m, b+48, 1, -80, b+284)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	O = Fn22818(m, b+48, b+284)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[165])) = O
	G = Fn22823(m, b+48, 1, b+284)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = G
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
f:
	p = float64(1.838821689216e+17)
	if base.F64_gt(g, p) != 0 {
		goto h
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(g, q) != 0 {
		goto i
	}
	A = Fn25718(m, g)
	a = m.M
	if A != 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	i = g
	h = B
c:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = i
	C = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(C)
	base.MemoryFill(m, b+52, int32(0), int32(120))
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(D)
	goto b
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if l&16 != 0 {
		i = p
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if n&16 != 0 {
		i = q
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
}
func Fn23408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, D, d, e, p, f, al, q, am, g, E, F, r, G, H, I int32
	var J, K, L, s, N, b, an, O, h, c, t, ao, P, u, ap, Q int32
	var i, R, S, v, T, aq, w, U, V, W, x, X, j, ar, Y, Z int32
	var k, y, as, aa, ab, ac, z, A, ad, at, l, au, B, n, ae, af int32
	var C, ag, ah, ai, o, av, aj, aw, ax int32
	_ = aw
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if D < 0 {
		goto b
	}
	d = D >> 5
c:
	e = d & (d >> 31)
	p = d - e
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if f&1 != 0 {
		s = -1
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&2 != 0 {
		goto e
	}
	q = al
f:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f < 0 {
		goto g
	}
	g = f >> 5
h:
	if e < g {
		goto i
	}
	E = g
j:
	F = 0
	if F <= e {
		goto k
	}
	r = F
l:
	G = g - r
	if p < G {
		goto m
	}
	H = G
n:
	I = 0
	if I <= p {
		goto o
	}
	J = I
p:
	K = Fn26890(m, q+r<<1, J, 23903056, 12)
	a = m.M
	if K != 0 {
		goto q
	}
	L = -1
r:
	s = L
d:
	if 0 <= s {
		goto s
	}
t:
	return
b:
	d = ak
	goto c
e:
	q = l1 + 6
	goto f
g:
	g = am
	goto h
i:
	E = e
	goto j
k:
	r = E
	goto l
m:
	H = p
	goto n
o:
	J = H
	goto p
q:
	L = (K - q) >> 1
	goto r
s:
	N = 47
	b = s + 12
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if O < 0 {
		goto u
	}
	h = O >> 5
v:
	if b < h {
		goto w
	}
	c = h
x:
	t = h - c
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if P&2 != 0 {
		goto y
	}
	u = ao
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = base.I32_extend16_s(P)
	if Q < 0 {
		goto A
	}
	i = Q >> 5
B:
	if c < i {
		goto C
	}
	R = i
D:
	S = 0
	if S <= c {
		goto E
	}
	v = S
F:
	T = 0
	aq = m.G0
	w = aq - 16
	m.G0 = w
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(N)
	U = i - v
	if t < U {
		goto G
	}
	V = U
H:
	W = 0
	if W <= t {
		goto I
	}
	x = W
J:
	if x <= 0 {
		k = T
		goto a
	}
	X = x << 1
	j = u + v<<1
K:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if N == ar {
		goto L
	}
	Y = 2
	Z = X - Y
	if Z != 0 {
		X = Z
		j = j + Y
		goto K
	}
	k = T
a:
	m.G0 = w + 16
	if k != 0 {
		goto M
	}
	y = -1
N:
	if y < 0 {
		goto O
	}
	ac = y
P:
	z = ac - b
	A = l0 + 260
	ad = 25
	at = m.G0
	l = at - 16
	m.G0 = l
	if A == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if B < 0 {
		goto R
	}
	n = B >> 5
S:
	if b < n {
		goto T
	}
	ae = n
U:
	af = 0
	if af <= b {
		goto V
	}
	C = af
W:
	ag = n - C
	if z < ag {
		goto X
	}
	ah = ag
Y:
	ai = 0
	if ai <= z {
		goto Z
	}
	o = ai
aa:
	if o <= ad {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	aw = Fn26907(m, A, ad, o, l+12)
	a = m.M
Q:
	m.G0 = l + 16
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+284)) = uint8(ax)
	goto t
u:
	h = an
	goto v
w:
	c = b
	goto x
y:
	u = l1 + 6
	goto z
A:
	i = ap
	goto B
C:
	R = c
	goto D
E:
	v = R
	goto F
G:
	V = t
	goto H
I:
	x = V
	goto J
L:
	k = j
	goto a
M:
	y = (k - u) >> 1
	goto N
O:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aa < 0 {
		goto ad
	}
	ab = aa >> 5
ae:
	ac = ab
	goto P
ad:
	ab = as
	goto ae
R:
	n = au
	goto S
T:
	ae = b
	goto U
V:
	C = ae
	goto W
X:
	ah = z
	goto Y
Z:
	o = ah
	goto aa
ab:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B&2 != 0 {
		goto af
	}
	aj = av
ag:
	Fn26399(m, C<<1+aj, A, o)
	a = m.M
	goto ac
af:
	aj = l1 + 6
	goto ag
}
func Fn23458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, h, i, j, d, k, l, n, o, p, b, q, e, r, c int32
	var s, t int32
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < f {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if j == 0 {
		goto e
	}
f:
	if l2 != 0 {
		c = l2
		goto b
	}
	b = Fn25405(m, 76)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	base.MemoryFill(m, b, int32(0), int32(76))
	e = Fn23197(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 23906060
	c = e
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	Fn26381(m, s, l1, c, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	return
d:
	if l2 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[h].(func(*base.Module, int32))(m, l2)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
e:
	d = Fn26366(m, 15598, 15599, 16049, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if !(0 < l) {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = 15796
		goto f
	}
	if l2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32))(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
g:
	c = 0
	goto b
}
func Fn23615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, b, n, o, p, q, r, g, h, i, d, s, j, t, u int32
	var e, k, v, w, x int32
	var l int64
	c = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + -44
	n = Fn23601(m, l0, b, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24872(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < g {
		goto c
	}
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if v != 0 {
		goto e
	}
b:
	m.G0 = b - -64
	return p
a:
	return 0
c:
	h = g
	i = 0
	d = c
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(s+d)))
	if j != 0 {
		goto g
	}
	e = h
h:
	k = i + 1
	if k < e {
		h = e
		i = k
		d = d + 4
		goto f
	}
	goto d
g:
	Fn24872(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = u
	goto h
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, j, b, k, e, i, l, n, o, p, q, c, r, s, t, u int32
	var v, d, f, w, x, y, z, A, g, B, C, D, E, F int32
	_, _, _, _ = p, u, z, E
	h = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l3)+52)) = h
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(h)
	e = b + 24
	i = 9212313
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	l = Fn27955(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = Fn25397(m, l3, n, o, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = b + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	if l0 == 0 {
		goto b
	}
	r = Fn27955(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = Fn25397(m, l3, s, t, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = b + 8
	if l1 != 0 {
		goto d
	}
	f = 8448632
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto f
	}
	w = Fn27955(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = Fn25397(m, l3, x, y, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l2 != 0 {
		goto h
	}
	g = 8495273
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g == 0 {
		goto j
	}
	B = Fn27955(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = Fn25397(m, l3, C, D, l4)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto c
d:
	f = 8751028
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto g
h:
	g = 8495108
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto k
}
func Fn23626(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, f, g, c, h, l, d, n, o, p, q, e, i, r int32
	var s, t, u, v, w, x, y, z, A int32
	_, _, _ = r, t, v
	b = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < b {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23909396
	f = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if 0 < f {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = 23912296
	r = Fn23530(m, l0+1112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn23530(m, l0+952)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26647(m, l0+828)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if x != 0 {
		goto f
	}
b:
	A = m.G0
	m.G0 = A + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = f
	c = b
	h = b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l+c)))
	if d != 0 {
		goto h
	}
	e = g
i:
	i = h + 1
	if i < e {
		g = e
		c = c + 8
		h = i
		goto g
	}
	goto e
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32))(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+120))
		e = q
		goto i
	}
a:
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn25407(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, k, l, e, n, o, p, f, q, r, s, t, c, d, u, g int32
	var v, w, x, y, z, h, i, j int32
	_, _ = r, w
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if k != -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l+b <= 0 {
		goto b
	}
	e = 2
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	o = Fn23216(m, l1, l2, l3, l0+4, e, b+e, n, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = o
c:
	return j
b:
	if 0 < b {
		goto d
	}
	c = b
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < d {
		goto f
	}
	h = c
	i = d
g:
	j = i + h
	goto c
a:
	return 0
d:
	f = 2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	r = Fn23215(m, l1, l2, l0+4, f, b+f, q, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = t
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = u + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	w = Fn23215(m, l1, l3+c, l0+4, g, d+g, v, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	h = y
	i = z
	goto g
}
func Fn23776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, d, k, l, n, o, c, p, q, r, s, e, f, t, u int32
	var g, v, w, h, x, y, z, A, B, C, i int32
	_, _ = t, v
	j = m.G0
	b = j - 128
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	c = Fn23532(m, b, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn23833(m, l1+96, c, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r <= 0 {
		goto c
	}
	g = 5
d:
	v = Fn23530(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = Fn23561(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, h, x, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = B
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = i
	m.G0 = b + 128
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = Fn23561(m, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(k+l<<2)+108))
		i = o
		goto e
	}
a:
	return
c:
	Fn24254(m, b - -64, d, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = Fn24664(m, b - -64)
	a = m.M
	if e < 0 {
		goto f
	}
	f = e
g:
	t = Fn26647(m, b - -64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = f
	goto d
f:
	f = 5
	goto g
}
func Fn23849(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, c, o, p, d, q, r, s, e, f int32
	var t, u, g int32
	_, _, _, _, _ = i, l, o, r, t
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0|l1 == 0 {
		goto c
	}
	k = 46
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(k)
	l = Fn26628(m, l2, b+12, 0, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 < l0 {
		goto d
	}
e:
	if l1 == -1 {
		goto f
	}
	e = l1 - l0
	if e <= 0 {
		goto b
	}
	f = e
g:
	t = Fn26658(m, l2, 35)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = f - 1
	if g != 0 {
		f = g
		goto g
	}
b:
	m.G0 = b + 16
	return
c:
	i = Fn26628(m, l2, 23913992, 0, -1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23913992
		goto b
	}
a:
	return
d:
	c = l0
h:
	o = Fn26658(m, l2, 48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = c - 1
	if d != 0 {
		c = d
		goto h
	}
	goto e
f:
	q = 42
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(q)
	r = Fn26628(m, l2, b+14, 0, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, e, f, L, l, i, n, o, N, O, p, g, h, P, q, j int32
	var r, s, Q, R, S, b, T, c, U, V, W, X, Y, Z, aa, ab int32
	var t, ac, d, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int64
	_, _, _, _ = ag, ai, ak, am
	k = 8
	e = l0 + k
	f = l1 + k
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	ap = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = ap
	u = 24
	Fn23430(m, l0+u, l1+u)
	a = m.M
	v = 36
	Fn23430(m, l0+v, l1+v)
	a = m.M
	w = 48
	base.MemoryCopy(m, l0+w, l1+w, int32(69))
	x = 120
	l = l0 + x
	i = l1 + x
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	o = 1
	if uint32(n-o) <= uint32(o) {
		goto c
	}
d:
	aq = *(*int64)(unsafe.Add(a, uint32(f)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+120))
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = ar
	C = 144
	Fn23742(m, l0+C, l1+C)
	a = m.M
	D = 156
	Fn23859(m, l0+D, l1+D)
	a = m.M
	E = 168
	Fn23859(m, l0+E, l1+E)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)+180))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = O
	as = *(*int64)(unsafe.Add(a, uint32(f)+172))
	*(*int64)(unsafe.Add(a, uint32(e)+172)) = as
	J = 192
	Fn25529(m, l0+J, l1+J)
	a = m.M
	p = 240
	g = l0 + p
	h = l1 + p
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	at = *(*int64)(unsafe.Add(a, uint32(h)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = at
	y = 256
	Fn23430(m, l0+y, l1+y)
	a = m.M
	z = 268
	Fn23430(m, l0+z, l1+z)
	a = m.M
	A = 280
	base.MemoryCopy(m, l0+A, l1+A, int32(69))
	B = 352
	q = l0 + B
	j = l1 + B
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	s = 1
	if uint32(r-s) <= uint32(s) {
		goto e
	}
f:
	au = *(*int64)(unsafe.Add(a, uint32(h)+128))
	*(*int64)(unsafe.Add(a, uint32(g)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(h)+120))
	*(*int64)(unsafe.Add(a, uint32(g)+120)) = av
	G = 376
	Fn23742(m, l0+G, l1+G)
	a = m.M
	H = 388
	Fn23859(m, l0+H, l1+H)
	a = m.M
	I = 400
	Fn23859(m, l0+I, l1+I)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(h)+180))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = R
	aw = *(*int64)(unsafe.Add(a, uint32(h)+172))
	*(*int64)(unsafe.Add(a, uint32(g)+172)) = aw
	K = 424
	Fn25529(m, l0+K, l1+K)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l1)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = S
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+472)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0+484))) = 23950300
	F = 488
	b = l0 + F
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(T)
	c = l1 + F
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch U {
	case 0:
		goto b
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	goto d
e:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	goto f
i:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = t
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+520))
	*(*int32)(unsafe.Add(a, uint32(l1)+520)) = t
	d = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = ac
	if d != 0 {
		goto j
	}
k:
	return
b:
	goto i
g:
	az = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	goto b
h:
	V = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+9))
	*(*int32)(unsafe.Add(a, uint32(b)+9)) = Y
	ay = *(*int64)(unsafe.Add(a, uint32(c)+1))
	*(*int64)(unsafe.Add(a, uint32(b)+1)) = ay
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+17)))
	*(*uint16)(unsafe.Add(a, uint32(b)+17)) = uint16(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(c)+13))
	*(*int32)(unsafe.Add(a, uint32(b)+13)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+19))
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = ab
	goto b
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1488)))
	if ad != 0 {
		goto l
	}
m:
	ag = Fn23583(m, d+1016)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn25953(m, d+948)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn23583(m, d+472)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn23583(m, d+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn24872(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto k
l:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+1480))
	Fn25407(m, ae)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto m
	}
a:
	return
}
func Fn24101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b int64
	var c, g, h, i, j, k, l, d, n, o, p, e, q, r, s, t int32
	var u, v int32
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	b = f + 6
	if uint64(b) <= 5 {
		goto c
	}
	t = Fn24207(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn24872(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
c:
	switch base.I32_wrap_i64(b) - 1 {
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
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if e != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l1
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l1
	return
e:
	Fn24102(m, l0, 3, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
f:
	Fn24102(m, l0, 2, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
g:
	Fn24102(m, l0, 1, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l1
	return
l:
	g = Fn24207(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn24872(m, g)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto m
	}
a:
	return
j:
	n = Fn24207(m, d)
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
	goto k
i:
	q = Fn24207(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn24872(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24107(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var s, t, f, u, v, g, h, w, x, i, j, k, y, l, z, A int32
	var b int32
	var c, e, n, d, o float64
	var p, q, r int64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if s != 0 {
		goto c
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		goto d
	}
	if base.F64_lt(l1, float64(0)) != 0 {
		goto e
	}
	c = l1
f:
	if base.F64_eq(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto g
	}
	if base.F64_ne(c, base.F64_floor(c)) != 0 {
		goto h
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if k != 0 {
		b = k
		goto a
	}
	e = base.F64_add(c, float64(0.5))
	y = Fn25718(m, e)
	a = m.M
	if y != 0 {
		goto j
	}
	n = float64(-1.8014398509481984e+16)
	if base.F64_lt(e, n) != 0 {
		d = n
		goto b
	}
	if base.F64_gt(e, float64(1.8014398509481984e+16)) == 0 {
		d = e
		goto b
	}
	d = float64(1.8014398509481984e+16)
b:
	l = base.F64_lt(d, float64(0))
	if l != 0 {
		goto k
	}
	o = d
l:
	p = base.I64_trunc_sat_f64_s(base.F64_floor(o))
	if l != 0 {
		goto m
	}
	q = p
n:
	r = q
o:
	z = Fn24104(m, l0, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto p
	}
	b = z
a:
	return b
c:
	t = Fn24105(m, l0, l1)
	a = m.M
	return t
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if f != 0 {
		b = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	v = *(*int32)(unsafe.Add(a, uint32(u)+176))
	return v
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if g != 0 {
		b = g
		goto a
	}
	c = base.F64_neg(l1)
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if h != 0 {
		b = h
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	x = *(*int32)(unsafe.Add(a, uint32(w)+172))
	return x
h:
	if base.F64_lt(c, float64(1)) != 0 {
		goto q
	}
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if j != 0 {
		b = j
		goto a
	}
	goto i
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if i != 0 {
		b = i
		goto a
	}
	goto r
j:
	r = 0
	goto o
k:
	o = base.F64_neg(d)
	goto l
m:
	q = 0 - p
	goto n
p:
	return 0
}
func Fn24189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, d, c, j, k, l, n, o, e, p, q, r, f, s, g int32
	var h, t, u, v, w, x, y, z, A int32
	_ = w
	i = m.G0
	b = i - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	d = l0 + 80
	c = Fn26092(m, b+12, b+8, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = Fn26094(m, c, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
c:
	Fn26093(m, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 176
		return
	}
a:
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn26640(m, b+112, l0+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26658(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g = int32(*(*int16)(unsafe.Add(a, uint32(c)+28)))
	if g < f {
		goto d
	}
	h = g >> 5
e:
	t = Fn26686(m, q, c+24, f, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn26566(m, o, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26647(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn26094(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	goto c
d:
	h = s
	goto e
}
func Fn24230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var f, a, c, d, g, h, i, j, k, l, n, o, p int32
	var e int64
	_, _, _ = j, l, o
	f = m.G0
	a = f - 176
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+172)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+164)) = 4294967295
	*(*int32)(unsafe.Add(b, uint32(a)+160)) = 23895588
	c = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+100)) = uint16(c)
	d = 24307284
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = d
	*(*uint16)(unsafe.Add(b, uint32(a)+32)) = uint16(c)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a))) = 23895492
	Fn26629(m, a+28)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_s(l2)
	h = Fn24228(m, l1, a, base.F64_convert_i32_s(l2), a+96, a+160, l3)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26640(m, l0, h)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn23181(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26647(m, a+96)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 176
		return
	}
a:
	return
}
func Fn24311(m *base.Module) int32 {
	a := m.M
	var i, j, c, k, l, n, b, e, f, g, d, o, p, q, h, r int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[167]))
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[168])) = 0
	b = *(*int32)(unsafe.Add(a, _consts[169]))
	if b != 0 {
		goto f
	}
g:
	h = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = h
	*(*int32)(unsafe.Add(a, _consts[171])) = h
	r = m.G0
	m.G0 = r + 32
	return 1
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, _consts[167])) = 0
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
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = 0
	goto g
h:
	g = 36
	d = f*g + b - g
i:
	o = Fn25523(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b != o {
		d = d - 36
		goto i
	}
	goto b
	goto b
}
func Fn24452(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, d, i, j, c, b, k, e, l, n, o, p, f, q, r int32
	var s, t, u, v, w, x, y int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	d = Fn25405(m, 88)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
e:
	y = m.G0
	m.G0 = y + 32
	return d
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	j = m.G0
	c = j - 16
	m.G0 = c
	b = Fn24055(m, d, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23933432
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = Fn24445(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	u = Fn24445(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if w != 0 {
		goto f
	}
b:
	m.G0 = c + 16
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn24446(m, b, c+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24492(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, f, c, g, h, d, b, e, l, i, n, o, p, q, r int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto b
	}
	if l1 == 0 {
		goto a
	}
	if l2 <= 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < f {
		goto c
	}
	d = l1
	b = l2
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = e + l
	if i == d {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b <= n-e {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, l0, d, b, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
a:
	r = m.G0
	m.G0 = r + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = f - l2
	g = 0
	if g < c {
		goto g
	}
	h = g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	if 0 <= c {
		goto a
	}
	d = l1 + f
	b = 0 - c
	goto d
g:
	h = c
	goto h
e:
	if b == 0 {
		goto a
	}
	base.MemoryCopy(m, i, d, b)
	goto a
f:
	return
}
func Fn24562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var k, l, f, g, h, i, n, j, d, e, o, b, c, p, q, r int32
	var s int32
	if 12 <= uint32(l3) {
		goto c
	}
	if l2&3 == 0 {
		goto d
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(l3)+uint32(_consts[174]))))
	if l3 != 0 {
		d = i
		e = 0
		goto a
	}
	b = i
	c = 31
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	r = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5, l6, b, c, l8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	return r
c:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 1
	return -1
a:
	o = int32(*(*int8)(unsafe.Add(a, uint32(e+l3)+uint32(_consts[172]))))
	b = d
	c = o
	goto b
f:
	n = base.I32_rem_s(l2, int32(400))
	if n != 0 {
		goto g
	}
	j = 12
h:
	d = g
	e = j
	goto a
d:
	k = base.I32_rem_s(l2, int32(100))
	if k == 0 {
		goto i
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(l3)+uint32(_consts[173]))))
	if l3 != 0 {
		d = h
		e = 12
		goto a
	}
	b = h
	c = 31
	goto b
i:
	l = base.I32_rem_s(l2, int32(400))
	if l != 0 {
		goto j
	}
	f = 12
k:
	g = int32(*(*int8)(unsafe.Add(a, uint32(l3+23896832+f))))
	if l3 != 0 {
		goto f
	}
	b = g
	c = 31
	goto b
j:
	f = 0
	goto k
g:
	j = 0
	goto h
e:
	return 0
}
func Fn24651(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, h, a, i, j, k, l, c, e, f, n, g, o, p, q, r int32
	var s int64
	_ = q
	d = 0
	h = m.G0
	a = h - 80
	m.G0 = a
	i = *(*int32)(unsafe.Add(b, uint32(l0)+320))
	j = 23935488
	k = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(k)
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 24307284
	l = int32(*(*uint16)(unsafe.Add(b, _consts[175])))
	if l != 0 {
		goto b
	}
	g = d
c:
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = j
	s = *(*int64)(unsafe.Add(b, uint32(a)+72))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	Fn26687(m, a+8, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn24647(m, l1, l0+92, i+352, a+8, l2)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26647(m, a+8)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = a + 80
	return
b:
	c = 23935490
	e = d
d:
	f = e + 1
	n = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if n != 0 {
		c = c + 2
		e = f
		goto d
	}
	g = f
	goto c
a:
	return
}
func Fn24677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, f, ai, u, C, aj, D, v, ak, al, w, x, am, y, E, c int32
	var F, G, H, h, I, p, J, b, K, an, ao, L, ap, aq, ar, k int32
	var l, N, O, d, q, P, Q, R, as, S, at, au, z, T, U, V int32
	var av, W, aw, ax, r, i, ay, X, az, aA, aB, n, o, Y, Z, e int32
	var s, aa, ab, ac, aC, ad, aD, aE, A, ae, af, ag, aF, ah, aG, aH int32
	var t, j, B int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if u < 0 {
		goto n
	}
	C = u >> 5
o:
	if uint32(C) <= uint32(g) {
		p = 65535
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if u&2 != 0 {
		goto p
	}
	D = aj
q:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+D))))
	if v&64512 != 55296 {
		p = v
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ak <= g+1 {
		p = v
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if w < 0 {
		goto r
	}
	x = w >> 5
s:
	if uint32(x) <= uint32(g) {
		h = 65535
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if w&2 != 0 {
		goto t
	}
	y = am
u:
	E = y + g<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if c&63488 != 55296 {
		h = c
		goto a
	}
	if c&1024 == 0 {
		goto v
	}
	if g <= 0 {
		h = c
		goto a
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(E-2))))
	if H&64512 != 55296 {
		h = c
		goto a
	}
	h = c + H<<10 - 56613888
a:
	I = h
w:
	b = I
x:
	K = base.B2i32(b == l1)
	if b == l1 {
		B = K
		goto i
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if an&1 == 0 {
		B = K
		goto i
	}
	if uint32(b) <= 55295 {
		goto y
	}
	if uint32(b) <= 65535 {
		goto z
	}
	if 1114111 < uint32(b) {
		k = 3596
		goto d
	}
	if 919551 < uint32(b) {
		k = 13540
		goto d
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[176]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aq<<1)+uint32(_consts[177]))))
	k = b&31 + ar<<2
d:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[177]))))
	if l&8 == 0 {
		goto A
	}
	N = int32(uint32(l)>>3) & 8190
	O = int32(*(*int16)(unsafe.Add(a, uint32(N)+uint32(_consts[178]))))
	if 0 <= O {
		goto j
	}
	if b == 73 {
		goto B
	}
	if b != 304 {
		goto j
	}
	i = 105
b:
	if uint32(l1) <= 55295 {
		goto C
	}
	if uint32(l1) <= 65535 {
		goto D
	}
	if 1114111 < uint32(l1) {
		n = 3596
		goto e
	}
	if 919551 < uint32(l1) {
		n = 13540
		goto e
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[176]))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+aA<<1)+uint32(_consts[177]))))
	n = l1&31 + aB<<2
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[177]))))
	if o&8 == 0 {
		goto E
	}
	Y = int32(uint32(o)>>3) & 8190
	Z = int32(*(*int16)(unsafe.Add(a, uint32(Y)+uint32(_consts[178]))))
	if 0 <= Z {
		goto k
	}
	if l1 == 73 {
		goto F
	}
	if l1 != 304 {
		goto k
	}
	j = 105
c:
	B = base.B2i32(i == j)
i:
	return B
h:
	if p&63488 == 55296 {
		goto G
	}
	J = p
H:
	b = J
	goto x
n:
	C = ai
	goto o
p:
	D = f + 6
	goto q
r:
	x = al
	goto s
t:
	y = f + 6
	goto u
v:
	F = g + 1
	if F == x {
		h = c
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(y+F<<1))))
	if G&64512 != 56320 {
		h = c
		goto a
	}
	I = c<<10 + G - 56613888
	goto w
G:
	J = -1
	goto H
f:
	i = r
	goto b
y:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[177]))))
	k = b&31 + ao<<2
	goto d
z:
	if uint32(b) < 56320 {
		goto I
	}
	L = 0
J:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+L)+uint32(_consts[177]))))
	k = b&31 + ap<<2
	goto d
I:
	L = 640
	goto J
A:
	if l&2 == 0 {
		r = b
		goto f
	}
	i = b + base.I32_extend16_s(l)>>7
	goto b
j:
	d = O & 65535
	if d&512 != 0 {
		r = b
		goto f
	}
	q = N + 24075186
	if d&16 != 0 {
		goto K
	}
	P = 0
L:
	if P == 0 {
		goto M
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[179]))))
	R = 0
	if d&256 == R {
		goto N
	}
	S = q + Q<<2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(S)+2)))
	z = at<<16 | au
O:
	if d&1024 != 0 {
		goto P
	}
	T = z
Q:
	i = T + b
	goto b
B:
	i = 305
	goto b
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(U)%32))^int64(int32(-1)))&d)+uint32(_consts[179]))))
	if d&256 == 0 {
		goto R
	}
	W = q + V<<2
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(W)+2)))
	r = aw<<16 | ax
	goto f
S:
	if d&1 == 0 {
		r = b
		goto f
	}
	U = 0
	goto l
K:
	P = l & 2
	goto L
M:
	if d&2 == 0 {
		goto S
	}
	U = 1
	goto l
N:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(q+Q<<1))))
	z = as
	goto O
P:
	T = R - z
	goto Q
R:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(q+V<<1))))
	i = av
	goto b
g:
	j = t
	goto c
C:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[177]))))
	n = l1&31 + ay<<2
	goto e
D:
	if uint32(l1) < 56320 {
		goto T
	}
	X = 0
U:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+X)+uint32(_consts[177]))))
	n = l1&31 + az<<2
	goto e
T:
	X = 640
	goto U
E:
	if o&2 == 0 {
		t = l1
		goto g
	}
	j = l1 + base.I32_extend16_s(o)>>7
	goto c
k:
	e = Z & 65535
	if e&512 != 0 {
		t = l1
		goto g
	}
	s = Y + 24075186
	if e&16 != 0 {
		goto V
	}
	aa = 0
W:
	if aa == 0 {
		goto X
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[179]))))
	ac = 0
	if e&256 == ac {
		goto Y
	}
	ad = s + ab<<2
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+2)))
	A = aD<<16 | aE
Z:
	if e&1024 != 0 {
		goto aa
	}
	ae = A
ab:
	j = ae + l1
	goto c
F:
	j = 305
	goto c
m:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(af)%32))^int64(int32(-1)))&e)+uint32(_consts[179]))))
	if e&256 == 0 {
		goto ac
	}
	ah = s + ag<<2
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	t = aG<<16 | aH
	goto g
ad:
	if e&1 == 0 {
		t = l1
		goto g
	}
	af = 0
	goto m
V:
	aa = o & 2
	goto W
X:
	if e&2 == 0 {
		goto ad
	}
	af = 1
	goto m
Y:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(s+ab<<1))))
	A = aC
	goto Z
aa:
	ae = ac - A
	goto ab
ac:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(s+ag<<1))))
	j = aF
	goto c
}
func Fn24689(m *base.Module) {
	a := m.M
	var e, r, c, j, s, b, t, u, v, w, x, k, d, y, f, z int32
	var l, n, A, B, h, C, D, E, F, G, H, I, J int32
	var K, L, o, N int64
	var g, p, q, i, O float64
	_, _, _ = u, y, I
	e = 0
	r = m.G0
	c = r - 304
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = e
	j = Fn25527(m, c+4, 8962794, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = Fn23249(m, c+40, j, c+300)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23938188
	u = Fn25523(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if w <= 0 {
		goto d
	}
e:
	I = Fn22805(m, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = c + 304
		return
	}
a:
	return
d:
	x = m.G0
	k = 16
	d = x - k
	m.G0 = d
	y = Fn27704(m, d)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(d)))
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	o = 1000
	N = base.I64_div_s(L, o)
	g = base.F64_convert_i64_s(K*o + N)
	f = c + 300
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z <= 0 {
		goto f
	}
b:
	Fn22840(m, b, 1, -80, c+300)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	O = Fn22818(m, b, c+300)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[180])) = O
	G = Fn22823(m, b, 1, c+300)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = G
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
f:
	p = float64(1.838821689216e+17)
	if base.F64_gt(g, p) != 0 {
		goto h
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(g, q) != 0 {
		goto i
	}
	A = Fn25718(m, g)
	a = m.M
	if A != 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	i = g
	h = B
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = i
	C = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(C)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(D)
	goto b
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if l&16 != 0 {
		i = p
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if n&16 != 0 {
		i = q
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
}
func Fn24699(m *base.Module, l0 int32) int32 {
	b := m.M
	var k, a, l, n, d, e, f, g, h, o, c, p, i, q, r, s int32
	var t, j int32
	_, _ = q, s
	k = m.G0
	a = k - 80
	m.G0 = a
	l = Fn24700(m, l0, a+76, a+72, a+68, a - -64)
	b = m.M
	if l == 0 {
		goto c
	}
	n = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+4)) = uint16(n)
	*(*int32)(unsafe.Add(b, uint32(a))) = 24307284
	d = *(*int32)(unsafe.Add(b, uint32(a)+72))
	e = *(*int32)(unsafe.Add(b, uint32(a)+68))
	f = *(*int32)(unsafe.Add(b, uint32(a)+64))
	g = *(*int32)(unsafe.Add(b, uint32(a)+76))
	h = Fn24701(m, d, e, f, int32(uint32(g)>>31), a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn25405(m, 136)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
b:
	s = Fn26647(m, h)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = c
e:
	m.G0 = a + 80
	return j
c:
	j = 0
	goto e
a:
	return 0
d:
	i = 60
	q = Fn24556(m, c, g*((d*i+e)*i+f)*1000, h)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24720(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, i, j, c, k, d, e, l, n, o int32
	var f, p int64
	b = Fn25405(m, 124)
	a = m.M
	g = m.ExcPending
	if g != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328000
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = 23938576
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
		p = *(*int64)(unsafe.Add(a, uint32(l0)+116))
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = p
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	c = Fn25405(m, j<<2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+116)) = 0
		return b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	e = d << 2
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	return b
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	base.MemoryCopy(m, c, l, e)
	goto e
}
func Fn25008(m *base.Module, l0 int32) {
	a := m.M
	var b, i, c, j, d, k, l, n, o, p, q, r, s, e, t, f int32
	var g, u, v, h, w, x int32
	if l0 != 0 {
		goto e
	}
f:
	return
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == l0+24 {
		goto b
	}
	if b == 0 {
		goto b
	}
	Fn25407(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	if c == 0 {
		goto c
	}
	if c == l0+1056 {
		goto c
	}
	Fn25407(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+3124))
	if d != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	Fn25001(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+3128))
	Fn25001(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3132)))
	if s == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+3112))
	if e == 0 {
		goto d
	}
	Fn23931(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto i
	}
	h = f
j:
	Fn25407(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn25407(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto f
	}
a:
	return
g:
	k = Fn24999(m, d)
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
	goto h
i:
	Fn23931(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = v
	goto j
}
func Fn25365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, v, w, x, n, f, d, y, z, A, o, g, p, h, i int32
	var j, k, q, r, s, l, t, e, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 <= c {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b-c))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+(c^-1)))))
	n = 1 - c
	f = w | x<<8
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 <= d {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b-d))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b+(d^-1)))))
	o = 1 - d
	g = z | A<<8
e:
	p = f - g
	if p <= 0 {
		goto f
	}
	h = g
g:
	i = 0
	if h == i {
		e = i
		goto a
	}
	j = b + n
	k = b + o
	q = h
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r == s {
		goto i
	}
	e = r - s
a:
	if e != 0 {
		goto j
	}
	u = p
k:
	return u
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	n = c + 1
	f = v
	goto c
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	o = d + 1
	g = y
	goto e
f:
	h = f
	goto g
i:
	l = 1
	t = q - l
	if t != 0 {
		j = j + l
		k = k + l
		q = t
		goto h
	}
	e = i
	goto a
j:
	u = e
	goto k
}
func Fn25371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, v, i, j, k, l, n, b, c, w, d, e, o, p, q int32
	var x, r, s, t, u, f int32
	g = 0
	h = l1 + 1
	if l2 <= h {
		f = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j+l1<<3)))
	l = k >> 31
	n = k ^ l - l
	b = h
	c = g
b:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n+i+l3+1))))
	d = j + b<<3
	e = b
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = o >> 31
	q = o ^ p - p
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+q+l3+1))))
	if x == w {
		goto d
	}
	s = 1
	t = c + s
	u = e + s
	if u < l2 {
		n = q
		b = u
		c = t
		goto b
	}
	f = t
a:
	return f + 1
d:
	r = e + 1
	if r < l2 {
		d = d + 8
		e = r
		goto c
	}
	f = c
	goto a
}
func Fn25414(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, g, h, i, d, e, a, b, j, k, l, n, o, p, q, r int32
	var s, t int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if h != 0 {
		goto c
	}
	r = g
d:
	if r&255 != 0 {
		goto e
	}
	s = 0
f:
	t = s
g:
	return t
a:
	if l1 != 0 {
		goto h
	}
	f = 0
i:
	return f
h:
	f = -1
	goto i
b:
	return 1
c:
	i = 1
	d = l0 + i
	e = l1 + i
	a = g
	b = h
j:
	if a&255 == 0 {
		goto k
	}
	if uint32((b-65)&255) < 26 {
		goto l
	}
	j = b
m:
	k = 255
	if uint32((a-65)&k) < 26 {
		goto n
	}
	l = a
o:
	n = j&k - l&255
	if n != 0 {
		t = n
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	p = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	q = 1
	if p != 0 {
		d = d + q
		e = e + q
		a = o
		b = p
		goto j
	}
	r = o
	goto d
k:
	return 1
l:
	j = b | 32
	goto m
n:
	l = a | 32
	goto o
e:
	s = -1
	goto f
}
func Fn25531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, i, j, k, l, n int32
	var o, p, q, r, s int64
	if l0 == l1 {
		goto a
	}
	b = l0 + 4
	Fn25521(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	c = l1 + 4
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch f {
	case 0:
		goto a
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return l0
b:
	return 0
c:
	p = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	goto a
d:
	g = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+13))
	*(*int32)(unsafe.Add(a, uint32(l0)+13)) = j
	o = *(*int64)(unsafe.Add(a, uint32(l1)+5))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = o
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+21)) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(l1)+17))
	*(*int32)(unsafe.Add(a, uint32(l0)+17)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+23))
	*(*int32)(unsafe.Add(a, uint32(l0)+23)) = n
	return l0
}
func Fn25555(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, g, c, l, d, n, e, o, f, p, h, i int32
	b = Fn25405(m, 120)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328000
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 23951044
	if c <= d {
		goto a
	}
	Fn24872(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = Fn25405(m, c+1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	if e == 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	f = 9355702
d:
	if c != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(p+c))) = uint8(h)
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i + (k - f)
a:
	return b
b:
	return 0
c:
	f = g
	goto d
e:
	base.MemoryCopy(m, e, f, c)
	goto f
}
func Fn25558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, Q, f, R, S, T, j, U, v, V, W, b, e, k, X, w int32
	var q, r, x, Y, y, z, A, B, C, D, E, c, d, F, Z, G int32
	var aa, H, ab, I, ac, l, ad, ae, af, ag, J, ah, n, ai, K, g int32
	var aj, h, o, ak, s, t, L, p, N, al, u, O, P int32
	i = 0
	Q = m.G0
	f = Q - 16
	m.G0 = f
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R <= i {
		goto f
	}
	P = i
g:
	m.G0 = f + 16
	return P
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	j = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, l0, f+12, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		u = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < V {
		u = i
		goto b
	}
	if v < 0 {
		goto h
	}
	b = v
i:
	e = l0 + 4
	k = Fn26651(m, e, b+1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if k == 0 {
		goto j
	}
	if b <= 0 {
		goto c
	}
	w = b & 7
	if w == 0 {
		goto k
	}
	q = j
	r = k
	x = w
l:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(Y)
	y = r + 2
	z = 1
	A = q + z
	B = x - z
	if B != 0 {
		q = A
		r = y
		x = B
		goto l
	}
	C = A
	D = y
	E = b & -8
m:
	if uint32(b) < 8 {
		goto c
	}
	c = C
	d = D
	F = E + 8
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(Z)
	G = 2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	*(*uint16)(unsafe.Add(a, uint32(d+G))) = uint16(aa)
	H = 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+G))))
	*(*uint16)(unsafe.Add(a, uint32(d+H))) = uint16(ab)
	I = 6
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	*(*uint16)(unsafe.Add(a, uint32(d+I))) = uint16(ac)
	l = 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+H))))
	*(*uint16)(unsafe.Add(a, uint32(d+l))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(ag)
	J = F - l
	if l < J {
		c = c + l
		d = d + 16
		F = J
		goto n
	}
c:
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(k+b<<1))) = uint16(ah)
	if b < -1 {
		goto d
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if n&16 == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = n & 2
	if K != 0 {
		goto o
	}
	g = ai
p:
	if b == -1 {
		goto q
	}
	if b < g {
		goto r
	}
	L = g
s:
	p = L
t:
	if p <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	N = n | -32
v:
	al = N & 65519
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(al)
d:
	u = e
b:
	O = u
w:
	P = O
	goto g
a:
	return 0
h:
	W = Fn27955(m, j)
	a = m.M
	b = W
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	O = 0
	goto w
k:
	C = j
	D = k
	E = b
	goto m
o:
	g = 29
	goto p
q:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if K != 0 {
		goto x
	}
	h = aj
y:
	if g <= 0 {
		t = h
		goto e
	}
	o = h
z:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if ak == 0 {
		t = o
		goto e
	}
	s = o + 2
	if uint32(s) < uint32(h+g<<1) {
		o = s
		goto z
	}
	t = s
e:
	p = (t - h) >> 1
	goto t
x:
	h = l0 + 10
	goto y
r:
	L = b
	goto s
u:
	N = n&31 | p<<5
	goto v
}
func Fn25643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, t, u, v, w, x, c, y, i, z, j, k, g, l, n int32
	var A, h, o, p, B, q, C, r, D, d, E, s, e, F, G int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1&-1024 != 55296 {
		b = *(*int32)(unsafe.Add(a, uint32(f)+32))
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
						i = 128
					} else {
						i = 2040
					}
					z = int32(*(*uint16)(unsafe.Add(a, uint32(c+l1>>14<<1+i))))
					j = int32(*(*int16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>8)&62+z<<1))))
					k = j & 65535
					g = int32(uint32(l1) >> 4)
					l = g & 31
					if 0 <= j {
						n = 1
						A = int32(*(*uint16)(unsafe.Add(a, uint32(c+l<<(uint(n)%32)+k<<(uint(n)%32)))))
						r = A
					} else {
						h = 1
						o = 2
						p = c + k&32767<<(uint(h)%32) + g&24<<(uint(h)%32) + int32(uint32(l)>>(uint(o)%32))&6
						B = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
						q = g & 7 << (uint(h) % 32)
						C = int32(*(*uint16)(unsafe.Add(a, uint32(p+q)+2)))
						r = B<<(uint(q+o)%32)&196608 | C
					}
					d = r + l1&15
				}
			} else {
				D = *(*int32)(unsafe.Add(a, uint32(b)+12))
				d = D - 1
			}
		}
		E = int32(*(*uint16)(unsafe.Add(a, uint32(t+d<<1))))
		s = E
	} else {
		s = 1
	}
	e = s & 65535
	F = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	return base.B2i32(e == 65024) | base.B2i32(uint32(e) < uint32(F)) | base.B2i32(uint32(e) < 64513)&base.B2i32(uint32(G) <= uint32(e))
}
func Fn25659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, x, y, z, A, B, c, C, j, D, k, l, g, n int32
	var o, E, h, p, q, F, r, G, s, H, d, I, t, i, J, u int32
	var K, v, w int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = 1
	if l1&-1024 != 55296 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+32))
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(l1) <= 65535 {
			y = *(*int32)(unsafe.Add(a, uint32(b)))
			z = int32(*(*uint16)(unsafe.Add(a, uint32(y+int32(uint32(l1)>>5)&134217726))))
			d = z + l1&63
		} else {
			if uint32(l1) <= 1114111 {
				A = *(*int32)(unsafe.Add(a, uint32(b)+16))
				if A <= l1 {
					B = *(*int32)(unsafe.Add(a, uint32(b)+12))
					d = B - 2
				} else {
					c = *(*int32)(unsafe.Add(a, uint32(b)))
					C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
					if C != 0 {
						j = 128
					} else {
						j = 2040
					}
					D = int32(*(*uint16)(unsafe.Add(a, uint32(c+l1>>14<<1+j))))
					k = int32(*(*int16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>8)&62+D<<1))))
					l = k & 65535
					g = int32(uint32(l1) >> 4)
					n = g & 31
					if 0 <= k {
						o = 1
						E = int32(*(*uint16)(unsafe.Add(a, uint32(c+n<<(uint(o)%32)+l<<(uint(o)%32)))))
						s = E
					} else {
						h = 1
						p = 2
						q = c + l&32767<<(uint(h)%32) + g&24<<(uint(h)%32) + int32(uint32(n)>>(uint(p)%32))&6
						F = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
						r = g & 7 << (uint(h) % 32)
						G = int32(*(*uint16)(unsafe.Add(a, uint32(q+r)+2)))
						s = F<<(uint(r+p)%32)&196608 | G
					}
					d = s + l1&15
				}
			} else {
				H = *(*int32)(unsafe.Add(a, uint32(b)+12))
				d = H - 1
			}
		}
		I = int32(*(*uint16)(unsafe.Add(a, uint32(x+d<<1))))
		t = I
	} else {
		t = f
	}
	i = t & 65535
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	if uint32(J) <= uint32(i) {
		u = 2
	} else {
		u = 0
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e)+14)))
	if uint32(i) < uint32(K) {
		v = f
	} else {
		v = u
	}
	if 65025 < uint32(i) {
		w = f
	} else {
		w = v
	}
	return w
}
func Fn25709(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, b, g, a, j, k, l, d, h, i, e int32
	if l1 <= 0 {
		e = l0
		goto a
	}
	f = 1
	b = l0
	g = l1 + f
d:
	a = int32(*(*uint16)(unsafe.Add(c, uint32(b))))
	if uint32(a) <= 255 {
		goto e
	}
	if uint32(a) < 8206 {
		goto b
	}
	if uint32(a) <= 12336 {
		goto f
	}
	if 264 < uint32((a+706)&65535) {
		goto b
	}
	d = base.B2i32(uint32((a+443)&65535) < 65275)
c:
	if d != 0 {
		e = b
		goto a
	}
b:
	h = 1
	i = g - h
	if h < i {
		b = b + 2
		g = i
		goto d
	}
	e = l0 + l1<<(uint(f)%32)
a:
	return e
e:
	j = int32(*(*uint8)(unsafe.Add(c, uint32(a)+uint32(_consts[182]))))
	d = j & 1
	goto c
f:
	k = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(a+-8192)>>5))+uint32(_consts[183]))))
	l = *(*int32)(unsafe.Add(c, uint32(k<<2)+uint32(_consts[184])))
	d = int32(uint32(l)>>(uint(a)%32)) & 1
	goto c
}
func Fn25798(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, k, l, n, c, f, o, p, q, r, g, d, h, i, s int32
	var t, u, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == k {
		goto a
	}
	g = 1
	d = (e + g) & 127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b+d<<2)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+232)) = i
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b+d<<(uint(g)%32))+536)))
	*(*int32)(unsafe.Add(a, uint32(h)+236)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	j = u
d:
	return j
a:
	l = Fn25820(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = 1
		o = l ^ f
		*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(o)
		p = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+232)) = p
		q = *(*int32)(unsafe.Add(a, uint32(b)+20))
		r = int32(*(*uint16)(unsafe.Add(a, uint32(b+q<<(uint(f)%32)+536))))
		*(*int32)(unsafe.Add(a, uint32(c)+236)) = r
		goto b
	}
	return 0
c:
	j = -1
	goto d
}
func Fn25937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, l, n, f, g, b, h, c, o, p, q, d, r, s, e int32
	var t, u, v, w, i, x, y int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l <= 0 {
		goto f
	}
c:
	y = m.G0
	m.G0 = y + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l1 == 0 {
		goto g
	}
	Fn26494(m, 25706484)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g <= 0 {
		goto a
	}
	b = 0
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = 0
	if b < c {
		d = c
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if o <= b {
		d = c
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p+b<<2)))
	d = q
d:
	if d == l1 {
		goto i
	}
	i = b + 1
	if g != i {
		b = i
		goto h
	}
a:
	x = *(*int32)(unsafe.Add(a, _consts[185]))
	Fn27779(m, x)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
b:
	return
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn27010(m, r, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32))(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto a
}
func Fn26031(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, e, f, g, a, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[177]))))
		a = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[177]))))
			a = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				a = 3596
			} else {
				if 919551 < uint32(l0) {
					a = 13540
				} else {
					f = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[176]))))
					g = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[177]))))
					a = l0&31 + g<<2
				}
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[177]))))
	return h & 3
}
func Fn26032(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, c, e, f, g, a, h int32
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[177]))))
		a = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[177]))))
			a = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				a = 3596
			} else {
				if 919551 < uint32(l0) {
					a = 13540
				} else {
					f = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[176]))))
					g = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[177]))))
					a = l0&31 + g<<2
				}
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[177]))))
	return h & 7
}
func Fn26052(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, d, i, j int32
	if uint32(l0) <= 55295 {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[186]))))
		b = l0&31 + e<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[186]))))
			b = l0&31 + f<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 6052
			} else {
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[187]))))
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[186]))))
				b = l0&31 + h<<2
			}
		}
	}
	d = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[186]))))
	j = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[188])))
	return j & d
}
func Fn26053(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, i, j, b, d, e, f int32
	if uint32(l0) <= 55295 {
		g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[189]))))
		b = l0&31 + g<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[189]))))
			b = l0&31 + h<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4756
			} else {
				i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[190]))))
				j = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+i<<1)+uint32(_consts[189]))))
				b = l0&31 + j<<2
			}
		}
	}
	d = 1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[189]))))
	if 704 <= uint32(e) {
		f = -1
	} else {
		f = int32(uint32(e)>>6) - d
	}
	return f
}
func Fn26087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, b, C, f, D, g, s, E, t, F, d, h, i, G, c int32
	var H, u, j, e, v, w, k, x, y, z, l, A, n, o, I, J int32
	var B, K, p, L, N, O, P int32
	_, _ = I, O
	q = 0
	r = m.G0
	b = r + -64
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(C+l1<<3)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if g < q {
		goto d
	}
	s = g >> 5
e:
	if uint32(f) < uint32(s) {
		goto f
	}
	d = 65535
g:
	h = l0 + 8
	i = f + 1
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	j = base.I32_extend16_s(u)
	if j < 0 {
		goto h
	}
	e = j >> 5
i:
	if i < e {
		goto j
	}
	v = e
k:
	w = 0
	if w <= i {
		goto l
	}
	k = w
m:
	if u&17 == 0 {
		goto n
	}
o:
	n = -2
	o = l0 + 14
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + k<<1
	I = Fn26636(m, b, 0, c+12, n)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	m.G0 = c + 16
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if B&17 != 0 {
		p = q
		goto b
	}
	if B&2 != 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = K
b:
	L = Fn26084(m, l0, p+l2<<1, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = Fn26647(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	m.G0 = b - -64
	return L
d:
	s = D
	goto e
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g&2 != 0 {
		goto q
	}
	t = E
r:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1+t))))
	d = F
	goto g
q:
	t = l0 + 14
	goto r
h:
	e = H
	goto i
j:
	v = i
	goto k
l:
	k = v
	goto m
n:
	x = e - k
	if d < x {
		goto s
	}
	y = x
t:
	z = 0
	if z <= d {
		goto u
	}
	l = z
v:
	if j&2 != 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if A != 0 {
		n = l
		o = A
		goto a
	}
	goto o
s:
	y = d
	goto t
u:
	l = y
	goto v
w:
	n = l
	o = l0 + 14
	goto a
p:
	p = r + -58
	goto b
c:
	return 0
}
func Fn26316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, e, p, f, g, c, h, i, q, d, j, k, r, l, s int32
	var n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if o != 0 {
		e = 128
	} else {
		e = 2040
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b+l1>>14<<1+e))))
	f = int32(*(*int16)(unsafe.Add(a, uint32(b+int32(uint32(l1)>>8)&62+p<<1))))
	g = f & 65535
	c = int32(uint32(l1) >> 4)
	h = c & 31
	if 0 <= f {
		i = 1
		q = int32(*(*uint16)(unsafe.Add(a, uint32(b+h<<(uint(i)%32)+g<<(uint(i)%32)))))
		n = q
	} else {
		d = 1
		j = 2
		k = b + g&32767<<(uint(d)%32) + c&24<<(uint(d)%32) + int32(uint32(h)>>(uint(j)%32))&6
		r = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
		l = c & 7 << (uint(d) % 32)
		s = int32(*(*uint16)(unsafe.Add(a, uint32(k+l)+2)))
		n = r<<(uint(l+j)%32)&196608 | s
	}
	return n + l1&15
}
func Fn26460(m *base.Module, l0 int32) int32 {
	h := m.M
	var i, j, o, b, a, k, c, l, d, e, n, f, g int32
	i = 0
	j = *(*int32)(unsafe.Add(h, uint32(l0)+4))
	if j == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(h, uint32(l0)))
	b = o
	a = i
	k = j
c:
	c = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
	if c != 45 {
		goto d
	}
	l = 0
	if 2 < uint32(a-4) {
		f = a
		g = l
		goto a
	}
	d = l
e:
	e = 1
	n = k - e
	if n != 0 {
		b = b + e
		a = d
		k = n
		goto c
	}
	f = d
	g = e
a:
	return g & base.B2i32(uint32(f-4) < 3)
b:
	return 0
d:
	if uint32((c-48)&255) < 10 {
		goto f
	}
	switch c&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		f = a
		g = 0
		goto a
	}
f:
	d = a + 1
	goto e
}
func Fn26496(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, z, k, l, A, B, n, C, D, E, F, f, G, c int32
	var g, e, o, p, H, I, J, q, r, s, t, h, u, i, j, v int32
	var d, w int32
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, _consts[191]))
	if y != -1 {
		goto g
	}
h:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, _consts[192]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	Fn26490(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	f = k
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if G == 1 {
		goto j
	}
k:
	m.G0 = b + 16
	return f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18042
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	Fn26486(m, b+12)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto h
	}
b:
	return 0
i:
	n = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 1 {
		f = n
		goto c
	}
l:
	D = *(*int32)(unsafe.Add(a, _consts[193]))
	Fn26489(m, D, b+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == 1 {
		goto l
	}
	f = n
	goto c
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	o = e & 128
	p = e & 15
	if p == g {
		i = g
		j = g
		goto a
	}
	H = 25709512
	I = *(*int32)(unsafe.Add(a, _consts[194]))
	if I != H {
		goto m
	}
n:
	J = *(*int32)(unsafe.Add(a, _consts[195]))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J != q&1073741823 {
		goto d
	}
	if e&3 != 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r - 1
o:
	goto k
d:
	goto o
a:
	v = c + 4
p:
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	if d == d {
		goto q
	}
	w = d
r:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if d != d {
		goto p
	}
	if p == 0 {
		goto f
	}
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = 0
f:
	goto d
m:
	Fn27768(m)
	a = m.M
	goto n
e:
	if o != 0 {
		goto s
	}
t:
	s = q << 1 & (e << 29) >> 31 & 2147483647
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	u = 25709512
	if h == 25709584 {
		i = s
		j = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h-4))) = t
	i = s
	j = u
	goto a
s:
	*(*int32)(unsafe.Add(a, _consts[196])) = c + 16
	goto t
q:
	w = i
	goto r
}
func Fn26499(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, j, k, f, b, l, n, c, d, o, e, p, q, r, g int32
	var s int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < h {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[197]))
	if i == 2 {
		goto c
	}
	j = Fn26496(m, 25707680)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	f = 0
	b = Fn26350(m, f, 24306676, 24306680, 18044, f, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[199])) = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < n {
		goto e
	}
	c = 0
	if b == c {
		e = c
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == 0 {
		e = c
		goto d
	}
	o = Fn26336(m, d)
	a = m.M
	e = o + d
d:
	*(*int32)(unsafe.Add(a, _consts[200])) = e
f:
	Fn26125(m, 18, 18045)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[198])) = q
	Fn26497(m, 25707680)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	return base.B2i32(s <= 0)
c:
	g = *(*int32)(unsafe.Add(a, _consts[198]))
	if g <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto b
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, _consts[199])) = 0
	goto f
}
func Fn26608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, h, i, c, j, k, l, n, o, p int32
	var d int64
	_ = o
	e = m.G0
	b = e - 112
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	Fn26610(m, l0, c, l3, b+48, 1, b+8, 0, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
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
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 30
	goto b
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65538
	goto c
}
func Fn26643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var s, c, t, d, u, a, e, h, i, j, f, k, g, l, v, n int32
	var o, p, q, r, w, x int32
	_ = w
	s = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(s)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24307284
	c = int32(*(*int16)(unsafe.Add(b, uint32(l1)+4)))
	if l2 < 0 {
		t = *(*int32)(unsafe.Add(b, uint32(l1)+8))
		if c < 0 {
			d = t
		} else {
			d = c >> 5
		}
		f = d
		k = d
		g = d & (d >> 31)
	} else {
		u = *(*int32)(unsafe.Add(b, uint32(l1)+8))
		if c < 0 {
			a = u
		} else {
			a = c >> 5
		}
		if l2 < a {
			e = l2
		} else {
			e = a
		}
		if e < a {
			h = e
		} else {
			h = a
		}
		i = 0
		if i <= a {
			j = h
		} else {
			j = i
		}
		f = a - e
		k = a
		g = j
	}
	l = 0
	v = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if c&2 != 0 {
		n = l1 + 6
	} else {
		n = v
	}
	o = k - g
	if f < o {
		p = f
	} else {
		p = o
	}
	q = 0
	if q <= f {
		r = p
	} else {
		r = q
	}
	w = Fn26644(m, l0, l, l, n, g, r)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		return 0
	}
	return l0
}
func Fn26652(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l, i, b, n, c, e, o, g, h, j, f, k, p int32
	if l1 < -1 {
		goto a
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if d&16 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = d & 2
	if i != 0 {
		goto c
	}
	b = l
d:
	if l1 == -1 {
		goto e
	}
	if l1 < b {
		goto f
	}
	j = b
g:
	f = j
h:
	if f <= 1023 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	k = d | -32
j:
	p = k & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(p)
a:
	return
c:
	b = 29
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto k
	}
	c = n
l:
	if b <= 0 {
		h = c
		goto b
	}
	e = c
m:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if o == 0 {
		h = e
		goto b
	}
	g = e + 2
	if uint32(g) < uint32(c+b<<1) {
		e = g
		goto m
	}
	h = g
b:
	f = (h - c) >> 1
	goto h
k:
	c = l0 + 6
	goto l
f:
	j = l1
	goto g
i:
	k = d&31 | f<<5
	goto j
}
func Fn26655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, c, d, e, k, l, b, f, g, h, n, o, p, q int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if i&4 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = j - 4
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d - e
	if d != e {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25407(m, k-4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
a:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(b)
	f = base.I32_extend16_s(b)
	if b&2 != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	if f < 0 {
		goto e
	}
f:
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(q)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
b:
	return l0
c:
	return 0
d:
	if l0 == l1 {
		goto b
	}
	g = f >> 5 << 1
	if g == 0 {
		goto b
	}
	h = 6
	base.MemoryCopy(m, l0+h, l1+h, g)
	return l0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	goto f
}
func Fn26671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, l, f, e, n, o, g, p, q, r, h, s, c, i int32
	var w, j, x, y, z, A, d, k, t, B int32
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	f = base.I32_extend16_s(l)
	if f < 0 {
		goto d
	}
	e = f >> 5
e:
	if l2 < e {
		goto f
	}
	n = e
g:
	o = 0
	if o <= l2 {
		goto h
	}
	g = o
i:
	if l&17 == 0 {
		goto j
	}
k:
	c = -2
	i = l1 + 6
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + g<<1
	w = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if j == 0 {
		goto l
	}
	if c < -1 {
		goto b
	}
	if 1&base.B2i32(c == -1) != 0 {
		goto b
	}
	if c != -1 {
		d = c
		k = 8
		goto m
	}
	z = Fn26892(m, j)
	a = m.M
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	d = z
	k = A
m:
	if d <= 1023 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	t = k | -32
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 0
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	m.G0 = b + 16
	return
d:
	e = v
	goto e
f:
	n = l2
	goto g
h:
	g = n
	goto i
j:
	p = e - g
	if l3 < p {
		goto p
	}
	q = p
q:
	r = 0
	if r <= l3 {
		goto r
	}
	h = r
s:
	if f&2 != 0 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s != 0 {
		c = h
		i = s
		goto a
	}
	goto k
p:
	q = l3
	goto q
r:
	h = q
	goto s
t:
	c = h
	i = l1 + 6
	goto a
l:
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(x)
	goto c
b:
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto c
n:
	t = k&31 | d<<5
	goto o
}
func Fn26713(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, h, i, e, j, k, f, l, c, g int32
	b = 0
	if l0 < b {
		c = b
		goto a
	}
	if uint32(l0) <= 75 {
		goto b
	}
	if uint32(l0) < 4096 {
		c = b
		goto a
	}
	if uint32(l0) <= 4122 {
		goto c
	}
	if uint32(l0) <= 16383 {
		goto d
	}
	if 16397 < uint32(l0) {
		goto e
	}
	f = l0 - 16384
	if 13 <= uint32(f) {
		c = b
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[203]))))
	c = l
a:
	return c
e:
	if l0&2147483646 == 28672 {
		goto f
	}
	g = 0
g:
	return g
b:
	d = l0 * 12
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
		return i
	}
	return 2
c:
	e = l0 * 20
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
		return k
	}
	return 2
d:
	return base.B2i32(l0&12287 == 8192)
f:
	g = 2
	goto g
}
func Fn26829(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, o, g, f, h, p, q, i, r, s, t, j, u, k, l, n int32
	var c, d, e int32
	b = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b < o {
		c = b
		d = b
		e = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = g & 268435455
	switch int32(uint32(g)>>28) - 8 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	k = 0
	l = k
	n = k
d:
	c = 0
	d = l
	e = n
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	j = t + f<<1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	l = j + 2
	n = u
	goto d
b:
	if f != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		q = *(*int32)(unsafe.Add(a, uint32(p)+4))
		i = q + f<<2
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		c = i + 4
		d = 0
		e = r
		goto a
	}
	h = 0
	c = h
	d = h
	e = b
	goto a
}
func Fn26847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, v, c, w, x, o, y, z, A, B, g, p, C, q, r, k int32
	var D, E, F, d, h, s, G, i, b, H, e, I, l, J, j, K int32
	var t, u, L, f int32
	n = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n < w {
		f = n
		goto a
	}
	if l1 < 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = base.I32_div_s(x, int32(2))
	if l1 < o {
		goto e
	}
	g = l1 - o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if p == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = C
g:
	if g < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	f = -1
a:
	m.G0 = c + 16
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	f = -1
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y+l1<<3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A+l1<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = B - 1
	f = 0
	goto a
f:
	q = 0
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = 0
	if g < k {
		d = k
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if D <= g {
		d = k
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E+g<<2)))
	d = F
c:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	s = c + 12
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if i < h {
		goto i
	}
	b = i >> 5
j:
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	if H <= 0 {
		goto k
	}
	t = b
l:
	u = t
m:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	f = u
	goto a
i:
	b = G
	goto j
k:
	if i&1 != 0 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if b <= 0 {
		j = e
		goto b
	}
	if h < b {
		j = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&2 != 0 {
		goto o
	}
	l = I
p:
	if l == e {
		j = e
		goto b
	}
	Fn26902(m, e, l, b)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	j = J
b:
	K = Fn26906(m, j, h, b, l4)
	a = m.M
	t = K
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	u = b
	goto m
o:
	l = d + 6
	goto p
}
func Fn26928(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var e, i, f, c, b, j, k, g, l, h, d int32
	e = 0
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < i {
		d = e
		goto a
	}
	if 18446744071562067967 <= uint64(l2-2147483648) {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return 0
a:
	return d
d:
	b = Fn26926(m, l0, 480, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < k {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24328340
	g = base.I32_wrap_i64(l2)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	if l2 < 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h + 240
	d = b
	goto a
b:
	if l2 == 0 {
		goto h
	}
	f = l1
i:
	if l1 != 0 {
		goto j
	}
	c = f
k:
	if c != 0 {
		goto d
	}
	goto c
h:
	f = 24328336
	goto i
j:
	c = l1
	goto k
e:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l | 2
	goto g
}
func Fn26930(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var f, k, g, c, b, l, n, h, i, d int32
	var j, e int64
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < k {
		d = f
		goto a
	}
	if 18446744071562067967 <= uint64(l2-2147483648) {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return 0
a:
	return d
d:
	b = Fn26926(m, l0, 0, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < n {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24328472
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if l2 == -1 {
		goto f
	}
	h = 4
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	j = 0
	if j < l2 {
		goto h
	}
	e = j
i:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	i = base.I32_wrap_i64(e)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	d = b
	goto a
b:
	if l2 == 0 {
		goto j
	}
	g = l1
k:
	if l1 != 0 {
		goto l
	}
	c = g
m:
	if c != 0 {
		goto d
	}
	goto c
j:
	g = 24328468
	goto k
l:
	c = l1
	goto m
e:
	return 0
f:
	h = 6
	goto g
h:
	e = l2
	goto i
}
func Fn26968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, o, b, p, q, r, c, s, t, d, h, i, e, j, u, k int32
	var v, w, l, x, f, n, y, z int32
	_ = y
	g = 0
	o = m.G0
	b = o + -64
	m.G0 = b
	if l1 != 0 {
		goto b
	}
c:
	m.G0 = b - -64
	return
b:
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, b, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if d < 0 {
		goto d
	}
	h = d >> 5
e:
	if 0 < h {
		goto f
	}
g:
	y = Fn26647(m, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto c
	}
a:
	return
d:
	h = t
	goto e
f:
	i = d
	e = g
	j = g
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i&2 != 0 {
		goto i
	}
	k = u
j:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(k+e))))
	Fn26966(m, l0, v, 1, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = j + 1
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if f < 0 {
		goto k
	}
	n = f >> 5
l:
	if l < n {
		i = f
		e = e + 2
		j = l
		goto h
	}
	goto g
i:
	k = c + 6
	goto j
k:
	n = x
	goto l
}
func Fn27098(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, g, h, i, e, o, j, p, c, q, f, r, s, t, u int32
	var v, k, l, w, d int32
	if l0 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if n == 0 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if p != 0 {
		goto h
	}
i:
	c = Fn27096(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = base.B2i32(c == 0)
	if c == 0 {
		d = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn27076(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	switch r - 3 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	case 5:
		goto l
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if v != 1 {
		goto i
	}
	d = f
b:
	return d
e:
	return 0
f:
	b = l0 + 724
	if b != 0 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = 0
	goto g
m:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 24330144 {
		goto n
	}
	i = 256
	e = Fn27977(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e == 0 {
		goto o
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(o)
	j = i
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	goto d
n:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(h)
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = 24330144
	j = 0
	goto p
h:
	k = 8853483
q:
	l = 0
	Fn27161(m, l0, k, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = l
	goto b
l:
	k = 9089703
	goto q
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 1
	goto c
k:
	t = Fn27099(m, l0, 8970173)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 0 <= t {
		goto c
	}
	d = f
	goto b
}
func Fn27107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, t, u, v, w, x, y, z, A, f, g, j, b, B, k, C int32
	var h, l, c, D, n, o, i, E, F, p, q, G, H, I, r, J int32
	var K, L, N, O, s, P, Q, d int32
	e = -1
	if l0 == 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	switch t - 4 {
	case 0, 2:
		goto f
	default:
	}
	Fn27161(m, l0, 8510573, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return -1
a:
	return d
f:
	Fn27167(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if 0 < l2 {
		goto g
	}
h:
	d = 1
	goto a
b:
	return 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	if l2 <= w-x-5 {
		goto i
	}
	y = Fn27162(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y < 0 {
		d = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	f = l2 + A + 5
	g = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	if uint32(g) < uint32(f) {
		goto j
	}
	o = 0
k:
	i = o
e:
	if i != 0 {
		E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+275)))
		return 0 - (E ^ 1)
	}
i:
	F = 100
	p = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	q = p + 5
	G = Fn27147(m, q, l0)
	a = m.M
	if G != 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(H+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = p + 1
	r = 0
m:
	if r < 0 {
		d = e
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	K = Fn27147(m, J+l2, l0)
	a = m.M
	if K != 0 {
		goto n
	}
	if l2 != 0 {
		goto o
	}
p:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = O + l2
	s = 0
q:
	if s < 0 {
		d = e
		goto a
	}
	P = Fn27157(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P < 0 {
		d = e
		goto a
	}
	goto h
j:
	j = g
r:
	b = j << 1
	if 0 < b {
		goto s
	}
t:
	if uint32(b) < uint32(f) {
		h = g
		goto c
	}
	if b <= 0 {
		h = g
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	k = Fn27980(m, B, b)
	a = m.M
	if k == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+656)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+652)) = k
	i = 0
	goto e
s:
	if uint32(b) < uint32(f) {
		j = b
		goto r
	}
	goto t
c:
	l = h
v:
	c = l - -8192
	if 0 < c {
		goto w
	}
x:
	if uint32(c) < uint32(f) {
		goto d
	}
	if c <= 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	n = Fn27980(m, D, c)
	a = m.M
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+656)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+652)) = n
	i = 0
	goto e
u:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	h = C
	goto c
w:
	if uint32(c) < uint32(f) {
		l = c
		goto v
	}
	goto x
d:
	Fn27193(m, l0+724, 9314235)
	a = m.M
	o = -1
	goto k
l:
	r = -1
	goto m
n:
	s = -1
	goto q
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, L+N, l1, l2)
	goto p
}
func Fn27122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, b, e, f, l, g, h, n, o, p, i, j, d int32
	c = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	if l0 == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 0
	if base.B2i32(l1 < e)&base.B2i32(f <= l1) == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 0
	if base.B2i32(l2 < g)&base.B2i32(h <= l2) == h {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o+l1<<2)))
	i = *(*int32)(unsafe.Add(a, uint32(p+l2<<3)))
	if i != -1 {
		goto d
	}
	j = 0
e:
	d = j
a:
	m.G0 = b + 32
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e - 1
	Fn27078(m, l0+100, 8952523, b+16)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = c
		goto a
	}
f:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g - 1
	Fn27078(m, l0+100, 8952559, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	d = c
	goto a
d:
	j = i
	goto e
}
func Fn27123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, d, e, f, j, g, h, k, l, n, o, c int32
	i = m.G0
	b = i - 32
	m.G0 = b
	d = 1
	if l0 == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 0
	if base.B2i32(l1 < e)&base.B2i32(f <= l1) == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 0
	if base.B2i32(l2 < g)&base.B2i32(h <= l2) == h {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l+l1<<2)))
	o = *(*int32)(unsafe.Add(a, uint32(n+l2<<3)))
	c = base.B2i32(o == -1)
a:
	m.G0 = b + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e - 1
	Fn27078(m, l0+100, 8952523, b+16)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = d
		goto a
	}
d:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g - 1
	Fn27078(m, l0+100, 8952559, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = d
	goto a
}
func Fn27204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, d, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_, _, _, _ = j, q, s, t
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn15808(m, l0+24, 0)
	a = m.M
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 384
	d = Fn12033(m, f, 268439553, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == -1 {
		goto d
	}
	l = Fn27955(m, l1)
	a = m.M
	n = Fn12018(m, d, l1, l)
	a = m.M
	if n < 0 {
		goto e
	}
	s = Fn12018(m, d, 9355080, 1)
	a = m.M
c:
	t = Fn12021(m, d)
	a = m.M
b:
	m.G0 = b + 48
	return
a:
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = *(*int32)(unsafe.Add(a, _consts[206]))
	j = Fn27316(m, i, 9316596, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int32)(unsafe.Add(a, _consts[206]))
	q = Fn27316(m, p, 9316537, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn27274(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, a, e, h, b, k, l, n, d, i, j, c int32
	if l1 <= 0 {
		c = l0
		goto a
	}
	g = l1
	a = l0
d:
	e = int32(*(*int8)(unsafe.Add(f, uint32(a))))
	if 0 <= e {
		goto e
	}
	if uint32((e+127)&255) < 13 {
		b = 2
		goto c
	}
	if uint32((e+112)&255) < 12 {
		b = 3
		goto c
	}
	if e&-2 == -100 {
		goto f
	}
	h = 1
g:
	b = h
c:
	if uint32(g) < uint32(b) {
		c = a
		goto a
	}
	if uint32(b) <= 1 {
		d = b
		goto b
	}
	k = int32(*(*int8)(unsafe.Add(f, uint32(a)+1)))
	if 0 <= k {
		c = a
		goto a
	}
	if b == 2 {
		d = b
		goto b
	}
	l = int32(*(*int8)(unsafe.Add(f, uint32(a)+2)))
	if 0 <= l {
		c = a
		goto a
	}
	if uint32(b) < 4 {
		d = b
		goto b
	}
	n = int32(*(*int8)(unsafe.Add(f, uint32(a)+3)))
	if 0 <= n {
		c = a
		goto a
	}
	d = b
b:
	i = a + d
	j = g - d
	if 0 < j {
		g = j
		a = i
		goto d
	}
	c = i
a:
	return c - l0
e:
	if e != 0 {
		d = 1
		goto b
	}
	c = a
	goto a
f:
	h = 4
	goto g
}
func Fn27278(m *base.Module, l0 int32, l1 int32) int32 {
	k := m.M
	var e, a, b, l, f, g, h, c, i, j, d int32
	_ = l
	if l1 <= 0 {
		d = l0
		goto a
	}
	e = l1
	a = l0
e:
	b = int32(*(*int8)(unsafe.Add(k, uint32(a))))
	if 0 <= b {
		goto f
	}
	l = base.B2i32(uint32((b+95)&255) < 63)
	if uint32((b+95)&255) < 63 {
		goto c
	}
	if uint32(e) < 2 {
		goto c
	}
	if 31 <= uint32((b+127)&255) {
		goto g
	}
d:
	f = 2
	g = int32(*(*int8)(unsafe.Add(k, uint32(a)+1)))
	if g < -3 {
		c = f
		goto b
	}
	if uint32((g+-64)&255) < 63 {
		c = f
		goto b
	}
	d = a
a:
	return d - l0
h:
	d = i
	goto a
b:
	i = a + c
	j = e - c
	if 0 < j {
		e = j
		a = i
		goto e
	}
	goto h
f:
	if b != 0 {
		c = 1
		goto b
	}
	d = a
	goto a
c:
	h = 1
	if uint32((b+95)&255) < 63 {
		c = h
		goto b
	}
	if uint32(e) < 2 {
		d = a
		goto a
	}
	c = h
	goto b
g:
	if 28 < uint32((b+32)&255) {
		d = a
		goto a
	}
	goto d
	goto d
}
func Fn27283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, i, j, e, f, g, c int32
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if 0 <= d {
		goto d
	}
	b = d & 255
	if 4 <= l1 {
		goto e
	}
	if 2 <= l1 {
		goto b
	}
	return -1
d:
	return 1
b:
	e = -1
	if b == 128 {
		c = e
		goto c
	}
	if b == 255 {
		c = e
		goto c
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32((f+-64)&255) < 63 {
		goto f
	}
	if -2 < f {
		goto g
	}
	g = 2
h:
	c = g
c:
	return c
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if 9 < uint32((h-48)&255) {
		goto b
	}
	if b == 128 {
		goto a
	}
	if b == 255 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32((i+1)&255) < 130 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if !(10 <= uint32((j-48)&255)) {
		return 4
	}
a:
	return -1
f:
	return 2
g:
	g = -1
	goto h
}
func Fn27292(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, b, d, z, A, B, e, C, c int32
	if l0 == 0 {
		c = -1
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	Fn14946(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = Fn15022(m, w, 23438860)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = x
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = Fn15022(m, t, 23438748)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = u
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = Fn15022(m, q, 23438412)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = r
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = Fn15022(m, n, 23438300)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = o
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = Fn15022(m, j, 23438188)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = k
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = Fn15022(m, g, 23469684)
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
func Fn27462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, c, k, l, e, n, o, f, p, q, r, g, s, t int32
	var u, h, v, w, i, x, y, z, A, B int32
	d = 0
	j = m.G0
	b = j - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(d)
	c = d
	for {
		k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = l + c
		n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		f = o + c
		p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		q = k | (n ^ p)
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(q)
		r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
		g = 1
		s = int32(*(*uint8)(unsafe.Add(a, uint32(e+g))))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
		u = r | (s ^ t)
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(u)
		h = c + 2
		if h != 16 {
			c = h
			continue
		}
		break
		break
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(v)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	i = 1
	x = w - i
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(x)
	y = int32(*(*uint16)(unsafe.Add(a, _consts[207])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	A = int32(uint32(y)>>2) ^ int32(uint32(z)>>15)
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(A)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	return B - i
}
func Fn27463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, c, k, l, e, n, o, f, p, q, r, g, s, t int32
	var u, h, v, w, i, x, y, z, A, B int32
	d = 0
	j = m.G0
	b = j - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(d)
	c = d
	for {
		k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = l + c
		n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		f = o + c
		p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		q = k | (n ^ p)
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(q)
		r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
		g = 1
		s = int32(*(*uint8)(unsafe.Add(a, uint32(e+g))))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
		u = r | (s ^ t)
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(u)
		h = c + 2
		if h != 32 {
			c = h
			continue
		}
		break
		break
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(v)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	i = 1
	x = w - i
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(x)
	y = int32(*(*uint16)(unsafe.Add(a, _consts[207])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	A = int32(uint32(y)>>2) ^ int32(uint32(z)>>15)
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(A)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	return B - i
}
func Fn27542(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, g, o, b, h, p, i, j, k, q, l, r, s, t int32
	var u, v, w, f int32
	var n, x int64
	c = m.G0
	d = c + -64
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = l0
	e = c + -56
	n = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	if 18310926899920143615 <= uint64(n-67908586878892801) {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[47])) = 61
	b = 0
d:
	if b == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i <= 79 {
		goto f
	}
	k = i
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = 5
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = q<<(uint(l)%32) + r<<11 + int32(uint32(s)>>1)
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = u + (k<<9 + v<<(uint(l)%32)) + 24608
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(w)
	f = 0
a:
	m.G0 = d - -64
	return f
b:
	g = 0
	Fn27785(m, c+-24, c+-20, g, c+-16)
	a = m.M
	x = int64(*(*int32)(unsafe.Add(a, uint32(e)+36)))
	o = Fn27782(m, n+x, e)
	a = m.M
	if g <= o {
		b = e
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2162688
	h = -1
	if l2 == 0 {
		f = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[47]))
	if l2 != 0 {
		goto h
	}
i:
	f = h
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = 18
	goto i
f:
	j = 80
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = j
	goto g
}
func Fn27544(m *base.Module, l0 int32) int64 {
	a := m.M
	var u, b, v, f, g, i, j, d, c, k, l, n, w, o, p, x int32
	var y, z int32
	var A, e, B, q, r, s, C, D, E, F, G, H, I, h, t int64
	u = m.G0
	b = u - 48
	m.G0 = b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if v == 1 {
		A = *(*int64)(unsafe.Add(a, uint32(l0)+96))
		t = A
	} else {
		e = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
		f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = f & 31
		g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(g) >> 11)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = int32(uint32(f)>>9) + 80
		i = 5
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(g)>>(uint(i)%32)) & 63
		j = 1
		*(*int32)(unsafe.Add(a, uint32(b))) = g << (uint(j) % 32) & 62
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(f)>>(uint(i)%32))&15 - j
		d = m.G0
		c = d + -64
		m.G0 = c
		B = Fn27787(m, b)
		a = m.M
		k = d + -16
		l = d + -12
		n = d + -8
		Fn27785(m, k, l, d+-52, n)
		a = m.M
		w = *(*int32)(unsafe.Add(a, uint32(c)+12))
		o = *(*int32)(unsafe.Add(a, uint32(c)+52))
		p = *(*int32)(unsafe.Add(a, uint32(b)+32))
		x = *(*int32)(unsafe.Add(a, uint32(c)+48))
		if p != x {
			q = base.I64_extend_i32_s(w - o)
		} else {
			q = e
		}
		if 0 <= p {
			r = q
		} else {
			r = 0
		}
		s = B - (r + base.I64_extend_i32_s(o))
		Fn27785(m, k, l, d+-52, n)
		a = m.M
		C = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
		y = Fn27782(m, s+C, d+-48)
		a = m.M
		if 0 <= y {
			D = *(*int64)(unsafe.Add(a, uint32(c)+56))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
			E = *(*int64)(unsafe.Add(a, uint32(c)+48))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
			F = *(*int64)(unsafe.Add(a, uint32(c)+40))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
			G = *(*int64)(unsafe.Add(a, uint32(c)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
			H = *(*int64)(unsafe.Add(a, uint32(c)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
			I = *(*int64)(unsafe.Add(a, uint32(c)+16))
			*(*int64)(unsafe.Add(a, uint32(b))) = I
			h = s
		} else {
			*(*int32)(unsafe.Add(a, _consts[47])) = 61
			h = -1
		}
		m.G0 = c - -64
		z = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(z)
		*(*int64)(unsafe.Add(a, uint32(l0)+96)) = h
		t = h
	}
	m.G0 = b + 48
	return t
}
func Fn27634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, b, d, h, i, r, s, j, e, k int32
	var f, l, n, o, g, p, t int64
	q = m.G0
	c = q - 16
	m.G0 = c
	b = Fn27977(m, 64)
	a = m.M
	if b == 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967296
	h = b + 12
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(h))) = f
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	n = m.T0[l0].(func(*base.Module, int32, int32, int64, int32) int64)(m, l1, i, l, 14)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if n < 0 {
		goto c
	}
	o = n
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	s = m.G0
	j = s - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	e = c
	g = int64(1) << (uint(base.I64_extend_i32_u(int32(14))) % 64)
e:
	k = e + 4
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	p = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	if 0 <= p {
		e = k
		g = g | int64(1)<<(uint(p)%64)
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | t
f:
	m.G0 = c + 16
	return b
a:
	if l2 != 0 {
		goto g
	}
h:
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 14
	goto h
b:
	return 0
c:
	o = 63
	goto d
}
func Fn27761(m *base.Module) {
	a := m.M
	var e, p, f, b, g, h, i, j, k, q, r, s, t, c, l, u int32
	var n, o, d, v int32
	_ = t
	e = *(*int32)(unsafe.Add(a, _consts[208]))
	if e != 0 {
		goto a
	}
b:
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[209])) = uint8(v)
	return
a:
	p = *(*int32)(unsafe.Add(a, _consts[210]))
	f = e
	b = p
c:
	g = b - 1
	*(*int32)(unsafe.Add(a, _consts[210])) = g
	if 0 < b {
		goto d
	}
	n = f
e:
	o = 32
	*(*int32)(unsafe.Add(a, _consts[210])) = o
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, _consts[208])) = d
	if d != 0 {
		f = d
		b = o
		goto c
	}
	goto b
d:
	h = b
	i = g
f:
	j = *(*int32)(unsafe.Add(a, _consts[208]))
	k = 2
	q = *(*int32)(unsafe.Add(a, uint32(j+i<<(uint(k)%32)+132)))
	r = *(*int32)(unsafe.Add(a, uint32(j+h<<(uint(k)%32))))
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	t = 25709204
	c = *(*int32)(unsafe.Add(a, _consts[210]))
	l = c - 1
	*(*int32)(unsafe.Add(a, _consts[210])) = l
	if 0 < c {
		h = c
		i = l
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[208]))
	n = u
	goto e
g:
	return
}
func Fn27885(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, k, b, l, p, q, g, r, s, d, t int32
	var n, u, c, H, e, v, I, J, K, L, w, N, O, P, h, x int32
	var i, y, Q, R, S, T, U, z, f, A, V, j, o, W, X, Y int32
	_ = O
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if D < 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	F = 25709512
	G = *(*int32)(unsafe.Add(a, _consts[194]))
	if G != F {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, _consts[195]))
	if E&-1073741825 == k {
		i = 0
		goto b
	}
	b = l0 + 68
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto h
	}
	p = k
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = 1
	if l == 0 {
		i = q
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	r = k | 1073741824
	if g != 0 {
		goto j
	}
	s = r
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if g == 0 {
		i = q
		goto b
	}
	d = g
l:
	if d&1073741824 == 0 {
		goto m
	}
	c = d
n:
	H = m.G0
	e = H - 16
	m.G0 = e
	v = -100
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	w = v + 4
	if w != 0 {
		v = w
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N != c {
		goto a
	}
p:
	O = Fn27966(m, b, c, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P == c {
		goto p
	}
a:
	m.G0 = e + 16
q:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto r
	}
	x = r
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if h != 0 {
		d = h
		goto l
	}
	i = 1
b:
	y = i
t:
	Q = Fn27888(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if base.B2i32(y == 0) == 0 {
		goto u
	}
v:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if V&1 == 0 {
		goto w
	}
x:
	Y = m.G0
	m.G0 = Y + 32
	return Q | T
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	y = 0
	goto t
f:
	Fn27768(m)
	a = m.M
	goto g
h:
	p = l
	goto i
j:
	s = g
	goto k
m:
	t = d | 1073741824
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == n {
		goto y
	}
	u = n
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if d != n {
		goto q
	}
	c = t
	goto n
y:
	u = t
	goto z
r:
	x = h
	goto s
c:
	return 0
u:
	z = l0 + 68
A:
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	if f != f {
		goto B
	}
	A = 0
C:
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if f != f {
		goto A
	}
	goto v
B:
	A = f
	goto C
w:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o != 0 {
		goto D
	}
E:
	if j != 0 {
		goto F
	}
G:
	W = *(*int32)(unsafe.Add(a, _consts[211]))
	if l0 == W {
		goto H
	}
I:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn27978(m, X)
	a = m.M
	Fn27978(m, l0)
	a = m.M
	goto x
D:
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = j
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = o
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[211])) = j
	goto I
}
