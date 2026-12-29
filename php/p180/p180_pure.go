//go:build !arm64 && !amd64

package p180

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p179"
	"math"
	"unsafe"
)

func Fn87(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn11590(m, l0, l1)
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
	Fn11878(m, B, 8491920, 0)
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
	Fn343(m, c, E)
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
	Fn343(m, b, I)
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
func Fn122(m *base.Module) int32 {
	a := m.M
	var l, d, e, u, f, b, v, n, w, o, g, h, x, i, y, p int32
	var j, k, q, z, A, c, r, s, t, B, C, D int32
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if l == 0 {
		goto e
	}
	d = l
f:
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	if f == 0 {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A != 0 {
		c = f
		goto b
	}
a:
	c = 9127308
b:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if r != 0 {
		goto j
	}
	s = 9749860
k:
	t = Fn123(m, c, s)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
d:
	return t
e:
	d = 9749860
	goto f
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if u != 0 {
		c = e
		goto b
	}
	goto h
i:
	b = Fn11258(m, 25636068, 8817521, 14)
	a = m.M
	if b == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if v != 6 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if w == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o != 0 {
		goto m
	}
n:
	q = 0
o:
	if q == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	c = z + 16
	goto b
m:
	g = 0
	h = o - 1
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = int32(uint32(g+h) >> 1)
	y = *(*int32)(unsafe.Add(a, uint32(x+i<<3)))
	p = Fn338(m, n+16, y)
	a = m.M
	if p < 0 {
		goto q
	}
	if p == 0 {
		goto r
	}
	j = i + 1
	k = h
s:
	if j <= k {
		g = j
		h = k
		goto p
	}
	goto n
q:
	j = g
	k = i - 1
	goto s
r:
	q = 1
	goto o
j:
	s = r
	goto k
c:
	return 0
l:
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn11878(m, C, 8685272, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn151(m *base.Module, l0 int32) {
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
	Fn11878(m, o, 8583756, b)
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
	Fn11878(m, g, 8583862, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn11878(m, g, 8583985, b+32)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
}
func Fn206(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn11258(m, f, 8809347, 13)
	a = m.M
	if c == 0 {
		goto a
	}
	d = Fn11258(m, f, 8817630, 8)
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
	t = Fn28022(m, e+16)
	a = m.M
	if s != t {
		goto a
	}
	u = Fn203(m, b-24, e, 0)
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
	Fn11878(m, g, 8491725, g)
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
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
b:
	return
}
func Fn253(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, c, k, l, n, o, b, g, p, q, r, e, h, s, i int32
	var t, u, v, j, w int32
	_ = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(f-24)))
	c = l0 + 72
	Fn11805(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f-28)))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, _consts[6]))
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
	p = Fn9574(m, c, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = r - 8
	h = Fn324(m)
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
	t = Fn9499(m, i)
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
func Fn383(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, n, e, o, f, g, p, h, i, j, k, q, r, s, t int32
	var u, v, l, w, b, x int32
	c = 0
	d = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != d {
		goto d
	}
	f = l0 + 48
	g = 9
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == g {
		goto e
	}
	h = g
	i = f
	j = 14
	k = 1
f:
	Fn9530(m, h, k, 0, j, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
e:
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = Fn11511(m, f, 8435396, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if u != 0 {
		goto g
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, _consts[8])) = l
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, _consts[9])) = w
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, _consts[10])) = b
	if l&65280 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
b:
	return
d:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		h = d
		i = c
		j = c
		k = 0
		goto f
	}
a:
	return
g:
	Fn11805(m, 25528256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn389(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, b, n, o, p, c, q, r int32
	var s, t, u int32
	_ = e
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = Fn9574(m, l0, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn9600(m, l0, 8714586, 5, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn9600(m, l0, 8867211, 4, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn9600(m, l0, 8674286, 6, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn9602(m, l0, 8849590, 7, o)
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
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn9602(m, l0, 8834400, 4, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn9600(m, l0, 8819256, 4, t)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return
	}
a:
	return
c:
	Fn9603(m, l0, 8849590, 7, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	Fn9603(m, l0, 8834400, 4, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn397(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9443(m, b)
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
	d = Fn9463(m)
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
func Fn411(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn15676(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 6 {
		goto c
	}
d:
	q = Fn16467(m, l0, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if 0 < q {
		c = d
		goto b
	}
	f = Fn15016(m)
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
	Fn8929(m, k, 2, 8736733, k)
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
	o = Fn15676(m, l1)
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
	g = *(*int32)(unsafe.Add(a, _consts[13]))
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
	j = Fn15016(m)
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
	h = Fn9519(m, 1, 72)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = h
	b = h
	goto h
j:
	w = base.I32_rem_s(base.I32_extend8_s(e+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto k
}
func Fn513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn8929(m, 0, f, 8882493, b)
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
	*(*int32)(unsafe.Add(a, _consts[14])) = p
	c = 0
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if l^1953723747|(n^28015) != 0 {
		goto a
	}
	g = 25528416
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l1+19)))
	if j^1634100580|(k^1953264993) != 0 {
		goto a
	}
	g = 25528412
	goto c
f:
	f = 2
	goto g
h:
	return 0
}
func Fn699(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, i, j, k, d, l, e, n, o, p, f, g, q, r int32
	var s, t, u int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	j = Fn9565(m, i, 9053415, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = c - 72
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c-68)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = 0
	g = Fn19975(m, o, p+16, f, f, b+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	e = 0
	Fn11878(m, e, 8916504, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn697(m, d, g, 8580673, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn19931(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn705(m *base.Module, l0 int32, l1 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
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
	f = 0
	Fn11878(m, f, 8916504, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
d:
	g = Fn19995(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = Fn28022(m, g)
	a = m.M
	c = Fn9490(m, b&-8+24)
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
func Fn773(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn9565(m, l, 8990904, b)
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
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	if e == 0 {
		goto f
	}
	g = e
g:
	h = 0
	c = Fn817(m, h, q, 8992232, d, h, g)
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
	f = Fn9271(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = f
	g = f
	goto g
h:
	t = Fn9256(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn9235(m, c, 3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	i = 4
	goto i
}
func Fn961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1019(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, E, F, p, G, i, H, q, j, r, I, J, s, t, b, K int32
	var c, u, L, v, N, w, x, k, d, l, f, y, n, z, A, g int32
	var h, B, C, O, P, D, o int32
	if l0 != 0 {
		goto d
	}
e:
	i = 0
f:
	if i != 0 {
		goto g
	}
	q = 9070486
	j = *(*int32)(unsafe.Add(a, _consts[16]))
	r = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if r == 0 {
		o = q
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)+16))
	s = 0
	t = r
	b = J
h:
	if I&4 != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = K
	u = b + 24
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if L == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if N != 4 {
		goto a
	}
	w = 9006535
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if x == 0 {
		goto k
	}
	k = c + 17
	d = w
	l = 7
	f = x
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != y {
		g = d
		h = f
		goto b
	}
	if y == 0 {
		g = d
		h = f
		goto b
	}
	if l == 0 {
		g = d
		h = f
		goto b
	}
	n = 1
	z = d + n
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if A != 0 {
		k = k + n
		d = z
		l = l - n
		f = A
		goto l
	}
	g = z
	h = 0
b:
	B = g
	C = h
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if C-O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if P == l0 {
		goto n
	}
a:
	D = t - 1
	if D != 0 {
		s = c
		t = D
		b = u
		goto h
	}
	o = q
c:
	return o
d:
	e = 23799168
o:
	E = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if E != l0 {
		goto p
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	if F&1 == 0 {
		i = e
		goto f
	}
p:
	p = e + 16
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if G != 0 {
		e = p
		goto o
	}
	goto e
g:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	return H
n:
	o = c + 24
	goto c
i:
	c = s
	u = b + 16
	goto j
k:
	B = w
	C = 0
	goto m
}
func Fn1029(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, n, v, c, w, d, b, x, h, e, y, o, z, i, j, p int32
	var q, r, f, s, g, t, A, k, B, C, l, D, E, F int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[17]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, E+16, 0, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if y&1 != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	k = A
c:
	B = *(*int32)(unsafe.Add(a, uint32(k-52)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	return
k:
	C = *(*int32)(unsafe.Add(a, _consts[17]))
	l = C
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = z
	j = o - 1
m:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto m
	}
	g = q
	goto b
l:
	t = 0
	goto j
g:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
}
func Fn1053(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, n, w, c, x, d, b, y, h, e, z, o, A, i, j, p int32
	var q, r, f, s, g, t, B, k, u, C, D, l, E, F, G int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[18]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, F+16, 0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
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
	u = 4
	C = *(*int32)(unsafe.Add(a, uint32(k-u)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	return
k:
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	l = D
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = A
	j = o - 1
m:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto m
	}
	g = q
	goto b
l:
	t = 0
	goto j
g:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
}
func Fn1064(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, n, w, c, x, d, b, y, h, e, z, o, A, i, j, p int32
	var q, r, f, s, g, t, B, k, u, C, D, l, E, F, G int32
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
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, F+16, 0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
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
	u = 4
	C = *(*int32)(unsafe.Add(a, uint32(k-u)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	return
k:
	D = *(*int32)(unsafe.Add(a, _consts[19]))
	l = D
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = A
	j = o - 1
m:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto m
	}
	g = q
	goto b
l:
	t = 0
	goto j
g:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
}
func Fn1081(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn1366(m, b, 0)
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
	Fn1206(m, 11, 1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return -1
	}
c:
	return 0
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = Fn28022(m, j)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
func Fn1110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, e, g, n, d, o, f, b, c, p, h, i int32
	j = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if j != 0 {
		goto c
	}
	Fn11872(m, 8192, 8913002, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn1206(m, 11, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return -1
e:
	b = Fn28022(m, f)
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
func Fn1153(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn400(m, e)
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
	t = Fn400(m, h)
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
	w = Fn400(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l1
	goto l
}
func Fn1226(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, c, d, e, n, o, p, f, q, r, g, s int32
	var t, u, v, h int32
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	k = Fn9565(m, j, 8580701, b+16)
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
	g = Fn1223(m, d, f, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c-12)))
	u = Fn1227(m, f, g, t)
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
	Fn11878(m, 0, 9036108, b)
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
func Fn1277(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn12523(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	b = Fn28022(m, e)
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
	i = c + 16
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b+i))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	s = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn1206(m, 11, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = -1
		goto c
	}
a:
	return 0
f:
	Fn1206(m, 11, 1)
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
func Fn1300(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, f, c, g, p, d, q, e, r, s, t int32
	var u, v, h, w, i, x, y, z, A, B int32
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9165880
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	l = Fn9565(m, k, 8624219, b)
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
	g = Fn2994(m, 20866448, o, f)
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
	e = Fn1568(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	Fn1206(m, 11, 1)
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
	Fn9538(m, 1, 8762934, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = Fn12689(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = t
	v = *(*int32)(unsafe.Add(a, _consts[23]))
	h = Fn1545(m, l1, v, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 9928960
	x = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(x)
	y = Fn1571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	goto b
}
func Fn1347(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, b, i, f, j, c, k, l, n, g, o, p, d int32
	var q, r, s int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[24]))
	b = Fn9467(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 120259084288
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(f)
	q = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	j = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	c = Fn1348(m, l0, f, b)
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
	Fn9443(m, b)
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
func Fn1389(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn12539(m, o, b)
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
	Fn1206(m, 11, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = -1
		goto c
	}
a:
	return 0
f:
	c = Fn28022(m, e)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
	s = *(*int32)(unsafe.Add(a, _consts[22]))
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
func Fn1513(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, d, h, b, i, f, k, l, c, n, o, p, q, j, r, g int32
	var s, t, u, v, w, x int32
	var y int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h != 0 {
		goto d
	}
	b = 9909848
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i == 0 {
		goto f
	}
	c = i
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(b)+7))
	*(*int32)(unsafe.Add(a, uint32(c)+7)) = p
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != 0 {
		goto h
	}
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
b:
	return
d:
	b = h
	goto e
f:
	f = Fn9463(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, _consts[29]))
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
		y = *(*int64)(unsafe.Add(a, _consts[30]))
		*(*int64)(unsafe.Add(a, uint32(f))) = y
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
		c = f
		goto g
	}
a:
	return
h:
	j = Fn9467(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	g = 0
	Fn11260(m, j, g, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11328(m, t, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn1542(m, d, b+28)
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
	Fn11878(m, e, 8480563, b)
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
	Fn1451(m, q, r, 0, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = l3
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483647
	Fn11882(m, 8959838, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn1627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, i, j, k, l, e, d, n, f, o, p, q, r, s, t int32
	var u, v, w, g, x, y, b int32
	c = -1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn12685(m, l0, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		b = c
		goto b
	}
	k = Fn12653(m, l0, 2, 9285711)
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
	x = Fn12653(m, l0, 1, 9287909)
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
	q = Fn12653(m, l0, 1, 9273732)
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
	t = Fn1626(m, l0, s, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		b = c
		goto b
	}
	v = Fn12653(m, l0, 1, 9158226)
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
	o = Fn1626(m, l0, f, 1)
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
func Fn1840(m *base.Module, l0 int32) int32 {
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
	p = Fn28008(m, 9159616, d, 17)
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
func Fn1859(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, n, w, c, x, d, b, y, h, e, z, o, A, i, j, p int32
	var q, r, f, s, g, t, B, k, C, D, u, E, l, F, G, H int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[31]))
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
	Fn9530(m, 3, 1, G+16, 0, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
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
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[32])))
	if D != 0 {
		goto l
	}
	u = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	return
k:
	E = *(*int32)(unsafe.Add(a, _consts[31]))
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
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
}
func Fn1861(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, n, w, c, x, d, b, y, h, e, z, o, A, i, j, p int32
	var q, r, f, s, g, t, B, k, C, D, E, u, F, l, G, H int32
	var I int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[31]))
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
	Fn9530(m, 3, 1, H+16, 0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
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
	D = Fn2144(m, C)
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
	F = *(*int32)(unsafe.Add(a, _consts[31]))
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
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
}
func Fn2032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, g, d, e, h, i, j int32
	c = Fn9502(m, 36)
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
	b = Fn9502(m, 24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	Fn9443(m, c)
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
	e = Fn9502(m, l0)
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
	Fn9443(m, b)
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
func Fn2116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, j, b, d, e, k, h, f, c, i int32
	g = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = l4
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
func Fn2219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, n, f, g, c, h, o int32
	var i, j, k, l int64
	if l1 != 0 {
		goto b
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	return
b:
	b = Fn11258(m, l1, 8934631, 4)
	a = m.M
	if b == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d == 10 {
		goto c
	}
	f = b
	g = d
d:
	if g&255 == 4 {
		goto e
	}
	h = 0
	Fn8929(m, h, 8192, 9213121, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	f = e + 8
	g = n
	goto d
e:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto a
f:
	return
}
func Fn2329(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, e, c, d, o, f, p, q, r int32
	var s int32
	_ = r
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = Fn11261(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	n = *(*int32)(unsafe.Add(a, uint32(j-16)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	c = Fn28022(m, e)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto c
	}
d:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn11300(m, q, 8635665, 4, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
b:
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto e
	}
a:
	return
c:
	base.MemoryCopy(m, f, e, c)
	goto d
}
func Fn2364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, c, i, j, b, f, k, g, l, d, n, o, s, t, u, v int32
	var w, x, y, z, p, h, A, B, C, q, D, e int32
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j != 0 {
		goto f
	}
g:
	if l5 != 0 {
		goto h
	}
c:
	q = 2
	if l4 == 0 {
		e = q
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = D
	e = q
b:
	m.G0 = c + 16
	return e
f:
	b = j
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	d = g
d:
	if d == 0 {
		goto k
	}
	o = d
l:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	s = *(*int32)(unsafe.Add(a, _consts[34]))
	if s != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	w = Fn2365(m, i, l0, l3, t, u, c+12, v&1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	Fn9152(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	goto b
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	d = k
	goto d
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		goto m
	}
	o = n
	goto l
e:
	Fn9152(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p != 0 {
		b = p
		goto i
	}
	goto g
a:
	return 0
h:
	h = 0
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	B = Fn2365(m, i, l0, l3, h, h, c+12, A&1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		e = h
		goto b
	}
	goto c
	goto c
}
func Fn2495(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, b, i, j, k, l, e, n, o, p, f, q, d, g, r int32
	var s, t, u, v int32
	c = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn2376(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 31
	if k == 8 {
		goto c
	}
	e = 0
d:
	n = Fn9566(m, j, e, 8994828, b)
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
	Fn2376(m, f-32)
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
	Fn11878(m, g, 8598238, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2500(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, h, b, i, j, k, l, e, n, o, p, c, q, r, f, s int32
	var g int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2376(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	n = Fn9566(m, j, e, 9069318, b)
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
	Fn2376(m, c-32)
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
	Fn11878(m, f, 8598238, f)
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
func Fn2582(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, p, c, d, q, f, r, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	Fn2376(m, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	e = Fn24785(m, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[36])) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < o {
		goto c
	}
	c = Fn28022(m, e)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(r)
	g = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
g:
	m.G0 = b + 16
	return
a:
	return
b:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto g
c:
	Fn2377(m, 0, 8670549)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 2
	goto f
d:
	base.MemoryCopy(m, f, e, c)
	goto e
}
func Fn2690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, b, i, j, k, l, d, n, o, p, e, f, q, r, g int32
	var s, t, u, v int32
	c = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn2376(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if k == 8 {
		goto c
	}
	d = 0
d:
	n = Fn9566(m, j, d, 8556841, b)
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2691(m, f, t, u, l1)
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
	Fn11878(m, g, 8598378, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, c, f, q, d, g, r, s, t, u, v, h int32
	var w, i, e, x, y, z, A, j, k, B, C int32
	_ = B
	l = m.G0
	b = l + -64
	m.G0 = b
	Fn2376(m, 0)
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
	Fn2376(m, f)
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
	h = Fn26707(m, b, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = c - 36
	e = Fn2396(m, h, i)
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
	B = Fn26714(m, h)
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
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	g = 0
	Fn11878(m, g, 8586591, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn2382(m, f, y, 8758196)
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
func Fn3050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, e, l, n, o, c, p, q, f, r, s, d, b, t, u int32
	var v, w, x, g, y, h, i, z, A, B int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if j != 10 {
		c = l1
		goto b
	}
	Fn3072(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = Fn3071(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+52))
	return base.B2i32(o != 0)
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+51)))
	if q != 1 {
		d = c
		goto c
	}
	f = Fn3051(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto c
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
a:
	return 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 1 {
		goto d
	}
	h = b - 12
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	return 1
e:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if u != 28 {
		goto f
	}
	g = b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g - 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 2106
	return 1
f:
	v = Fn3051(m, l0, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = x
	goto g
}
func Fn3091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, e, f, g, d, h, i, j, k int32
	b = l2 + 1
	if uint32(l3) <= uint32(b) {
		goto b
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((c-48)&255) <= 9 {
		goto c
	}
	if c != 46 {
		goto a
	}
	d = l2 + 2
	if uint32(l3) <= uint32(d) {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 9 < uint32((h-48)&255) {
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(i)
	j = Fn3092(m, l0, l1, b, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	return j
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 43
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	return b
c:
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(e)
	f = Fn3092(m, l0, l1, b, l3)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
e:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 43
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 43
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	return b
}
func Fn3368(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, n, o, p, q, i, b, j, r, s, k, t, e, l int32
	var d int32
	var c int64
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+128)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, _consts[38]))
	h = g + f
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if uint32(o) < uint32(h) {
		goto c
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+128)) = uint8(q)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if i != 0 {
		d = i
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if k != 0 {
		d = e
		goto a
	}
	if e != 0 {
		d = e
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = l
	d = l
a:
	return d
b:
	return 0
}
func Fn3386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[39]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[39]))))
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
	Fn3358(m, l, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, v, l1, 19)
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
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 20863200
	return o + 1
}
func Fn3387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[39]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[39]))))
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
	Fn3358(m, l, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, v, l1, 19)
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
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 20863560
	return o + 1
}
func Fn3403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, f, n, b, g, h, d, i, c, o, e, p int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[40])))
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
	c = Fn3535(m, d, i)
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
func Fn3408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, f, n, b, g, h, d, i, c, o, e, p int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[40])))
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
	c = Fn3535(m, d, i)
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
func Fn3420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, f, n, b, g, h, d, i, c, o, e, p int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[40])))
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
	c = Fn3535(m, d, i)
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
func Fn3586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = 24
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = a + 4096
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = a
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = a
	e = Fn3545(m, l0, n, o, 2638, a)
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
	i = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	if a != i {
		goto f
	}
b:
	m.G0 = a + 4112
	return h
c:
	k = Fn3587(m, l1, l2)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
d:
	c = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	d = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	if uint32(d) < uint32(c) {
		goto g
	}
	g = c
h:
	r = Fn8210(m, d, g-d, l2)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
	goto e
g:
	f = c - 1
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = f
	g = f
	goto h
f:
	t = Fn3537(m, i)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3797(m *base.Module, l0 int32) int32 {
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
func Fn4085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, o, c, p, h, q, b, r, i, s, t, j, u, v, w int32
	var d, e, x, y, k, l, f, z int32
	g = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < g {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto f
	}
g:
	if l2 != 0 {
		l = -1
		goto b
	}
	h = 0
	Fn11878(m, h, 8479556, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = -1
c:
	z = m.G0
	m.G0 = z + 32
	return f
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = l
	goto c
h:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i != 0 {
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	f = 0
	goto c
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(p) {
		goto h
	}
	goto g
a:
	return 0
j:
	v = Fn11261(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	d = j
	e = 0
k:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9585(m, l1, e, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = e + 1
	if i != k {
		d = d + 4
		e = k
		goto k
	}
	l = g
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	j = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	goto d
	goto d
}
func Fn4160(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, b, q, c, d, r, e, f, g, j, k, l, h, n, i int32
	var s, t, u, v, w, x, y, z int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, _consts[45]))
	if b == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if q == 0 {
		goto b
	}
	c = Fn28022(m, b)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[46]))
	if d == 0 {
		goto c
	}
	r = Fn28022(m, d)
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
	Fn11872(m, 2, 8776255, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
a:
	return
b:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if t != 1 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if u&1 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[49]))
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
	Fn4234(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn4242(m, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn4233(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn4215(m *base.Module, l0 int32) {
	a := m.M
	var n, o, p, c, q, r, s, d, e, t, H, u, I, v, f, w int32
	var g, J, K, b, x, y, L, z, A, B, h, i, C, N, D, O int32
	var E, j, F, k, P, Q, l, R, S, G, T int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Q = *(*int32)(unsafe.Add(a, _consts[51]))
	l = Fn11312(m, Q, l0)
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
	G = Fn11886(m)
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[52]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[52]))))
	if u == v {
		goto n
	}
	g = u - v
d:
	if g == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[50]))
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[52]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[52]))))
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
func Fn4242(m *base.Module, l0 int32) {
	a := m.M
	var i, d, j, k, e, l, n, o, b, p, q, r, s, c, t, u int32
	var f int32
	var g, v, w, x, h int64
	_ = t
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+81)))
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[53]))
	if e != 0 {
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	Fn4144(m, 4, 8572555, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	q = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(p)
	r = *(*int32)(unsafe.Add(a, _consts[55]))
	if r != 0 {
		goto e
	}
	h = 0
	f = b
f:
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = h
a:
	m.G0 = d + 16
	return
b:
	m.T0[e].(func(*base.Module, int32))(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
d:
	return
e:
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	g = 1000000000
	t = Fn27780(m, 0, g, c+8)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(c)+8))
	w = base.I64_div_u_s(v, g)
	m.G0 = c + 16
	x = int64(*(*int32)(unsafe.Add(a, _consts[55])))
	u = *(*int32)(unsafe.Add(a, _consts[49]))
	h = w + x
	f = u
	goto f
}
func Fn4267(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, d, c, i, j, e, k, l, n, b, o, p, q, r, s int32
	var f, t int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[56]))
	if d != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[59]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	f = r
f:
	t = m.G0
	m.G0 = t + 32
	return f
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(a, _consts[57]))
	if c == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k == 1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[58]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != n {
		goto a
	}
h:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if o&64 == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	f = 0
	goto f
a:
	*(*int64)(unsafe.Add(a, _consts[58])) = 0
	goto d
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if i != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[58]))
	if j == 0 {
		goto h
	}
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
	goto j
e:
	return 0
}
func Fn4310(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, c, g, d, e, h, i int32
	var j, k, l, n, o int64
	b = *(*int32)(unsafe.Add(a, _consts[60]))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[60])) = f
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
	g = *(*int32)(unsafe.Add(a, _consts[61]))
	if g == c {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[62]))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
c:
	e = 1
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(e)
	*(*int32)(unsafe.Add(a, _consts[62])) = b
	h = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if h != e {
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(i)
a:
	return
b:
	*(*int32)(unsafe.Add(a, _consts[61])) = b
	goto c
}
func Fn4359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, d, k, l, e, n, o, p, c, q, r, f, g, s int32
	var h, t, u, v, w int32
	var x int64
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	d = 25639280
	k = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[67])) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if l != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if g == 0 {
		goto a
	}
	m.T0[g].(func(*base.Module, int32, int32))(m, b, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	t = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (t - h) >> 4
	u = Fn11544(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = m.G0
	m.G0 = w + 32
	return u
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = *(*int32)(unsafe.Add(a, _consts[67]))
	n = *(*int32)(unsafe.Add(a, _consts[68]))
	if e == n {
		goto f
	}
	c = e
g:
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	r = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = r + 16
	goto e
f:
	Fn11225(m, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[67]))
		c = p
		goto g
	}
b:
	return 0
}
func Fn4411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn11650(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	e = Fn4406(m, l0, b, l2, 0, l3)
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
	Fn9443(m, b)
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
	Fn11878(m, f, 8480532, f)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
a:
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Fn4406(m, l0, n, l2, 0, l3)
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
	Fn4373(m, g, l3, d, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return l3
f:
	return 0
}
func Fn4447(m *base.Module, l0 int32) int32 {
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
	Fn4363(m, l0, z)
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
	Fn4428(m, u, l0, 8977052, 142)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
}
func Fn4486(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, q, j, b, f, r, g, h, s, c, k, t, l, u, v, n int32
	var d, o, w, x, y, e, z, p, A int32
	i = Fn4485(m, 9027670, l0)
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
	Fn11507(m, l)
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
func Fn4837(m *base.Module, l0 int32) {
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
	Q = Fn11775(m, i+16, ak)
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
func Fn4861(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, i, j, d, k, e, f, g, l int32
	var n, b, h, o int64
	c = 0
	base.MemoryFill(m, l2, c, int32(144))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+106)))
	if i&8 == c {
		n = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
		*(*int64)(unsafe.Add(a, uint32(l2)+48)) = n
		j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		d = j&511 | 32768
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = d
		f = d
		g = l1 + 4
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		e = k&511 | 16384
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = e
		f = e
		g = l1 + 4
	}
	b = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = b
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = b
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	if l&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = f & 65389
	} else {
	}
	h = -1
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l2))) = 12
	o = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+104)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = -1
	return
}
func Fn4911(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, d, e, l, b, n, c, o, p, h, q, r, f, g, s int32
	var t, i, u int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	d = 0
	e = Fn12062(m, d, d)
	a = m.M
	if e < d {
		goto d
	}
	b = Fn9490(m, e<<2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn12062(m, e, b)
	a = m.M
	if c < 0 {
		goto e
	}
	h = Fn11264(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	Fn11270(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
b:
	Fn9443(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
c:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[70])) = l
	return
e:
	o = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[70])) = o
	Fn9443(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	f = 0
	g = b
g:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn9585(m, l1, f, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = f + 1
	if c != i {
		f = i
		g = g + 4
		goto g
	}
	goto b
	goto b
}
func Fn4921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, c, n, e, f, o, p, g, h, q, r, s, t int32
	var u, i, v, w, x, d int32
	_ = v
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	l = *(*int32)(unsafe.Add(a, _consts[72]))
	c = Fn11512(m, l0, 8702188, k, l)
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
	o = Fn9143(m, c, e, f, f)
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
	q = Fn9143(m, c, g, h, h)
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
	Fn8929(m, 0, 2, 9265491, b)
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
	v = Fn9143(m, c, i, b+12, 0)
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
func Fn4947(m *base.Module, l0 int32, l1 int32) int32 {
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
	av = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[73]))))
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
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[74]))))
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
func Fn5481(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var q, a, i, j, c, e, k, l, r, f, s, t, d, n, g, o int32
	var p, u, h, v int32
	q = m.G0
	a = q - 32
	m.G0 = a
	i = a + 31
	if l1 < 0 {
		j = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+31)) = uint8(j)
		c = j - l1
		e = a + 30
		for {
			k = 10
			l = base.I32_div_u_s(c, k)
			r = c - l*k | 48
			*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(r)
			f = e - 1
			if 9 < uint32(c) {
				c = l
				e = f
				continue
			}
			break
			break
		}
		s = 45
		*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(s)
		h = f
	} else {
		t = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+31)) = uint8(t)
		d = l1
		n = i
		for {
			g = n - 1
			o = 10
			p = base.I32_div_u_s(d, o)
			u = d - p*o | 48
			*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(u)
			if 9 < uint32(d) {
				d = p
				n = g
				continue
			}
			break
			break
		}
		h = g
	}
	Fn5446(m, l0, h, i-h)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		return
	}
	m.G0 = a + 32
	return
}
func Fn5838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, d, b, e, g, i, j, k, l, n, o, p, q, r, s int32
	var h, t, u, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = c - 1360
	d = c - 83312
	b = c - 83296
	e = 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+69)))
	if j != 1 {
		goto a
	}
	k = Fn5914(m, d, e, 9352105, 17, 43)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+69)) = uint8(s)
a:
	h = e + 1
	if h != 16384 {
		b = b + 4
		e = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t)+120)))
	if u != 1 {
		goto f
	}
	Fn9593(m, f, 1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return
	}
b:
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n)+120)))
	if o != 1 {
		goto g
	}
	Fn9593(m, f, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn5986(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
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
	d = Fn5463(m, l0, b+12)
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
	Fn5464(m, l0, d, q, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = t
	goto h
}
func Fn6008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, b, g, h, F, G, H, n, I, J, o, K, d, c, i, p int32
	var q, r, L, s, t, u, v, w, j, x, y, z, A, N, B, k int32
	var l, C, O, P, Q, R, D, e, f int32
	_, _ = O, Q
	E = m.G0
	b = E - 4112
	m.G0 = b
	g = -1
	h = 2
	F = Fn5449(m, l2, b+16, 4095, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 0 {
		e = g
		f = h
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch H - 42 {
	case 0:
		goto f
	default:
		e = g
		f = h
	case 3:
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	m.G0 = b + 4112
	return e
a:
	return 0
f:
	o = Fn11261(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = b + 16 | 1
c:
	c = d + 1
	i = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	p = i & 255
	if p == 32 {
		d = c
		goto c
	}
	if 4294967290 < uint32(i-14) {
		d = c
		goto c
	}
	q = 1
	switch p - 43 {
	case 0:
		r = q
		goto d
	default:
	case 2:
		goto h
	}
	s = c - 1
	t = i
	u = q
i:
	v = 0
	w = t - 48
	if uint32(w) <= 9 {
		goto j
	}
	k = v
k:
	if u != 0 {
		goto l
	}
	l = k
m:
	if 0 < l {
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	e = 0
	f = 775
	goto b
g:
	n = 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5450(m, l2, b+16|n, I-n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = g
	f = h
	goto b
d:
	L = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	s = c
	t = L
	u = r
	goto i
h:
	r = 0
	goto d
j:
	j = s + 1
	x = w
	y = v
o:
	z = 10
	A = y*z - x
	N = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	B = N - 48
	if uint32(B) < uint32(z) {
		j = j + 1
		x = B
		y = A
		goto o
	}
	k = A
	goto k
l:
	l = 0 - k
	goto m
n:
	C = l
p:
	O = Fn5492(m, l0, l1, l2, l3, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn11308(m, o, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	D = C - 1
	if D != 0 {
		C = D
		goto p
	}
	goto e
	goto e
}
func Fn6238(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, e, f, l, n, g, o, d, b, c, p, h, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if d == 0 {
		goto d
	}
	b = Fn28022(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(q)
g:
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
	f = *(*int32)(unsafe.Add(a, _consts[21]))
	if f != 0 {
		goto h
	}
i:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if l == n {
		goto g
	}
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
e:
	base.MemoryCopy(m, h, d, b)
	goto f
}
func Fn6281(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, b, n, f, o, p, q, g, h, d, e, r, i, c int32
	var s, t int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l-32)))
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch n {
	case 0, 3:
		goto a
	default:
	}
	p = *(*int32)(unsafe.Add(a, _consts[76]))
	if b != p {
		goto c
	}
	g = l0
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if h != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
b:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
g:
	return
a:
	f = 0
	Fn11878(m, f, 8908910, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	return
h:
	c = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+180))
	g = q
	goto d
e:
	d = h
j:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != 0 {
		goto k
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if i != 0 {
		d = i
		goto j
	}
	goto f
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != 1 {
		goto h
	}
	goto l
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6412(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, c, d, e, o, f, g, p, h, q, i, r int32
	var s, t, u int32
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	l = Fn9565(m, k, 8514543, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c-68)))
	if d == 0 {
		goto c
	}
	f = c - 60
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto d
	}
	i = g
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = Fn13250(m, i, r, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	e = 0
	Fn11878(m, e, 8895068, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Fn13253(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	i = h
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6498(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, p, q, r, s int32
	var t, d int32
	_ = q
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9565(m, f, 8580701, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != 32 {
		goto d
	}
	c = Fn9468(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn27510(m, c+16, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&64 != 0 {
		goto e
	}
	d = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
b:
	m.G0 = b + 16
	return
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn6481(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn9541(m, l, 1, 8748313, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	d = 6
	goto f
}
func Fn6642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, f, p, q, r, c, s, g, h, i, t, e int32
	var j, u, d, v int32
	var w int64
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	n = Fn9565(m, l, 8389974, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn6643(m, f-56, q, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == l1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g&65280 == 0 {
		d = c
		goto c
	}
	if g&255 == 10 {
		goto d
	}
	e = c
e:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	d = e
c:
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = b + 16
	return
a:
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if t == 0 {
		d = i
		goto c
	}
	e = i
	goto e
}
func Fn6648(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, c, e, f, d, g, h, i, o, p, q, r int32
	var s, t int32
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	l = Fn9565(m, k, 8389974, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(c-32)))
	if e&33554432 != 0 {
		goto d
	}
	h = c
	i = e
e:
	if i&16777216 == 0 {
		goto f
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11878(m, 0, 8945992, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	f = c
g:
	d = *(*int32)(unsafe.Add(a, uint32(f-56)))
	g = *(*int32)(unsafe.Add(a, uint32(d-32)))
	if g&33554432 != 0 {
		f = d
		goto g
	}
	h = d
	i = g
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn6645(m, 1, c, 0, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h-48))))
	if o != 8 {
		goto h
	}
	goto c
	goto c
}
func Fn6654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, b, j, d, k, l, e, f, n, o, g, h, p, q int32
	c = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	j = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	k = Fn9565(m, d, 9127002, b)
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
	Fn6655(m, l0+16, e-56, p, h, base.B2i32(g == 1))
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
func Fn6728(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn6726(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	e = 0
	Fn6729(m, e, d, e, e, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
c:
	Fn9528(m)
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
	j = Fn6726(m, d)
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
func Fn6791(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn11261(m)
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
	Fn9597(m, l1, b+14)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9597(m, l1, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9597(m, l1, b+10)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
b:
	Fn9528(m)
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
func Fn6817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, f, b, c, j, g, k, l, n, e, o, p, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i&3840 == 256 {
		goto b
	}
	l = Fn6726(m, d)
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
	b = Fn28022(m, f)
	a = m.M
	c = Fn9490(m, b&-8+24)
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
func Fn7054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = Fn11583(m, l0, l1, l2)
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
	N = Fn28009(m, d+16, l1+16, v)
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
	Fn11878(m, p, 8401261, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		f = p
		goto a
	}
c:
	return 0
g:
	H = Fn11774(m, l1)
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
func Fn7318(m *base.Module) {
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
	*(*int32)(unsafe.Add(a, _consts[79])) = d
g:
	m.G0 = b + 192
	return
c:
	s = *(*int32)(unsafe.Add(a, _consts[80]))
	if s == 0 {
		goto g
	}
	t = 25638312
	u = *(*int32)(unsafe.Add(a, _consts[79]))
	c = b + 16
	*(*int32)(unsafe.Add(a, _consts[79])) = c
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
	v = *(*int32)(unsafe.Add(a, _consts[80]))
	Fn11325(m, v, 5666)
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
	Fn12165(m, e, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7348(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, f, n, c, o, g, p, q, e, h, i, r, j, s int32
	var t int32
	var d int64
	k = m.G0
	b = k - 96
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l != 1 {
		goto d
	}
	g = l0 + 48
	p = Fn9633(m, g, b+16, b - -64, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	if j != 0 {
		goto f
	}
b:
	Fn9628(m, b - -64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	return
d:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != 0 {
		goto g
	}
	h = 9
h:
	if e != 0 {
		goto i
	}
	i = 12
j:
	Fn9530(m, h, 1, e, i, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
g:
	h = 2
	goto h
i:
	i = 0
	goto j
f:
	Fn11523(m, j, b - -64, 5671)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7350(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[82]))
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
	T = Fn28009(m, f+16, b+16, C)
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
	Fn9530(m, i, k, 0, j, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	return
g:
	u = 1
	Fn9529(m, u, u)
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
	L = Fn28022(m, d+y)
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
	w = Fn9547(m, c, v)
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
	O = Fn11774(m, b)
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
func Fn7375(m *base.Module, l0 int32, l1 int32) {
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
	C = *(*int32)(unsafe.Add(a, _consts[71]))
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
	Fn11507(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[83]))
	if h != w {
		goto b
	}
	if h != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
b:
	m.G0 = b + 16
	return
f:
	Fn9528(m)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	return
g:
	j = 0
	Fn11878(m, j, 8919494, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Fn11880(m, 8916905, b)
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
	r = 8676233
p:
	t = r
	goto n
k:
	F = *(*int32)(unsafe.Add(a, _consts[84]))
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
	Fn11878(m, v, 8919494, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	Fn11505(m, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7404(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, d, l, e, n, c, o, p, f, q, r, g, h, i, j int32
	var s int32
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
	q = Fn9553(m, c, b+12, f)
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
	Fn9530(m, i, g, j, j, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto f
c:
	e = 1
	Fn9529(m, e, e)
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
func Fn7418(m *base.Module, l0 int32, l1 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn9530(m, k, n, 0, j, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9213(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9242(m, o)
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
	Fn9216(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
c:
	d = 1
	Fn9529(m, d, d)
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
	t = *(*int32)(unsafe.Add(a, _consts[71]))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[72]))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == w {
		goto b
	}
	Fn9537(m, 1, 8869335, 0)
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
func Fn7423(m *base.Module, l0 int32, l1 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn9530(m, l, n, 0, j, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9213(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9251(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn9216(m, o)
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
	Fn9529(m, d, d)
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
	t = *(*int32)(unsafe.Add(a, _consts[71]))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[72]))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == w {
		goto b
	}
	Fn9537(m, 1, 8869335, 0)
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
func Fn7431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, p, d, q, e, f, r, s, b, t, u, v, w, g, h, i int32
	var j, k, l, n, x, o, y, z, A, B int32
	c = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != c {
		goto c
	}
	f = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 9 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn9530(m, l, n, 0, j, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9213(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9256(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9216(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	return
c:
	d = 1
	Fn9529(m, d, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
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
	s = *(*int32)(unsafe.Add(a, _consts[71]))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[72]))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == v {
		goto b
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	h = 1
	goto g
h:
	i = 0
	goto i
}
func Fn7825(m *base.Module, l0 int32, l1 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn9530(m, k, n, 0, j, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9213(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9243(m, o, 6, 0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto k
	}
	p = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	Fn9216(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
c:
	d = 1
	Fn9529(m, d, d)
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
	t = *(*int32)(unsafe.Add(a, _consts[71]))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[72]))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == w {
		goto b
	}
	Fn9537(m, 1, 8869335, 0)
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
func Fn7930(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, t, g, u, b, v, w, h, i, x, c, d, y, z, j, k int32
	var A, l, n, o, p, q, r, B, e, s, C, D, E int32
	f = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto c
	}
	b = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto d
	}
	h = 1
	i = Fn9547(m, b, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		l = b
		n = h
		goto e
	}
	c = i
f:
	d = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y == 6 {
		goto g
	}
	j = 2
	k = Fn9547(m, d, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto b
	}
	l = d
	n = j
e:
	o = 4
	p = l
	q = n
	r = 9
h:
	Fn9530(m, r, q, 0, o, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
b:
	s = 16
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = Fn7945(m, c+s, C, e+s, D, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	return
c:
	g = 2
	Fn9529(m, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		o = 0
		p = f
		q = f
		r = 1
		goto h
	}
a:
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	c = w
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	e = z
	goto b
}
func Fn8008(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, e, b, n, f, o, p, g, q, d, h, r, c, s, t int32
	var u, i, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[85]))
	if e != 0 {
		goto f
	}
	b = 25636912
g:
	if b == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n&4 != 0 {
		goto b
	}
	f = Fn11261(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Fn11270(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = q + 20
	h = g * 24
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d-12))))
	if r == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 == 0 {
		goto i
	}
j:
	Fn9596(m, l1, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	i = 24
	j = h - i
	if j != 0 {
		d = d + i
		h = j
		goto h
	}
c:
	return
e:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto c
f:
	b = e
	goto g
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	goto j
}
func Fn8014(m *base.Module, l0 int32) {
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
	b = Fn9464(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(d)
	k = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = l
	e = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = Fn10041(m, n, b, c, d, d)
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
	Fn9443(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	Fn11805(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11805(m, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto d
	}
a:
	return
e:
	Fn28045(m, b)
	a = m.M
	goto b
}
func Fn8045(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn9547(m, c, g)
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
	Fn9530(m, n, q, 0, o, p)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
c:
	Fn8044(m, l1, d+16, w, r, 8774894)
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
	Fn9529(m, f, 2)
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
func Fn8168(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	k = Fn9547(m, c, 1)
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
	Fn9530(m, l, o, 0, p, n)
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
	Fn8167(m, l0, l1, l2, b)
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
	Fn9529(m, i, i)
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
func Fn8238(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn8278(m, l0, h, l2, l3)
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
	l = Fn8278(m, l0, k, l2, l3)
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
	g = Fn8278(m, l0, f, l2, l3)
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
func Fn8286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = 23096680
	d = 0
	t = *(*int32)(unsafe.Add(a, _consts[88]))
	if t == 0 {
		c = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[89]))
	if u == 0 {
		c = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[90]))
	if v == 0 {
		c = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[91]))
	if w == 0 {
		c = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[92]))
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
	E = Fn8246(m, i+12, l1, l2)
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
	F = Fn8287(m, l0, n, k, l, 23096680)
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
	y = Fn8287(m, l0, 3, l1, l2, 23096680)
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
func Fn8341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, f, l, e, c, d, n, g, o int32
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
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(f) <= 101 {
		goto c
	}
	e = 8641338
d:
	if e == 0 {
		goto b
	}
	c = Fn28022(m, e)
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
	g = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(o)
b:
	m.G0 = b + 16
	return
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[93])))
	e = l
	goto d
e:
	base.MemoryCopy(m, g, e, c)
	goto f
}
func Fn8413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, p, c, e, q, r, f, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 31
	if j == 8 {
		goto c
	}
	d = 0
d:
	l = Fn9566(m, i, d, 8994828, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	c = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if c == 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if c == 0 {
		f = -1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	f = 0
f:
	if f != 0 {
		goto g
	}
	g = 3
h:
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
	e = 0
	Fn11878(m, e, 8490611, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	g = 2
	goto h
}
func Fn8515(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9565(m, h, 8702592, b)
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
	Fn11882(m, 8491047, 0)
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
	q = Fn27660(m, d, e+16, o)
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
func Fn8740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	k = Fn9116(m, b+16, 255, 9102009, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	p = Fn11789(m, b+16, 0)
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
	Fn8929(m, c, 2, 8485545, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 0
		goto e
	}
a:
	return
d:
	i = Fn11802(m, f, 6, 46, 101, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8820(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if e != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[96]))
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
func Fn8955(m *base.Module, l0 int32, l1 int32) {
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
	B = Fn11678(m, b+16, p, 8582221, p)
	a = m.M
	if B == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != 6 {
		goto c
	}
	q = 6
	D = Fn11678(m, b+16, q, 8437896, q)
	a = m.M
	if D == 0 {
		c = d
		goto a
	}
c:
	r = Fn27994(m, b+16)
	a = m.M
	if 2 < uint32(r&255) {
		goto o
	}
	s = r
p:
	c = s
a:
	t = 1
	h = *(*int32)(unsafe.Add(a, _consts[97]))
	E = Fn28015(m, h, 8729724)
	a = m.M
	if E == 0 {
		e = t
		goto d
	}
	F = Fn28015(m, h, 8730523)
	a = m.M
	if F == 0 {
		e = t
		goto d
	}
	G = Fn28015(m, h, 8767405)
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
	Q = Fn8990(m, 8771639, 3)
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
	v = Fn11678(m, b+16, k, 8673838, k)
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
	x = Fn11678(m, b+16, l, 8537989, l)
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
	z = Fn11678(m, b+16, n, 8780740, n)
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
	O = Fn8990(m, 8690071, 2)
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
	J = Fn8990(m, 8690071, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	return
t:
	H = Fn8990(m, 9054998, 6)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		return
	}
b:
	return
s:
	L = Fn8990(m, 9020227, 6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	return
}
func Fn9292(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, i, b, j, d, k, l, n, o, p, q, f, r, g, s int32
	var t, u, e, v int32
	var w int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn9465(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(d)
	w = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	k = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	n = Fn10041(m, l, b, c, d, d)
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
	Fn9443(m, b)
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
	t = Fn11668(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t - 1
c:
	Fn11805(m, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = c + 16
		return e
	}
a:
	return 0
}
func Fn9398(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, h, d, i, j, e, b, n, f, o, p, k, q, r, s int32
	var t, l, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 48 <= uint32(h-d) {
		goto d
	}
	i = 64
	j = h - c
	if uint32(j) <= uint32(i) {
		goto e
	}
	e = j
f:
	b = Fn9490(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + e
	*(*int32)(unsafe.Add(a, uint32(b))) = b - -64
	f = b + 16
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	Fn11260(m, f, 16, 7285, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = p
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn11291(m, k, q, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if t == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u + 1
b:
	return
c:
	k = g
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 48
	f = d
	goto g
e:
	e = i
	goto f
a:
	return
}
func Fn9430(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn9505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, _consts[100]))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(d)
	e = Fn9491(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*uint8)(unsafe.Add(a, uint32(g)+164)) = uint8(c)
	return e
}
func Fn9527(m *base.Module, l0 int32) int32 {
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
	b = Fn11333(m, 25642860, w)
	a = m.M
	if b == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c = y
k:
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	if c != 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+192))
	e = A
	goto i
g:
	t = *(*int32)(unsafe.Add(a, _consts[50]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	return u
f:
	r = *(*int32)(unsafe.Add(a, _consts[50]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+184))
	return s
e:
	p = *(*int32)(unsafe.Add(a, _consts[50]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+120))
	return q
d:
	n = *(*int32)(unsafe.Add(a, _consts[50]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+180))
	return o
c:
	k = *(*int32)(unsafe.Add(a, _consts[50]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+176))
	return l
b:
	i = *(*int32)(unsafe.Add(a, _consts[50]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+172))
	return j
a:
	g = *(*int32)(unsafe.Add(a, _consts[50]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+168))
	return h
j:
	c = 0
	goto k
l:
	z = *(*int32)(unsafe.Add(a, uint32(d)+188))
	return z
}
func Fn9602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	b = Fn9490(m, l2&-8+24)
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
	Fn9443(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	Fn11805(m, c)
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
func Fn9652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, c, h, i, b, j, d, e, k, l, n, o, p, q, f, r int32
	_, _ = h, n
	g = m.G0
	c = g - 16
	m.G0 = c
	h = 25638380
	i = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	b = Fn9490(m, l3&-8+24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = b + 16
	if l3 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+d))) = uint8(e)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, b, c, e)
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
	Fn9443(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[101])) = i
	m.G0 = c + 16
	return
a:
	return
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn9654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, c, i, j, d, b, k, e, f, l, n, o, p, q, r, g int32
	var s int32
	_, _ = i, o
	h = m.G0
	c = h - 16
	m.G0 = c
	i = 25638380
	j = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = l0
	if l4 != 0 {
		goto c
	}
	d = 2
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	b = Fn9490(m, l3&-8+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	e = b + 16
	if l3 != 0 {
		goto e
	}
f:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+e))) = uint8(f)
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, b, c, f)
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
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[101])) = j
	m.G0 = c + 16
	return
c:
	d = 3
	goto d
a:
	return
e:
	base.MemoryCopy(m, e, l2, l3)
	goto f
}
func Fn9752(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, B, i, C, d, D, E, j, k, F, e, f, G, H, l, n int32
	var I, o, p, q, r, s, t, J, g, u, v, b, w, c, K, x int32
	var y, z, A int32
	h = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 2 {
		goto c
	}
	d = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto d
	}
	j = 1
	k = Fn9547(m, d, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k == 0 {
		o = d
		p = j
		goto e
	}
	e = k
f:
	f = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 6 {
		goto g
	}
	l = 2
	n = Fn9547(m, f, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if n != 0 {
		g = n
		goto b
	}
	o = f
	p = l
e:
	q = 4
	r = o
	s = p
	t = 9
h:
	Fn9530(m, t, s, 0, q, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
b:
	u = 16
	v = e + u
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = g + u
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if v == w {
		goto i
	}
	K = base.B2i32(uint32(b) < uint32(c))
	if uint32(b) < uint32(c) {
		goto j
	}
	x = c
k:
	y = Fn28009(m, v, w, x)
	a = m.M
	if y != 0 {
		goto l
	}
	z = base.B2i32(uint32(c) < uint32(b)) - K
m:
	A = z
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	return
c:
	i = 2
	Fn9529(m, i, i)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		q = 0
		r = h
		s = h
		t = 1
		goto h
	}
a:
	return
d:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	e = E
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	g = H
	goto b
i:
	A = 0
	goto n
j:
	x = b
	goto k
l:
	z = y
	goto m
}
func Fn9754(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, G, o, H, d, I, J, p, q, K, e, f, L, N, r, s int32
	var O, t, u, v, w, x, y, P, g, z, A, b, B, c, Q, h int32
	var i, j, C, R, D, S, E, k, F, l int32
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 2 {
		goto e
	}
	d = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto f
	}
	p = 1
	q = Fn9547(m, d, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		t = d
		u = p
		goto g
	}
	e = q
h:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto i
	}
	r = 2
	s = Fn9547(m, f, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s != 0 {
		g = s
		goto c
	}
	t = f
	u = r
g:
	v = 4
	w = t
	x = u
	y = 9
j:
	Fn9530(m, y, x, 0, v, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
c:
	z = 16
	A = e + z
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = g + z
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if A == B {
		goto k
	}
	Q = base.B2i32(uint32(b) < uint32(c))
	if uint32(b) < uint32(c) {
		goto l
	}
	h = c
m:
	if h == 0 {
		goto b
	}
	i = A
	j = B
	C = h
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[52]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[52]))))
	if D == E {
		goto o
	}
	l = D - E
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	return
e:
	o = 2
	Fn9529(m, o, o)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		v = 0
		w = n
		x = n
		y = 1
		goto j
	}
a:
	return
f:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	e = J
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	g = N
	goto c
k:
	l = 0
	goto d
b:
	l = base.B2i32(uint32(c) < uint32(b)) - Q
	goto d
l:
	h = b
	goto m
o:
	k = 1
	F = C - k
	if F != 0 {
		i = i + k
		j = j + k
		C = F
		goto n
	}
	goto b
	goto b
}
func Fn9799(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, f, r, s, e, c, d, t, g int32
	var u, v, w, h, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	l = Fn9565(m, k, 8623239, b)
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
	f = Fn11333(m, 25642860, q)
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
	v = *(*int32)(unsafe.Add(a, _consts[50]))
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
	c = Fn28022(m, e)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
func Fn9802(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9565(m, j, 8990918, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = Fn11261(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[102]))
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[103]))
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
	Fn11528(m, 25641804, 7325, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	Fn9597(m, l1, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	w = *(*int32)(unsafe.Add(a, uint32(v+d)))
	b = w
a:
	return b
b:
	k = 25639280
	l = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[67])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	e = *(*int32)(unsafe.Add(a, _consts[67]))
	o = *(*int32)(unsafe.Add(a, _consts[68]))
	if e == o {
		goto d
	}
	c = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	r = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = r + 16
	f = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	s = *(*int32)(unsafe.Add(a, _consts[67]))
	h = (s - f) >> 4
	goto c
d:
	Fn11225(m, k)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[67]))
		c = q
		goto e
	}
	return 0
}
func Fn9859(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, u, d, v, w, x, e, f, y, V, z, W, A, g, B int32
	var h, X, Y, b, i, C, Z, D, E, F, j, k, G, aa, H, ab int32
	var I, l, J, n, ac, ad, c, K, L, ae, N, O, P, o, p, Q int32
	var af, R, ag, S, q, T, r, U int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, _consts[50]))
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[52]))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[52]))))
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[52]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[52]))))
	if z == A {
		goto s
	}
	h = z - A
d:
	if h == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, _consts[50]))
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[52]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[52]))))
	if H == I {
		goto w
	}
	n = H - I
f:
	if n == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, _consts[50]))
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
func Fn10074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, d, o, e, f, p, g, h, q, r, s, i, b, t int32
	var u, v, w, x, y, z, j, A, k, B int32
	var C int64
	_ = w
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, _consts[21]))
	if n != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	d = Fn9856(m, c+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if e == 10 {
		goto d
	}
	g = l1
	h = e
e:
	switch h&255 - 2 {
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
		i = 8710982
	}
u:
	b = i
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = Fn9858(m, v, c+28, c+24, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	Fn11880(m, 9036720, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto v
	}
	Fn9443(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
b:
	m.G0 = c + 32
	return
c:
	return
s:
	i = 8705109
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
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b = s + 16
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = p
	goto e
v:
	Fn28045(m, d)
	a = m.M
	goto b
}
func Fn10078(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, i, j, k, l, c, n, d, o, e, p int32
	f = m.G0
	a = f - 48
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	Fn10063(m, l0, g-20, l1, a+44, a+40, a+36, a+32, a+28)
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
	Fn11880(m, 8921726, a)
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
	Fn9443(m, c)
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
	Fn28045(m, c)
	b = m.M
	goto b
}
func Fn10093(m *base.Module, l0 int32, l1 int32) {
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
	f = 9357320
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(g)+4))
		h = 9159636
		i = r + 16
	} else {
		h = f
		i = f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		j = 9260179
	} else {
		j = 9357320
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	if c != 0 {
		k = c
	} else {
		k = 9357320
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = k
	if c != 0 {
		l = 9273926
	} else {
		l = 9357320
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn11872(m, 2, 8682514, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn10131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn11656(m, l0+l, b, c)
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
	Fn11804(m, s)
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
	Fn11804(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10099(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25638056
		goto e
	}
a:
	return 0
f:
	Fn10101(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25638056
	goto g
}
func Fn10137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn11660(m, l0+l, b, c)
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
	Fn11804(m, s)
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
	Fn11804(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10099(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25638056
		goto e
	}
a:
	return 0
f:
	Fn10101(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25638056
	goto g
}
func Fn10142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn11661(m, l0+l, b, c)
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
	Fn11804(m, s)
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
	Fn11804(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10099(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25638056
		goto e
	}
a:
	return 0
f:
	Fn10101(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25638056
	goto g
}
func Fn10155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn11804(m, s)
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
	Fn11804(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10099(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25638056
		goto e
	}
a:
	return 0
f:
	Fn10101(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25638056
	goto g
}
func Fn10161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn11675(m, l0+l, b, c)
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
	Fn11804(m, s)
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
	Fn11804(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10099(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25638056
		goto e
	}
a:
	return 0
f:
	Fn10101(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25638056
	goto g
}
func Fn10166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn11676(m, l0+l, b, c)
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
	Fn11804(m, s)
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
	Fn11804(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10099(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25638056
		goto e
	}
a:
	return 0
f:
	Fn10101(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25638056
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
	n = Fn11672(m, l0+l, b, c)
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
	Fn11804(m, s)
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
	Fn11804(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10099(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25638056
		goto e
	}
a:
	return 0
f:
	Fn10101(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25638056
	goto g
}
func Fn10183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn11673(m, l0+l, b, c)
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
	Fn11804(m, s)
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
	Fn11804(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10099(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25638056
		goto e
	}
a:
	return 0
f:
	Fn10101(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25638056
	goto g
}
func Fn10187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn11674(m, l0+l, b, c)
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
	Fn11804(m, s)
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
	Fn11804(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
d:
	Fn10099(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 25638056
		goto e
	}
a:
	return 0
f:
	Fn10101(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 25638056
	goto g
}
func Fn10393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, f, p, q, c, r, s, g, t, u, d, v, h int32
	var w, i, x, y, z, e, A, j, B, k, C, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n == 12 {
		goto d
	}
	f = b
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 12 {
		goto f
	}
	g = c
g:
	Fn10394(m, f, p, g, l1, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if A == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	return E + 56
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	f = o
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s
	goto g
a:
	return 0
}
func Fn10881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, c, k, d, e, l, n, o, b, p, f, q, r, s int32
	var t, u, v, w, g, x, y, z int32
	_, _ = n, r
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 6 {
		goto e
	}
	b = Fn11655(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 0 {
		goto c
	}
	Fn10099(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if v&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	g = w - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = m.G0
	m.G0 = z + 32
	return y + 28
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[105]))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, d+16, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return 0
f:
	q = *(*int32)(unsafe.Add(a, _consts[105]))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, b+16, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10966(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = 25493620
	o = *(*int32)(unsafe.Add(a, _consts[106]))
	f = o - 1
	*(*int32)(unsafe.Add(a, _consts[106])) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		goto e
	}
f:
	p = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if p != 1 {
		h = g
		goto b
	}
	q = Fn10127(m, l0, g)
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
	*(*int32)(unsafe.Add(a, _consts[106])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto f
g:
	return 0
}
func Fn11249(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, h, c, i, d, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto d
	}
	Fn11228(m, l0, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if b == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if h&64 == 0 {
		goto b
	}
	c = b - 48
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	d = i - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b-44)))
	if k&-1008 != 0 {
		goto b
	}
	Fn11215(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	Fn11805(m, l0+56)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn11805(m, l0+72)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if p != 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if 2 <= uint32(r) {
		goto h
	}
c:
	Fn11604(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = m.G0
	m.G0 = x + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	Fn11600(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
f:
	Fn11805(m, l0+88)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Fn11320(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Fn9443(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11331(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn11775(m, l1+16, y)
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
func Fn11336(m *base.Module, l0 int32, l1 int32) {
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
func Fn11342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, p, k, q, g, h, r, l, s, i, j, t, n, f int32
	var o, c int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = p & 4
	if k != 0 {
		goto c
	}
	if uint32(e) <= uint32(b) {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = b
	j = s + b*24 + 8
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t != 0 {
		f = i
		goto b
	}
	n = i + 1
	if e != n {
		i = n
		j = j + 24
		goto d
	}
	c = d
a:
	return c
b:
	if uint32(e) <= uint32(f) {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto e
	}
	c = o + f*24
	goto a
c:
	if uint32(e) <= uint32(b) {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = b
	h = q + b<<4 + 8
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		f = g
		goto b
	}
	l = g + 1
	if e != l {
		g = l
		h = h + 16
		goto f
	}
	c = d
	goto a
e:
	return o + f<<4
}
func Fn11444(m *base.Module, l0 int32, l1 int32) {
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
	Fn10039(m, k, f, l, l1, c, c, c, c)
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
	Fn9486(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
}
func Fn11449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn11440(m, h, i, c, 8775035, 9, b+16, c, c, c)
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
	Fn11805(m, d)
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
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	if w != 0 {
		f = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	l = 0
	y = Fn10008(m, l, l, 9082320, b)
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
	r = Fn9500(m, j+16, q)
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
func Fn11504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, h, n, H, I, o, p, i, d, q, J, K, L, r, N int32
	var s, O, t, u, e, P, Q, v, j, k, R, w, S, c, x, T int32
	var U, y, l, z, A, V, f, B, W, C, X, D, E, F, g int32
	_ = G
	G = 25638692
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if J&4 != 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, _consts[108]))
	O = *(*int32)(unsafe.Add(a, _consts[109]))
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
	K = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(d) < uint32(K) {
		goto q
	}
r:
	k = 0
	goto f
q:
	L = *(*int32)(unsafe.Add(a, _consts[108]))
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
func Fn11682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, d, n, b, e, o, p, f, q, c, g, h, r, s, t int32
	var u, i, v, w, x, j, y int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k == 6 {
		goto d
	}
	d = Fn11655(m, l0)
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
	f = Fn11655(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = f
	g = f
g:
	h = 16
	r = *(*int32)(unsafe.Add(a, _consts[111]))
	if r == 0 {
		goto h
	}
i:
	s = Fn28015(m, e+h, g+h)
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
	Fn9443(m, b)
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
	Fn9443(m, c)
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
	*(*int32)(unsafe.Add(a, _consts[111])) = 25711880
	goto i
}
func Fn11760(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	p = *(*int32)(unsafe.Add(a, _consts[113]))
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
	s = *(*int32)(unsafe.Add(a, _consts[114]))
	if f < s {
		c = f
		goto g
	}
	goto a
d:
	d = *(*int32)(unsafe.Add(a, _consts[114]))
	if d <= 0 {
		goto a
	}
	b = d + 1
h:
	j = *(*int32)(unsafe.Add(a, _consts[112]))
	k = *(*int32)(unsafe.Add(a, _consts[113]))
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
	i = *(*int32)(unsafe.Add(a, _consts[114]))
	if i <= 0 {
		goto a
	}
	goto f
b:
	return
}
func Fn11823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, d, n, b, e, f, o, p, g, q, r, s, c, t, u int32
	var h, i, j, v int32
	var w int64
	k = 25639280
	l = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[67])) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if d != 0 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	v = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (v - j) >> 4
	return 0
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	b = n
	e = d * 24
d:
	f = b + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[67]))
	q = *(*int32)(unsafe.Add(a, _consts[68]))
	if g == q {
		goto e
	}
	c = g
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	u = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = u + 16
a:
	h = 24
	i = e - h
	if i != 0 {
		b = b + h
		e = i
		goto d
	}
	goto c
e:
	Fn11225(m, k)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, _consts[67]))
		c = s
		goto f
	}
	return 0
}
func Fn11887(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, n, g, b, o, h, p, c, i, j, k, l int32
	d = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(d) < uint32(l0) {
		goto a
	}
b:
	return
a:
	e = *(*int32)(unsafe.Add(a, _consts[116]))
	f = *(*int32)(unsafe.Add(a, _consts[117]))
	n = *(*int32)(unsafe.Add(a, _consts[118]))
	if uint32(n) <= uint32(l0) {
		goto c
	}
	c = d
	i = f
	j = e
d:
	k = (l0 - c) << 2
	if k != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[115])) = l0
	goto b
c:
	g = (l0 + 4095) & -4096
	*(*int32)(unsafe.Add(a, _consts[118])) = g
	b = Fn9497(m, f, (g+e)<<2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[117])) = b
		h = *(*int32)(unsafe.Add(a, _consts[116]))
		*(*int32)(unsafe.Add(a, _consts[104])) = b + h<<2 - 1
		p = *(*int32)(unsafe.Add(a, _consts[115]))
		c = p
		i = b
		j = h
		goto d
	}
	return
e:
	l = 2
	base.MemoryFill(m, i+j<<(uint(l)%32)+c<<(uint(l)%32), int32(0), k)
	goto f
}
func Fn11982(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, c, d, l, e, f, g, n, h, o, p, q, r, s int32
	var t, i, u, v, w, x, y, z, A, B, C, D, E, F int32
	_ = r
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[119]))
	if b == 0 {
		goto b
	}
	c = 69
	d = Fn28014(m, b, c)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l == c {
		goto e
	}
	e = 0
f:
	if e == 0 {
		goto g
	}
h:
	o = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if o != 7 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, _consts[122]))
	if i == u {
		goto b
	}
	Fn11322(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[122]))
	x = Fn11286(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
k:
	F = m.G0
	m.G0 = F + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn11959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto l
	}
c:
	goto k
e:
	e = d
	goto f
g:
	f = 101
	g = Fn28014(m, b, f)
	a = m.M
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n == f {
		goto m
	}
	h = 0
n:
	if h == 0 {
		goto b
	}
	goto h
m:
	h = g
	goto n
i:
	p = *(*int32)(unsafe.Add(a, _consts[50]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+296))
	r = Fn9860(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if t != 7 {
		goto b
	}
	goto j
a:
	return
l:
	D = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn11970(m, D, 8716, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, e, f, g, n, d, b, o, p, q, r, c, h, i, j, s int32
	var t, k, u, v int32
	if l0 < 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[124]))
	if l <= l0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[125]))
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
	*(*int32)(unsafe.Add(a, _consts[69])) = 8
	d = -1
b:
	b = d
a:
	if b < 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[126]))
	if b < o {
		goto h
	}
i:
	r = m.G0
	c = r - 16
	m.G0 = c
	h = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = Fn27789(m, b, 0, c+12)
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
	u = Fn12018(m, b, l1, l2, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto o
	}
	return u
h:
	p = *(*int32)(unsafe.Add(a, _consts[127]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+b*12))))
	if q != 0 {
		goto n
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[69])) = i
	k = h
	goto m
k:
	base.MemoryFill(m, l1, int32(0), j)
	goto l
o:
	return 0
}
func Fn12020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, _consts[124]))
	if D <= l0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[125]))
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
	*(*int32)(unsafe.Add(a, _consts[69])) = 8
	j = -1
c:
	d = j
a:
	if d < 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, _consts[126]))
	if d < F {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[69])) = 57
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
	k = Fn28028(m, e, 58)
	a = m.M
	if k == 0 {
		goto o
	}
	P = Fn27994(m, k+1)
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
	W = Fn1800(m, n&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(W)
	X = Fn27834(m, A, b, b+48|4)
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
	G = *(*int32)(unsafe.Add(a, _consts[127]))
	s = G + d*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if H != 0 {
		goto l
	}
	goto k
m:
	*(*int32)(unsafe.Add(a, _consts[69])) = u
	i = -1
	goto b
n:
	w = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(w)
	L = Fn28026(m, b+48|2, e, 107)
	a = m.M
	N = Fn28022(m, L)
	a = m.M
	g = N + w
	goto d
o:
	O = Fn28022(m, e)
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
	S = Fn28022(m, b)
	a = m.M
	y = 1
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(S+b-y))) = uint8(T)
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(z)
	U = Fn1800(m, n&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(U)
	V = Fn27834(m, z, b|y, b+48|8)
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
func Fn12075(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn27799(m, l0, h+12, 25711556, 25711560, 1)
	a = m.M
	if q == g {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[128]))
	I = m.G0
	i = I - 96
	m.G0 = i
	r = Fn27785(m, q, 1, H, i+32)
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
	j = *(*int32)(unsafe.Add(a, _consts[129]))
	if v == 0 {
		goto j
	}
	K = Fn28022(m, j)
	a = m.M
	if 4096 < uint32(K+1) {
		goto k
	}
	L = Fn28016(m, v, j)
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
	N = Fn27984(m, b+16, 4096, 8562068, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto m
	}
	e = b + 16
c:
	P = Fn28022(m, e)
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
	*(*int32)(unsafe.Add(a, _consts[69])) = f
	d = -1
a:
	m.G0 = b + 8208
	return d
f:
	*(*int32)(unsafe.Add(a, _consts[69])) = 44
	t = g
	goto i
o:
	s = -1
	goto h
g:
	*(*int32)(unsafe.Add(a, _consts[69])) = r
	goto o
j:
	w = Fn28018(m, j)
	a = m.M
	if w != 0 {
		x = w
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = 48
	k = 0
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[69])) = 68
	k = 0
	goto d
m:
	return 0
n:
	Q = m.G0
	l = Q - 16
	m.G0 = l
	n = Fn27799(m, l0, l+12, 25711556, 25711560, 1)
	a = m.M
	y = -1
	if n == y {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, _consts[128]))
	S = m.G0
	c = S - 96
	m.G0 = c
	if 7 < uint32(l1) {
		goto q
	}
	z = Fn27785(m, n, 1, R, c+32)
	a = m.M
	if z != 0 {
		goto r
	}
	o = 0
	if l1 == o {
		p = o
		goto e
	}
	A = Fn27781(m, n, c+8)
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
	*(*int32)(unsafe.Add(a, _consts[69])) = 2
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
	*(*int32)(unsafe.Add(a, _consts[69])) = 44
	B = y
	goto x
q:
	*(*int32)(unsafe.Add(a, _consts[69])) = 28
	goto b
r:
	*(*int32)(unsafe.Add(a, _consts[69])) = z
	goto b
s:
	*(*int32)(unsafe.Add(a, _consts[69])) = A
	goto b
t:
	C = 16384
	goto u
v:
	D = C
	goto w
}
func Fn12138(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, c, n, d, o, p, q, e, j, r, s, t, u, f, v int32
	var g, w, h, x, y, z, i, k, A, B, C int32
	var D int64
	_, _ = o, x
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = l + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) < uint32(n) {
		e = c
		j = b
		goto c
	}
	d = c
d:
	o = Fn11745(m, l0, d, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = d
	j = q
c:
	r = 112
	*(*uint8)(unsafe.Add(a, uint32(e+j+15))) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = e
	D = Fn12139(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn12123(m, l0, D)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(w) {
		i = g
		k = f
		goto f
	}
	h = g
g:
	x = Fn11745(m, l0, h, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = h
	k = z
f:
	A = 111
	*(*uint8)(unsafe.Add(a, uint32(i+k+15))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	Fn12140(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
b:
	d = 1
	goto d
a:
	return
e:
	h = 1
	goto g
}
func Fn12172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn12335(m *base.Module, l0 int32) int32 {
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
	n = Fn12398(m, l0)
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
	Fn12401(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = Fn12319(m, l0)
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
	Fn12401(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 9322256
	c = 0
	Fn12393(m, l0, 1, 68, 3, c, c, c, c, 8580673, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = c
	goto b
e:
	h = 0
	Fn12396(m, l0, 23, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = h
	goto b
}
func Fn12523(m *base.Module, l0 int32) int32 {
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
	d = Fn12199(m, 50)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		e = b
		goto b
	}
	Fn12487(m, d, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn12201(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn12202(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = A
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = Fn12689(m, v)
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
	t = Fn12689(m, 9357320)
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
	p = Fn12689(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return p
h:
	i = Fn12689(m, 9357320)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
a:
	return 0
i:
	n = Fn12689(m, 9357320)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return n
g:
	r = Fn12689(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
}
func Fn12527(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, b, l, f, n, g, o, h, p, q, i, r, s, t, u int32
	var c, j int32
	var d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto d
	}
	j = e
e:
	return j
d:
	k = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[k].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		c = 0
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	f = Fn12689(m, 8874834)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if f != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[r].(func(*base.Module, int32))(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[t].(func(*base.Module, int32))(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	j = c
	goto e
a:
	return 0
f:
	g = Fn12689(m, 8709409)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[p].(func(*base.Module, int32))(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
h:
	c = b
	goto b
}
func Fn12629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, s, f, p, A, B, t, C, g, h, q, u, i, D, l, E int32
	var F, v, G, H, I, J, d, n, w, j, r, x, k, K, o, L int32
	var N, y, O, P, Q, R, e, z, S, b int32
	c = 0
	if l2 == c {
		b = c
		goto a
	}
	if l0 == 0 {
		goto e
	}
	f = l0
f:
	p = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if p == 0 {
		goto g
	}
h:
	if l1 == 0 {
		b = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if B == 13 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if t != 0 {
		goto i
	}
	g = 0
j:
	if p == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = 0
	D = m.G0
	l = D - 16
	m.G0 = l
	if h == i {
		d = i
		goto b
	}
	if q == 0 {
		d = i
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if E == 0 {
		d = i
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	v = 0
	G = Fn12291(m, F, q, g, u, v)
	a = m.M
	H = Fn12292(m, h, q, g, u, G, l+12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if I == v {
		d = i
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(H)+16))
	d = J
b:
	m.G0 = l + 16
	if d != 0 {
		z = d
		goto k
	}
d:
	n = 0
	w = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if w == n {
		b = n
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if j == 0 {
		b = n
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 0
	K = m.G0
	o = K - 16
	m.G0 = o
	if j == k {
		e = k
		goto c
	}
	if r == 0 {
		e = k
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if L == 0 {
		e = k
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+16))
	y = 0
	O = Fn12291(m, N, r, g, x, y)
	a = m.M
	P = Fn12292(m, j, r, g, x, O, o+12)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Q == y {
		e = k
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(P)+16))
	e = R
c:
	m.G0 = o + 16
	if e == 0 {
		b = n
		goto a
	}
	z = e
k:
	S = *(*int32)(unsafe.Add(a, uint32(z)+40))
	b = base.B2i32(uint32(S-3) < 2)
a:
	return b
e:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if s == 0 {
		b = c
		goto a
	}
	f = s
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if A == 0 {
		b = c
		goto a
	}
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = C
	goto j
}
func Fn12648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, l, g, n, h, i, o, e, f, j, p, k, q, r, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if g != 0 {
		goto g
	}
h:
	h = l0 + 36
	i = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if i == 0 {
		e = h
		goto c
	}
	Fn12300(m, i, 8854, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = h
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if j != 0 {
		goto i
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if k == 0 {
		goto d
	}
	Fn12300(m, k, 8854, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	c = r
a:
	return c
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if l == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	e = l0 + 36
	goto c
g:
	Fn12300(m, g, 8853, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto h
	}
b:
	return 0
i:
	Fn12300(m, j, 8853, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn12705(m *base.Module, l0 int32) int32 {
	e := m.M
	var h, i, a, b, j, k, f, s, l, n, t, o, u, c, g, p int32
	var q, r, d int32
	h = 0
	if l0 == h {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if i == 0 {
		goto d
	}
	a = l0
	b = i
	j = h
e:
	k = a + 1
	if 0 <= base.I32_extend8_s(b) {
		c = k
		goto b
	}
	f = -1
	s = int32(*(*int8)(unsafe.Add(e, uint32(k))))
	if -65 < s {
		d = f
		goto a
	}
	l = a + 2
	n = 224
	if b&n != n {
		c = l
		goto b
	}
	t = int32(*(*int8)(unsafe.Add(e, uint32(l))))
	if -65 < t {
		d = f
		goto a
	}
	o = 240
	if b&o == o {
		goto f
	}
	c = a + 3
b:
	g = j + 1
	p = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
	if p != 0 {
		a = c
		b = p
		j = g
		goto e
	}
	q = 0
	if q < g {
		goto g
	}
	r = q
h:
	d = r
a:
	return d
c:
	return -1
d:
	return 0
f:
	if b&248 != 240 {
		d = f
		goto a
	}
	u = int32(*(*int8)(unsafe.Add(e, uint32(a)+3)))
	if -65 < u {
		d = f
		goto a
	}
	c = a + 4
	goto b
g:
	r = g
	goto h
}
func Fn12716(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn12685(m, e, 9156525)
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
	y = Fn12685(m, f, 9287711)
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
	Fn12711(m, l1, c, 115, c, 9305571, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		h = c
		goto i
	}
a:
	return 0
f:
	l = Fn12685(m, e, 9158601)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = Fn12685(m, o, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = Fn12685(m, s, 9156951)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
h:
	Fn12686(m, f, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12798(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, i, f, j, b, g, k, l, h, d, n, o, p, q, r, s int32
	var t, u, c int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		c = e
		goto a
	}
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == f {
		c = f
		goto a
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(g)+212))
	if 1 < k {
		c = b
		goto a
	}
	if b == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l != 0 {
		c = b
		goto a
	}
	h = b
e:
	d = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n == 0 {
		h = d
		goto e
	}
	c = b
a:
	return c
b:
	c = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	return u
c:
	o = *(*int32)(unsafe.Add(a, uint32(g)+56))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if o < p {
		c = b
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 3 {
		c = b
		goto a
	}
	r = Fn12797(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	if r < 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 3 {
		goto d
	}
	goto g
h:
	return 0
}
func Fn12948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, g, o, b, h, p, i, j, q, r, k, s, t, l int32
	var u, d, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 < e {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	if l1 <= 0 {
		goto c
	}
d:
	return
a:
	f = e
	c = l1*24 + 20
	g = l1
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b = o + c
	h = b - 16
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p&1 != 0 {
		goto f
	}
	d = f
g:
	n = g + 1
	if n < d {
		f = d
		c = c + 24
		g = n
		goto e
	}
	goto b
f:
	i = b - 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto j
	}
k:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = u
	goto g
h:
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[q].(func(*base.Module, int32))(m, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto i
	}
l:
	return
j:
	s = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[s].(func(*base.Module, int32))(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto l
	}
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto d
}
func Fn12990(m *base.Module, l0 int32) {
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
	x = *(*int32)(unsafe.Add(a, _consts[22]))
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
	n = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[n].(func(*base.Module, int32))(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
l:
	k = *(*int32)(unsafe.Add(a, _consts[22]))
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
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
n:
	p = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[p].(func(*base.Module, int32))(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto o
g:
	Fn12287(m, g, 8903)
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
	u = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn12220(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var n, b, o, e, f, c, p, d, q, r, s, g, t, u, v, h int32
	var i, j, w, k, x, y, l, z, A int32
	_ = q
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l2 != 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 1 {
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch f - 2 {
	case 0, 19, 20, 21, 22:
		goto f
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		d = e
		goto d
	case 2, 3, 12:
		c = 36
		goto b
	case 4, 5, 6:
		goto g
	case 13:
		goto h
	case 14:
		goto i
	case 15, 23:
		goto j
	case 24:
		goto k
	default:
	}
	if f != 2000 {
		d = e
		goto d
	}
k:
	c = 20
b:
	p = *(*int32)(unsafe.Add(a, uint32(l3+c)))
	d = p
d:
	q = Fn13005(m, b+12, l3, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn12703(m, s, 9299296)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = d
	i = g
l:
	j = Fn12703(m, i, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = Fn12703(m, j, 9344683)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	Fn12997(m, l0, 2, l1, h, 0, k, l5, l6, l7, l8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto m
	}
e:
	m.G0 = b + 16
	return
c:
	Fn13006(m, b+12, l0, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = l2
	i = v
	goto l
i:
	c = 32
	goto b
g:
	c = 16
	goto b
j:
	c = 24
	goto b
f:
	c = 12
	goto b
h:
	c = 52
	goto b
a:
	return
m:
	z = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[z].(func(*base.Module, int32))(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[c].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2000
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	l = Fn13035(m, k+48, 10, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 <= l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, p, q, r, 16, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[t].(func(*base.Module, int32))(m, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return 0
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, f, g, h, 16, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
c:
	return b
}
func Fn13130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn13124(m, l0, d, l2, l3)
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
func Fn13171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, l, n, g, h, o, p, e, i, f, j, k, q, c int32
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	l = Fn27984(m, d+-48, 43, 9211318, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = g + 1
	o = Fn28015(m, h, 9212251)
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
	q = Fn28015(m, h, d+-48|1)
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
func Fn13191(m *base.Module, l0 int32) {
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
	x = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	n = Fn12663(m, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto h
	}
a:
	return
i:
	Fn12589(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto j
k:
	Fn12589(m, f)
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
	Fn12484(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	c = h
c:
	Fn12422(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto n
o:
	Fn12484(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto p
q:
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[v].(func(*base.Module, int32))(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13272(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = 8473025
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
func Fn13274(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = 8473025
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
func Fn13398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, g, l, c, n, o, d, p, q, e, r, s, t, h, u int32
	var v, w, i, x, y, z, f, b, A int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto f
	}
	g = -1
	if l0 == 0 {
		f = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		f = g
		goto b
	}
	c = 0
	if l0 == c {
		d = c
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		d = c
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = o
e:
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e < 0 {
		goto g
	}
	if e != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8984659, 27, 8539848)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 20, 229, h, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = -1
d:
	A = m.G0
	m.G0 = A + 32
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = f
	goto d
c:
	if 16385 <= uint32(l3) {
		goto h
	}
	y = Fn13760(m, l0, l1, l2, l3, l4)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		f = y
		goto b
	}
a:
	return 0
g:
	b = e
	goto d
h:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8984659, 33, 8539848)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 20, 334, i, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = -1
	goto d
}
func Fn13454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, b, f, i, o, g, j, p, k, d, q, r, s, e, t int32
	var u, v, w, x, y, z, A, l, B, C, D, E, F, h, G, H int32
	c = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	i = *(*int32)(unsafe.Add(a, uint32(f)+980))
	if i == c {
		d = c
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+976))
	g = o
	j = i
e:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g+16))))
	if l1 != p {
		goto f
	}
	d = g
c:
	if d == 0 {
		h = c
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)+672))
	e = Fn15710(m, q, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		h = c
		goto d
	}
	u = Fn15699(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = Fn15185(m, e, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= 0 {
		goto g
	}
	C = Fn15704(m, e, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < C {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15665(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
b:
	h = e
d:
	Fn15712(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return H
f:
	k = j - 1
	if k != 0 {
		g = g + 40
		j = k
		goto e
	}
	d = c
	goto c
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8988994, 5449, 8624718)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	Fn13998(m, l0, 80, 524294, l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, d, n, o, p, e, q, r, f, s, t int32
	var u, v, w, x, g, c int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn13491(m, l1, b+12, l2)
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
	q = Fn16903(m, e, l1)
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
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8989168, 138, 8405830)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 20, 247, d, d)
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
	Fn15665(m, u)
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
func Fn13916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, j, c, k, d, b, e, l, n, f, o, p, q, r, g int32
	var s, t int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + e
	if 4 <= uint32((b-e)&255) {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2252)))
	if p != b {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*uint8)(unsafe.Add(a, uint32(t)+768)) = uint8(b)
	return 1
b:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1648, 8686438)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn13998(m, l0, 50, 110, c, c)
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
	Fn15027(m, 8976935, 1655, 8686438)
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
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1667, 8686438)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn13998(m, l0, 47, 232, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn13920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, j, k, b, c, l, d, n, o, e, p, q, r, s, f, t int32
	var u, v, g, h int32
	if l2 != 16384 {
		goto c
	}
	g = 1
d:
	return g
b:
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2108)) = h
	return h
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2096))
	if i != 1 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(d)+116))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+40)))
	if o&8 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto b
	}
g:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1797, 8443969)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 50, 110, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
e:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1793, 8443969)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 110
	c = 0
	Fn13998(m, l0, b, b, c, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
h:
	u = Fn14021(m, l0, l4, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(772 <= e)&base.B2i32(e != 65536) != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn13929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15908(m, k, 8745505, 487)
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
	g = Fn15922(m, f, b, 8745505, 496)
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
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2331, 8843223)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 50, 159, d, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = d
		goto c
	}
a:
	return 0
}
func Fn13932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, j, c, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, d, y, e, f int32
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(b)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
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
	c = Fn13848(m, l0, l1)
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
	l = Fn15949(m, l1, 19, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	o = Fn15938(m, l1, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	s = Fn15952(m, l1, q, r, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	u = Fn15939(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
c:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2466, 8808644)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 80, 786691, d, d)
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
func Fn13934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, j, c, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, d, y, e, f int32
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2283)) = uint8(b)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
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
	c = Fn13848(m, l0, l1)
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
	l = Fn15949(m, l1, 20, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	o = Fn15938(m, l1, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	s = Fn15952(m, l1, q, r, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	u = Fn15939(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
c:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8976935, 2521, 8808780)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 80, 786691, d, d)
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
func Fn13939(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, b, h, i, s, d, j, t, k, u, l, v, n, o int32
	var p, e, q, w, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	f = c & 3
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 4 <= uint32(c) {
		goto b
	}
	p = g
c:
	e = p + 12
	q = f
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w & -4
	r = q - 1
	if r != 0 {
		e = e + 36
		q = r
		goto d
	}
a:
	return
b:
	b = g
	h = c & -4
e:
	i = b + 12
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	d = -4
	*(*int32)(unsafe.Add(a, uint32(i))) = s & d
	j = b + 48
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t & d
	k = b + 84
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u & d
	l = b + 120
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v & d
	n = b + 144
	o = h - 4
	if o != 0 {
		b = n
		h = o
		goto e
	}
	if f == 0 {
		goto a
	}
	p = n
	goto c
}
func Fn13973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	q = Fn15949(m, l1, 13172, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
c:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1821, 8767159)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	Fn13998(m, l0, 80, 786691, e, e)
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
	u = Fn15952(m, l1, s, t, 2)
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
func Fn14069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, e, f, g, d, h int32
	var i, j, k, l, n, o, p, q int64
	c = l3 - -64
	b = Fn15905(m, c, 8988631, 2795)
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
	Fn15026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8988631, 2798, 8555913)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 80, 524303, d, d)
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
func Fn14078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, d, e, f, q, i, r, s, t, u, g, j, k, l, v, w int32
	var n, x, y, b, c, z, A, h, B, o int32
	p = m.G0
	d = p - 16
	m.G0 = d
	e = 400
	f = 1533
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+136))
	if i == 0 {
		b = e
		c = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	t = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, r, s, d+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		b = e
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(g) {
		b = e
		c = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	*(*int32)(unsafe.Add(a, uint32(j)+256)) = g
	k = 786691
	l = 1540
	v = Fn15949(m, l1, 65279, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		b = k
		c = l
		goto b
	}
	n = 1
	x = Fn15952(m, l1, j, g, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		o = n
		goto c
	}
	b = k
	c = l
b:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8979249, c, 8443797)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, -1, b, h, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = h
c:
	m.G0 = d + 16
	return o
a:
	return 0
}
func Fn14148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, f, k, c, l, d, e, n, g, o, p int32
	if l2 < 0 {
		goto c
	}
	b = l2
d:
	if 2147483647 <= uint32(b) {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l) <= uint32(b) {
		goto f
	}
	if c != 0 {
		g = c
		goto b
	}
	d = 0
g:
	e = Fn15907(m, d, b+1, 8989020, 314)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if e != 0 {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	return 0
c:
	if l1 != 0 {
		h = Fn28022(m, l1)
		a = m.M
		b = h
		goto d
	}
	return 0
e:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8989020, 305, 8481834)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 13, 223, f, f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if l1 != 0 {
		goto h
	}
i:
	return 1
f:
	d = c
	goto g
h:
	if b != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(o+b))) = uint8(p)
	goto i
j:
	base.MemoryCopy(m, g, l1, b)
	goto k
}
func Fn14246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, d, q, r int32
	var s, t, u, v int32
	if l1 == 0 {
		goto b
	}
	e = Fn15168(m, l1, 9203405)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	b = Fn14198(m, 23330696)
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
	c = Fn16134(m, i)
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
	Fn14113(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14135(m, t, 5, 0)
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
	Fn14193(m, b, 23330696)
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
	Fn14113(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14223(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto g
f:
	d = Fn14198(m, 23330376)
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
func Fn14288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, i, e, j, k, f, l, g, n, o, h, p, q, c int32
	d = -1
	if l0 == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		c = d
		goto a
	}
	switch l1 - 79 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	if base.B2i32(l1 != 1)&base.B2i32(l1 != 128) == 0 {
		goto f
	}
g:
	if l0 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = i
i:
	if e != 0 {
		goto j
	}
	return 0
a:
	return c
j:
	if l0 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = o
l:
	p = Fn14304(m, h, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = p
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	return n
d:
	g = 0
	if l2 < g {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	return 1
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15908(m, j, 8974928, 161)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if l3 == 0 {
		goto m
	}
	f = Fn15919(m, l3, 8974928, 166)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	return base.B2i32(f != 0)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto g
h:
	e = 0
	goto i
b:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	return 1
k:
	h = 0
	goto l
}
func Fn14347(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, i, j, d, k, l, n, o, p, e, q, f, r, s int32
	var g int32
	_ = l
	b = Fn15906(m, 48, 8979535, 279)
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
	c = Fn16108(m)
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
	d = Fn15905(m, 15408, 8979535, 37)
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
	Fn15908(m, b, 8979535, 290)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
e:
	l = Fn14342(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8979535, 309, 8474307)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 32, 524320, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
}
func Fn14549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, q, b, d, r, g, h, s, i, e, j, k, t, f, l, u int32
	var n, v, w, x, y, o, z, p int32
	c = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = Fn14188(m, l2, b+12, l0)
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
	h = Fn14309(m, l1, g, d)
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
	Fn15908(m, v, 8980270, 107)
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
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8980270, 92, 8635485)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 13, 524301, o, o)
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
	l = Fn14309(m, l1, k+t, f)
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
func Fn14819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, D, c, E, F, G, r, i, e, f, j, H, k, I, s, t int32
	var J, u, g, l, K, n, L, v, w, N, x, h, o, O, p, P int32
	var y, z, Q, A, q, B, C, d int32
	b = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch E - 4 {
	case 0:
		goto e
	default:
		d = b
	case 2:
		goto f
	}
a:
	m.G0 = c + 16
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	d = 1
	goto a
c:
	f = e
	j = 8914743
g:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	k = Fn15868(m, H)
	a = m.M
	I = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	s = Fn15868(m, I)
	a = m.M
	if k != s {
		u = s
		goto h
	}
	t = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if J != 0 {
		f = f + t
		j = j + t
		goto g
	}
	u = k
h:
	if k-u == 0 {
		q = 23372144
		goto d
	}
	g = e
	l = 8915227
i:
	K = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	n = Fn15868(m, K)
	a = m.M
	L = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	v = Fn15868(m, L)
	a = m.M
	if n != v {
		x = v
		goto j
	}
	w = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if N != 0 {
		g = g + w
		l = l + w
		goto i
	}
	x = n
j:
	if n-x == 0 {
		q = 23372152
		goto d
	}
	h = e
	o = 8891173
k:
	O = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	p = Fn15868(m, O)
	a = m.M
	P = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	y = Fn15868(m, P)
	a = m.M
	if p != y {
		A = y
		goto l
	}
	z = 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Q != 0 {
		h = h + z
		o = o + z
		goto k
	}
	A = p
l:
	if p-A != 0 {
		d = b
		goto a
	}
	q = 23372160
d:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B < 0 {
		d = b
		goto a
	}
	C = B
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if i == 0 {
		d = b
		goto a
	}
	e = i
	goto c
f:
	F = Fn15999(m, l0, c+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto m
	}
	if F == 0 {
		d = b
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		e = r
		goto c
	}
	C = 4
	goto b
m:
	return 0
}
func Fn14824(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, c, d, e, j, f, k, g, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto e
	}
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto c
	}
	m.T0[e].(func(*base.Module, int32))(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if g == 0 {
		goto d
	}
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	Fn15879(m, 8, l0, l0+36)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn14853(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn14854(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn14404(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn15908(m, u, 8974425, 94)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15910(m, l0, 56, 8974425, 96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = m.G0
	m.G0 = x + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn14877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, j, k, e, l, n, c, f, g, o, h, p, q, r, s int32
	var t, i, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != n {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != p {
		goto b
	}
c:
	q = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
d:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8988868, 985, 8715958)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 16, 786689, e, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
b:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8988868, 989, 8715958)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 16, 101, i, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != f {
		goto f
	}
	g = 0
g:
	if g != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != o {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if h == 0 {
		goto c
	}
	if h == c {
		goto c
	}
	goto b
f:
	g = f
	goto g
}
func Fn14881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn14382(m)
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
	Fn14384(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = Fn14386(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c == 0 {
		e = d
		goto c
	}
	K = Fn14415(m, c, 2)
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
	O = Fn14450(m, c, N, c)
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
	S = Fn14399(m, l1, l2, c, Q, b, R)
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
	Fn14383(m, s)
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
func Fn15003(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn16524(m, u, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < v {
		goto b
	}
	Fn15528(m, l0)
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
	b = Fn15854(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = Fn15853(m, b, k)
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
	n = Fn28015(m, d, 8411140)
	a = m.M
	if n != 0 {
		goto h
	}
e:
	p = Fn15853(m, b, 9191706)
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
	o = Fn28015(m, d, 9206457)
	a = m.M
	if o != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn15078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, c, d, e, k, l, b, n, f, g, o, p, q, r, s int32
	var h, t int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f - g
	if g < f {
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
b:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	t = m.G0
	m.G0 = t + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if e == 0 {
		goto c
	}
	m.T0[e].(func(*base.Module, int32))(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l | 2
	goto f
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto h
}
func Fn15334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, w, b, j, g, k, x, l, n, o, d, p, q, h, r, y int32
	var s, t, e, z, A, B, C, u, v, D, E, F, G, i, H, I int32
	var J, f int32
	c = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if l0 == c {
		f = c
		goto b
	}
	if l2 != 0 {
		goto g
	}
	d = 0
h:
	p = 1
	if l1 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto c
	}
	h = l1
	r = q
i:
	y = Fn28015(m, 8991905, r)
	a = m.M
	if y == 0 {
		goto j
	}
	s = h + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		h = s
		r = t
		goto i
	}
c:
	e = 0
k:
	if d|e == 0 {
		f = p
		goto b
	}
	if e == 0 {
		goto d
	}
	z = Fn15988(m, e, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
	i = 0
e:
	Fn14404(m, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14406(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = b + 16
	return f
g:
	if l1 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto f
	}
	g = l1
	k = j
l:
	x = Fn28015(m, 8426841, k)
	a = m.M
	if x == 0 {
		goto m
	}
	l = g + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		g = l
		k = n
		goto l
	}
f:
	o = 0
n:
	d = o
	goto h
m:
	o = g
	goto n
j:
	e = h
	goto k
d:
	if d == 0 {
		goto o
	}
	B = Fn15988(m, d, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B == 0 {
		i = u
		goto e
	}
	v = u
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = Fn15325(m, l0, D, v)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		f = p
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = G
	goto e
a:
	return 0
o:
	v = 0
	goto p
}
func Fn15395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, d, f, b, g, h, i, j, k, l, n, o, p, c int32
	var q, r, s, t int64
	e = l5
	d = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(g)
	q = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	r = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	h = Fn15089(m, l0, l1)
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
	j = Fn15090(m, l0, f+-48, 32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		c = d
		goto a
	}
	l = Fn15090(m, l0, f+-50, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		c = d
		goto a
	}
	o = Fn15090(m, l0, l4, e)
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
func Fn15442(m *base.Module, l0 int32) int32 {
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
	w = Fn15437(m, t, l0+9, u, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		b = c
		goto b
	}
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8987148, 47, 8788550)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 16, 166, d, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = d
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn15434(m, l0+9, r)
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
	l = Fn15406(m, i, l0+9, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		b = c
		goto b
	}
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8987148, 37, 8788550)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 16, 166, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn15407(m, l0+9, g)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 1
	}
a:
	return 0
}
func Fn15496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8986797, 455, 8778964)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 6, 786690, d, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return -1
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8986797, 460, 8778964)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 6, 151, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return -1
f:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8986797, 465, 8778964)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 150, f, f)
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
func Fn15598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, g, h, e, i, j, k, b, l, n, o, p, q, r, c int32
	_ = j
	d = Fn15591(m, l0, l1)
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
	b = Fn15590(m, l0, l1, l2)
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
	j = Fn16143(m, e, 50, i, 0)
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
	q = Fn16138(m, p, 0)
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
func Fn15603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, e, g, h, i, j, k, d, l, n, o, p, c int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	e = Fn15591(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e <= 0 {
		c = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if h != 2 {
		c = 0
		goto b
	}
	switch l0 - 1 {
	case 0:
		goto d
	default:
	case 6:
		goto e
	}
c:
	d = Fn15590(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l0 != 7 {
		c = d
		goto b
	}
	if d <= 0 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = Fn16139(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = o
	c = d
b:
	m.G0 = b + 16
	return c
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = 50
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2 + 40
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	j = Fn16136(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = j
	goto c
}
func Fn15610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, b, l, s, t, u, v, w, x, y, z, c, e, A, f int32
	var B, n, o, C, p, q, D, E, g, F, h, i, j, k int32
	d = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	switch l0 - 7 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		k = d
	}
c:
	m.G0 = b + 16
	return k
a:
	*(*int32)(unsafe.Add(a, uint32(l2+i))) = h
	k = j
	goto c
f:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	v = Fn16008(m, u, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y
	e = z
g:
	A = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = Fn15868(m, A)
	a = m.M
	B = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	n = Fn15868(m, B)
	a = m.M
	if f != n {
		p = n
		goto h
	}
	o = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if C != 0 {
		c = c + o
		e = e + o
		goto g
	}
	p = f
h:
	if f-p != 0 {
		goto d
	}
	q = 1
	h = q
	i = 20
	j = q
	goto a
e:
	l = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t&6 != l {
		h = l
		i = 4
		j = 1
		goto a
	}
	k = d
	goto c
d:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn15027(m, 8986034, 2071, 8420897)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	g = 0
	Fn15028(m, 6, 524550, g, g)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		h = g
		i = 20
		j = 0
		goto a
	}
b:
	return 0
}
func Fn15611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, r, k, s, t, e, l, b, u, i, v, w, n, f, o int32
	var c, x, y, p, z, A, d, B, C, q, D, E, g, F, G, H int32
	h = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	j = Fn15676(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if j != 408 {
		goto g
	}
	v = Fn15588(m, h)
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
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	if x == f {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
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
	F = Fn28022(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = F
	G = Fn15590(m, l0, l1, l2)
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
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	Fn15027(m, 8986034, 1547, 8825069)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	q = 0
	Fn15028(m, 6, 224, q, q)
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
	k = Fn15674(m, h)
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
		l = 23447360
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
	l = 23447724
	goto f
B:
	b = 23447696
	goto a
A:
	b = 23447668
	goto a
z:
	b = 23447640
	goto a
y:
	b = 23447612
	goto a
x:
	b = 23447584
	goto a
w:
	b = 23447556
	goto a
v:
	b = 23447528
	goto a
u:
	b = 23447500
	goto a
s:
	b = 23447472
	goto a
r:
	b = 23447444
	goto a
q:
	b = 23447416
	goto a
p:
	b = 23447388
	goto a
D:
	i = 0
	goto E
h:
	d = 0
	goto d
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	d = A
	goto d
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	d = z
	goto d
l:
	return 1
}
func Fn15752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, d, u, v, aV, X, aW, w, k, Y, Z, aa, x, ab, ac, y int32
	var z, ad, ae, A, B, af, C, D, ag, E, F, ah, ai, aj, ak, al int32
	var am, an, ao, aX, G, ap, aq, H, ar, I, J, as, K, L, at, N int32
	var O, au, av, P, aw, ax, ay, l, az, e, b, aY, aZ, a0, f, aA int32
	var aB, Q, n, a1, g, aC, aD, aE, a2, a3, R, S, aF, aG, aH, aI int32
	var aJ, o, p, a4, c, a5, a6, a7, a8, aK, aL, T, q, a9, h, aM int32
	var aN, aO, ba, bb, U, V, aP, aQ, aR, aS, aT, r, s, aU, i, j int32
	var bc, W int32
	t = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = u - 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aV&4 != 0 {
		goto m
	}
	if u == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(aX+v<<2)))
	ap = 0
	aq = 16
	H = int32(uint32(G) >> (uint(aq) % 32))
	if H != 0 {
		goto o
	}
	ar = ap
p:
	if H != 0 {
		goto q
	}
	I = G
r:
	J = int32(uint32(I) >> 8)
	if J != 0 {
		goto s
	}
	as = 0
t:
	if J != 0 {
		goto u
	}
	K = I
v:
	L = int32(uint32(K) >> 4)
	if L != 0 {
		goto w
	}
	at = 0
x:
	if L != 0 {
		goto y
	}
	N = K
z:
	O = int32(uint32(N) >> 2)
	if O != 0 {
		goto A
	}
	au = 0
B:
	if O != 0 {
		goto C
	}
	av = N
D:
	P = v<<5 | base.B2i32(G != ap) | ar | as | at | au + base.B2i32(1 < uint32(av))
g:
	if l3 == 0 {
		goto h
	}
	if l2 != 0 {
		goto E
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ax = l3 << 1
	if aw != 0 {
		goto F
	}
	ay = ax
G:
	l = ay
	az = ax
H:
	e = 0
	if l < az {
		W = e
		goto i
	}
	if P < l {
		W = e
		goto i
	}
	b = Fn14407(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	aZ = Fn14486(m, b, 23346280, l)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		i = e
		j = b
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f != 0 {
		goto I
	}
	aA = 0
J:
	if aA == 0 {
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q != 0 {
		goto L
	}
	n = 1
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Q != a1 {
		o = n
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aC < g {
		o = n
		goto c
	}
	if Q != 0 {
		goto N
	}
	aD = -1
O:
	if g < aC {
		goto j
	}
	if g <= 0 {
		goto P
	}
	aE = g<<2 - 4
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	R = aE + a2
	S = a3 + aE
	aF = g + 1
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(aH) < uint32(aG) {
		o = n
		goto c
	}
	if uint32(aG) < uint32(aH) {
		goto j
	}
	aI = 4
	aJ = aF - 1
	if 2 <= aJ {
		R = R - aI
		S = S - aI
		aF = aJ
		goto Q
	}
	p = 0
e:
	if 0 < p {
		goto R
	}
	c = b
k:
	a5 = Fn14748(m, l4, b, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		i = e
		j = b
		goto b
	}
	a7 = Fn14496(m, l4, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		i = e
		j = b
		goto b
	}
	if c != 0 {
		goto S
	}
	aK = 0
T:
	if aK == 0 {
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if T != 0 {
		goto V
	}
	q = 1
W:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != a9 {
		r = q
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aM < h {
		r = q
		goto d
	}
	if T != 0 {
		goto X
	}
	aN = -1
Y:
	if h < aM {
		goto l
	}
	if h <= 0 {
		goto Z
	}
	aO = h<<2 - 4
	ba = *(*int32)(unsafe.Add(a, uint32(l4)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	U = aO + ba
	V = bb + aO
	aP = h + 1
aa:
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(aR) < uint32(aQ) {
		r = q
		goto d
	}
	if uint32(aQ) < uint32(aR) {
		goto l
	}
	aS = 4
	aT = aP - 1
	if 2 <= aT {
		U = U - aS
		V = V - aS
		aP = aT
		goto aa
	}
	s = 0
f:
	if 0 <= s {
		goto k
	}
	i = 1
	j = b
b:
	Fn14406(m, j)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	W = i
i:
	return W
m:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < X {
		goto ab
	}
	an = t
ac:
	if u != 0 {
		goto ad
	}
	ao = 0
ae:
	P = ao
	goto g
ab:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	w = aW
	k = v
	Y = t
	Z = X
	aa = t
af:
	if k != 0 {
		goto ag
	}
	x = -1
ah:
	ab = 0
	ac = 16
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	z = int32(uint32(y) >> (uint(ac) % 32))
	if z != 0 {
		goto ai
	}
	ad = ab
aj:
	ae = 0
	if z != 0 {
		goto ak
	}
	A = y
al:
	B = int32(uint32(A) >> 8)
	if B != 0 {
		goto am
	}
	af = ae
an:
	if B != 0 {
		goto ao
	}
	C = A
ap:
	D = int32(uint32(C) >> 4)
	if D != 0 {
		goto aq
	}
	ag = 0
ar:
	if D != 0 {
		goto as
	}
	E = C
at:
	F = int32(uint32(E) >> 2)
	if F != 0 {
		goto au
	}
	ah = 0
av:
	if F != 0 {
		goto aw
	}
	ai = E
ax:
	if k != 0 {
		goto ay
	}
	aj = ad | base.B2i32(y != ae) | af | ag | ah + base.B2i32(1 < uint32(ai))
az:
	ak = (x^-1)&32 + Y + aj
	al = 1
	am = Z - al
	if am != 0 {
		w = w + 4
		k = k - al
		Y = ak
		Z = am
		aa = x
		goto af
	}
	an = ak
	goto ac
ag:
	x = aa
	goto ah
ai:
	ad = ac
	goto aj
ak:
	A = z
	goto al
am:
	af = 8
	goto an
ao:
	C = B
	goto ap
aq:
	ag = 4
	goto ar
as:
	E = D
	goto at
au:
	ah = 2
	goto av
aw:
	ai = F
	goto ax
ay:
	aj = ab
	goto az
ad:
	ao = an
	goto ae
n:
	P = 0
	goto g
o:
	ar = aq
	goto p
q:
	I = H
	goto r
s:
	as = 8
	goto t
u:
	K = J
	goto v
w:
	at = 4
	goto x
y:
	N = L
	goto z
A:
	au = 2
	goto B
C:
	av = O
	goto D
h:
	aU = 0
	i = aU
	j = aU
	goto b
E:
	l = l2
	az = l3 << 1
	goto H
F:
	ay = aw
	goto G
a:
	return 0
I:
	aA = b
	goto J
K:
	if b != 0 {
		goto aA
	}
	aB = base.B2i32(f != 0)
aB:
	p = aB
	goto e
aA:
	aB = -1
	goto aB
L:
	n = -1
	goto M
c:
	p = o
	goto e
N:
	aD = 1
	goto O
j:
	o = aD
	goto c
P:
	p = 0
	goto e
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = a4
	goto k
S:
	aK = l4
	goto T
U:
	if l4 != 0 {
		goto aC
	}
	aL = base.B2i32(c != 0)
aD:
	s = aL
	goto f
aC:
	aL = -1
	goto aD
V:
	q = -1
	goto W
d:
	s = r
	goto f
X:
	aN = 1
	goto Y
l:
	r = aN
	goto d
Z:
	s = 0
	goto f
}
func Fn15878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, k, c, l, d, h, n, o, p, i, q, r, s, e, f int32
	var t, u, j, v int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		c = g
		goto c
	}
	b = Fn16511(m)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8989130, f, 8996837)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 15, e, j, j)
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
	o = Fn16524(m, n, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10110
	goto f
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Fn16530(m, q, l1, l2)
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
func Fn15924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = Fn28022(m, i)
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
func Fn16006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, i, b, j, k, f, g, l, e, n, o, p, q, r, h, s int32
	var t, u, v, d int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 != 0 {
		goto d
	}
e:
	d = 1
b:
	m.G0 = b + 16
	return d
d:
	j = Fn16007(m, l0, l1, 0, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto f
	}
	e = Fn15905(m, f, 8978721, 1647)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	o = Fn16007(m, l0, l1, e, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		h = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15910(m, e, q, 8978721, 1653)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = c
		goto b
	}
a:
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn15910(m, s, t, 8978721, 1658)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	goto e
f:
	g = Fn15906(m, 1, 8978721, 1641)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == 0 {
		d = c
		goto b
	}
	h = g
	goto c
}
func Fn16074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, p, b, q, r, s, e, f, t, u, v, w, c, g, x int32
	var d, y, z, A, h, i, j, B, C, k, D, E, l, F int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = Fn16364(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+92))
	if base.B2i32(s != 0) == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if f != 0 {
		goto e
	}
	c = e
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if g == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = 0
	y = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, x, l1, l2, l3, l4, d, d, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	h = A
	i = y
h:
	j = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if j != 0 {
		goto i
	}
c:
	k = i
j:
	l = k
k:
	F = m.G0
	m.G0 = F + 32
	return l
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = Fn16348(m, l1, l2, l3, l4)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		l = D
		goto k
	}
a:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = m.T0[f].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		k = 0
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	c = w
	goto f
g:
	h = c
	i = 0
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[j].(func(*base.Module, int32))(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, w, l, b, c, e, x, n, y, z, f, g, h, o, p, q int32
	var i, r, j, s, t, A, u, v, B, C, D, d int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = k - w
	if l != 0 {
		d = l
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch k {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
		d = 0
	}
a:
	return d
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = C - D
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		goto h
	}
	B = Fn28015(m, u, v)
	a = m.M
	return B
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == 0 {
		goto j
	}
	A = Fn28015(m, s, t)
	a = m.M
	return A
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = e - x
	if n != 0 {
		d = n
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = 0
	if e == f {
		j = f
		goto b
	}
	g = y
	h = z
	o = e
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == q {
		goto l
	}
	j = p - q
b:
	return j
l:
	i = 1
	r = o - i
	if r != 0 {
		g = g + i
		h = h + i
		o = r
		goto k
	}
	j = f
	goto b
i:
	return -1
j:
	return 1
g:
	return -1
h:
	return 1
}
func Fn16303(m *base.Module, l0 int64, l1 int32, l2 int32) {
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
	Fn15806(m, N, 10312)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn15802(m, P)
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
	Fn15908(m, c, 8973990, 224)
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
func Fn16342(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, d, e, f, l, n, o, p, g, c, h, i, q, r int32
	var s, t, u, v, w int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	b = l0
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d - e
	if e < d {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.T0[o].(func(*base.Module, int32))(m, l)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == g {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h - i
	if i < h {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15908(m, q, 8987268, 73)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn16042(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15908(m, c, 8987268, 76)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	Fn15908(m, b, 8987268, 399)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f != 0 {
		b = f
		goto e
	}
b:
	w = m.G0
	m.G0 = w + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn16431(m *base.Module, l0 int32) int32 {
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
	b = Fn16415(m, 0, c+12, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = Fn16430(m, b, v)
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
	i = Fn16144(m, B)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8987218, 690, 9162038)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 4, 524292, h, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = e
	goto c
i:
	Fn16445(m, b)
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
func Fn16890(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn17053(m, l0, 0)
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
	z = Fn17053(m, l1, 0)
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
func Fn16953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, l, i, n, o, b, p, q, r, s, f, d, t, u int32
	var v, e, g, w, x, y, h int32
	j = m.G0
	c = j - 32
	m.G0 = c
	if l1 == 0 {
		goto e
	}
	if 9 <= uint32(l1) {
		goto f
	}
	g = l1*24 + 25511560
g:
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, g, l0, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x
c:
	m.G0 = c + 32
	return h
e:
	k = Fn16954(m, 910, l0, l2|8)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		h = k
		goto c
	}
a:
	return 0
h:
	f = *(*int32)(unsafe.Add(a, _consts[144]))
	d = 0
	if f == d {
		e = d
		goto b
	}
	if b < 0 {
		e = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t <= b {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u+b<<2)))
	e = v
b:
	g = e
	goto g
f:
	i = *(*int32)(unsafe.Add(a, _consts[144]))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	Fn16531(m, i)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[144]))
	b = Fn16522(m, o, c+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b < 0 {
		goto d
	}
	if uint32(b) < 2147483640 {
		goto h
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[145]))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
	goto c
}
func Fn17254(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, j, k, b, l, d, e, n, f, o, p, q, r, s, t int32
	var g, u, v, w, h, x int32
	c = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < c {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto b
	}
	b = Fn15922(m, l0, 416, 8976255, 68)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, b, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = t
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15910(m, g, u, 8976255, 86)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15908(m, b, 8976255, 87)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	h = 0
h:
	x = m.G0
	m.G0 = x + 32
	return h
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = Fn15922(m, e, (n+15)&-16, 8976255, 76)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if f == 0 {
		g = c
		goto g
	}
	goto e
f:
	h = b
	goto h
}
func Fn17256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, f, g, h, i, j, c, k, l, n, d, o, p, q, r, s int32
	var t, u, v, e int32
	var w int64
	b = 0
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	g = f&254 | l6
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(g)
	if l1 == b {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != l2 {
		goto c
	}
	if l2 == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+28, l1, l2)
b:
	if l3 != 0 {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	e = b
g:
	return e
c:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8976255, 105, 8474032)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 105, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
d:
	if l4 == 12 {
		p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = p
		w = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0)+140)) = w
		goto e
	}
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8976255, 112, 8474032)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 109, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
f:
	u = Fn17263(m, l0, l5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
	goto g
}
func Fn17615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8980702, 540, 8607718)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 114, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = 0
		goto b
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8980702, 545, 8607718)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 106, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = 0
	goto b
f:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8980702, 550, 8607718)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 102, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn17629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	p = Fn17627(m, l0, l1, l2, l4, l5)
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
	j = Fn17627(m, l0, b+14, l2, b+15, 0)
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
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8982025, 320, 8607687)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 106, h, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = c
	goto b
}
func Fn17695(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15911(m, h, 64)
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
func Fn18094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, n, b, o, p, q, r, s, t, u, v, h, w, e int32
	var x, i, j, k, f, y, z, g int32
	c = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	b = Fn17074(m, d+12, l1, c, c, 1)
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
	s = Fn15488(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1034 {
		goto e
	}
	e = Fn15671(m, b)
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
	Fn15665(m, b)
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
	Fn15665(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = c
	goto b
e:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8988551, 876, 9010986)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 219, h, h)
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
func Fn18095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, n, b, o, p, q, r, s, t, u, v, h, w, e int32
	var x, i, j, k, f, y, z, g int32
	c = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	b = Fn17074(m, d+12, l1, c, c, 1)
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
	s = Fn15488(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1035 {
		goto e
	}
	e = Fn15671(m, b)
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
	Fn15665(m, b)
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
	Fn15665(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = c
	goto b
e:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8988551, 876, 9010986)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 219, h, h)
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
func Fn18097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, n, b, o, p, q, r, s, t, u, v, h, w, e int32
	var x, i, j, k, f, y, z, g int32
	c = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	b = Fn17074(m, d+12, l1, c, c, 1)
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
	s = Fn15488(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1088 {
		goto e
	}
	e = Fn15671(m, b)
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
	Fn15665(m, b)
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
	Fn15665(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = c
	goto b
e:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8988551, 876, 9010986)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 219, h, h)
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
func Fn18468(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn28015(m, 8714391, g)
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
	q = Fn15974(m, e, l0+4)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn15027(m, 8966495, 38, 8611994)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn15028(m, 57, 252, 8909657, c)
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
func Fn18597(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn28015(m, 8774738, g)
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
	q = Fn15981(m, e, -1)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn15027(m, 8968881, 233, 8614510)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn15028(m, 57, 252, 8909657, c)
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
func Fn18643(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn28015(m, 8775263, d+1)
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
	p = Fn15981(m, b, -1)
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
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn15027(m, 8968155, 312, 8613910)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn15028(m, 57, 252, 8909657, c)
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
func Fn18661(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn28015(m, 8775263, d+1)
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
	p = Fn15981(m, b, -1)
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
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn15027(m, 8968923, 173, 8614567)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn15028(m, 57, 252, 8909657, c)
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
func Fn18670(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn28015(m, 8774738, g)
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
	q = Fn15981(m, e, -1)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn15027(m, 8968373, 157, 8614597)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn15028(m, 57, 252, 8909657, c)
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
func Fn18680(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn28015(m, 8774738, g)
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
	q = Fn15981(m, e, -1)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn15027(m, 8965779, 164, 8613415)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn15028(m, 57, 252, 8909657, c)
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
func Fn18707(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn28015(m, 8775263, d+1)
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
	p = Fn15981(m, b, -1)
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
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn15027(m, 8968073, 245, 8613880)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn15028(m, 57, 252, 8909657, c)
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
func Fn18719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, i, j, k, b, l, n, o, p, c, q, d, r, s, e int32
	var t, u, v, w, x, y, z, f int32
	g = Fn18720(m, l0, l3)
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
	y = Fn18714(m, d, u, v, w, x, 1, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
	goto c
d:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8985518, 579, 8778917)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 132, b, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
e:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8985518, 584, 8778917)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 136, c, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
f:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8985518, 591, 8778917)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 129, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
}
func Fn18733(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn28015(m, 8775263, d+1)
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
	p = Fn15981(m, b, -1)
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
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn15027(m, 8967860, 237, 8613820)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn15028(m, 57, 252, 8909657, c)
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
func Fn18862(m *base.Module, l0 int32) {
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
	Fn15910(m, b, c, 8977466, 1387)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn14853(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn14406(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn14406(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn14406(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn14406(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14406(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, r, 8977466, 1394)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15908(m, t, 8977466, 1395)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15908(m, v, 8977466, 1396)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15908(m, x, 8977466, 1397)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn15908(m, z, 8977466, 1398)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15908(m, B, 8977466, 1399)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15908(m, l0, 8977466, 1400)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto c
	}
a:
	return
}
func Fn18933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, j, k, e, l, n, f, o, p, g, h, q, r, s, c, t int32
	var u, v, w, i, x, y, z, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto e
	}
	j = Fn15976(m, d, l2)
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
	l = Fn15976(m, e, l3)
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
	o = Fn15976(m, f, l4)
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
	v = Fn15969(m, c, t, 8991905, l0+9, u)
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
	q = Fn15976(m, g, h)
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
	y = Fn15969(m, 0, s, 8426841, i, x)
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
func Fn18945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	K = Fn15175(m, A)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	N = Fn15168(m, B, K)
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
func Fn19076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn15956(m)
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
	s = Fn15969(m, c, h, 8426841, i, r<<2)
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
	f = Fn15966(m, c)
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
	Fn16015(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = A
b:
	Fn15957(m, c)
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
	x = Fn15969(m, c, 0, 8991905, u, w<<1)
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
func Fn19205(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, p, d, e, f, g, q, h, i, r, s, t, u, j, k int32
	var v, l, n, w, x, y, o, z int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		goto d
	}
	j = h
	k = b
e:
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, k, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n == 0 {
		goto b
	}
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	d = p
g:
	e = *(*int32)(unsafe.Add(a, _consts[146]))
	if e == 0 {
		goto h
	}
	g = e
i:
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, d, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
j:
	return
f:
	d = 0
	goto g
h:
	f = *(*int32)(unsafe.Add(a, _consts[147]))
	if f == 0 {
		goto j
	}
	g = f
	goto i
a:
	return
k:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8985154, 70, 8462733)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 182, o, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
d:
	r = m.T0[i].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = t
	k = u
	goto e
}
func Fn19276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, j, k, c, d, l, b, n, o, p, e, q, f, r, s int32
	var t, u, v, g, w int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 1 {
		goto c
	}
	b = Fn16370(m, l3, 1, l2, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	f = Fn19296(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	s = Fn16379(m, b, l5, l6)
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
	Fn16371(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return base.B2i32(f != 0)
c:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8987716, 103, 8790299)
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
	Fn15028(m, 57, c, d, d)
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
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8987716, 109, 8790299)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524324, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
e:
	Fn16371(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
}
func Fn19451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, b, i, d, e, f, j, p, g, k, l, n, q, r, s int32
	var t, u, h int32
	c = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	if l0 == c {
		h = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if l1 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		goto c
	}
	d = l1
	e = i
	f = c
	j = c
d:
	p = Fn28015(m, 8755866, e)
	a = m.M
	if p != 0 {
		goto e
	}
	if f != 0 {
		goto f
	}
	g = d
	k = d
g:
	l = d + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		d = l
		e = n
		f = k
		j = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
c:
	q = Fn19447(m, l0, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = q
b:
	m.G0 = b + 16
	return h
f:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8967561, 148, 8611215)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	goto b
e:
	g = j
	k = f
	goto g
a:
	return 0
}
func Fn19486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	l = Fn16356(m, k, b, 32, 0)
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
	g = Fn17750(m, o, p, l4, l5, l0+8, q, c, r, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == l0+268 {
		f = g
		goto c
	}
	Fn15911(m, b, 32)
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
func Fn19748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, d, e, a, o, g, h, i, j, k, l, f, p, n int32
	if 1073741824 <= uint32(l3) {
		c = l1
		d = l2
		e = l3
		for {
			a = 1073741824
			o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			g = 1
			Fn19746(m, d, c, a, l0+128, l0+32, l0+256, l0+384, int32(uint32(o)>>(uint(g)%32))&g)
			b = m.M
			h = c + a
			i = d + a
			j = e - a
			if e < a {
				c = h
				d = i
				e = j
				continue
			}
			break
			break
		}
		k = h
		l = i
		f = j
	} else {
		k = l1
		l = l2
		f = l3
	}
	if f != 0 {
		p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
		n = 1
		Fn19746(m, l, k, f, l0+128, l0+32, l0+256, l0+384, int32(uint32(p)>>(uint(n)%32))&n)
		b = m.M
	} else {
	}
	return 1
}
func Fn19873(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn28015(m, 8774738, g)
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
	q = Fn15981(m, e, -1)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn15027(m, 8968965, 137, 8614627)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn15028(m, 57, 252, 8909657, c)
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
func Fn19884(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn28015(m, 8774738, g)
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
	q = Fn15981(m, e, -1)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn15027(m, 8968031, 124, 8613639)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn15028(m, 57, 252, 8909657, c)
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
func Fn19955(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn28022(m, b-1)
	a = m.M
	e = b + k&1073741823
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l == 0 {
		goto a
	}
	c = e
e:
	n = Fn28015(m, c, l1)
	a = m.M
	o = Fn28022(m, c)
	a = m.M
	d = c + o&1073741823 + 1
	if n == 0 {
		goto f
	}
	p = Fn28022(m, d)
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
func Fn19978(m *base.Module, l0 int32) int32 {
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
	Fn19918(m, h, 8467934, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 93796
	*(*int32)(unsafe.Add(a, uint32(b))) = 8796958
	Fn19918(m, 21, 9006668, b)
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
	e = Fn19982(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn19921(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
c:
	o = Fn19983(m, c, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
i:
	Fn19996(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = g
	goto b
f:
	Fn19981(m, c, l0)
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
func Fn19994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, o, f, g, p, b, h, i, q, r, s, t, c, j, k int32
	var l, u, v, w, n int32
	d = 23768744
	if l0 == 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if e == 0 {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(o) <= uint32(l1) {
		goto b
	}
	b = e + l1*40
a:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	i = 514
	if h&i != i {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if q != 1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = r
d:
	if l0 != 0 {
		goto g
	}
h:
	return c
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 25
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = g
	Fn19992(m, f, g)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = d
		goto a
	}
e:
	return 0
c:
	if h&1 != 0 {
		c = 0
		goto d
	}
	s = Fn19937(m, b, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	c = s
	goto d
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 0 {
		goto i
	}
f:
	v = Fn19983(m, j, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	n = v
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	goto h
i:
	l = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if u == l {
		n = l
		goto j
	}
	goto f
	goto f
}
func Fn20041(m *base.Module, l0 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[148]))
	if b != 0 {
		goto e
	}
f:
	Fn20037(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[149]))
	if c == 0 {
		goto b
	}
	m.T0[c].(func(*base.Module))(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn20239(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
b:
	Fn20239(m, l0)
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
	u = Fn20237(m, l0, 1)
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
	k = Fn20030(m, l0, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn20239(m, l0)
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
func Fn20191(m *base.Module, l0 int32, l1 int32) {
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
	Fn19923(m, l0, l1)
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
	i = *(*int32)(unsafe.Add(a, _consts[150]))
	if i != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, _consts[154]))
	m.T0[r].(func(*base.Module, int32))(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
g:
	j = *(*int32)(unsafe.Add(a, _consts[151]))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 25704416
	o = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = o - k
	p = 25704452
	q = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = q - 1
	goto h
}
func Fn20301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn20035(m, f, g, g)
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
	i = Fn20256(m, q, l1, l2)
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
	t = Fn20009(m, b)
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
func Fn20330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, n, e, c, o, f, g, p, h, q, i, r, j, b, s, t int32
	var u, v, k, w, x, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto a
	}
	c = e
e:
	if l1 != 0 {
		goto f
	}
	f = e
g:
	g = Fn20035(m, f, l1, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if g != 0 {
		l = g
		goto h
	}
a:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if q == 0 {
		goto c
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(i)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if j == i {
		goto c
	}
	b = j
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if s&16 == 0 {
		goto d
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u != l1 {
		goto d
	}
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		b = k
		goto i
	}
c:
	w = Fn20357(m, d, l1, 0, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	l = w
h:
	return l
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h != 0 {
		c = h
		goto e
	}
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if o != l1 {
		goto j
	}
	f = c
	goto g
b:
	return 0
}
func Fn20345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, i, j, k, c, l, e, f, n, o, p, q, r, s int32
	var t, g int32
	d = Fn20339(m, l0)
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
	f = Fn20355(m, l0, int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(e)%32))^base.I32_rotr(c, e))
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
func Fn20519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, d, b, f, g, h, i, j, k, l, n, o, p, q, r int32
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn20518(m, d, 172, l2, 1)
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
	Fn19984(m, l0, 9031394, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p | 8
	Fn20525(m, l0, b)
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
	Fn20133(m, d, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, h, i, j, k, f, l, n, o, b, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e << 1
	c = e<<5 | 8
	h = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(h) <= uint32(l1) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(i) <= uint32(l1) {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(j) {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
	if uint32(c) <= uint32(k) {
		goto c
	}
a:
	f = Fn19944(m, l0, l1, base.I64_extend_i32_u(c))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if f != 0 {
		b = f
		goto d
	}
	Fn20133(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l2 != 0 {
		goto g
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
	d = b + g<<4
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l2
	return b
c:
	b = l1
	goto d
f:
	if 129 <= uint32(c) {
		goto a
	}
	goto c
b:
	return 0
g:
	Fn19924(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn20666(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn19924(m, e, c)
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
	r = Fn20565(m, d, l1, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = d
	c = r
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14067
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14068
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	j = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(j)
	if l1 == 0 {
		goto h
	}
	k = Fn20528(m, b+4, l1)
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
	p = Fn20713(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto d
	}
a:
	return
g:
	Fn20546(m, l0, c, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20720(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, f, b, F, G, g, H, h, I, i, q, r, s, t, j int32
	var d, J, c, K, L, k, N, l, O, n, u, v, w, x, o, e int32
	var P, y, z, A, B, p, C, Q int32
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 1 < uint32((f-43)&255) {
		p = l0
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto e
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 1 < uint32((g-43)&255) {
		j = b
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = Fn20720(m, H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = Fn20720(m, I)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if q&268435457 != 268435456 {
		goto f
	}
g:
	if g == 44 {
		goto h
	}
	s = i
i:
	d = s
j:
	J = m.G0
	m.G0 = J + 32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto k
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((k-43)&255) {
		o = c
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = Fn20720(m, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = Fn20720(m, O)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if u&268435457 != 268435456 {
		goto l
	}
m:
	if k == 44 {
		goto n
	}
	w = n
o:
	e = w
p:
	P = m.G0
	m.G0 = P + 32
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y&268435457 != 268435456 {
		goto q
	}
r:
	if f == 44 {
		goto s
	}
	A = e
t:
	C = A
u:
	Q = m.G0
	m.G0 = Q + 32
	return C
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	C = p
	goto u
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = j
	goto j
v:
	if base.B2i32(q&536870913 != 536870912)&base.B2i32(r&268435457 != 268435456) != 0 {
		j = b
		goto b
	}
	if g == 44 {
		goto w
	}
	t = h
x:
	j = t
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r&536870913 != 536870912 {
		goto v
	}
	goto g
h:
	s = h
	goto i
w:
	t = i
	goto x
y:
	if base.B2i32(y&536870913 != 536870912)&base.B2i32(z&268435457 != 268435456) != 0 {
		p = l0
		goto a
	}
	if f == 44 {
		goto z
	}
	B = d
A:
	p = B
	goto a
k:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = o
	goto p
B:
	if base.B2i32(u&536870913 != 536870912)&base.B2i32(v&268435457 != 268435456) != 0 {
		o = c
		goto c
	}
	if k == 44 {
		goto C
	}
	x = l
D:
	o = x
	goto c
l:
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if v&536870913 != 536870912 {
		goto B
	}
	goto m
n:
	w = l
	goto o
C:
	x = n
	goto D
q:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&536870913 != 536870912 {
		goto y
	}
	goto r
s:
	A = d
	goto t
z:
	B = e
	goto A
}
func Fn20730(m *base.Module, l0 int32) int32 {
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
func Fn20757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, g, b, h, i, j, e, k int32
	var c int64
	if l2 == 0 {
		return l1
	}
	f = Fn28022(m, l2)
	a = m.M
	d = f & 1073741823
	if d == 0 {
		return l1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19943(m, g, base.I64_extend_i32_u(d+53))
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if b == 0 {
		return l1
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	i = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(i)
	j = 114
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	e = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if d != 0 {
		base.MemoryCopy(m, e, l2, d)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d+e))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8704
	return b
}
func Fn20771(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, k, l, d, b, e, n, o, f, g, h, i, p, q, r, s int32
	var j, t int32
	_ = p
	c = l2
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	if l1 == 0 {
		goto a
	}
	d = l1
d:
	b = d
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e&532480 == 0 {
		goto f
	}
	if e&524288 != 0 {
		goto g
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f != 114 {
		i = f
		goto b
	}
	g = b + 12
h:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		b = h
		goto e
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c)
i:
	t = m.G0
	m.G0 = t + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto a
k:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c)
	if c != i&255 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn20771(m, l0, r, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j != 0 {
		d = j
		goto d
	}
	goto j
b:
	goto k
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	i = n
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = o + 8
	goto h
l:
	p = Fn20772(m, l0, d, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto i
	}
m:
	return
}
func Fn20949(m *base.Module, l0 int32) {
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
	j = Fn20083(m, l0, 24)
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
	Fn19989(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto i
g:
	Fn19989(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn20996(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn20986(m, l0, l1, l2, 2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8875896
	c = Fn19948(m, 8503901, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn19988(m, g, c, -1, d, -1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[150]))
	if j != 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, _consts[154]))
	m.T0[s].(func(*base.Module, int32))(m, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	return
d:
	k = *(*int32)(unsafe.Add(a, _consts[151]))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 25704416
	p = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = p - l
	q = 25704452
	r = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = r - 1
	goto e
}
func Fn21060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, c, l, f, n, g, o, p, q, r, s, d int32
	var e int32
	h = m.G0
	b = h - 112
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	j = Fn19928(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	e = 0
c:
	m.G0 = b + 112
	return e
a:
	return 0
d:
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19933(m, b+8, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(g)
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == g {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if p&4 != 0 {
		goto b
	}
	q = Fn19946(m, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
f:
	if d != 0 {
		e = d
		goto c
	}
	goto e
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = s
	goto f
}
func Fn21291(m *base.Module, l0 int32) int32 {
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
	Fn21292(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = Fn19978(m, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[150]))
	if j != 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, _consts[154]))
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
	x = Fn20134(m, w)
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
	k = *(*int32)(unsafe.Add(a, _consts[151]))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 25704416
	p = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = p - l
	q = 25704452
	r = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = r - 1
	goto e
}
func Fn21344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, e, c, s, k, t, u, l, v, i, d, n, o, b, w int32
	var p, f, x, q, r, j int32
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	if l2 == g {
		f = g
		goto a
	}
	h = l1
	e = l2
c:
	c = Fn21345(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if c == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = base.B2i32(i == d)
	if i == d {
		f = n
		goto a
	}
	o = i - d
	if uint32(o) < uint32(e) {
		goto f
	}
	b = e
g:
	if b != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + d
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = w + b
	p = e - b
	if p != 0 {
		h = h + b
		e = p
		goto c
	}
	f = n
a:
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x != 0 {
		goto j
	}
	q = 81
k:
	if f != 0 {
		goto l
	}
	r = 0
m:
	j = r
b:
	return j
d:
	return 0
e:
	k = 27
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(t) < uint32(u) {
		j = k
		goto b
	}
	l = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if v&l == 0 {
		f = l
		goto a
	}
	j = k
	goto b
f:
	b = o
	goto g
h:
	base.MemoryCopy(m, c+d+16, h, b)
	goto i
j:
	q = 0
	goto k
l:
	r = q
	goto m
}
func Fn21346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn21347(m, l0)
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
func Fn21408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, c, h, d, i, j, k, l, n, e, o, p, q, r int32
	var s, t int32
	_ = s
	f = m.G0
	b = f - 1040
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if g&1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if h&8 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if d != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k <= 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn21519(m, l1, l0, 8953034, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if e == -1 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+236)))
	if o != 3 {
		goto a
	}
	p = Fn22177(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p < 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+80))
	s = Fn12024(m, r, b+16, 1024, 0)
	a = m.M
a:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(t)
	m.G0 = b + 1040
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i <= 0 {
		goto b
	}
	goto e
c:
	return 0
}
func Fn21553(m *base.Module, l0 int32) {
	a := m.M
	var g, o, h, i, c, p, d, j, b, q, r, e, k, s, t, u int32
	var v, w, x, l, y, f, n int32
	g = 0
	if l0 == g {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = h
	c = g
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = p + c<<2
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto d
	}
	f = i
e:
	n = c + 1
	if uint32(n) < uint32(f) {
		i = f
		c = n
		goto c
	}
a:
	return
d:
	b = j
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r - 1
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != 0 {
		b = l
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = y
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[u].(func(*base.Module, int32))(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, b+16, s, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto j
	}
b:
	return
}
func Fn21582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn28008(m, l1, 58, l2)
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
	s = Fn28008(m, a, 13, i)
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
	v = Fn21580(m, l0, l1, o, a, t)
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
	u = Fn28008(m, a, 10, i)
	b = m.M
	j = u
	goto f
g:
	t = j - a
	goto h
i:
	return 0
}
func Fn21602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, c, n, d, o, h, i, p, j, e, f, q, g int32
	k = m.G0
	b = k - 16
	m.G0 = b
	if uint32(l1) <= 307199 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	j = p + l1
	if j != 0 {
		e = 307200
		f = j
		goto a
	}
	g = 0
b:
	m.G0 = b + 16
	return g
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn21514(m, l0, 8433034, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	g = 56
	goto b
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2276))
	c = l + l1
	*(*int32)(unsafe.Add(a, uint32(l0)+2276)) = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	d = n + l1
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = d
	if l2 == 0 {
		goto e
	}
f:
	h = 307200
	if uint32(h) < uint32(d) {
		e = h
		f = d
		goto a
	}
	i = 6144000
	if uint32(i) < uint32(c) {
		e = i
		f = c
		goto a
	}
	g = 0
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = o + l1
	goto f
d:
	return 0
}
func Fn21676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn21677(m, e)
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
	Fn21514(m, l0, 8997973, 0)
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
func Fn21886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, c, f, g, k, h, e, l, n, o, p, b, q, i, r, s int32
	var t, u, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if f != 0 {
		e = f
		goto b
	}
	g = Fn21887(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if g != 0 {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if h != 0 {
		e = h
		goto b
	}
	b = 23
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if q&8 == 0 {
		d = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if i != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[156]))
	if t <= 0 {
		d = b
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn21524(m, l0, 8961415, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	d = b
a:
	m.G0 = c + 16
	return d
b:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, l1, l2, l3)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = o
		goto d
	}
c:
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if r <= 0 {
		d = b
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[156]))
	if 0 < s {
		goto f
	}
	d = b
	goto a
}
func Fn21925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, d, e, o, f, g, p, h, q, b, r, s, t, i int32
	var j, u, c int32
	var v int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[l].(func(*base.Module, int32))(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if l1 == d {
		c = 0
		goto a
	}
	e = 43
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(f-8000001) < 4286967296 {
		c = e
		goto a
	}
	g = 12
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&1 != 0 {
		goto d
	}
	h = g
e:
	q = *(*int32)(unsafe.Add(a, _consts[157]))
	b = m.T0[q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if b == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if t&1 == 0 {
		goto c
	}
	i = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, i, u, j)
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	c = 0
a:
	return c
b:
	return 0
d:
	h = f + g
	goto e
f:
	return 27
}
func Fn21978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, j, f, a, g, k, l, h, i, n, o, p, c, d int32
	var s, q, r int64
	e = 0
	j = -1
	f = l1 + 1
	a = int32(uint32(f) >> 6)
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g) <= uint32(a) {
		c = j
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int64)(unsafe.Add(b, uint32(k+a<<3)))
	q = int64(uint64(s) >> (uint(base.I64_extend_i32_u(f)) % 64))
	if q == 0 {
		goto b
	}
	p = f + base.I32_wrap_i64(base.I64_ctz(q))
c:
	c = p
	d = 1
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	return d
d:
	h = a<<3 + k + 8
	i = l << 6
	n = l + g
e:
	r = *(*int64)(unsafe.Add(b, uint32(h)))
	if r == 0 {
		goto f
	}
	p = base.I32_wrap_i64(base.I64_ctz(r)) - i
	goto c
b:
	if a == g-1 {
		c = j
		d = e
		goto a
	}
	l = a ^ -1
	goto d
f:
	o = n - 1
	if o != 0 {
		h = h + 8
		i = i + -64
		n = o
		goto e
	}
	c = -1
	d = e
	goto a
}
func Fn22054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, f, g, i, j, k, l, n, c, o, d, p, q, e, r int32
	var s int32
	var t, u int64
	h = m.G0
	b = h - 16
	m.G0 = b
	f = b + 4
	g = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	i = Fn28022(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	j = 65
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(j)
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+20)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, _consts[158]))
	c = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 1, l+40)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
d:
	r = Fn22055(m, l0, c, l1, l2, 0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 16
		return r
	}
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(p)
	if d == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, c+37, q, d)
a:
	e = l0 + 1056
	Fn22200(m, e)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	goto d
}
func Fn22192(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[159]))))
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
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[159]))))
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
func Fn22337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, e, f, g, p, q, r, h, b, k, c, s, t, i int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			e = l1
			f = l3
			g = l4
			for {
				p = *(*int32)(unsafe.Add(a, uint32(l2)))
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				b = r
				k = j
				for {
					c = 2
					s = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					t = *(*int32)(unsafe.Add(a, uint32(d+s<<(uint(c)%32))+2048))
					i = 1
					u = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u<<(uint(c)%32))+1024))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
					l = k - i
					if l != 0 {
						h = h + i
						b = b + 3
						k = l
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, e, f, g, p, q, r, h, b, k, c, s, t, i int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			e = l1
			f = l3
			g = l4
			for {
				p = *(*int32)(unsafe.Add(a, uint32(l2)))
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				b = r
				k = j
				for {
					c = 2
					s = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					t = *(*int32)(unsafe.Add(a, uint32(d+s<<(uint(c)%32))+2048))
					i = 1
					u = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u<<(uint(c)%32))+1024))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
					l = k - i
					if l != 0 {
						h = h + i
						b = b + 4
						k = l
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, e, f, g, p, q, r, h, b, k, s, c, t, i int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			e = l1
			f = l3
			g = l4
			for {
				p = *(*int32)(unsafe.Add(a, uint32(l2)))
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				b = r
				k = j
				for {
					s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					c = 2
					t = *(*int32)(unsafe.Add(a, uint32(d+s<<(uint(c)%32))+2048))
					i = 1
					u = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u<<(uint(c)%32))+1024))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
					l = k - i
					if l != 0 {
						h = h + i
						b = b + 3
						k = l
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, e, f, g, p, q, r, h, b, k, s, c, t, i int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			e = l1
			f = l3
			g = l4
			for {
				p = *(*int32)(unsafe.Add(a, uint32(l2)))
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				b = r
				k = j
				for {
					s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					c = 2
					t = *(*int32)(unsafe.Add(a, uint32(d+s<<(uint(c)%32))+2048))
					i = 1
					u = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u<<(uint(c)%32))+1024))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
					l = k - i
					if l != 0 {
						h = h + i
						b = b + 4
						k = l
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, e, f, g, p, q, r, h, b, k, c, s, t, i int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			e = l1
			f = l3
			g = l4
			for {
				p = *(*int32)(unsafe.Add(a, uint32(e)))
				q = *(*int32)(unsafe.Add(a, uint32(l2)))
				r = *(*int32)(unsafe.Add(a, uint32(q+f<<2)))
				h = r
				b = p + 3
				k = j
				for {
					c = 2
					s = int32(*(*uint8)(unsafe.Add(a, uint32(b-c))))
					t = *(*int32)(unsafe.Add(a, uint32(d+s<<(uint(c)%32))+2048))
					i = 1
					u = int32(*(*uint8)(unsafe.Add(a, uint32(b-i))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u<<(uint(c)%32))+1024))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
					l = k - i
					if l != 0 {
						h = h + i
						b = b + 4
						k = l
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, e, f, g, p, q, r, h, b, k, c, s, t, i int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			e = l1
			f = l3
			g = l4
			for {
				p = *(*int32)(unsafe.Add(a, uint32(e)))
				q = *(*int32)(unsafe.Add(a, uint32(l2)))
				r = *(*int32)(unsafe.Add(a, uint32(q+f<<2)))
				h = r
				b = p + 1
				k = j
				for {
					c = 2
					s = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					t = *(*int32)(unsafe.Add(a, uint32(d+s<<(uint(c)%32))+2048))
					i = 1
					u = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u<<(uint(c)%32))+1024))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
					l = k - i
					if l != 0 {
						h = h + i
						b = b + 4
						k = l
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22484(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn22489(m, b, o)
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
	Fn22490(m, b, s>>(uint(k)%32), 1)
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
func Fn22881(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var h, d, e, i, b, j, k int32
	var f, g, c float64
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h <= 0 {
		goto b
	}
c:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
b:
	f = float64(1.838821689216e+17)
	if base.F64_gt(l1, f) != 0 {
		goto e
	}
	g = float64(-1.84303902528e+17)
	if base.F64_lt(l1, g) != 0 {
		goto f
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	c = l1
	b = i
a:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = c
	j = b&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(j)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	k = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(k)
	goto c
e:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if d&16 != 0 {
		c = f
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
f:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if e&16 != 0 {
		c = g
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
}
func Fn22942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, n, b, o, f, p, g, q, h, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, j, c, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, k, d, ao, ap, i int32
	var aq, ar, as, at, l int32
	_, _, _, _, _ = u, y, A, aq, as
	e = 0
	n = m.G0
	b = n - 240
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o <= e {
		goto e
	}
	l = e
f:
	m.G0 = b + 240
	return l
e:
	f = Fn12170(m, l1, 24042984, 24043204, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	g = Fn25592(m, b+204)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	h = Fn25592(m, b+168)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+48))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+44))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, f, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = Fn25613(m, g, 23885035, b, 157, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < C {
		i = e
		goto d
	}
	D = Fn25481(m, b, 23888668)
	a = m.M
	if D == 0 {
		goto g
	}
	E = Fn25481(m, b, 8800897)
	a = m.M
	if E == 0 {
		goto h
	}
	F = Fn25481(m, b, 8443383)
	a = m.M
	if F == 0 {
		goto i
	}
	G = Fn25481(m, b, 8964330)
	a = m.M
	if G == 0 {
		goto j
	}
	H = Fn25481(m, b, 8688977)
	a = m.M
	if H == 0 {
		goto k
	}
	I = Fn25481(m, b, 8713347)
	a = m.M
	if I == 0 {
		goto l
	}
	J = Fn25481(m, b, 8970214)
	a = m.M
	if J == 0 {
		goto m
	}
	K = Fn25481(m, b, 8424882)
	a = m.M
	if K == 0 {
		goto n
	}
	L = Fn25481(m, b, 8800839)
	a = m.M
	if L == 0 {
		goto o
	}
	N = Fn25481(m, b, 8689108)
	a = m.M
	if N == 0 {
		goto p
	}
	O = Fn25481(m, b, 8969461)
	a = m.M
	if O == 0 {
		goto q
	}
	P = Fn25481(m, b, 8970066)
	a = m.M
	if P == 0 {
		goto r
	}
	Q = Fn25481(m, b, 8699371)
	a = m.M
	if Q == 0 {
		goto s
	}
	R = Fn25481(m, b, 9205399)
	a = m.M
	if R == 0 {
		goto t
	}
	S = Fn25481(m, b, 8730495)
	a = m.M
	if S == 0 {
		goto u
	}
	T = Fn25481(m, b, 9002019)
	a = m.M
	if T == 0 {
		goto v
	}
	U = Fn25481(m, b, 9003804)
	a = m.M
	if U == 0 {
		goto w
	}
	V = Fn25481(m, b, 9001619)
	a = m.M
	if V != 0 {
		goto x
	}
	j = 17
y:
	c = j
a:
	if c == -1 {
		i = e
		goto d
	}
	W = Fn25481(m, b, 23888668)
	a = m.M
	if W == 0 {
		goto z
	}
	X = Fn25481(m, b, 8800897)
	a = m.M
	if X == 0 {
		goto A
	}
	Y = Fn25481(m, b, 8443383)
	a = m.M
	if Y == 0 {
		goto B
	}
	Z = Fn25481(m, b, 8964330)
	a = m.M
	if Z == 0 {
		goto C
	}
	aa = Fn25481(m, b, 8688977)
	a = m.M
	if aa == 0 {
		goto D
	}
	ab = Fn25481(m, b, 8713347)
	a = m.M
	if ab == 0 {
		goto E
	}
	ac = Fn25481(m, b, 8970214)
	a = m.M
	if ac == 0 {
		goto F
	}
	ad = Fn25481(m, b, 8424882)
	a = m.M
	if ad == 0 {
		goto G
	}
	ae = Fn25481(m, b, 8800839)
	a = m.M
	if ae == 0 {
		goto H
	}
	af = Fn25481(m, b, 8689108)
	a = m.M
	if af == 0 {
		goto I
	}
	ag = Fn25481(m, b, 8969461)
	a = m.M
	if ag == 0 {
		goto J
	}
	ah = Fn25481(m, b, 8970066)
	a = m.M
	if ah == 0 {
		goto K
	}
	ai = Fn25481(m, b, 8699371)
	a = m.M
	if ai == 0 {
		goto L
	}
	aj = Fn25481(m, b, 9205399)
	a = m.M
	if aj == 0 {
		goto M
	}
	ak = Fn25481(m, b, 8730495)
	a = m.M
	if ak == 0 {
		goto N
	}
	al = Fn25481(m, b, 9002019)
	a = m.M
	if al == 0 {
		goto O
	}
	am = Fn25481(m, b, 9003804)
	a = m.M
	if am == 0 {
		goto P
	}
	an = Fn25481(m, b, 9001619)
	a = m.M
	if an != 0 {
		goto Q
	}
	k = 17
R:
	d = k
b:
	ao = Fn22861(m, d, h, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	i = ao
d:
	aq = Fn25590(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	as = Fn25590(m, g)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		l = i
		goto f
	}
c:
	return 0
g:
	c = 0
	goto a
h:
	c = 1
	goto a
i:
	c = 2
	goto a
j:
	c = 3
	goto a
k:
	c = 4
	goto a
l:
	c = 5
	goto a
m:
	c = 6
	goto a
n:
	c = 7
	goto a
o:
	c = 8
	goto a
p:
	c = 9
	goto a
q:
	c = 10
	goto a
r:
	c = 11
	goto a
s:
	c = 12
	goto a
t:
	c = 13
	goto a
u:
	c = 14
	goto a
v:
	c = 15
	goto a
w:
	c = 16
	goto a
x:
	j = -1
	goto y
z:
	d = 0
	goto b
A:
	d = 1
	goto b
B:
	d = 2
	goto b
C:
	d = 3
	goto b
D:
	d = 4
	goto b
E:
	d = 5
	goto b
F:
	d = 6
	goto b
G:
	d = 7
	goto b
H:
	d = 8
	goto b
I:
	d = 9
	goto b
J:
	d = 10
	goto b
K:
	d = 11
	goto b
L:
	d = 12
	goto b
M:
	d = 13
	goto b
N:
	d = 14
	goto b
O:
	d = 15
	goto b
P:
	d = 16
	goto b
Q:
	k = -1
	goto R
}
func Fn22989(m *base.Module) {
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
	j = Fn25594(m, b+4, 8800829, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn22967(m, b+40, j, b+284)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn25590(m, j)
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
	J = Fn22872(m, b+40)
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
	z = Fn27771(m, d)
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
	Fn22907(m, b+40, 1, -80, b+284)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	P = Fn22885(m, b+40, b+284)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[160])) = P
	H = Fn22890(m, b+40, 1, b+284)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = H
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
	B = Fn25785(m, g)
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
func Fn23085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, y, h, z, A, B, C, D, i, j, k, l, E, F, n, o int32
	var d, G, H, p, q, e, I, r, J, s, K, t, f, L, g, u int32
	var v, N, w, O, P, x, Q, b int32
	c = 0
	if l0 == l1 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 4
	z = *(*int32)(unsafe.Add(a, uint32(y-h)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B-h)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if A == D {
		goto d
	}
	b = c
a:
	return b & 1
d:
	i = 12
	j = l0 + i
	k = l1 + i
	l = 9357320
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	switch E {
	case 0:
		d = l
		goto b
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.B2i32(I == 0) == 0 {
		goto i
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+52)))
	if r&1 != 0 {
		goto j
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if s&1 != 0 {
		b = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = base.I32_extend16_s(r)
	if t < 0 {
		goto k
	}
	f = t >> 5
l:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	g = base.I32_extend16_s(s)
	if g < 0 {
		goto m
	}
	u = g >> 5
n:
	if f != u {
		b = c
		goto a
	}
	v = l0 + 48
	N = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if g&2 != 0 {
		goto o
	}
	w = N
p:
	O = *(*int32)(unsafe.Add(a, uint32(v)+16))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if P&2 != 0 {
		goto q
	}
	x = O
r:
	Q = Fn28009(m, x, w, f<<1)
	a = m.M
	b = base.B2i32(base.B2i32(Q == 0) != 0)
	goto a
c:
	I = Fn28015(m, d, e)
	a = m.M
	goto h
s:
	e = l0 + 31
	goto c
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	switch G {
	case 0:
		e = l
		goto c
	case 1:
		goto s
	case 2:
		goto t
	default:
		goto g
	}
e:
	d = l1 + 31
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(k)+28))
	n = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if n != 0 {
		goto u
	}
	o = 9357320
v:
	d = o
	goto b
u:
	o = n
	goto v
t:
	H = *(*int32)(unsafe.Add(a, uint32(j)+28))
	p = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if p != 0 {
		goto w
	}
	q = 9357320
x:
	e = q
	goto c
w:
	q = p
	goto x
i:
	b = c
	goto a
j:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	b = J
	goto a
k:
	f = K
	goto l
m:
	u = L
	goto n
o:
	w = l1 + 54
	goto p
q:
	x = l0 + 54
	goto r
}
func Fn23151(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, b, g, o, h, p, i, e, q, f, j, r, k, s, t int32
	var l, u, v, d, w, x, y int32
	_ = w
	n = m.G0
	c = n - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b == 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if g&1 != 0 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if h&1 != 0 {
		d = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = base.I32_extend16_s(g)
	if i < 0 {
		goto e
	}
	e = i >> 5
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f = base.I32_extend16_s(h)
	if f < 0 {
		goto g
	}
	j = f >> 5
h:
	if e != j {
		d = b
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if f&2 != 0 {
		goto i
	}
	k = r
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if t&2 != 0 {
		goto k
	}
	l = s
l:
	u = Fn28009(m, l, k, e<<1)
	a = m.M
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = v
b:
	w = Fn26720(m, d+116, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn23113(m, l0, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
a:
	m.G0 = c + 16
	return
d:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if o&1 == 0 {
		d = b
		goto b
	}
	goto a
e:
	e = p
	goto f
g:
	j = q
	goto h
i:
	k = b + 122
	goto j
k:
	l = l1 + 6
	goto l
c:
	return
}
func Fn23341(m *base.Module) {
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
	j = Fn25594(m, b+4, 8398979, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn23316(m, b+40, j, b+300)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn25590(m, j)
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
	J = Fn22872(m, b+40)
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
	z = Fn27771(m, d)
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
	Fn22907(m, b+40, 1, -80, b+300)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	P = Fn22885(m, b+40, b+300)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[162])) = P
	H = Fn22890(m, b+40, 1, b+300)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[163])) = H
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
	B = Fn25785(m, g)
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
func Fn23347(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	r := m.M
	var a, d, e, f, j int64
	var g, k, l, b, n, h, o, p, q, i, c int32
	a = base.I64_extend_i32_s(l0) - 1
	d = a * 365
	if 0 < l0 {
		g = base.I32_wrap_i64(a)
		k = base.I32_div_u_s(g, int32(400))
		l = base.I32_div_u_s(g, int32(100))
		e = base.I64_extend_i32_u(k) + (d + int64(uint64(a)>>2)&1073741823) + 1721423
		f = base.I64_extend_i32_u(l)
	} else {
		b = 0 - l0
		n = base.I32_div_u_s(b, int32(400))
		h = -1
		o = base.I32_div_u_s(b, int32(100))
		e = base.I64_extend_i32_s(1721422-int32(uint32(b)>>2)) + base.I64_extend_i32_s(n^h) + d
		f = base.I64_extend_i32_s(o ^ h)
	}
	if l0&3 != 0 {
		c = 0
	} else {
		p = base.I32_rem_s(l0, int32(100))
		if p != 0 {
			c = 12
		} else {
			q = base.I32_rem_s(l0, int32(400))
			if q != 0 {
				i = 0
			} else {
				i = 12
			}
			c = i
		}
	}
	j = int64(*(*int16)(unsafe.Add(r, uint32(l1<<1+c<<1)+uint32(_consts[164]))))
	return j + (base.I64_extend_i32_s(l2) + e - f) - 2440586
}
func Fn23385(m *base.Module) {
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
	j = Fn25594(m, b+12, 8689098, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn23377(m, b+48, j, b+284)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn25590(m, j)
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
	I = Fn22872(m, b+48)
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
	y = Fn27771(m, d)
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
	Fn22907(m, b+48, 1, -80, b+284)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	O = Fn22885(m, b+48, b+284)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[165])) = O
	G = Fn22890(m, b+48, 1, b+284)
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
	A = Fn25785(m, g)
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
func Fn23406(m *base.Module) {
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
	j = Fn25594(m, b+12, 8713337, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn23391(m, b+48, j, b+284)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn25590(m, j)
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
	I = Fn22872(m, b+48)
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
	y = Fn27771(m, d)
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
	Fn22907(m, b+48, 1, -80, b+284)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	O = Fn22885(m, b+48, b+284)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[167])) = O
	G = Fn22890(m, b+48, 1, b+284)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = G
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
	A = Fn25785(m, g)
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
func Fn23476(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, i, f, b, j, d, e, k, h, l, c int32
	g = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if f < g {
		goto c
	}
	b = f >> 5
d:
	if b == 0 {
		c = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f&2 != 0 {
		goto e
	}
	d = j
f:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if e != 104 {
		goto g
	}
	if b < 2 {
		goto a
	}
h:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if k|32 != 105 {
		goto a
	}
	h = 1
	if b == 2 {
		c = h
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	switch l - 65 {
	case 0, 4, 32, 36:
		goto a
	default:
		c = h
	}
b:
	return c
c:
	b = i
	goto d
a:
	c = base.B2i32(e == 73)
	goto b
e:
	d = l0 + 6
	goto f
g:
	if base.B2i32(e == 72)&base.B2i32(2 <= b) != 0 {
		goto h
	}
	if e == 105 {
		c = 1
		goto b
	}
	goto a
	goto a
}
func Fn23540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, l, n, o, f, p, g, c, h, q, d, r, i, s, t int32
	var u, v, w, x, j, k, y, z int32
	_, _, _ = n, u, y
	e = m.G0
	b = e + -64
	m.G0 = b
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	n = Fn23268(m, l1, l2, b, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p <= f {
		goto c
	}
d:
	y = Fn26714(m, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b - -64
		return
	}
a:
	return
c:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	c = base.I32_extend16_s(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g&17 != 0 {
		d = f
		goto b
	}
	if c&2 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = q
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c < 0 {
		goto f
	}
	i = c >> 5
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, h, d, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if j < 0 {
		goto h
	}
	k = j >> 5
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w + k
	goto d
e:
	d = e + -58
	goto b
f:
	i = r
	goto g
h:
	k = x
	goto i
}
func Fn23543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, k, l, n, c, o, p, d, g, h, e, q, r, s, f int32
	var i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if k != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23990908
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+92))
	c = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, b+4, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 6
	d = 0
	if c == d {
		f = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c-4)))
	if g != 0 {
		goto f
	}
c:
	Fn24939(m, c-8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = d
b:
	i = f
g:
	m.G0 = b + 16
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65804
	i = 0
	goto g
a:
	return 0
e:
	f = c
	goto b
f:
	h = 96
	e = g*h + c - h
h:
	q = Fn23248(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != q {
		e = e - 96
		goto h
	}
	goto c
	goto c
}
func Fn23672(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, b, n, o, p, q, r, s, g, h, i, d, t, j, u int32
	var v, e, k, w, x, y int32
	var l int64
	_ = n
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
	n = Fn23667(m, b, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn23662(m, b, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn23498(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24939(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < g {
		goto c
	}
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if w != 0 {
		goto e
	}
b:
	m.G0 = b - -64
	return
a:
	return
c:
	h = g
	i = 0
	d = c
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(t+d)))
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
	Fn24939(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = v
	goto h
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23682(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn23668(m, l0, b, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24939(m, q)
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
	Fn24939(m, j)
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
	Fn25474(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, c, k, l, n, f, d, o, p, g, q, r, h, i, s int32
	var t, e, u, v, w int32
	_, _ = s, u
	j = m.G0
	b = j - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if c != 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	d = Fn23599(m, b, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn23900(m, l2+96, d, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 5
	if f == 0 {
		e = g
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < q {
		e = g
		goto b
	}
	Fn24321(m, b - -64, f, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = Fn24731(m, b - -64)
	a = m.M
	if h < 0 {
		goto e
	}
	i = h
f:
	s = Fn26714(m, b - -64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = i
b:
	u = Fn23597(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = l0 + e*96 + 8
	w = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = w
	m.G0 = b + 128
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.T0[l].(func(*base.Module, int32, int32, int32, int32))(m, c, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto d
	}
a:
	return
e:
	i = 5
	goto f
}
func Fn23783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = Fn23283(m, l1, l2, l3, l0+4, e, b+e, n, l4)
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
	r = Fn23282(m, l1, l2, l0+4, f, b+f, q, l4)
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
	w = Fn23282(m, l1, l3+c, l0+4, g, d+g, v, l4)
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
func Fn23916(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = Fn26695(m, l2, b+12, 0, 1)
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
	t = Fn26725(m, l2, 35)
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
	i = Fn26695(m, l2, 23916024, 0, -1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23916024
		goto b
	}
a:
	return
d:
	c = l0
h:
	o = Fn26725(m, l2, 48)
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
	r = Fn26695(m, l2, b+14, 0, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23932(m *base.Module, l0 int32) {
	a := m.M
	var g, h, i, c, r, b, s, t, j, k, d, l, n, u, o, v int32
	var w, e, p, x, y, z, A, B, f, q, C, D, E int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g < h {
		goto c
	}
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if C != 0 {
		goto e
	}
b:
	return
c:
	i = h
	c = g
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(r+c<<2)))
	if b != 0 {
		goto g
	}
	f = i
h:
	q = c + 1
	if q < f {
		i = f
		c = q
		goto f
	}
	goto d
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn24939(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < j {
		goto i
	}
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if x != 0 {
		goto k
	}
l:
	Fn24939(m, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = B
		goto h
	}
a:
	return
i:
	k = 0
	d = k
	l = j
	n = k
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(u+d)))
	if o != 0 {
		goto n
	}
	e = l
o:
	p = n + 1
	if p < e {
		d = d + 4
		l = e
		n = p
		goto m
	}
	goto j
n:
	Fn24939(m, o)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = w
	goto o
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25474(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25474(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24103(m *base.Module, l0 int32, l1 int32) {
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
	Fn23497(m, l0+u, l1+u)
	a = m.M
	v = 36
	Fn23497(m, l0+v, l1+v)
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
	Fn23809(m, l0+C, l1+C)
	a = m.M
	D = 156
	Fn23926(m, l0+D, l1+D)
	a = m.M
	E = 168
	Fn23926(m, l0+E, l1+E)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)+180))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = O
	as = *(*int64)(unsafe.Add(a, uint32(f)+172))
	*(*int64)(unsafe.Add(a, uint32(e)+172)) = as
	J = 192
	Fn25596(m, l0+J, l1+J)
	a = m.M
	p = 240
	g = l0 + p
	h = l1 + p
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	at = *(*int64)(unsafe.Add(a, uint32(h)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = at
	y = 256
	Fn23497(m, l0+y, l1+y)
	a = m.M
	z = 268
	Fn23497(m, l0+z, l1+z)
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
	Fn23809(m, l0+G, l1+G)
	a = m.M
	H = 388
	Fn23926(m, l0+H, l1+H)
	a = m.M
	I = 400
	Fn23926(m, l0+I, l1+I)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(h)+180))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = R
	aw = *(*int64)(unsafe.Add(a, uint32(h)+172))
	*(*int64)(unsafe.Add(a, uint32(g)+172)) = aw
	K = 424
	Fn25596(m, l0+K, l1+K)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l1)+480))
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = S
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+472)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0+484))) = 23952332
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
	ag = Fn23650(m, d+1016)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn26020(m, d+948)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn23650(m, d+472)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn23650(m, d+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn24939(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto k
l:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+1480))
	Fn25474(m, ae)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto m
	}
a:
	return
}
func Fn24154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, d, g, n, h, o, e, c, p, i, q, r, s, t, u int32
	var v, j, w, x, y, z, A, B, k, f, C int32
	var D int64
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	if 12 <= uint32(l2) {
		goto d
	}
	c = l1
e:
	p = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if p != 0 {
		goto f
	}
	i = 0
g:
	if c < i {
		goto b
	}
	q = Fn24152(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn26618(m, q, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if v != 0 {
		goto i
	}
	j = 0
j:
	if c <= j {
		goto b
	}
	w = Fn24152(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn26618(m, w, c-1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = A + 23922608
c:
	C = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.G0 = b + 16
	return C
d:
	d = 12
	g = b + d
	if 0 <= l2 {
		goto k
	}
	h = 1
	o = base.I32_div_s(l2+h, d)
	e = o - h
l:
	if g != 0 {
		goto m
	}
n:
	c = e + l1
	goto e
k:
	n = base.I32_div_s(l2, d)
	e = n
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = l2 - d*e
	goto n
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = base.I64_rem_s(base.I64_extend_i32_s(c)*25+11, int64(33))
	if 7 < D {
		goto o
	}
	k = 23922608
p:
	f = B + k
	goto c
f:
	i = 1502
	goto g
a:
	return 0
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = u + 23922620
	goto c
i:
	j = 1502
	goto j
o:
	k = 23922620
	goto p
}
func Fn24159(m *base.Module) {
	a := m.M
	var e, r, c, h, s, t, u, b, v, w, x, y, z, k, d, A int32
	var f, B, l, n, C, D, i, E, F, G, H, I, J, K, L int32
	var N, O, o, P int64
	var g, p, q, j, Q float64
	_, _, _ = w, A, K
	e = 0
	r = m.G0
	c = r - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = e
	h = Fn25594(m, c+12, 8688967, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn24770(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = Fn22871(m, c+48, t, h, c+284)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23921988
	w = Fn25590(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if y <= 0 {
		goto d
	}
e:
	K = Fn22872(m, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = c + 288
		return
	}
a:
	return
d:
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	A = Fn27771(m, d)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(d)))
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	o = 1000
	P = base.I64_div_s(O, o)
	g = base.F64_convert_i64_s(N*o + P)
	f = c + 284
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B <= 0 {
		goto f
	}
b:
	Fn22907(m, b, 1, -80, c+284)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Q = Fn22885(m, b, c+284)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[170])) = Q
	I = Fn22890(m, b, 1, c+284)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = I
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
	C = Fn25785(m, g)
	a = m.M
	if C != 0 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	j = g
	i = D
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = j
	E = i&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(E)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(F)
	goto b
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if l&16 != 0 {
		j = p
		i = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if n&16 != 0 {
		j = q
		i = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
}
func Fn24174(m *base.Module, l0 int32, l1 float64) int32 {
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
	y = Fn25785(m, e)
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
	z = Fn24171(m, l0, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto p
	}
	b = z
a:
	return b
c:
	t = Fn24172(m, l0, l1)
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
func Fn24297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var f, a, c, d, g, h, i, j, k, l, n, o, p int32
	var e int64
	_, _, _ = j, l, o
	f = m.G0
	a = f - 176
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+172)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+164)) = 4294967295
	*(*int32)(unsafe.Add(b, uint32(a)+160)) = 23897620
	c = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+100)) = uint16(c)
	d = 24309316
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = d
	*(*uint16)(unsafe.Add(b, uint32(a)+32)) = uint16(c)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a))) = 23897524
	Fn26696(m, a+28)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_s(l2)
	h = Fn24295(m, l1, a, base.F64_convert_i32_s(l2), a+96, a+160, l3)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26707(m, l0, h)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn23248(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26714(m, a+96)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 176
		return
	}
a:
	return
}
func Fn24362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, f, k, l, g, n, b, o, h, i, d int32
	var c int64
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < j {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if f == 0 {
		goto c
	}
	i = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	d = 1
a:
	return d
c:
	k = Fn25692(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < n {
		d = g
		goto a
	}
	b = Fn25472(m, 84)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if b == 0 {
		goto e
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 301989888
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = b
	i = b
	goto d
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = h
	return h
}
func Fn24378(m *base.Module) int32 {
	a := m.M
	var i, j, c, k, l, n, b, e, f, g, d, o, p, q, h, r int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[172]))
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[173])) = 0
	b = *(*int32)(unsafe.Add(a, _consts[174]))
	if b != 0 {
		goto f
	}
g:
	h = 0
	*(*int32)(unsafe.Add(a, _consts[175])) = h
	*(*int32)(unsafe.Add(a, _consts[176])) = h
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
		*(*int32)(unsafe.Add(a, _consts[172])) = 0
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
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[174])) = 0
	goto g
h:
	g = 36
	d = f*g + b - g
i:
	o = Fn25590(m, d)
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
func Fn24629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var k, l, f, g, h, i, n, j, d, e, o, b, c, p, q, r int32
	var s int32
	if 12 <= uint32(l3) {
		goto c
	}
	if l2&3 == 0 {
		goto d
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(l3)+uint32(_consts[179]))))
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
	o = int32(*(*int8)(unsafe.Add(a, uint32(e+l3)+uint32(_consts[177]))))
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
	h = int32(*(*int8)(unsafe.Add(a, uint32(l3)+uint32(_consts[178]))))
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
	g = int32(*(*int8)(unsafe.Add(a, uint32(l3+23898864+f))))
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
func Fn24776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, ad, d, ae, s, af, B, i, j, C, ag, t, k, u, D, E int32
	var F, e, ah, G, ai, v, w, H, I, x, J, y, K, L, N, O int32
	var P, f, g, aj, z, Q, ak, b, c, l, al, R, S, T, U, V int32
	var n, o, W, p, am, X, q, an, Y, A, Z, ao, aa, ap, ab, ac int32
	var r int32
	h = 0
	ad = m.G0
	d = ad - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(h)
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h < ae {
		r = h
		goto c
	}
	s = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if B < s {
		goto e
	}
	i = B >> 5
f:
	j = 11
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if C&1 != 0 {
		f = 255
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = base.I32_extend16_s(C)
	if t < 0 {
		goto g
	}
	k = t >> 5
h:
	if s < k {
		goto i
	}
	u = k
j:
	D = k - u
	if i < D {
		goto k
	}
	E = D
l:
	F = 0
	if F <= i {
		goto m
	}
	e = F
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = 23940576
	ai = base.B2i32(e < j)
	v = base.B2i32(j < e) - ai
	if e < j {
		goto o
	}
	w = j
p:
	if w <= 0 {
		f = v
		goto a
	}
	if t&2 != 0 {
		goto q
	}
	H = ah
r:
	I = u<<1 + H
	if I == G {
		f = v
		goto a
	}
	x = I
	J = w + 1
	y = G
s:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if K == L {
		goto t
	}
	f = int32(uint32(K-L)>>15) | 1
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 23940576
	if base.I32_extend8_s(f) != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	r = h
c:
	m.G0 = d + 16
	return r
e:
	i = af
	goto f
g:
	k = ag
	goto h
i:
	u = s
	goto j
k:
	E = i
	goto l
m:
	e = E
	goto n
o:
	w = e
	goto p
q:
	H = l0 + 6
	goto r
t:
	N = 2
	O = 1
	P = J - O
	if O < P {
		x = x + N
		J = P
		y = y + N
		goto s
	}
	f = v
	goto a
w:
	z = 0
x:
	Q = z + 2
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(g+z))))
	if ak != 0 {
		z = Q
		goto x
	}
	b = (Q - 2) >> 1
	if b < l2 {
		goto y
	}
	c = l2
z:
	if c <= 0 {
		goto d
	}
	if c&1 != 0 {
		goto A
	}
	T = g
	U = l1
	V = c
B:
	if c == 1 {
		goto d
	}
	n = T
	o = U
	W = V + 2
C:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if uint32(p) <= 127 {
		goto D
	}
E:
	X = 0
F:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(X)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(n+2))))
	if uint32(q) <= 127 {
		goto G
	}
H:
	Y = 0
I:
	*(*uint8)(unsafe.Add(a, uint32(o+1))) = uint8(Y)
	A = 2
	Z = W - A
	if A < Z {
		n = n + 4
		o = o + A
		W = Z
		goto C
	}
d:
	if l2 < b {
		goto J
	}
	if l3 == 0 {
		goto b
	}
	if b < 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ao {
		goto b
	}
	if b < l2 {
		goto K
	}
	if l2 == b {
		goto L
	}
	ab = 15
M:
	ac = ab
N:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ac
b:
	r = b
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	g = Fn24782(m, l0, d+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto O
	}
	if g != 0 {
		goto w
	}
	goto v
O:
	return 0
y:
	c = b
	goto z
A:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(l) <= 127 {
		goto P
	}
Q:
	R = 0
R:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(R)
	S = 1
	T = g + 2
	U = l1 + S
	V = c - S
	goto B
P:
	al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[180])))
	if int32(uint32(al)>>(uint(l)%32))&1 != 0 {
		R = l
		goto R
	}
	goto Q
D:
	am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>3)&8188)+uint32(_consts[180])))
	if int32(uint32(am)>>(uint(p)%32))&1 != 0 {
		X = p
		goto F
	}
	goto E
G:
	an = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&8188)+uint32(_consts[180])))
	if int32(uint32(an)>>(uint(q)%32))&1 != 0 {
		Y = q
		goto I
	}
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	r = b
	goto c
K:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(aa)
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ap == -124 {
		ac = aa
		goto N
	}
	goto b
L:
	ab = -124
	goto M
}
func Fn24787(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, i, j, c, k, d, e, l, n, o int32
	var f, p int64
	b = Fn25472(m, 124)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b))) = 24330032
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = 23940608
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
	c = Fn25472(m, j<<2)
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
func Fn24973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, y, l, z, A, B, C, D, d, E, n, F, G, H, I, J int32
	var o, K, p, L, q, f, N, g, r, O, s, P, Q, R, S, T int32
	var b, t, U, V, h, W, X, Y, i, j, k, u, v, c int32
	var w, x float64
	e = 0
	if l0 == l1 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 4
	z = *(*int32)(unsafe.Add(a, uint32(y-l)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B-l)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if A != D {
		c = e
		goto a
	}
	d = 0
	if l0 == l1 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 4
	F = *(*int32)(unsafe.Add(a, uint32(E-n)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(H-n)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if G != J {
		b = d
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if o&1 != 0 {
		goto e
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if p&1 != 0 {
		b = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = base.I32_extend16_s(o)
	if q < 0 {
		goto f
	}
	f = q >> 5
g:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = base.I32_extend16_s(p)
	if g < 0 {
		goto h
	}
	r = g >> 5
i:
	if f != r {
		b = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g&2 != 0 {
		goto j
	}
	s = O
k:
	P = Fn26726(m, l0+4, s, f)
	a = m.M
	if P == 0 {
		b = d
		goto b
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if Q != R {
		b = d
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	b = base.B2i32(S == T)
b:
	t = b
m:
	if t == 0 {
		c = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if U != V {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if h != W {
		c = e
		goto a
	}
	if h <= 0 {
		c = 1
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	i = Y
	j = X
	k = h - 1
n:
	w = *(*float64)(unsafe.Add(a, uint32(i)))
	x = *(*float64)(unsafe.Add(a, uint32(j)))
	u = base.F64_eq(w, x)
	if base.F64_ne(w, x) != 0 {
		c = u
		goto a
	}
	v = 8
	if k != 0 {
		i = i + v
		j = j + v
		k = k - 1
		goto n
	}
	c = u
a:
	return c
c:
	return 1
d:
	t = 1
	goto m
e:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if K&1 != 0 {
		goto l
	}
	b = d
	goto b
f:
	f = L
	goto g
h:
	r = N
	goto i
j:
	s = l1 + 10
	goto k
}
func Fn25011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, l, c, g, n, e, o, p, q, r, s, d, f, h, t int32
	var u, i, v, w, x, j, y, z, A int32
	_ = z
	k = m.G0
	b = k - 96
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l <= 0 {
		goto g
	}
h:
	m.G0 = b + 96
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	c = b + 32
	g = base.B2i32(l3 == -1)
	n = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	e = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if e == 0 {
		goto i
	}
	if l3 < -1 {
		goto a
	}
	if base.B2i32(g == 0)&base.B2i32(l3 == -1) != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	if l3 == -1 {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e+l3<<1))))
	if p != 0 {
		goto a
	}
	d = l3
	f = 8
c:
	if d <= 1023 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	h = f | -32
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + base.B2i32(g != 0)
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23990908
	if l4 != 0 {
		goto l
	}
	i = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+44))
	m.T0[w].(func(*base.Module, int32, int32, int32, int32))(m, l0, c, l1, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == -1 {
		goto n
	}
	if l4 != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 9
f:
	z = Fn26714(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	goto h
i:
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(o)
	goto d
b:
	if l3 != -1 {
		d = l3
		f = 8
		goto c
	}
	r = Fn26959(m, e)
	a = m.M
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	d = r
	f = s
	goto c
a:
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(q)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto d
j:
	h = f&31 | d<<5
	goto k
l:
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = u
	goto m
e:
	return
n:
	if l4 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	goto p
}
func Fn25360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, i, f, j, k, l, b, d, g, n, o, p, q int32
	_ = j
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23949696
	e = Fn26707(m, l0+4, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l2
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(f)
	j = Fn26695(m, e, c+14, f, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if b < 0 {
		goto d
	}
	d = b >> 5
e:
	g = d - 1
	if g != 0 {
		goto c
	}
	if b&1 == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if n&1 != 0 {
		goto f
	}
a:
	m.G0 = c + 16
	return l0
b:
	return 0
c:
	if d == 0 {
		goto a
	}
	if d <= 1024 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	q = b | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(q)
	goto a
d:
	d = l
	goto e
f:
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(o)
	goto a
g:
	p = b&31 | g<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(p)
	goto a
}
func Fn25369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, i, j, k, l, n, c, d, b, e, o, p, q, r, f int32
	var s, t, u, v int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+32))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c < 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d < c {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if b < d {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e < b {
		goto a
	}
	if e <= l {
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
g:
	v = m.G0
	m.G0 = v + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto g
c:
	return
f:
	if b != 0 {
		goto h
	}
d:
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+48))
	m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1, l2, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+36))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l1, b-1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q&64512 == 55296 {
		goto b
	}
	goto d
	goto d
}
func Fn25438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn25444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, h, e, f, i, b, c, o, p, q, r, j, d, s, t int32
	var k, l, u int32
	n = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto b
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	return u
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = h + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f <= h {
		goto d
	}
	k = f
	l = g
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*uint8)(unsafe.Add(a, uint32(l+(k-e)))) = uint8(n)
	goto c
d:
	i = f
f:
	b = i << 1
	if b <= e {
		i = b
		goto f
	}
	c = Fn25472(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		goto h
	}
i:
	Fn25474(m, j)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
		k = b
		l = c
		goto e
	}
a:
	return 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn25474(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	return r
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	base.MemoryCopy(m, c+(b-d), j+(s-d), d)
	goto i
}
func Fn25622(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, g, c, l, d, n, e, o, f, p, h, i int32
	b = Fn25472(m, 120)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b))) = 24330032
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 23953076
	if c <= d {
		goto a
	}
	Fn24939(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = Fn25472(m, c+1)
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
	f = 9357320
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
func Fn25649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, f, c, g, h, i, j int32
	var d, k, l, n int64
	e = m.G0
	b = e - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < f {
		goto a
	}
	g = Fn28022(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	h = Fn28022(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	i = Fn28022(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn25648(m, l0, l1, b+16, b+8, b, 1, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	m.G0 = b + 48
	return
a:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d
	c = 9357320
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8884054
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d
	goto c
b:
	return
}
func Fn25710(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25726(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25981(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, g, F, G, k, l, n, o, p, H, q, c, h int32
	var I, r, d, s, t, u, J, i, K, L, N, O, P, v, w, x int32
	var y, z, Q, A, e, j, R, B, f int32
	_ = L
	C = m.G0
	b = C - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+32))
	g = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = b + 12
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = n + 1
	p = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if p <= o {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	q = 12
	c = H + n*q + q
	h = o
f:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= I {
		goto g
	}
	r = h + 1
	if r < p {
		c = c + 12
		h = r
		goto f
	}
	d = 0
c:
	if d == 0 {
		goto b
	}
	s = d
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if G&1 != 0 {
		goto i
	}
	i = Fn25472(m, 64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i != 0 {
		goto j
	}
k:
	Fn26445(m, t, i, l0, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < P {
		goto b
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	w = b + 12
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = x + 1
	z = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if z <= y {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	A = 12
	e = Q + x*A + A
	j = y
n:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 <= R {
		goto o
	}
	B = j + 1
	if B < z {
		e = e + 12
		j = B
		goto n
	}
	f = 0
d:
	if f != 0 {
		s = f
		goto h
	}
b:
	m.G0 = b + 16
	return
a:
	return
e:
	d = 0
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	d = c
	goto c
i:
	Fn26452(m, t, u)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
j:
	L = Fn26707(m, i, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
m:
	f = 0
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	f = e
	goto d
}
func Fn26120(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, i, j, b, d, e, f int32
	if uint32(l0) <= 55295 {
		g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[181]))))
		b = l0&31 + g<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[181]))))
			b = l0&31 + h<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4756
			} else {
				i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[182]))))
				j = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+i<<1)+uint32(_consts[181]))))
				b = l0&31 + j<<2
			}
		}
	}
	d = 1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<(uint(d)%32))+uint32(_consts[181]))))
	if 704 <= uint32(e) {
		f = -1
	} else {
		f = int32(uint32(e)>>6) - d
	}
	return f
}
func Fn26151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, o, c, f, g, b, d, p, e, i, q, r, j, s, t, k int32
	var l, n, u, v, w, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if h != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	return x
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = o + l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f < c {
		goto f
	}
	k = h
	l = f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	if l2 <= 0 {
		goto a
	}
	n = l2 << 1
	if n == 0 {
		goto a
	}
	base.MemoryCopy(m, k+(l-c)<<1, l1, n)
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	return u
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn25474(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto e
f:
	g = f
i:
	b = g << 1
	if b <= c {
		g = b
		goto i
	}
	d = Fn25472(m, g<<2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if d == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e <= 0 {
		goto c
	}
	j = e << 1
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, d+(b-e)<<(uint(i)%32), q+(r-e)<<(uint(i)%32), j)
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn25474(m, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
		k = d
		l = b
		goto g
	}
b:
	return 0
}
func Fn26154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = Fn26703(m, b, 0, c+12, n)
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
	L = Fn26151(m, l0, p+l2<<1, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = Fn26714(m, b)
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
func Fn26184(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, d, f, g, h, i, a, j, k, l, b int32
	e = 65535
	d = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if d < f {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if g <= d {
		b = e
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	i = h + d<<1
	a = int32(*(*uint16)(unsafe.Add(c, uint32(i))))
	if a&63488 != 55296 {
		b = a
		goto a
	}
	if a&1024 == 0 {
		goto b
	}
	if d <= f {
		b = a
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(c, uint32(i-2))))
	if l&64512 != 55296 {
		b = a
		goto a
	}
	b = a + l<<10 - 56613888
a:
	return b
b:
	j = d + 1
	if j == g {
		b = a
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(c, uint32(h+j<<1))))
	if k&64512 != 56320 {
		b = a
		goto a
	}
	return a<<10 + k - 56613888
}
func Fn26326(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, j, k, l, d, n, o, e, p, q, r, s, b, c, t int32
	var u int32
	var f, g int64
	_ = k
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j != 0 {
		goto d
	}
	d = Fn26193(m, 9088227, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o <= 0 {
		goto e
	}
b:
	u = m.G0
	m.G0 = u + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = Fn26229(m, 9088227, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = f
	e = *(*int32)(unsafe.Add(a, _consts[183]))
	if e != 0 {
		goto f
	}
	s = Fn28044(m, 16)
	a = m.M
	b = s
g:
	if b != 0 {
		goto h
	}
	c = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if c != 0 {
		goto j
	}
	Fn26195(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
f:
	p = *(*int32)(unsafe.Add(a, _consts[184]))
	q = m.T0[e].(func(*base.Module, int32, int32) int32)(m, p, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
	goto g
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	c = b
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto b
}
func Fn26429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, B, C, r, e, D, b, f, E, F, G, H, I, c, J, s int32
	var l, n, d, g, K, t, u, v, w, h, i, x, j, L, y, k int32
	var N, z, o, A, p, O int32
	q = 0
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < q {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
g:
	p = q
b:
	O = m.G0
	m.G0 = O + 32
	return p
e:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	p = 0
	goto b
f:
	e = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto i
	}
	H = Fn25472(m, b+13)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b + 9
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = J
	l = c
k:
	n = l + 4
	d = s + 1
	if d <= 0 {
		goto c
	}
	if d&1 != 0 {
		goto l
	}
	u = e
	v = n
	w = d
m:
	if d == 1 {
		goto c
	}
	h = u
	i = v
	x = w + 2
n:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(j) <= 127 {
		goto o
	}
p:
	y = 0
q:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(y)
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if uint32(k) <= 127 {
		goto r
	}
d:
	z = 0
s:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(z)
	o = 2
	A = x - o
	if o < A {
		h = h + 4
		i = i + o
		x = A
		goto n
	}
c:
	p = n
	goto b
a:
	return 0
i:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if b < E {
		s = b
		l = f
		goto k
	}
	F = Fn25473(m, f, b+13)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto j
l:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32(g) <= 127 {
		goto t
	}
u:
	t = 0
v:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(t)
	u = e + 2
	v = l + 5
	w = d - 1
	goto m
t:
	K = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[180])))
	if int32(uint32(K)>>(uint(g)%32))&1 != 0 {
		t = g
		goto v
	}
	goto u
o:
	L = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[180])))
	if int32(uint32(L)>>(uint(j)%32))&1 != 0 {
		y = j
		goto q
	}
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[180])))
	if int32(uint32(N)>>(uint(k)%32))&1 != 0 {
		z = k
		goto s
	}
	goto d
	goto d
}
func Fn26527(m *base.Module, l0 int32) int32 {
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
func Fn26563(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, z, k, l, A, B, n, C, D, E, F, f, G, c int32
	var g, e, o, p, H, I, J, q, r, s, t, h, u, i, j, v int32
	var d, w int32
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, _consts[185]))
	if y != -1 {
		goto g
	}
h:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	Fn26557(m, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18065
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 4
	Fn26553(m, b+12)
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
	D = *(*int32)(unsafe.Add(a, _consts[187]))
	Fn26556(m, D, b+4)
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
	H = 25711912
	I = *(*int32)(unsafe.Add(a, _consts[188]))
	if I != H {
		goto m
	}
n:
	J = *(*int32)(unsafe.Add(a, _consts[189]))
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
	Fn27835(m)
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
	u = 25711912
	if h == 25711984 {
		i = s
		j = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h-4))) = t
	i = s
	j = u
	goto a
s:
	*(*int32)(unsafe.Add(a, _consts[190])) = c + 16
	goto t
q:
	w = i
	goto r
}
func Fn26566(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, j, k, f, b, l, n, c, d, o, e, p, q, r, g int32
	var s int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < h {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[191]))
	if i == 2 {
		goto c
	}
	j = Fn26563(m, 25710080)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	f = 0
	b = Fn26417(m, f, 24308708, 24308712, 18067, f, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = b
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
	o = Fn26403(m, d)
	a = m.M
	e = o + d
d:
	*(*int32)(unsafe.Add(a, _consts[194])) = e
f:
	Fn26192(m, 18, 18068)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[192])) = q
	Fn26564(m, 25710080)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	return base.B2i32(s <= 0)
c:
	g = *(*int32)(unsafe.Add(a, _consts[192]))
	if g <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto b
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, _consts[193])) = 0
	goto f
}
func Fn26641(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, i, b, j, k, c, l, n, o, p, q, d, e, r, s int32
	var f, t int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g|h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if i&1 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn26598(m, l0, n+1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = q << 2
	if d != 0 {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s + 1
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		goto a
	}
	Fn25474(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
a:
	return l0
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = k<<2 - 4
	if c != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l - 1
	goto f
g:
	base.MemoryCopy(m, b, b+4, c)
	goto h
b:
	return 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, e+4, e, d)
	goto e
}
func Fn26675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 24309316
	c = b + 28
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	Fn26677(m, l0, c, l3, b+48, 1, b+8, 0, l4)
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
	Fn26671(m, l0, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = Fn26714(m, b+48)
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
func Fn26710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var s, c, t, d, u, a, e, h, i, j, f, k, g, l, v, n int32
	var o, p, q, r, w, x int32
	_ = w
	s = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(s)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 24309316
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
	w = Fn26711(m, l0, l, l, n, g, r)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		return 0
	}
	return l0
}
func Fn26719(m *base.Module, l0 int32, l1 int32) {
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
func Fn26722(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn25474(m, k-4)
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
func Fn26738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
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
	z = Fn26959(m, j)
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
func Fn26780(m *base.Module, l0 int32) int32 {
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
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[197]))))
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
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
		return i
	}
	return 2
c:
	e = l0 * 20
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
		return k
	}
	return 2
d:
	return base.B2i32(l0&12287 == 8192)
f:
	g = 2
	goto g
}
func Fn26807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, a int32
	if l1 < 1620 {
		goto b
	}
	b = 1
	if uint32(l1) <= 1621 {
		a = b
		goto a
	}
	if uint32(l1) < 1624 {
		goto c
	}
	if l1 == 1624 {
		a = b
		goto a
	}
	if uint32(l1) < 1756 {
		goto d
	}
	if l1 == 1756 {
		a = b
		goto a
	}
	if uint32(l1) < 1763 {
		goto e
	}
	if l1 == 1763 {
		a = b
		goto a
	}
	if uint32(l1) < 1767 {
		goto f
	}
	if uint32(l1) < 1769 {
		a = b
		goto a
	}
	if uint32(l1) < 2250 {
		goto g
	}
	if uint32(l1) < 2252 {
		a = b
		goto a
	}
	if l1 == 2252 {
		goto h
	}
	if uint32(l1) < 2256 {
		a = b
		goto a
	}
	if uint32(l1) < 2259 {
		goto i
	}
	if l1 == 2259 {
		a = b
		goto a
	}
	if uint32(l1) < 2291 {
		a = 0
		goto a
	}
	return base.B2i32(l1 == 2291)
b:
	return 0
a:
	return a
c:
	return 0
d:
	return 0
e:
	return 0
f:
	return 0
g:
	return 0
h:
	return 0
i:
	return 0
}
func Fn26997(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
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
	b = Fn26993(m, l0, 0, l3)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24330504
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
	g = 24330500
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
func Fn27052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, i, j, c, d, g, k, e, f, l, n, h, o int32
	b = Fn27049(m, l0, l1, 0, 1, l2, l3, l4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if c < 0 {
		goto d
	}
	d = c >> 5
e:
	if d < 254 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g&4 != 0 {
		goto a
	}
	if c&17 != 0 {
		e = 0
		goto b
	}
	if c&2 != 0 {
		e = b + 6
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = k
b:
	f = e
f:
	if uint32(f) < uint32(e+d<<1) {
		goto g
	}
	if d == 254 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g | 4
a:
	return b
c:
	return 0
d:
	d = j
	goto e
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(l) <= 127 {
		f = f + 2
		goto f
	}
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c&2 != 0 {
		goto j
	}
	h = n
k:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h)+506)))
	if o == 46 {
		goto a
	}
	goto i
j:
	h = b + 6
	goto k
}
func Fn27165(m *base.Module, l0 int32) int32 {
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
	c = Fn27163(m, l0)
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
	Fn27143(m, c)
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
	if g != 24332176 {
		goto n
	}
	i = 256
	e = Fn28044(m, i)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24332176
	j = 0
	goto p
h:
	k = 8854649
q:
	l = 0
	Fn27228(m, l0, k, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = l
	goto b
l:
	k = 9091255
	goto q
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 1
	goto c
k:
	t = Fn27166(m, l0, 8971699)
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
func Fn27174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn27228(m, l0, 8510731, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return -1
a:
	return d
f:
	Fn27234(m, l0)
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
	y = Fn27229(m, l0)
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
	G = Fn27214(m, q, l0)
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
	K = Fn27214(m, J+l2, l0)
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
	P = Fn27224(m, l0)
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
	k = Fn28047(m, B, b)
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
	n = Fn28047(m, D, c)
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
	Fn27260(m, l0+724, 9315853)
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
func Fn27189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn27145(m, l0+100, 8954049, b+16)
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
	Fn27145(m, l0+100, 8954085, b)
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
func Fn27244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, i, c, j, d, b, k, h, l, n, o, e, f int32
	g = 0
	i = m.G0
	c = i - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[69])) = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	d = Fn12024(m, j, l1, l2, g)
	a = m.M
	if g <= d {
		e = d
		f = g
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[69]))
	switch b {
	case 0:
		goto d
	case 1, 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		goto c
	case 6, 27:
		e = d
		f = b
		goto a
	case 15:
		goto e
	default:
	}
	if b != 64 {
		goto c
	}
e:
	Fn27228(m, l0, 9217363, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = d
	f = b
a:
	*(*int32)(unsafe.Add(a, _consts[69])) = f
	m.G0 = c + 272
	return e
c:
	l = Fn27384(m, b, c+16, 256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	Fn27228(m, l0, 8572167, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = d
	f = b
	goto a
d:
	h = 0
	e = h
	f = h
	goto a
b:
	return 0
}
func Fn27271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, d, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_, _, _, _ = j, q, s, t
	e = m.G0
	b = e - 48
	m.G0 = b
	c = Fn15875(m, l0+24, 0)
	a = m.M
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 384
	d = Fn12042(m, f, 268439553, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == -1 {
		goto d
	}
	l = Fn28022(m, l1)
	a = m.M
	n = Fn12027(m, d, l1, l)
	a = m.M
	if n < 0 {
		goto e
	}
	s = Fn12027(m, d, 9356698, 1)
	a = m.M
c:
	t = Fn12030(m, d)
	a = m.M
b:
	m.G0 = b + 48
	return
a:
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = *(*int32)(unsafe.Add(a, _consts[200]))
	j = Fn27383(m, i, 9318214, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int32)(unsafe.Add(a, _consts[200]))
	q = Fn27383(m, p, 9318155, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn27331(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, f, g, j, k, l, n, e, h, i, b int32
	if l1 <= 0 {
		b = l0
		goto a
	}
	d = l1
	a = l0
c:
	f = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	g = base.I32_extend8_s(f)
	if 0 <= g {
		goto d
	}
	switch f - 142 {
	case 0:
		goto e
	case 1:
		b = a
		goto a
	default:
	}
	if d == 1 {
		b = a
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(c, uint32(a)+1)))
	if 93 < uint32((n+95)&255) {
		b = a
		goto a
	}
	e = 2
b:
	h = e + a
	i = d - e
	if 0 < i {
		d = i
		a = h
		goto c
	}
	b = h
a:
	return b - l0
d:
	if g == 0 {
		b = a
		goto a
	}
	e = 1
	goto b
e:
	if uint32(d) < 4 {
		b = a
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(a)+1)))
	if uint32((j+88)&255) < 249 {
		b = a
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(a)+2)))
	if 93 < uint32((k+95)&255) {
		b = a
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(c, uint32(a)+3)))
	if 94 <= uint32((l+95)&255) {
		b = a
		goto a
	}
	e = 4
	goto b
}
func Fn27341(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27350(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27359(m *base.Module, l0 int32) int32 {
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
	d = Fn15016(m)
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
	Fn15013(m)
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
	x = Fn15089(m, w, 23440892)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = x
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = Fn15089(m, t, 23440780)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = u
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = Fn15089(m, q, 23440444)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = r
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = Fn15089(m, n, 23440332)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = o
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = Fn15089(m, j, 23440220)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = k
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = Fn15089(m, g, 23471716)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto b
	}
a:
	return 0
k:
	A = Fn15021(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
	goto l
}
func Fn27440(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var r, L, s, j, d, N, t, k, e, u, v, O, f, w, x, y int32
	var z, b, l, A, g, c, P, h, Q, R, B, C, S, T, U, D int32
	var E, V, W, X, F, G, Y, Z, aa, n, o, i, p, H, ab, ac int32
	var ad, q, I, ae, J, K int32
	r = l0 + 236
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if L != 0 {
		goto b
	}
c:
	j = base.I32_wrap_i64(l2)
	if j != 0 {
		goto d
	}
e:
	return
b:
	Fn27435(m, l0)
	a = m.M
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0+224))) = s
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(s)
	goto c
d:
	d = l0 + 224
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	t = l0 + 228
	k = N
	e = 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == k {
		goto g
	}
	f = k
	w = u
h:
	x = l1 + e
	y = w - f
	z = j - e
	if uint32(y) < uint32(z) {
		goto i
	}
	b = z
j:
	l = 0
	if b == l {
		goto a
	}
	A = b & 3
	if 4 <= uint32(b) {
		goto k
	}
	o = l
l:
	i = l0 + (f + o)
	p = x + o
	H = A
m:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ad = ab ^ ac
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ad)
	q = 1
	I = H - q
	if I != 0 {
		i = i + q
		p = p + q
		H = I
		goto m
	}
a:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	J = ae + b
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	K = b + e
	if uint32(K) < uint32(j) {
		k = J
		e = K
		goto f
	}
	goto e
g:
	Fn27435(m, l0)
	a = m.M
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	f = v
	w = O
	goto h
i:
	b = y
	goto j
k:
	g = l
n:
	c = g + (l0 + f)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = x + g
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	R = P ^ Q
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(R)
	B = 1
	C = c + B
	S = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	U = S ^ T
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	D = 2
	E = c + D
	V = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h+D))))
	X = V ^ W
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(X)
	F = 3
	G = c + F
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h+F))))
	aa = Y ^ Z
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aa)
	n = g + 4
	if b&-4 != n {
		g = n
		goto n
	}
	if A == 0 {
		goto a
	}
	o = n
	goto l
}
func Fn27442(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, Y, b, Z, q, h, w, x, aa, y, i, z, A, B, c, r int32
	var C, j, f, ab, k, ac, ad, D, E, ae, af, ag, F, G, ah, ai int32
	var aj, H, I, ak, al, am, s, t, l, u, J, an, ao, ap, v, K int32
	var aq, L, N, ar, d, as, O, P, Q, R, S, at, n, T, au, av int32
	var U, aw, ax, V, W, ay, az, aA, g, e, aB, o, aC, aD, aE, X int32
	p = 0
	Y = m.G0
	b = Y - 256
	m.G0 = b
	base.MemoryFill(m, b, p, int32(200))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+236)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 32
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 584115552256
	q = p
	h = p
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if w == q {
		goto c
	}
	y = w
	i = q
d:
	z = l1 + h
	A = y - i
	B = 1184 - h
	if uint32(A) < uint32(B) {
		goto e
	}
	c = B
f:
	r = 0
	if c == r {
		goto a
	}
	C = c & 3
	if 4 <= uint32(c) {
		goto g
	}
	t = r
h:
	l = b + (i + t)
	u = z + t
	J = C
i:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ap = an ^ ao
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ap)
	v = 1
	K = J - v
	if K != 0 {
		l = l + v
		u = u + v
		J = K
		goto i
	}
a:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+224))
	L = aq + c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = L
	N = c + h
	if uint32(N) < 1184 {
		q = L
		h = N
		goto b
	}
	ar = m.G0
	d = ar - 16
	m.G0 = d
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+236))))
	if as != 0 {
		goto j
	}
	O = b + 224
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = b + 228
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if P == R {
		goto k
	}
	n = P
	T = R
l:
	if T-1 == n {
		goto m
	}
	av = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(av)
	U = 1
	Fn27436(m, b, d+15, n, U)
	a = m.M
	aw = 128
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(b+228)))
	V = ax - U
n:
	Fn27436(m, b, d+15, V, 1)
	a = m.M
	Fn27435(m, b)
	a = m.M
o:
	W = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b+232)))
	Fn27437(m, b, l0, W, ay)
	a = m.M
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(b+236))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b+224))) = W
	m.G0 = d + 16
	aA = m.G0
	g = aA - 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	e = 0
p:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+e))) = uint8(o)
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(aC+e+1))) = uint8(o)
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(aD+e+2))) = uint8(o)
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(aE+e+3))) = uint8(o)
	X = e + 4
	if 256 != X {
		e = X
		goto p
	}
	m.G0 = b + 256
	return
c:
	Fn27435(m, b)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x
	aa = *(*int32)(unsafe.Add(a, uint32(b)+228))
	y = aa
	i = x
	goto d
e:
	c = A
	goto f
g:
	j = r
q:
	f = j + (b + i)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = z + j
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ad = ab ^ ac
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ad)
	D = 1
	E = f + D
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k+D))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ag)
	F = 2
	G = f + F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k+F))))
	aj = ah ^ ai
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aj)
	H = 3
	I = f + H
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k+H))))
	am = ak ^ al
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(am)
	s = j + 4
	if c&-4 != s {
		j = s
		goto q
	}
	if C == 0 {
		goto a
	}
	t = s
	goto h
j:
	Fn27435(m, b)
	a = m.M
	goto o
k:
	Fn27435(m, b)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = S
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = S
	T = at
	goto l
m:
	au = 134
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(au)
	V = n
	goto n
}
func Fn27523(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, bD, bE, bF, P, bG, f, Q, R, bH, bI, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, u, v, p, q, ae, r, bJ, af int32
	var d, b, w, x, y, z, A, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, g, au, av, h, aw, ax, i, ay, az, j, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, B, C, D, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, E, F, G, a5, a6, a7, a8, a9, ba, bb, H, I, J, bc, bd int32
	var be, bf, bg, bh, K, L, N, bi, bj, bk, bK, bl, bL, bm, bM, bn int32
	var bN, bo, bO, bp, bP, bq, bQ, br, bR, bs, bS, bt, bT, bu, bU, bv int32
	var bV, bw, bW, bx, bX, by, bY, bZ, O, bz, s, b0, bA, bB, b1, o int32
	var n, b2, t, b3, b4, b5, bC int32
	var b6, b7, b8, b9, l, k int64
	c = m.G0
	e = c + -64
	m.G0 = e
	if l1 != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 7719281312240119090
		*(*int64)(unsafe.Add(a, uint32(e))) = 3684054920433006693
		*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
		bD = *(*int32)(unsafe.Add(a, uint32(l3)))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = bD
		b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(e)+52)) = b6
		b7 = *(*int64)(unsafe.Add(a, uint32(l3+4)))
		*(*int64)(unsafe.Add(a, uint32(e)+20)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(l3+12)))
		*(*int64)(unsafe.Add(a, uint32(e)+28)) = b8
		b9 = *(*int64)(unsafe.Add(a, uint32(l3+20)))
		*(*int64)(unsafe.Add(a, uint32(e)+36)) = b9
		bE = *(*int32)(unsafe.Add(a, uint32(l3+28)))
		*(*int32)(unsafe.Add(a, uint32(e)+44)) = bE
		bF = *(*int32)(unsafe.Add(a, uint32(l2+8)))
		*(*int32)(unsafe.Add(a, uint32(e)+60)) = bF
		P = base.I32_wrap_i64(l1)
		if P != 0 {
			base.MemoryFill(m, l0, int32(0), P)
		} else {
		}
		bG = m.G0
		f = bG + -64
		Q = *(*int32)(unsafe.Add(a, uint32(c+-4)))
		R = *(*int32)(unsafe.Add(a, uint32(c+-8)))
		bH = *(*int32)(unsafe.Add(a, uint32(c+-12)))
		bI = *(*int32)(unsafe.Add(a, uint32(c+-16)))
		S = *(*int32)(unsafe.Add(a, uint32(c+-20)))
		T = *(*int32)(unsafe.Add(a, uint32(c+-24)))
		U = *(*int32)(unsafe.Add(a, uint32(c+-28)))
		V = *(*int32)(unsafe.Add(a, uint32(c+-32)))
		W = *(*int32)(unsafe.Add(a, uint32(c+-36)))
		X = *(*int32)(unsafe.Add(a, uint32(c+-40)))
		Y = *(*int32)(unsafe.Add(a, uint32(c+-44)))
		Z = *(*int32)(unsafe.Add(a, uint32(c+-48)))
		aa = *(*int32)(unsafe.Add(a, uint32(c+-52)))
		ab = *(*int32)(unsafe.Add(a, uint32(c+-56)))
		ac = *(*int32)(unsafe.Add(a, uint32(c+-60)))
		ad = *(*int32)(unsafe.Add(a, uint32(e)))
		u = l0
		v = l0
		l = l1
		p = bH
		q = bI
		ae = 0
		for {
			if 63 < uint64(l) {
				d = u
				b = v
				w = ae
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
					bJ = int32(*(*uint8)(unsafe.Add(a, uint32(u+r))))
					*(*uint8)(unsafe.Add(a, uint32(r+f))) = uint8(bJ)
					af = r + 1
					if uint64(base.I64_extend_i32_u(af)) < uint64(l) {
						r = af
						continue
					}
					break
					break
				}
				d = f
				b = f
				w = v
			}
			x = Y
			y = Z
			z = X
			A = W
			ag = ad
			ah = ac
			ai = ab
			aj = V
			ak = T
			al = Q
			am = p
			an = q
			ao = S
			ap = aa
			aq = U
			ar = R
			as = -20
			for {
				at = y + ag
				g = 16
				au = base.I32_rotl(at^an, g)
				av = au + aj
				h = 12
				aw = base.I32_rotl(av^y, h)
				ax = aw + at
				i = 8
				ay = base.I32_rotl(ax^au, i)
				az = ay + av
				j = 7
				aA = base.I32_rotl(az^aw, j)
				aB = A + ap
				aC = base.I32_rotl(aB^al, g)
				aD = aC + ao
				aE = base.I32_rotl(aD^A, h)
				aF = aE + aB
				aG = aA + aF
				aH = z + ai
				aI = base.I32_rotl(aH^ar, g)
				aJ = aI + ak
				aK = base.I32_rotl(aJ^z, h)
				aL = aK + aH
				aM = base.I32_rotl(aL^aI, i)
				aN = base.I32_rotl(aG^aM, g)
				aO = x + ah
				aP = base.I32_rotl(aO^am, g)
				aQ = aP + aq
				aR = base.I32_rotl(aQ^x, h)
				aS = aR + aO
				aT = base.I32_rotl(aS^aP, i)
				aU = aT + aQ
				aV = aN + aU
				aW = base.I32_rotl(aV^aA, h)
				B = aW + aG
				C = base.I32_rotl(B^aN, i)
				D = C + aV
				aX = base.I32_rotl(D^aW, j)
				aY = base.I32_rotl(aC^aF, i)
				aZ = aY + aD
				a0 = base.I32_rotl(aZ^aE, j)
				a1 = a0 + aL
				a2 = base.I32_rotl(a1^aT, g)
				a3 = a2 + az
				a4 = base.I32_rotl(a3^a0, h)
				E = a4 + a1
				F = base.I32_rotl(E^a2, i)
				G = F + a3
				a5 = base.I32_rotl(G^a4, j)
				a6 = aJ + aM
				a7 = base.I32_rotl(a6^aK, j)
				a8 = a7 + aS
				a9 = base.I32_rotl(a8^ay, g)
				ba = a9 + aZ
				bb = base.I32_rotl(ba^a7, h)
				H = bb + a8
				I = base.I32_rotl(H^a9, i)
				J = I + ba
				bc = base.I32_rotl(J^bb, j)
				bd = base.I32_rotl(aR^aU, j)
				be = bd + ax
				bf = base.I32_rotl(be^aY, g)
				bg = bf + a6
				bh = base.I32_rotl(bg^bd, h)
				K = bh + be
				L = base.I32_rotl(K^bf, i)
				N = L + bg
				bi = base.I32_rotl(N^bh, j)
				bj = as + 2
				if bj != 0 {
					x = bi
					y = aX
					z = bc
					A = a5
					ag = K
					ah = H
					ai = E
					aj = G
					ak = N
					al = L
					am = F
					an = I
					ao = J
					ap = B
					aq = D
					ar = C
					as = bj
					continue
				}
				break
				break
			}
			bk = 4
			bK = *(*int32)(unsafe.Add(a, uint32(d+bk)))
			bl = 8
			bL = *(*int32)(unsafe.Add(a, uint32(d+bl)))
			bm = 12
			bM = *(*int32)(unsafe.Add(a, uint32(d+bm)))
			bn = 16
			bN = *(*int32)(unsafe.Add(a, uint32(d+bn)))
			bo = 20
			bO = *(*int32)(unsafe.Add(a, uint32(d+bo)))
			bp = 24
			bP = *(*int32)(unsafe.Add(a, uint32(d+bp)))
			bq = 28
			bQ = *(*int32)(unsafe.Add(a, uint32(d+bq)))
			br = 32
			bR = *(*int32)(unsafe.Add(a, uint32(d+br)))
			bs = 36
			bS = *(*int32)(unsafe.Add(a, uint32(d+bs)))
			bt = 40
			bT = *(*int32)(unsafe.Add(a, uint32(d+bt)))
			bu = 44
			bU = *(*int32)(unsafe.Add(a, uint32(d+bu)))
			bv = 48
			bV = *(*int32)(unsafe.Add(a, uint32(d+bv)))
			bw = 52
			bW = *(*int32)(unsafe.Add(a, uint32(d+bw)))
			bx = 56
			bX = *(*int32)(unsafe.Add(a, uint32(d+bx)))
			by = 60
			bY = *(*int32)(unsafe.Add(a, uint32(d+by)))
			bZ = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(b))) = bZ ^ (K + ad)
			*(*int32)(unsafe.Add(a, uint32(b+by))) = bY ^ (L + Q)
			*(*int32)(unsafe.Add(a, uint32(b+bx))) = bX ^ (C + R)
			*(*int32)(unsafe.Add(a, uint32(b+bw))) = bW ^ (F + p)
			*(*int32)(unsafe.Add(a, uint32(b+bv))) = bV ^ (I + q)
			*(*int32)(unsafe.Add(a, uint32(b+bu))) = bU ^ (J + S)
			*(*int32)(unsafe.Add(a, uint32(b+bt))) = bT ^ (N + T)
			*(*int32)(unsafe.Add(a, uint32(b+bs))) = bS ^ (D + U)
			*(*int32)(unsafe.Add(a, uint32(b+br))) = bR ^ (G + V)
			*(*int32)(unsafe.Add(a, uint32(b+bq))) = bQ ^ (a5 + W)
			*(*int32)(unsafe.Add(a, uint32(b+bp))) = bP ^ (bc + X)
			*(*int32)(unsafe.Add(a, uint32(b+bo))) = bO ^ (bi + Y)
			*(*int32)(unsafe.Add(a, uint32(b+bn))) = bN ^ (aX + Z)
			*(*int32)(unsafe.Add(a, uint32(b+bm))) = bM ^ (B + aa)
			*(*int32)(unsafe.Add(a, uint32(b+bl))) = bL ^ (E + ab)
			*(*int32)(unsafe.Add(a, uint32(b+bk))) = bK ^ (H + ac)
			O = q + 1
			bz = p + base.B2i32(O == 0)
			if uint64(l) <= 64 {
				break
			}
			bB = -64
			u = d - bB
			v = b - bB
			l = l + -64
			p = bz
			q = O
			ae = w
			continue
			break
		}
		if uint64(l) <= 63 {
			s = 0
			for {
				b0 = int32(*(*uint8)(unsafe.Add(a, uint32(s+b))))
				*(*uint8)(unsafe.Add(a, uint32(s+w))) = uint8(b0)
				bA = s + 1
				if uint32(bA) < uint32(base.I32_wrap_i64(l)) {
					s = bA
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(c+-12))) = bz
		*(*int32)(unsafe.Add(a, uint32(c+-16))) = O
		b1 = m.G0
		o = b1 - 16
		*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
		n = 0
		for {
			b2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			t = 0
			*(*uint8)(unsafe.Add(a, uint32(b2+n))) = uint8(t)
			b3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			*(*uint8)(unsafe.Add(a, uint32(b3+n+1))) = uint8(t)
			b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			*(*uint8)(unsafe.Add(a, uint32(b4+n+2))) = uint8(t)
			b5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			*(*uint8)(unsafe.Add(a, uint32(b5+n+3))) = uint8(t)
			bC = n + 4
			if 64 != bC {
				n = bC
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
func Fn27609(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[69])) = 61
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
	Fn27852(m, c+-24, c+-20, g, c+-16)
	a = m.M
	x = int64(*(*int32)(unsafe.Add(a, uint32(e)+36)))
	o = Fn27849(m, n+x, e)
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
	p = *(*int32)(unsafe.Add(a, _consts[69]))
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
func Fn27611(m *base.Module, l0 int32) int64 {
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
		B = Fn27854(m, b)
		a = m.M
		k = d + -16
		l = d + -12
		n = d + -8
		Fn27852(m, k, l, d+-52, n)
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
		Fn27852(m, k, l, d+-52, n)
		a = m.M
		C = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
		y = Fn27849(m, s+C, d+-48)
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
			*(*int32)(unsafe.Add(a, _consts[69])) = 61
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
func Fn27701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, b, d, h, i, r, s, j, e, k int32
	var f, l, n, o, g, p, t int64
	q = m.G0
	c = q - 16
	m.G0 = c
	b = Fn28044(m, 64)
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
func Fn27952(m *base.Module, l0 int32) int32 {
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
	F = 25711912
	G = *(*int32)(unsafe.Add(a, _consts[188]))
	if G != F {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, _consts[189]))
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
	O = Fn28033(m, b, c, 0)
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
	Q = Fn27955(m, l0)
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
	Fn27835(m)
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
	W = *(*int32)(unsafe.Add(a, _consts[201]))
	if l0 == W {
		goto H
	}
I:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn28045(m, X)
	a = m.M
	Fn28045(m, l0)
	a = m.M
	goto x
D:
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = j
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = o
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[201])) = j
	goto I
}
func Fn27991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, q, i, j, c, r, k, s, l, f, g, d, t, n int32
	var u, o, v, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = q - i
	if uint32(e) < uint32(j) {
		c = e
	} else {
		c = j
	}
	if c != 0 {
		if c != 0 {
			base.MemoryCopy(m, h, i, c)
		} else {
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		k = r + c
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = s - c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		f = l
		g = k
	} else {
		f = e
		g = h
	}
	if uint32(f) < uint32(l2) {
		d = f
	} else {
		d = l2
	}
	if d != 0 {
		if d != 0 {
			base.MemoryCopy(m, g, l1, d)
		} else {
		}
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		n = t + d
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - d
		o = n
	} else {
		o = g
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(v)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	return l2
}
