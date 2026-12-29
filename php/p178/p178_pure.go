//go:build !arm64 && !amd64

package p178

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p177"
	"math"
	"unsafe"
)

func Fn92(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn11595(m, l0, l1)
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
	q = Fn11544(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = Fn11286(m, q)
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
	v = Fn11300(m, e, 8809347, 13, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn208(m, f, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn11300(m, e, 8817630, 8, b)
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
	c = Fn11547(m, l0, b)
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
func Fn195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, f, c, g, p, q, r, s int32
	var t, u, v, d, w int32
	var x int64
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9566(m, i, e, 8719932, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto e
	}
f:
	m.G0 = b + 32
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	c = f - 8
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto g
	}
	x = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	Fn347(m, g, x)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn343(m, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = 0
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Fn151(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn196(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, p, b, g, q, h, r, c, s, t, i, u, v, j, k, l int32
	var n, w, x, d, y, e, o, z, A, B, C, D, E int32
	var F int64
	f = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	g = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != g {
		goto d
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 4 {
		goto e
	}
	i = 1
	u = Fn9553(m, c, b+12, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	j = c
	k = 9
	l = i
f:
	n = 0
	Fn9530(m, k, l, n, n, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn88(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = d - 8
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto h
	}
	F = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	Fn347(m, o, F)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn343(m, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto g
d:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = f
		k = g
		l = f
		goto f
	}
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn151(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn199(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if q == 8 {
		goto c
	}
	f = 0
d:
	s = Fn9566(m, p, f, 9069318, b)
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
	Fn343(m, c, 0)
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
	Fn151(m, v)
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
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn11878(m, B, 8609047, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn313(m *base.Module, l0 int32) {
	a := m.M
	var b, k, c, l, d, n, e, o, f, p, g, q, h, r, i, s int32
	var j, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if f != 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if g != 0 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if h != 0 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if i != 0 {
		goto q
	}
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if j != 0 {
		goto s
	}
b:
	Fn9443(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
c:
	Fn9443(m, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto d
	}
a:
	return
e:
	Fn9443(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto f
g:
	Fn9443(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto h
i:
	Fn9443(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto j
k:
	Fn9443(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto l
m:
	Fn9443(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto n
o:
	Fn9443(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto p
q:
	Fn9443(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto r
s:
	Fn317(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn477(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l, e, n, o, p, q, f, r int32
	_ = p
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	i = Fn9565(m, h, 9288441, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		goto c
	}
	if 0 <= c {
		goto c
	}
	Fn9538(m, 2, 8751035, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = Fn531(m, l, 0, d, c, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = Fn9574(m, l1, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(f-4))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(f-8))) = e
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, p, q, r, s, f, g, t, h, i, u, b, j, v, d int32
	var w, x, k, y, c, l, n, z int32
	e = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = Fn15488(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l2 == 0 {
		c = e
		goto b
	}
	if p != 6 {
		goto c
	}
	switch l2 - 1 {
	case 0:
		c = e
		goto b
	default:
		l = 8812761
	case 5:
		goto d
	}
e:
	n = 0
	Fn8929(m, n, 2, l, n)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return -1
	}
a:
	return 0
b:
	return c
c:
	l = 8496935
	goto e
d:
	r = Fn16462(m, l0, 6)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 0 < r {
		c = e
		goto b
	}
	f = -1
	g = Fn15016(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g == 0 {
		c = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if h == 0 {
		goto f
	}
	b = h
g:
	j = g
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = base.I32_rem_s(v+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == d {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+d<<2))) = j
	k = Fn15016(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k != 0 {
		j = k
		goto h
	}
	c = f
	goto b
f:
	i = Fn9519(m, 1, 72)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = i
	b = i
	goto g
i:
	x = base.I32_rem_s(base.I32_extend8_s(d+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	goto j
}
func Fn583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, i, j, B, e, k, C, D, E, f, F, l, n, o, p int32
	var q, G, H, r, I, J, K, g, L, N, s, b, h, t, u, v int32
	var w, O, P, x, Q, R, S, c, T, U, V, W, d, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	i = l1 + 128
	j = Fn13463(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k == e {
		f = e
		goto d
	}
	C = Fn16528(m, k)
	a = m.M
	if C <= j {
		f = e
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	E = Fn16529(m, D, j)
	a = m.M
	f = E
d:
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	l = Fn15875(m, f+24, F)
	a = m.M
	if z != 18 {
		b = l0
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+100))
	if n == 0 {
		b = l0
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if o == 0 {
		b = l0
		goto a
	}
	p = 8703260
	q = 8922823
	G = *(*int32)(unsafe.Add(a, uint32(o)+8))
	H = Fn28022(m, p)
	a = m.M
	r = Fn11258(m, G, p, H)
	a = m.M
	if r == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = Fn28022(m, q)
	a = m.M
	K = Fn11258(m, I, q, J)
	a = m.M
	g = K
f:
	if g == 0 {
		b = l0
		goto a
	}
	L = Fn11668(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != 0 {
		goto g
	}
	s = l0
h:
	b = s
a:
	h = 9
	t = *(*int32)(unsafe.Add(a, uint32(l)+100))
	if t == 0 {
		d = h
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u == 0 {
		d = h
		goto b
	}
	v = 8703260
	w = 8734829
	O = *(*int32)(unsafe.Add(a, uint32(u)+8))
	P = Fn28022(m, v)
	a = m.M
	x = Fn11258(m, O, v, P)
	a = m.M
	if x == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	R = Fn28022(m, w)
	a = m.M
	S = Fn11258(m, Q, w, R)
	a = m.M
	c = S
j:
	if c == 0 {
		d = h
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if T == 4 {
		goto k
	}
	V = Fn11642(m, c, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	d = V
b:
	if uint32(d) < uint32(A) {
		goto l
	}
	y = b
m:
	return y
c:
	return 0
e:
	g = 0
	goto f
g:
	s = 1
	goto h
i:
	c = 0
	goto j
k:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	d = U
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = 22
	y = 0
	goto m
}
func Fn607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, j, d, e, f, g, h, c int32
	b = l0 - 6
	if 5 < uint32(b) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[6])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[7]))))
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
func Fn994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, l, b, c, n, o, d, p, q, r int32
	var s int32
	_, _ = g, k
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto d
	}
	g = 25704944
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = 1
	if h != 0 {
		goto b
	}
e:
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	if b == 0 {
		goto a
	}
	c = b - 1
	*(*int32)(unsafe.Add(a, _consts[9])) = c
	if c != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if n != 0 {
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, _consts[8])) = 0
	Fn11414(m, l1, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	s = m.G0
	m.G0 = s + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	if i != 0 {
		goto c
	}
h:
	k = 25704944
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = 1
	if l != 0 {
		goto b
	}
	goto e
c:
	Fn27768(m)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 0 {
		goto c
	}
	goto h
f:
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if d != 0 {
		goto i
	}
j:
	q = 0
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(q)
	goto a
i:
	m.T0[d].(func(*base.Module))(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto j
	}
g:
	return 0
}
func Fn1143(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, c, g, h, u, v, w, x, d, i, j, e int32
	var y, f, k, l, n, o, z, A, B, p, C, D, E int32
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	s = Fn9565(m, r, 8580701, b+16)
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
	e = Fn12324(m, d, -1, j)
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
	p = Fn12501(m, x, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if p == 0 {
		goto h
	}
	Fn1511(m, p, l1, g)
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
	Fn11878(m, 0, 9036108, b)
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
	o = 9909848
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	Fn1206(m, 5, z)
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
	Fn1206(m, 11, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1163(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	w = Fn398(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	y = Fn400(m, b)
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
	Fn399(m, b, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(s)+24)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	Fn397(m, b, l2, b)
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
func Fn1433(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, d, e, f, t, g, h, i, j, k, l, n, u, o, p int32
	var q, v, w, x, y, c, r, z int32
	s = m.G0
	b = s - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(d) {
		goto d
	}
	if d == 0 {
		goto a
	}
	h = 7
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == h {
		goto a
	}
	if i == 1 {
		goto a
	}
	j = 9
	k = l0 + 48
	l = h
	n = 1
e:
	Fn9530(m, j, n, 0, l, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = o - 16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	c = y
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r != 0 {
		c = r
		goto g
	}
	Fn1511(m, c, l1, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
d:
	e = 1
	f = 0
	Fn9529(m, f, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		g = 0
		j = e
		k = f
		l = g
		n = g
		goto e
	}
b:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(o)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn11878(m, 0, 9036108, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn11215(m, p)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto f
g:
	Fn11600(m, p)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto c
	}
h:
	return
}
func Fn1681(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, i, c, j, k, l, n int32
	d = m.G0
	b = d - 80
	m.G0 = b
	Fn7601(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8447801
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8930257
	Fn7603(m, 2, b - -64)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9209781
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8671748
	Fn7603(m, 2, b+48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9064591
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8544835
	Fn7603(m, 2, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn11258(m, 25637252, 8755047, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8755014
	if i != 0 {
		goto b
	}
	c = 8929587
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn7603(m, 2, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8643760
	*(*int32)(unsafe.Add(a, uint32(b))) = 8509545
	Fn7603(m, 2, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9033(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
b:
	c = 8930257
	goto c
}
func Fn1687(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, k, f, c, y, l, z, A, B, n, C, o int32
	var D, p, q, g, E, F, r, i, h, G, s, d, e, H, t, I int32
	var j int32
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	w = Fn9565(m, v, 8720096, b)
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
	c = Fn1688(m, 9929680)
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
	d = Fn28022(m, s)
	a = m.M
	e = Fn9490(m, d&-8+24)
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
func Fn1722(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, g, d, e, h, c, i, f, j int32
	a = Fn9498(m, 1, 240)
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
	Fn9443(m, a)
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
	e = Fn9474(m)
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
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 8641315
	*(*int64)(unsafe.Add(b, uint32(a))) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = 281474984050688
	*(*int64)(unsafe.Add(b, uint32(a)+214)) = 18049582898350080
	f = a
	goto d
e:
	d = -1
	goto f
g:
	*(*int32)(unsafe.Add(b, _consts[12])) = 28
	goto b
}
func Fn1779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn1780(m, l0, o, p, l1, e, l2, l3, e, b, b+2, b+12, b+8, b+4, e, e)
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
func Fn1799(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, o, g, b, p, h, i, j, q, k, c, r, s, l, t int32
	var u, v, w, d, x, y, n, z int32
	var A, B int64
	e = 37
	f = Fn28014(m, l0, e)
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
	b = Fn9465(m)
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
	j = Fn645(m, b, h)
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
	c = Fn649(m, 0, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		d = i
		goto b
	}
	s = Fn28022(m, l0)
	a = m.M
	l = 0
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	u = Fn629(m, k, l0, s, l, l, c, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn650(m, c)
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
	Fn9443(m, b)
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
func Fn2063(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, g, k, d, l, n, o, c, h, p, q, i, r, e, f int32
	var s, t int32
	j = m.G0
	b = j - 240
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto d
	}
	d = 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 < 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if d|base.B2i32(s < l1) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	Fn2108(m, 9314304, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 240
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(g)+164))
	d = base.B2i32(k != 0)
	goto e
a:
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if h != 0 {
		goto g
	}
	if d != 0 {
		e = 0
		f = c
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	Fn2108(m, 9313960, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(i)+108))
	e = r
	f = i
c:
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = e + 1
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if d|base.B2i32(p < 3) == 0 {
		goto h
	}
	e = h
	f = c
	goto c
}
func Fn2074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, f, g, h, i, b, c, d, j, e, k float64
	l = *(*float64)(unsafe.Add(a, uint32(l2)+32))
	n = *(*float64)(unsafe.Add(a, uint32(l2)+40))
	f = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	g = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	d = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	e = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	k = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = base.F64_add(base.F64_mul(d, j), base.F64_mul(e, k))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_add(base.F64_mul(b, j), base.F64_mul(c, k))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(base.F64_mul(h, d), base.F64_mul(i, e))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_mul(h, b), base.F64_mul(i, c))
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = base.F64_add(n, base.F64_add(base.F64_mul(d, f), base.F64_mul(e, g)))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = base.F64_add(l, base.F64_add(base.F64_mul(b, f), base.F64_mul(c, g)))
	return 1
}
func Fn2113(m *base.Module, l0 int32) {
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
	Fn9443(m, l0)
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
	Fn9443(m, g)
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
	Fn9443(m, r)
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
	Fn9443(m, l)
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
	Fn9443(m, y)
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
	Fn9443(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	Fn9443(m, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, j, k, l, n, o, e, p, q, r, s, t, b, u, v int32
	var w, f, d, g, x, y, z, h int32
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if l2 < i {
		b = c
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
		if j < l2 {
			b = c
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
			if l1 < k {
				b = c
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
				if l < l1 {
					b = c
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
					if n != 0 {
						o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
						e = 2
						p = *(*int32)(unsafe.Add(a, uint32(o+l2<<(uint(e)%32))))
						q = *(*int32)(unsafe.Add(a, uint32(p+l1<<(uint(e)%32))))
						b = q
					} else {
						r = *(*int32)(unsafe.Add(a, uint32(l0)))
						s = *(*int32)(unsafe.Add(a, uint32(r+l2<<2)))
						t = int32(*(*uint8)(unsafe.Add(a, uint32(s+l1))))
						b = t
					}
				}
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if u != 0 {
		h = b
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
		if b != v {
			w = *(*int32)(unsafe.Add(a, uint32(l0+b<<2)+uint32(_consts[25])))
			f = w << 24
		} else {
			f = 2130706432
		}
		d = l0 + b<<2
		g = 16
		x = *(*int32)(unsafe.Add(a, uint32(d+g)))
		y = *(*int32)(unsafe.Add(a, uint32(d+1040)))
		z = *(*int32)(unsafe.Add(a, uint32(d+2064)))
		h = f + x<<(uint(g)%32) + y<<8 + z
	}
	return h
}
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var c, l, d, e, r, n, f, g, o, h, i, s, p, j, a, k int32
	var q int32
	if l1 != l3 {
		goto b
	}
	if l2 == l4 {
		Fn2120(m, l0, l1, l2, l5)
		b = m.M
		return
	}
b:
	if l2 < l4 {
		goto c
	}
	c = l4
d:
	l = 0
	if l < c {
		goto e
	}
	d = l
f:
	if l4 < l2 {
		goto g
	}
	e = l4
h:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = r - 1
	if e < n {
		goto i
	}
	f = n
j:
	if f < d {
		goto a
	}
	if l1 < l3 {
		goto k
	}
	g = l3
l:
	o = 0
	if o < g {
		goto m
	}
	h = o
n:
	if l3 < l1 {
		goto o
	}
	i = l3
p:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p = s - 1
	if i < p {
		goto q
	}
	j = p
r:
	if j < h {
		goto a
	}
	a = d
s:
	k = h
t:
	Fn2120(m, l0, k, a, l5)
	b = m.M
	q = k + 1
	if j+1 != q {
		k = q
		goto t
	}
	if a < f {
		a = a + 1
		goto s
	}
a:
	return
c:
	c = l2
	goto d
e:
	d = c
	goto f
g:
	e = l2
	goto h
i:
	f = e
	goto j
k:
	g = l1
	goto l
m:
	h = g
	goto n
o:
	i = l1
	goto p
q:
	j = i
	goto r
}
func Fn2249(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		Fn2250(m, l0, h)
		a = m.M
		if uint32(c^255) < uint32(l2) {
			d = b
			for {
				Fn2250(m, l0, l1+d)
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
func Fn2392(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o int32
	c = m.G0
	b = c - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn7601(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8446902
	Fn7603(m, 2, b - -64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9188824
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8670624
	Fn7603(m, 2, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9188824
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8670607
	Fn7603(m, 2, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn24785(m, b+76)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9211838
	*(*int32)(unsafe.Add(a, uint32(b))) = 8670317
	Fn7603(m, 2, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9033(m, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8670588
	Fn7603(m, 2, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2592(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, l, n, o, e, p, q, r, f, g, s, h, i int32
	var t, c, u, v int32
	var w int64
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2376(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if n == 8 {
		goto c
	}
	e = 0
d:
	p = Fn9566(m, l, e, 9069318, b)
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
	Fn2376(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if h == 0 {
		goto e
	}
	c = Fn2563(m, h, g, b+16)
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
	Fn11878(m, i, 8818437, i)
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
func Fn2616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, d, l, c, n, o, p, e, q, f, g, r int32
	var s, t, u, v int32
	h = m.G0
	b = h - 48
	m.G0 = b
	Fn2376(m, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	d = 16
	*(*int32)(unsafe.Add(a, uint32(b+d))) = b + 36
	l = *(*int32)(unsafe.Add(a, _consts[27]))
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
	n = Fn9566(m, j, c, 8711470, b)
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
	Fn2376(m, e-16)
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
	Fn22893(m, f, s, t, u)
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
	Fn11878(m, g, 8622578, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, b, l, n, o, p, d, q, r, s, e, f, t, g, h int32
	var u, i, v, w, j, x, y, z int32
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2376(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if o == 8 {
		goto c
	}
	d = 0
d:
	q = Fn9566(m, n, d, 9069318, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	f = e - 16
	Fn2376(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+136))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+48))
	j = m.T0[w].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	Fn2562(m, j, l1, 1)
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
	d = l0 + 16
	goto d
e:
	h = 0
	Fn11878(m, h, 8622578, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	Fn2382(m, f, 7, 8818543)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, q, b, r, f, s, g, t, d, u, v, h, w, x, i, j int32
	var k, l, y, n, z, e, o, A, B, C, D, E, F, p int32
	c = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	Fn2376(m, c)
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
	w = Fn9553(m, d, b+12, h)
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
	Fn9530(m, k, j, l, l, i)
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
	Fn2376(m, n-40)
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
	Fn9529(m, g, g)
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
	Fn11878(m, o, 8586591, o)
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
func Fn2769(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, e, n, f, o, p, c, q, r, g, h, i, s, j, k int32
	var t, d, u, v, w, x, y int32
	l = m.G0
	b = l - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2376(m, e-16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e-8))) = l1
	f = b + 28
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+52))
	c = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
c:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if i&17 != 0 {
		goto d
	}
	if i&2 != 0 {
		k = c + 6
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = s
f:
	k = j
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = Fn2370(m, k, t, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
h:
	m.G0 = b + 32
	return
a:
	return
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if g < 0 {
		goto i
	}
	h = g >> 5
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	goto c
i:
	h = r
	goto j
d:
	j = 0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	v = *(*int32)(unsafe.Add(a, _consts[28]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9651(m, v, w, 8894451, 2, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y - 1
	goto h
}
func Fn2923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, c, e, j, k, b, l, z, d, A, B, C, n, o, p, q int32
	var r, f, D, s, t int32
	var E, g, u, h, v, w, x, i int64
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	E = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = E
	g = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) <= uint32(c) {
		i = g
		goto a
	}
	j = e - c
	k = j & 3
	if uint32(c-e) <= 4294967292 {
		goto b
	}
	q = c
	v = g
c:
	r = k
	f = q
	w = v
d:
	D = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	x = w + base.I64_extend_i32_u(base.B2i32(-65 < D))
	s = 1
	t = r - s
	if t != 0 {
		r = t
		f = f + s
		w = x
		goto d
	}
	i = x
a:
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = i
	return
b:
	b = c
	u = g
	l = j & -4
e:
	z = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	d = -65
	A = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	B = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	C = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = base.I64_extend_i32_u(base.B2i32(d < z)) + (base.I64_extend_i32_u(base.B2i32(d < A)) + (base.I64_extend_i32_u(base.B2i32(d < B)) + (u + base.I64_extend_i32_u(base.B2i32(d < C)))))
	n = 4
	o = b + n
	p = l - n
	if p != 0 {
		b = o
		u = h
		l = p
		goto e
	}
	if k == 0 {
		i = h
		goto a
	}
	q = o
	v = h
	goto c
}
func Fn2936(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, f, l, e, n, o, c, d, p, g, q, h int32
	var i, j int64
	k = m.G0
	b = k - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(f) <= 11 {
		goto c
	}
	e = 8590163
d:
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+16))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	n = Fn11854(m, 0, 8429365, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	h = n
e:
	m.G0 = b + 32
	return h
c:
	l = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[29])))
	e = l
	goto d
a:
	c = Fn28022(m, e)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto f
	}
g:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(q)
	h = d
	goto e
b:
	return 0
f:
	base.MemoryCopy(m, g, e, c)
	goto g
}
func Fn2960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, d, g, h, c, i, j, e, k, f, l, q int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn2968(m, n)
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
func Fn3511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, j, k, l, n, o, p, q, d, e, r, b, f, g, h int32
	var s, t int32
	c = Fn3496(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c
	if c != 0 {
		goto d
	}
	n = Fn3475(m, l0, l1, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e - 1
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if r&2 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch b - 18 {
	case 0, 5, 14, 22, 37:
		goto a
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36:
		goto c
	default:
	}
	f = b - 100
	if int32(1)<<(uint(f)%32)&16810081 != 0 {
		goto g
	}
	g = 0
h:
	if g != 0 {
		goto a
	}
	h = b - 168
	if 28 < uint32(h) {
		goto c
	}
	if int32(1)<<(uint(h)%32)&272629761 != 0 {
		goto a
	}
c:
	Fn3472(m, l0, l1, 11)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(t)
	return 1
b:
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j == 0 {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = 3
	return 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+144)) = 3
	return 1
g:
	g = base.B2i32(uint32(f) <= 24)
	goto h
}
func Fn3602(m *base.Module) {
	a := m.M
	var l, t, b, g, u, n, v, w, c, h, x, d, o, y, p, i int32
	var j, z, q, k, r, e, f, s, A int32
	l = 0
	t = *(*int32)(unsafe.Add(a, _consts[30]))
	if t == l {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[31]))
	if b == 0 {
		goto c
	}
	g = Fn9493(m, b, 4, 0)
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
	v = *(*int32)(unsafe.Add(a, _consts[30]))
	base.MemoryCopy(m, g, v, n)
	e = b
	f = g
b:
	s = *(*int32)(unsafe.Add(a, _consts[32]))
	if s != 0 {
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, _consts[33])) = e
	*(*int32)(unsafe.Add(a, _consts[32])) = f
	return
c:
	w = *(*int32)(unsafe.Add(a, _consts[34]))
	c = *(*int32)(unsafe.Add(a, _consts[35]))
	h = Fn9493(m, c, 4, 0)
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
	p = *(*int32)(unsafe.Add(a, _consts[36]))
	if p == 0 {
		goto i
	}
	i = p
	j = 25488420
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
	Fn9443(m, s)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, g, o, c, p, h, q, r, d, i, e, s, t, u, v int32
	var w, j, x, k, l, f int32
	n = m.G0
	b = n - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if g&3 != 0 {
		goto c
	}
	c = Fn9493(m, g, 4, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		f = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = r
	i = h
	e = c
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if s != 0 {
		goto e
	}
	k = e
f:
	l = i - 1
	if l != 0 {
		d = d + (q<<1&8 ^ 24)
		i = l
		e = k
		goto d
	}
	f = c
b:
	m.G0 = b + 16
	return f
c:
	Fn9538(m, 2, 8505284, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		f = 0
		goto b
	}
a:
	return 0
e:
	t = Fn11639(m, d, b+15)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if v != 1 {
		*(*int32)(unsafe.Add(a, uint32(e))) = t
		k = e + 4
		goto f
	}
	Fn9443(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn9538(m, 2, 8459711, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = j
	goto b
}
func Fn3683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aJ, b, p, aK, q, aL, c, aM, d, U, V, r, f, s, h, W int32
	var t, X, Y, k, l, Z, aa, aN, aO, e, ab, ac, u, g, v, i int32
	var ad, w, ae, af, n, o, ag, ah, aP, ai, aQ, aR, aj, aS, aT, ak int32
	var aU, aV, al, aW, aX, am, aY, aZ, a0, a1, an, ao, ap, aq, a2, a3 int32
	var x, y, z, A, a4, a5, ar, B, C, D, as, E, F, a6, a7, at int32
	var au, G, H, av, a8, a9, aw, ba, bb, ax, bc, bd, ay, be, bf, az int32
	var bg, bh, bi, bj, aA, aB, aC, aD, bk, bl, I, J, K, L, bm, bn int32
	var aE, N, O, P, aF, Q, R, bo, bp, aG, aH, S, T, j, aI int32
	if l1 != 0 {
		goto q
	}
r:
	p = *(*int32)(unsafe.Add(a, _consts[37]))
	if p != 0 {
		goto s
	}
t:
	q = *(*int32)(unsafe.Add(a, _consts[38]))
	if q != 0 {
		goto u
	}
v:
	c = 9165880
h:
	aM = 0
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(aM)
	d = Fn28022(m, c)
	a = m.M
	if d != 4 {
		goto i
	}
	U = 8512598
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if V == 0 {
		goto w
	}
	r = c + 1
	f = U
	s = 3
	h = V
x:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != W {
		k = f
		l = h
		goto d
	}
	if W == 0 {
		k = f
		l = h
		goto d
	}
	if s == 0 {
		k = f
		l = h
		goto d
	}
	t = 1
	X = f + t
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Y != 0 {
		r = r + t
		f = X
		s = s - t
		h = Y
		goto x
	}
	k = X
	l = 0
d:
	Z = k
	aa = l
y:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aa-aN != 0 {
		goto i
	}
	j = 22738196
e:
	*(*int32)(unsafe.Add(a, _consts[40])) = j
	*(*int32)(unsafe.Add(a, _consts[41])) = j
	aI = 0
z:
	return aI
i:
	av = d - 2
	if 21 < uint32(av) {
		goto a
	}
	switch av {
	case 0:
		az = d
		goto A
	case 1, 2:
		ay = d
		goto B
	case 3:
		ax = d
		goto C
	case 4:
		aw = d
		goto D
	default:
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[42]))))
	aw = d + a9
D:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[42]))))
	ax = aw + bb
C:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[42]))))
	ay = ax + bd
B:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[42]))))
	az = ay + bf
A:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c+d-1))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[42]))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[42]))))
	aA = bh + (az + bj)
	if 108 < uint32(aA) {
		goto a
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(aA)+uint32(_consts[43]))))
	if aB < 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[36])))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bk = Fn28022(m, aD)
	a = m.M
	if bk != d {
		goto a
	}
	bl = Fn28023(m, aD, c, d)
	a = m.M
	if bl == 0 {
		S = aC
		goto j
	}
a:
	I = *(*int32)(unsafe.Add(a, _consts[36]))
	if I != 0 {
		goto E
	}
F:
	S = 0
j:
	T = S
G:
	if T == 0 {
		aI = 0
		goto z
	}
	j = T
	goto e
H:
	aO = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(aO)
	e = l1 + 16
	if b != 4 {
		goto k
	}
	ab = 8512598
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ac == 0 {
		goto I
	}
	u = l1 + 17
	g = ab
	v = 3
	i = ac
J:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i != ad {
		n = g
		o = i
		goto f
	}
	if ad == 0 {
		n = g
		o = i
		goto f
	}
	if v == 0 {
		n = g
		o = i
		goto f
	}
	w = 1
	ae = g + w
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if af != 0 {
		u = u + w
		g = ae
		v = v - w
		i = af
		goto J
	}
	n = ae
	o = 0
f:
	ag = n
	ah = o
K:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ah-aP != 0 {
		goto k
	}
	j = 22738196
	goto e
q:
	Fn8929(m, 8755001, 8192, 8910403, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto L
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto H
	}
	goto r
L:
	return 0
s:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aK != 0 {
		c = p
		goto h
	}
	goto t
u:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aL != 0 {
		c = q
		goto h
	}
	goto v
w:
	Z = U
	aa = 0
	goto y
k:
	ai = b - 2
	if 21 < uint32(ai) {
		goto b
	}
	switch ai {
	case 0:
		am = b
		goto M
	case 1, 2:
		al = b
		goto N
	case 3:
		ak = b
		goto O
	case 4:
		aj = b
		goto P
	default:
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[42]))))
	aj = b + aR
P:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[42]))))
	ak = aj + aT
O:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[42]))))
	al = ak + aV
N:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[42]))))
	am = al + aX
M:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e+b-1))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[42]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[42]))))
	an = aZ + (am + a1)
	if 108 < uint32(an) {
		goto b
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(an)+uint32(_consts[43]))))
	if ao < 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[36])))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a2 = Fn28022(m, aq)
	a = m.M
	if a2 != b {
		goto b
	}
	a3 = Fn28023(m, aq, e, b)
	a = m.M
	if a3 == 0 {
		G = ap
		goto l
	}
b:
	x = *(*int32)(unsafe.Add(a, _consts[36]))
	if x != 0 {
		goto Q
	}
R:
	G = 0
l:
	H = G
S:
	if H != 0 {
		j = H
		goto e
	}
	return -1
I:
	ag = ab
	ah = 0
	goto K
Q:
	y = x
	z = 25488420
T:
	A = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if A == 0 {
		goto m
	}
	a4 = Fn28022(m, A)
	a = m.M
	if a4 != b {
		goto m
	}
	a5 = Fn28023(m, A, e, b)
	a = m.M
	if a5 == 0 {
		G = y
		goto l
	}
m:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if ar != 0 {
		y = ar
		z = z + 4
		goto T
	}
	B = 25488416
	C = x
U:
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if as == 0 {
		goto g
	}
	E = as
	F = D + 4
V:
	a6 = Fn28022(m, E)
	a = m.M
	if a6 != b {
		goto n
	}
	a7 = Fn28023(m, e, E, b)
	a = m.M
	if a7 != 0 {
		goto n
	}
	H = C
	goto S
g:
	au = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if au != 0 {
		B = B + 4
		C = au
		goto U
	}
	goto R
n:
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if at != 0 {
		E = at
		F = F + 4
		goto V
	}
	goto g
E:
	J = I
	K = 25488420
W:
	L = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if L == 0 {
		goto o
	}
	bm = Fn28022(m, L)
	a = m.M
	if bm != d {
		goto o
	}
	bn = Fn28023(m, L, c, d)
	a = m.M
	if bn == 0 {
		S = J
		goto j
	}
o:
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if aE != 0 {
		J = aE
		K = K + 4
		goto W
	}
	N = 25488416
	O = I
X:
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	if aF == 0 {
		goto c
	}
	Q = aF
	R = P + 4
Y:
	bo = Fn28022(m, Q)
	a = m.M
	if bo != d {
		goto p
	}
	bp = Fn28023(m, c, Q, d)
	a = m.M
	if bp != 0 {
		goto p
	}
	T = O
	goto G
c:
	aH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aH != 0 {
		N = N + 4
		O = aH
		goto X
	}
	goto F
p:
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if aG != 0 {
		Q = aG
		R = R + 4
		goto Y
	}
	goto c
	goto c
}
func Fn3700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, h, b, i, j, k, l, n, c, o, f, e, p, q, r, g int32
	var s int32
	var t int64
	_ = k
	d = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[44])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9273732
	i = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	t = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	j = *(*int32)(unsafe.Add(a, _consts[47]))
	k = Fn9253(m, j, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[47]))
	c = Fn9257(m, n, -1)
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
	e = Fn3699(m, b+8, l1, f)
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
	Fn9443(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[48])) = e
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
	*(*int32)(unsafe.Add(a, _consts[44])) = e
	goto f
}
func Fn3876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var o, p, c, f, q, j, r, k, l, v, s, d, t, g, e, a int32
	var h, u, i, n int32
	o = 0
	p = base.B2i32(l3 != o)
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = f & -4
	j = c + q
	if q == o {
		goto c
	}
	if l3 == 0 {
		e = c
		a = l2
		h = p
		goto a
	}
	r = l2 + l3<<2
	k = c
	l = l2
d:
	v = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(l))) = v
	s = 4
	d = l + s
	t = base.B2i32(uint32(d) < uint32(r))
	g = k + s
	if uint32(j) <= uint32(g) {
		e = g
		a = d
		h = t
		goto a
	}
	if uint32(d) < uint32(r) {
		k = g
		l = d
		goto d
	}
	e = g
	a = d
	h = t
a:
	if e != j {
		i = e
		n = a
		goto b
	}
	u = 0
	if h&base.B2i32(f&3 != u) == u {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	i = c + f
	n = a + 4
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	*(*int32)(unsafe.Add(b, uint32(l1))) = c + f - i
	return (n - l2) >> 2
c:
	e = c
	a = l2
	h = p
	goto a
e:
	i = j
	n = a
	goto b
}
func Fn3878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn4005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, n, c, d, o, p, q, r, s int32
	var t, u, v, f, w, x, y, z int32
	_ = y
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if i == 8 {
		goto c
	}
	e = 0
d:
	k = Fn9566(m, h, e, 9069318, b+32)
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
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+32))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4046(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, e, k, b, l, d, f, n, o, p, c, g, q, r, s int32
	var t, u, h, v int32
	var w int64
	_ = q
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[50]))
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
	n = Fn11264(m, f)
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
	Fn9528(m)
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
	q = Fn9116(m, b+16, 25, 8429447, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	Fn9582(m, l1, s, t, b+16)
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
func Fn4070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11878(m, 0, 8916315, c)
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
	Fn11878(m, h, 8479556, h)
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
	Fn11878(m, 0, 8895217, c+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = j
	goto a
}
func Fn4073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11878(m, 0, 8916315, c)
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
	if uint32(q) <= 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+856))
	w = *(*int32)(unsafe.Add(a, uint32(v)+132))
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
	Fn11878(m, h, 8479556, h)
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
	Fn11878(m, 0, 8895217, c+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = j
	goto a
}
func Fn4078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11878(m, 0, 8916315, c)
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
	if uint32(q) <= 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+856))
	w = *(*int32)(unsafe.Add(a, uint32(v)+88))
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
	Fn11878(m, h, 8479556, h)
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
	Fn11878(m, 0, 8895217, c+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = j
	goto a
}
func Fn4080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11878(m, 0, 8916315, c)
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
	if uint32(q) <= 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+856))
	w = *(*int32)(unsafe.Add(a, uint32(v)+104))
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
	Fn11878(m, h, 8479556, h)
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
	Fn11878(m, 0, 8895217, c+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = j
	goto a
}
func Fn4082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11878(m, 0, 8916315, c)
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
	if uint32(q) <= 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+856))
	w = *(*int32)(unsafe.Add(a, uint32(v)+128))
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
	Fn11878(m, h, 8479556, h)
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
	Fn11878(m, 0, 8895217, c+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = j
	goto a
}
func Fn4089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = Fn11854(m, j, 8429447, b+16)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, h, 8479556, h)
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
func Fn4090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = Fn11854(m, j, 8429447, b+16)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, h, 8479556, h)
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
func Fn4168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, e, l, c, n, o, p, d int32
	f = m.G0
	b = f - 32
	m.G0 = b
	if l5 == 1 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if g&1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	i = Fn28015(m, h, 8730501)
	a = m.M
	if i == 0 {
		goto d
	}
	Fn4144(m, 2, 9341566, 0)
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
	c = Fn11427(m, l1, l)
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
	Fn4144(m, 2, 9329787, 0)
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
	Fn4144(m, 2, 9342060, b)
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
	Fn4144(m, 2, 9341983, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = e
	goto b
}
func Fn4176(m *base.Module, l0 int32) {
	a := m.M
	var n, o, p, q, r, d, b, A, B, e, c, f, g, C, h, i int32
	var j, s, t, u, k, v, l, w, D, x, y, z int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	q = p + n<<4
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = p
	b = r
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if A == 145 {
		goto e
	}
	y = d
f:
	z = b + 28
	if uint32(z) < uint32(r+o*28) {
		d = y
		b = z
		goto d
	}
a:
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, uint32(B)+16))
	c = d
g:
	f = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if f == e {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == C {
		goto h
	}
i:
	w = c + 16
	if uint32(w) < uint32(q) {
		c = w
		goto g
	}
	goto a
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = D
	x = c + 16
	if uint32(q) <= uint32(x) {
		goto a
	}
	y = x
	goto f
b:
	goto j
h:
	h = 0
	if g == h {
		l = h
		goto c
	}
	i = f + 16
	j = e + 16
	s = g
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t == u {
		goto l
	}
	l = t - u
c:
	if l == 0 {
		goto b
	}
	goto i
l:
	k = 1
	v = s - k
	if v != 0 {
		i = i + k
		j = j + k
		s = v
		goto k
	}
	l = h
	goto c
}
func Fn4338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	b = Fn9465(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(g)
	x = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	o = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+23)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = Fn11562(m, p, b, c, g)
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
	Fn9443(m, b)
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
	Fn10039(m, i, j, v, d, d, d, l3, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4383(m *base.Module, l0 int32, l1 int32) {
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
	b = Fn28022(m, f)
	a = m.M
	c = Fn9490(m, b&-8+24)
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
	Fn9528(m)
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
	Fn11878(m, 0, 8895041, d)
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
func Fn4390(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, b, g, h, i, c, j, k, l, n, o, e, p, q, r int32
	var s, t, u int32
	d = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	h = Fn9565(m, g, 9227596, b+16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c-24)))
	if j == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c-74))))
	if o&2 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	t = Fn4389(m, c-88, q, 1, r, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
a:
	m.G0 = b + 48
	return
b:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
d:
	e = 0
	Fn11878(m, e, 8762072, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4544(m *base.Module, l0 int32) int32 {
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
	k = Fn19974(m, j)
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
	q = Fn19972(m, p)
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
	I = Fn19974(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4517(m, K, l0, 8977132, 72)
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
	Fn4363(m, l0, g)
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
	D = Fn19974(m, C)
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
	Fn4363(m, l0, e)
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
func Fn4568(m *base.Module, l0 int32) {
	a := m.M
	var i, c, j, d, k, l, e, n, o, p, q, r, s, t, u, v int32
	var w, x, b, f, y, g, z, h, A, B, C int32
	_, _ = t, w
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn27163(m, i)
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
	t = 25546668
	u = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = u - 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Fn11316(m, 25546828, v)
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
	Fn9443(m, b)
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
	Fn27143(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn27163(m, l)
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
	Fn27247(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn27116(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
g:
	Fn28045(m, b)
	a = m.M
	goto b
h:
	Fn11320(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9487(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto i
}
func Fn4673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, h, i, j, k, b, t, l, n, e, u, v, w, o int32
	var x, p, y, z, A, q, r, s, B, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto c
	}
d:
	b = Fn647(m, l1)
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
	e = Fn649(m, l, n)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	s = 8998612
f:
	Fn8929(m, l, 2, s, 0)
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
	p = Fn629(m, n, l0+16, w, o, o, e, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn650(m, e)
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
	s = 8418331
	goto f
}
func Fn4818(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, i, j, k, l, d, e, f, n, o, p, q, g, r int32
	var s, t, u, v int32
	_ = p
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+229)))
	if h&1 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	c = b - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
	if b <= 0 {
		goto h
	}
	if c != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	d = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if f == d {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+170)))
	if n&240 != 0 {
		goto i
	}
e:
	p = Fn9235(m, f, 3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if base.B2i32(e == g)|r&15728640 != 0 {
		goto f
	}
a:
	return
g:
	return
c:
	Fn4816(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
h:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn11316(m, 25547364, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto c
	}
	goto a
b:
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = Fn11316(m, 25547364, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto a
	}
	goto c
d:
	if e != 0 {
		goto a
	}
	goto f
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn4909(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn9553(m, c, b+12, g)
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
	Fn9530(m, j, h, k, k, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	w = Fn12060(m)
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
	Fn9529(m, e, e)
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
	*(*int32)(unsafe.Add(a, _consts[12])) = 63
	n = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[61])) = x
	goto b
}
func Fn4910(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn9553(m, c, b+12, g)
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
	Fn9530(m, j, h, k, k, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	w = Fn12061(m)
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
	Fn9529(m, e, e)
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
	*(*int32)(unsafe.Add(a, _consts[12])) = 63
	n = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[61])) = x
	goto b
}
func Fn4917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p int32
	c = m.G0
	b = c - 400
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto c
	}
	f = Fn12071(m, b+10)
	a = m.M
	if f < 0 {
		goto d
	}
	h = Fn11261(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	Fn9582(m, l1, 8823559, 7, b+10)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9582(m, l1, 8824490, 8, b+75)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9582(m, l1, 8801212, 7, b+140)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9582(m, l1, 8670880, 7, b+205)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9582(m, l1, 8819323, 7, b+270)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9582(m, l1, 8823804, 10, b+335)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 400
	return
c:
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto b
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	g = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[61])) = g
	goto b
}
func Fn4932(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn9553(m, c, b+12, g)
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
	Fn9530(m, j, h, k, k, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	n = Fn12066(m, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n == 0 {
		goto h
	}
	y = Fn11261(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	Fn4931(m, n, l1)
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
	Fn9529(m, e, e)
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
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[61])) = x
	goto b
}
func Fn4953(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn11542(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
c:
	q = Fn11286(m, d)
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
	u = Fn11261(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Fn11298(m, w, 8542970, 8, b)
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
	F = Fn9987(m, g, 8927152, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
e:
	l = Fn11503(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto c
}
func Fn4966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, n, o, d, p, q, e, f, r, s, g, t, u, h int32
	var v, w, i, x, y, j, z, A, k, B, C int32
	_, _, _, _ = p, t, x, B
	l = m.G0
	b = l - 16
	m.G0 = b
	c = Fn4978(m, l0, 8)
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
	p = Fn11308(m, l1, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 8
	f = Fn4978(m, l0+e, e)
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
	t = Fn11308(m, l1, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = Fn4978(m, l0+16, 8)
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
	x = Fn11308(m, l1, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = Fn4978(m, l0+24, 8)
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
	B = Fn11308(m, l1, b)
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
func Fn4979(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5435(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, c, d, p, e, f, q, r int32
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
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = Fn5479(m, l2, k, b+8, b+4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Fn9490(m, c&-8+24)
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
	Fn9443(m, q)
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
func Fn5439(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, c, d, p, e, f, q, r int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 4
	i = Fn9565(m, h, 8389974, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = Fn5477(m, l2, k, b+8, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn9490(m, c&-8+24)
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
	Fn9443(m, q)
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
func Fn5526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, d, p, e, q, r, s int32
	var t, u, v, w, x, y, c int32
	var z int64
	_ = x
	f = m.G0
	b = f - 32
	m.G0 = b
	g = Fn11261(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	i = Fn5461(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if 0 <= i {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = p - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if s == 0 {
		goto f
	}
	Fn9593(m, l3, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = -1
c:
	m.G0 = b + 32
	return c
a:
	return 0
g:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if u == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = Fn11309(m, w, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	c = 0
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = Fn5525(m, l2, k, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 <= l {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if o == 0 {
		goto b
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	c = -1
	goto c
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = z
	goto i
}
func Fn5539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, q, r, s, t, d int32
	var u, e, v, w, x, y, c int32
	var z int64
	_ = r
	f = m.G0
	b = f - 32
	m.G0 = b
	g = Fn5461(m, l2, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	i = Fn11261(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = Fn5531(m, l2, b+16, k)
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
	Fn11804(m, v)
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
	Fn9593(m, l3, 0)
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
	r = Fn11309(m, q, b+16)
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
func Fn5545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, e, i, j, f, c, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	_, _, _ = l, r, v
	g = m.G0
	b = g - 48
	m.G0 = b
	d = Fn5463(m, l2, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d == 0 {
		goto b
	}
	Fn5464(m, l2, d, e, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
c:
	c = Fn11261(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	l = Fn11308(m, c, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn11261(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	Fn9577(m, b+32, 8738019, 6, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn11308(m, c, b+32)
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
	v = Fn11308(m, u, b+16)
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
func Fn5546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, d, e, j, g, k, b, c, l, h, n, o, p, f int32
	i = m.G0
	d = i - 16
	m.G0 = d
	e = Fn5463(m, l2, d+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if e == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g&65535 == 0 {
		goto d
	}
	Fn9598(m, l3, e, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	Fn9443(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = d + 16
	return f
a:
	return 0
c:
	if g&65535 == 0 {
		goto f
	}
	Fn9593(m, l3, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = -1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	f = -1
	goto b
d:
	c = Fn9490(m, b&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(n)
	goto e
g:
	base.MemoryCopy(m, h, e, b)
	goto h
}
func Fn5594(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l, e, n, o, f, p, q, r int32
	var s int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = 16
	*(*int32)(unsafe.Add(a, uint32(b+c))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	if i == 8 {
		goto d
	}
	d = 0
e:
	k = Fn9566(m, h, d, 9002004, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n == 8 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = b + 48
	return
d:
	d = l0 + c
	goto e
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5595(m, l0, l1, f, p, q, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(o-8)))
	if f != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn5834(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, d, f, o, p, c, g, q, e, r, s, t int32
	var h, u, v, w, x, y, z, A, B, i int32
	_ = A
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = Fn11261(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	d = *(*int32)(unsafe.Add(a, uint32(k-17760)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = p
	g = f
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if q != 0 {
		goto e
	}
c:
	i = g - 1
	if i != 0 {
		c = c + (o<<1&8 ^ 24)
		g = i
		goto d
	}
b:
	m.G0 = b + 16
	return
a:
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto b
	}
	r = Fn11261(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn9598(m, b, h+16, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn9591(m, b, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = Fn11308(m, z, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5994(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, l, p, 0, o, n)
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
	d = Fn5549(m, 9206823, 9, 26379, s, s, c, c, c)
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
	Fn9529(m, g, f)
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
	y = Fn5547(m, d, b)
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
func Fn6106(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r&268435456 != 0 {
		goto d
	}
	h = 25551368
e:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = Fn9574(m, l1, s)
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
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	j = 262
g:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = j
h:
	return
b:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[64]))
	if o == p {
		goto h
	}
	goto j
d:
	h = 25551364
	goto e
f:
	j = 6
	goto g
}
func Fn6122(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, uint32(e)+24))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r&268435456 != 0 {
		goto d
	}
	h = 25551368
e:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = Fn9574(m, l1, s)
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
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	j = 262
g:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = j
h:
	return
b:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[64]))
	if o == p {
		goto h
	}
	goto j
d:
	h = 25551364
	goto e
f:
	j = 6
	goto g
}
func Fn6175(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, C, b, j, D, E, k, F, l, G, n, H, o, f, I, p int32
	var c, J, q, K, g, h, r, s, t, d, u, e, v, L, w, N int32
	var x, O, y, z, A, B, P int32
	i = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if b == i {
		goto f
	}
	l = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != l {
		goto g
	}
	f = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 8 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if b != c {
		goto h
	}
	w = p
i:
	N = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if N < 0 {
		goto j
	}
	x = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	return
d:
	return
f:
	j = *(*int32)(unsafe.Add(a, _consts[63]))
	if j != 0 {
		goto l
	}
m:
	k = 0
	Fn11878(m, k, 8491231, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
l:
	D = *(*int32)(unsafe.Add(a, uint32(j)+16))
	E = *(*int32)(unsafe.Add(a, _consts[64]))
	if D == E {
		goto d
	}
	goto m
a:
	return
e:
	Fn9530(m, z, B, y, 0, A)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
g:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	y = o
	z = l
	A = i
	B = o
	goto e
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = O + 16
	z = 3
	A = f
	B = 1
	goto e
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto n
	}
	t = c
o:
	d = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(d == b)
	if d == b {
		e = u
		goto b
	}
	if d != 0 {
		t = d
		goto o
	}
	e = u
b:
	v = e
p:
	if v == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	w = L
	goto i
n:
	q = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if q == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+288))
	g = K
	h = q - 1
r:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = base.B2i32(r == b)
	if r == b {
		e = s
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h - 1
		goto r
	}
	e = s
	goto b
q:
	v = 0
	goto p
j:
	x = 3
	goto k
}
func Fn6251(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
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
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[64]))
	if l == n {
		goto e
	}
	goto g
d:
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
func Fn6252(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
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
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[64]))
	if l == n {
		goto e
	}
	goto g
d:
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
func Fn6253(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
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
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[64]))
	if l == n {
		goto e
	}
	goto g
d:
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
func Fn6254(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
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
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[64]))
	if l == n {
		goto e
	}
	goto g
d:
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
func Fn6273(m *base.Module, l0 int32, l1 int32) {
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
	Fn6059(m, b, l1, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
a:
	m.G0 = b + 16
	return
d:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
c:
	return
e:
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[64]))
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
func Fn6358(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 22790020
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l0 + 80
	*(*uint8)(unsafe.Add(a, uint32(l0)+326)) = uint8(b)
	return
}
func Fn6429(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, e, p, f, q, r, g, h, s, t, d, i, j, k, b int32
	var c, u, v, l, w int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e-32))))
	if p == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e-40)))
	g = *(*int32)(unsafe.Add(a, uint32(r-72)))
	if g == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	d = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if d == 0 {
		goto e
	}
	i = Fn28022(m, d)
	a = m.M
	j = 0
	if j < i {
		goto f
	}
	k = j
g:
	b = k
h:
	c = Fn9504(m, b, 1, 24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	l = c + 16
	if b != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l))) = uint8(w)
	return
b:
	Fn9528(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
c:
	f = 0
	Fn11878(m, f, 8923019, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
d:
	h = 0
	Fn11878(m, h, 8923019, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
e:
	b = 0
	goto h
f:
	k = i
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	v = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	return
j:
	base.MemoryCopy(m, l, d, b)
	goto k
}
func Fn6482(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, D, i, n, o, p, E, c, q, F, G int32
	var H, I, j, J, f, r, K, d, s, t, e, L, g, N, O, P int32
	var k, u, l, v, Q, R, w, x, S, h, T int32
	_ = G
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	A = Fn9565(m, z, 8389974, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if n == 10 {
		goto f
	}
	c = i
	q = n
g:
	if q&255 != 6 {
		goto h
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if I == 0 {
		h = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J != 1 {
		h = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if f == 0 {
		h = c
		goto b
	}
	r = 16
	K = m.G0
	d = K - r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j + r
	if f == 0 {
		goto c
	}
	s = f & 3
	t = 0
	if 4 <= uint32(f) {
		goto i
	}
	u = t
j:
	l = u
	v = s
k:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+l))) = uint8(R)
	w = 1
	x = v - w
	if x != 0 {
		l = l + w
		v = x
		goto k
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = S
b:
	Fn11644(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
a:
	return
e:
	C = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn6481(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = o + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	c = p
	q = E
	goto g
h:
	F = *(*int32)(unsafe.Add(a, _consts[66]))
	G = Fn9987(m, F, 8918072, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
i:
	e = t
l:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(L+e))) = uint8(g)
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(N+e+1))) = uint8(g)
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(O+e+2))) = uint8(g)
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(P+e+3))) = uint8(g)
	k = e + 4
	if f&-4 != k {
		e = k
		goto l
	}
	if s == 0 {
		goto c
	}
	u = k
	goto j
}
func Fn6521(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn9565(m, f, 8514543, b)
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
	r = Fn27477(m, p, q, base.I64_extend_i32_u(d))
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
	i = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn6481(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
e:
	Fn11872(m, 2, 8878012, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = o
	goto f
d:
	k = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn9541(m, k, 2, 8751287, 0)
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
func Fn6772(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9253(m, d, f, f)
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
	x = Fn6773(m, l0, l1)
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
	Fn11878(m, e, 8895340, e)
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
	o = *(*int32)(unsafe.Add(a, _consts[67]))
	p = Fn10008(m, o, 0, 9037451, c)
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
	Fn9443(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = 0
	goto g
h:
	Fn11805(m, l1+56)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 0
	goto i
}
func Fn6802(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9565(m, j, 8720096, b+16)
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
	q = Fn9243(m, e, 10, g, g)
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
	y = Fn9255(m, w, x)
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
	Fn11878(m, f, 8895340, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	Fn9538(m, 1, 9212670, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(c-4152)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, _consts[68]))
	u = Fn10008(m, t, 0, 9037427, b)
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
func Fn6814(m *base.Module, l0 int32) {
	a := m.M
	var b, j, c, e, k, f, l, g, n, o, p, d, h, q, i, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 1
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g != 0 {
		goto f
	}
g:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(p)
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != 0 {
		goto i
	}
j:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto k
	}
	Fn9443(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto e
k:
	Fn28045(m, c)
	a = m.M
	goto a
b:
	return
f:
	n = Fn9268(m, g, b - -64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto h
	}
	goto g
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&64 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	i = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	if h&128 != 0 {
		goto l
	}
	Fn9443(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto j
l:
	Fn28045(m, d)
	a = m.M
	goto c
}
func Fn6953(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, q, e, f, g, r, s, h, t, u, b, v, i, j int32
	var k, w, d, l, x, c, y, z int32
	var A int64
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e-88)))
	if f == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(e-84)))
	h = *(*int32)(unsafe.Add(a, uint32(f+s*40)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+64))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b = m.T0[u].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if b != 0 {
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
	Fn9528(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto a
	}
b:
	return
f:
	g = 0
	Fn11878(m, g, 8923822, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i&65280 == 0 {
		c = b
		goto c
	}
	if i&255 == 10 {
		goto h
	}
	d = b
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	c = d
c:
	A = *(*int64)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l1))) = A
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = j + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if w == 0 {
		c = k
		goto c
	}
	d = k
	goto i
}
func Fn6976(m *base.Module, l0 int32) {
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
	Fn11805(m, l0+88)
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
	Fn11805(m, l0+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto f
g:
	Fn11805(m, l0+48)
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
	Fn9443(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto j
k:
	Fn28045(m, b)
	a = m.M
	goto b
}
func Fn7135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, s, f, g, t, h, i, d, u, v, j, k, w, l, n, o int32
	var e, x, y, p, q, r, b int32
	c = Fn11685(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if f == 10 {
		goto d
	}
	h = l1
	i = f
e:
	if i&255 == 8 {
		goto f
	}
	if c != 0 {
		b = c
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = base.B2i32(uint32(r) < uint32(q)) - base.B2i32(uint32(q) < uint32(r))
a:
	return b
c:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	i = t
	goto e
f:
	switch c {
	case 0:
		goto b
	case 1:
	default:
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+19)))
	if v&16 == 0 {
		b = 1
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j == 10 {
		goto g
	}
	l = j
	n = l0
h:
	o = -1
	if l&255 != 8 {
		b = o
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+19)))
	if y&16 == 0 {
		b = o
		goto a
	}
	if e == d {
		goto b
	}
	if uint32(e) < uint32(d) {
		goto i
	}
	p = 1
j:
	return p
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = w
	n = k + 8
	goto h
i:
	p = -1
	goto j
}
func Fn7161(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn11687(m, d, c)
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
	w = Fn11685(m, b+16, b)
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
func Fn7313(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, d, k, e, l, f, c, g, n, h, o, p int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, _consts[69]))
	if b == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[70])) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto f
	}
	Fn9443(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	f = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = f
	c = *(*int32)(unsafe.Add(a, _consts[71]))
	if c == f {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	h = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	if g&128 != 0 {
		goto g
	}
	Fn9443(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
d:
	Fn11805(m, 25638328)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	return
e:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
b:
	return
f:
	Fn28045(m, b)
	a = m.M
	goto a
g:
	Fn28045(m, c)
	a = m.M
	goto c
}
func Fn7354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, e, C, D, q, d, h, f, E, i, j, c, r, k, s, l int32
	var t, n, u, v, w, o, F, x, p, y, z, g, G, b, H, I int32
	var J, K, L, N, A, O int32
	_, _ = I, K
	B = m.G0
	e = B - 16
	m.G0 = e
	if l3 == 2 {
		goto e
	}
	if l1 == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if N != 0 {
		goto f
	}
	A = l4
g:
	Fn7353(m, l0, l1, l2, l3, A)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
c:
	m.G0 = e + 16
	return
e:
	C = Fn11261(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 775
	*(*int32)(unsafe.Add(a, _consts[74])) = C
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < h {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h <= 47 {
		goto h
	}
i:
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
		goto j
	}
	u = 1
k:
	if f != u {
		goto l
	}
	g = n
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if G == 45 {
		goto n
	}
	if g < 0 {
		b = c
		goto a
	}
o:
	b = 1
a:
	if b == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = Fn11310(m, q, H, 25554328)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		goto c
	}
d:
	return
b:
	K = Fn11293(m, q, d, 25554328)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	goto c
h:
	if h != 45 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((E-58)&255) < 246 {
		goto b
	}
	goto i
j:
	u = 2
	goto k
l:
	v = k ^ -1 + f
	w = n
	o = s + 1
p:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = (F - 48) & 255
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
		goto p
	}
	g = p
	goto m
n:
	if g-1 < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0 - g
	goto o
f:
	A = 25554328
	goto g
}
func Fn7387(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn12070(m, b+16, 256)
	a = m.M
	if o != 0 {
		goto d
	}
	c = Fn28022(m, b+16)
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
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = *(*int32)(unsafe.Add(a, _consts[75]))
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
	p = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[76]))))
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	r = Fn27883(m, p+24459168, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn8929(m, 0, 2, 8577742, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	g = 25711880
	*(*int32)(unsafe.Add(a, _consts[75])) = g
	h = g
	goto h
i:
	i = e
	goto j
e:
	base.MemoryCopy(m, j, b+16, c)
	goto f
}
func Fn7425(m *base.Module, l0 int32, l1 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[63]))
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
	p = *(*int32)(unsafe.Add(a, uint32(o)+104))
	Fn9216(m, o)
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
	t = *(*int32)(unsafe.Add(a, _consts[77]))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[78]))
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7513(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn9547(m, b, n)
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
	Fn9530(m, g, h, 0, j, i)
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
	k = Fn7514(m, e+16, y, q, f, 1)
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
	Fn9529(m, l, -1)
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
func Fn7595(m *base.Module, l0 int32) {
	a := m.M
	var h, b, e, d, i, c, j, k, f, l, n, o, g, p, q int32
	h = m.G0
	b = h - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto a
	}
	d = Fn11258(m, e, 8829164, 27)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8390861
	f = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + f
	Fn8929(m, 0, 2, 8649995, b+f)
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
	Fn9443(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8641315
	*(*int32)(unsafe.Add(a, uint32(b))) = 8390861
	Fn8929(m, 0, 2, 8649995, b)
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
func Fn7637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, n, x, c, y, d, b, z, h, e, A, o, B, i, j, p int32
	var q, r, f, s, g, t, C, k, D, E, F, u, v, G, l, H int32
	var I, J int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[79]))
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
	Fn9530(m, 3, 1, I+16, 0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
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
	G = *(*int32)(unsafe.Add(a, _consts[79]))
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
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
}
func Fn7680(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn9557(m, c, b+12, h)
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
	Fn9530(m, k, i, 0, l, j)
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
	Fn9529(m, f, f)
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
	x = Fn11654(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = x
	goto b
}
func Fn7681(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn9557(m, c, b+12, h)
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
	Fn9530(m, k, i, 0, l, j)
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
	Fn9529(m, f, f)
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
	x = Fn11654(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = x
	goto b
}
func Fn7733(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cB, cJ, c4, cC, cK, cL, ap, c5, c6, c7, c8, b, cM, f, h, aq int32
	var cD, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, b9, i, j, ca, k, cb, l, n, o, p, q int32
	var r, s, t, u, v, aL, w, x, cc, y, cd, z, ce, A, B, C int32
	var D, E, F, G, H, I, J, K, aM, cf, cN, aN, aO, cg, aP, aQ int32
	var ch, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, d, ci int32
	var a4, cj, a5, ck, a6, cl, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var cm, cE, cO, cP, cQ, cR, cS, cT, cF, bh, c9, da, db, dc, c, cU int32
	var g, L, bi, cG, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, cn, N, O, co, P, cp, Q, R int32
	var S, T, U, V, W, X, Y, Z, bD, aa, ab, cq, ac, cr, ad, cs int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, bE, ct, cV, bF, bG int32
	var cu, bH, bI, cv, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, e, cw, bW, cx, bX, cy, bY, cz, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, cA, cH, cW, cX, cY, cZ, c0, c1, c2, c3, cI int32
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	cJ = (cB + l2) & 536870911
	*(*int32)(unsafe.Add(a, uint32(l0))) = cJ
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c4 + base.B2i32(uint32(cJ) < uint32(cB)) + int32(uint32(l2)>>29)
	cC = cB & 63
	if cC != 0 {
		goto b
	}
	cF = l1
	bh = l2
c:
	if uint32(bh) < 64 {
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = cF
	cU = bh & -64
	g = db
	L = da
	bi = c9
	cG = dc
e:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bj
	bk = 4
	bl = *(*int32)(unsafe.Add(a, uint32(c+bk)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bm
	bn = 12
	bo = *(*int32)(unsafe.Add(a, uint32(c+bn)))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bo
	bp = 16
	bq = *(*int32)(unsafe.Add(a, uint32(c+bp)))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bq
	br = 20
	bs = *(*int32)(unsafe.Add(a, uint32(c+br)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c+48)))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c+56)))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c+60)))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bC
	cn = 7
	N = base.I32_rotl(bj+(cG+(g&(L^bi)^bi))-680876936, cn) + g
	O = base.I32_rotl(bi+bl+(N&(g^L)^L)-389564586, bn) + N
	co = 17
	P = base.I32_rotl(L+bm+(O&(N^g)^g)+606105819, co) + O
	cp = 22
	Q = base.I32_rotl(g+bo+(P&(N^O)^N)-1044525330, cp) + P
	R = base.I32_rotl(N+bq+(Q&(O^P)^O)-176418897, cn) + Q
	S = base.I32_rotl(O+bs+(R&(Q^P)^P)+1200080426, bn) + R
	T = base.I32_rotl(bt+P+(S&(Q^R)^Q)-1473231341, co) + S
	U = base.I32_rotl(Q+bu+(T&(R^S)^R)-45705983, cp) + T
	V = base.I32_rotl(R+bv+(U&(S^T)^S)+1770035416, cn) + U
	W = base.I32_rotl(S+bw+(V&(U^T)^T)-1958414417, bn) + V
	X = base.I32_rotl(bx+T+(W&(U^V)^U)-42063, co) + W
	Y = base.I32_rotl(U+by+(X&(V^W)^V)-1990404162, cp) + X
	Z = base.I32_rotl(V+bz+(Y&(W^X)^W)+1804603682, cn) + Y
	bD = base.I32_rotl(W+bA+(Z&(Y^X)^X)-40341101, bn) + Z
	aa = base.I32_rotl(bB+X+(bD&(Y^Z)^Y)-1502002290, co) + bD
	ab = base.I32_rotl(Y+bC+(aa&(Z^bD)^Z)+1236535329, cp) + aa
	cq = 5
	ac = base.I32_rotl(Z+bl+((ab^aa)&bD^aa)-165796510, cq) + ab
	cr = 9
	ad = base.I32_rotl(bD+bt+((ac^ab)&aa^ab)-1069501632, cr) + ac
	cs = 14
	ae = base.I32_rotl(by+aa+((ad^ac)&ab^ac)+643717713, cs) + ad
	af = base.I32_rotl(ab+bj+((ad^ae)&ac^ad)-373897302, br) + ae
	ag = base.I32_rotl(ac+bs+((af^ae)&ad^ae)-701558691, cq) + af
	ah = base.I32_rotl(ad+bx+((ag^af)&ae^af)+38016083, cr) + ag
	ai = base.I32_rotl(bC+ae+((ah^ag)&af^ag)-660478335, cs) + ah
	aj = base.I32_rotl(af+bq+((ah^ai)&ag^ah)-405537848, br) + ai
	ak = base.I32_rotl(ag+bw+((aj^ai)&ah^ai)+568446438, cq) + aj
	al = base.I32_rotl(ah+bB+((ak^aj)&ai^aj)-1019803690, cr) + ak
	am = base.I32_rotl(bo+ai+((al^ak)&aj^ak)-187363961, cs) + al
	an = base.I32_rotl(aj+bv+((al^am)&ak^al)+1163531501, br) + am
	ao = base.I32_rotl(ak+bA+((an^am)&al^am)-1444681467, cq) + an
	bE = base.I32_rotl(al+bm+((ao^an)&am^an)-51403784, cr) + ao
	ct = base.I32_rotl(bu+am+((bE^ao)&an^ao)+1735328473, cs) + bE
	cV = bE ^ ct
	bF = base.I32_rotl(an+bz+(ao&cV^bE)-1926607734, br) + ct
	bG = base.I32_rotl(ao+bs+(cV^bF)-378558, bk) + bF
	cu = 11
	bH = base.I32_rotl(bE+bv+(bF^ct^bG)-2022574463, cu) + bG
	bI = base.I32_rotl(by+ct+(bG^bF^bH)+1839030562, bp) + bH
	cv = 23
	bJ = base.I32_rotl(bF+bB+(bG^bH^bI)-35309556, cv) + bI
	bK = base.I32_rotl(bG+bl+(bJ^(bH^bI))-1530992060, bk) + bJ
	bL = base.I32_rotl(bH+bq+(bJ^bI^bK)+1272893353, cu) + bK
	bM = base.I32_rotl(bu+bI+(bK^bJ^bL)-155497632, bp) + bL
	bN = base.I32_rotl(bJ+bx+(bK^bL^bM)-1094730640, cv) + bM
	bO = base.I32_rotl(bK+bA+(bN^(bL^bM))+681279174, bk) + bN
	bP = base.I32_rotl(bL+bj+(bN^bM^bO)-358537222, cu) + bO
	bQ = base.I32_rotl(bo+bM+(bO^bN^bP)-722521979, bp) + bP
	bR = base.I32_rotl(bN+bt+(bO^bP^bQ)+76029189, cv) + bQ
	bS = base.I32_rotl(bO+bw+(bR^(bP^bQ))-640364487, bk) + bR
	bT = base.I32_rotl(bP+bz+(bR^bQ^bS)-421815835, cu) + bS
	bU = base.I32_rotl(bC+bQ+(bS^bR^bT)+530742520, bp) + bT
	bV = base.I32_rotl(bR+bm+(bS^bT^bU)-995338651, cv) + bU
	e = -1
	cw = 6
	bW = base.I32_rotl(bS+bj+(bV|(bT^e)^bU)-198630844, cw) + bV
	cx = 10
	bX = base.I32_rotl(bT+bu+(bW|(bU^e)^bV)+1126891415, cx) + bW
	cy = 15
	bY = base.I32_rotl(bB+bU+(bX|(bV^e)^bW)-1416354905, cy) + bX
	cz = 21
	bZ = base.I32_rotl(bV+bs+(bY|(bW^e)^bX)-57434055, cz) + bY
	b0 = base.I32_rotl(bW+bz+(bZ|(bX^e)^bY)+1700485571, cw) + bZ
	b1 = base.I32_rotl(bX+bo+(b0|(bY^e)^bZ)-1894986606, cx) + b0
	b2 = base.I32_rotl(bx+bY+(b1|(bZ^e)^b0)-1051523, cy) + b1
	b3 = base.I32_rotl(bZ+bl+(b2|(b0^e)^b1)-2054922799, cz) + b2
	b4 = base.I32_rotl(b0+bv+(b3|(b1^e)^b2)+1873313359, cw) + b3
	b5 = base.I32_rotl(b1+bC+(b4|(b2^e)^b3)-30611744, cx) + b4
	b6 = base.I32_rotl(bt+b2+(b5|(b3^e)^b4)-1560198380, cy) + b5
	b7 = base.I32_rotl(b3+bA+(b6|(b4^e)^b5)+1309151649, cz) + b6
	b8 = base.I32_rotl(b4+bq+(b7|(b5^e)^b6)-145523070, cw) + b7
	cA = base.I32_rotl(b5+by+(b8|(b6^e)^b7)-1120210379, cx) + b8
	cH = base.I32_rotl(bm+b6+(cA|(b7^e)^b8)+718787259, cy) + cA
	cW = g + cH + base.I32_rotl(b7+bw+(cH|(b8^e)^cA)-343485551, cz)
	cX = cH + L
	cY = cA + bi
	cZ = b8 + cG
	c0 = -64
	c1 = c - c0
	c2 = cU + c0
	if c2 != 0 {
		c = c1
		cU = c2
		g = cW
		L = cX
		bi = cY
		cG = cZ
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cZ
	c3 = c1
	cI = bh & 63
f:
	if cI == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+24, c3, cI)
a:
	return
b:
	cK = l0 + 24
	cL = cK + cC
	ap = 64 - cC
	if uint32(l2) < uint32(ap) {
		goto g
	}
	if ap != 0 {
		goto h
	}
i:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = cK
	cM = 64
	f = c7
	h = c6
	aq = c5
	cD = c8
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ar
	as = 4
	at = *(*int32)(unsafe.Add(a, uint32(b+as)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = at
	au = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = au
	av = 12
	aw = *(*int32)(unsafe.Add(a, uint32(b+av)))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aw
	ax = 16
	ay = *(*int32)(unsafe.Add(a, uint32(b+ax)))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ay
	az = 20
	aA = *(*int32)(unsafe.Add(a, uint32(b+az)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b+28)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(b+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(b+56)))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b+60)))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = aK
	b9 = 7
	i = base.I32_rotl(ar+(cD+(f&(h^aq)^aq))-680876936, b9) + f
	j = base.I32_rotl(aq+at+(i&(f^h)^h)-389564586, av) + i
	ca = 17
	k = base.I32_rotl(h+au+(j&(i^f)^f)+606105819, ca) + j
	cb = 22
	l = base.I32_rotl(f+aw+(k&(i^j)^i)-1044525330, cb) + k
	n = base.I32_rotl(i+ay+(l&(j^k)^j)-176418897, b9) + l
	o = base.I32_rotl(j+aA+(n&(l^k)^k)+1200080426, av) + n
	p = base.I32_rotl(aB+k+(o&(l^n)^l)-1473231341, ca) + o
	q = base.I32_rotl(l+aC+(p&(n^o)^n)-45705983, cb) + p
	r = base.I32_rotl(n+aD+(q&(o^p)^o)+1770035416, b9) + q
	s = base.I32_rotl(o+aE+(r&(q^p)^p)-1958414417, av) + r
	t = base.I32_rotl(aF+p+(s&(q^r)^q)-42063, ca) + s
	u = base.I32_rotl(q+aG+(t&(r^s)^r)-1990404162, cb) + t
	v = base.I32_rotl(r+aH+(u&(s^t)^s)+1804603682, b9) + u
	aL = base.I32_rotl(s+aI+(v&(u^t)^t)-40341101, av) + v
	w = base.I32_rotl(aJ+t+(aL&(u^v)^u)-1502002290, ca) + aL
	x = base.I32_rotl(u+aK+(w&(v^aL)^v)+1236535329, cb) + w
	cc = 5
	y = base.I32_rotl(v+at+((x^w)&aL^w)-165796510, cc) + x
	cd = 9
	z = base.I32_rotl(aL+aB+((y^x)&w^x)-1069501632, cd) + y
	ce = 14
	A = base.I32_rotl(aG+w+((z^y)&x^y)+643717713, ce) + z
	B = base.I32_rotl(x+ar+((z^A)&y^z)-373897302, az) + A
	C = base.I32_rotl(y+aA+((B^A)&z^A)-701558691, cc) + B
	D = base.I32_rotl(z+aF+((C^B)&A^B)+38016083, cd) + C
	E = base.I32_rotl(aK+A+((D^C)&B^C)-660478335, ce) + D
	F = base.I32_rotl(B+ay+((D^E)&C^D)-405537848, az) + E
	G = base.I32_rotl(C+aE+((F^E)&D^E)+568446438, cc) + F
	H = base.I32_rotl(D+aJ+((G^F)&E^F)-1019803690, cd) + G
	I = base.I32_rotl(aw+E+((H^G)&F^G)-187363961, ce) + H
	J = base.I32_rotl(F+aD+((H^I)&G^H)+1163531501, az) + I
	K = base.I32_rotl(G+aI+((J^I)&H^I)-1444681467, cc) + J
	aM = base.I32_rotl(H+au+((K^J)&I^J)-51403784, cd) + K
	cf = base.I32_rotl(aC+I+((aM^K)&J^K)+1735328473, ce) + aM
	cN = aM ^ cf
	aN = base.I32_rotl(J+aH+(K&cN^aM)-1926607734, az) + cf
	aO = base.I32_rotl(K+aA+(cN^aN)-378558, as) + aN
	cg = 11
	aP = base.I32_rotl(aM+aD+(aN^cf^aO)-2022574463, cg) + aO
	aQ = base.I32_rotl(aG+cf+(aO^aN^aP)+1839030562, ax) + aP
	ch = 23
	aR = base.I32_rotl(aN+aJ+(aO^aP^aQ)-35309556, ch) + aQ
	aS = base.I32_rotl(aO+at+(aR^(aP^aQ))-1530992060, as) + aR
	aT = base.I32_rotl(aP+ay+(aR^aQ^aS)+1272893353, cg) + aS
	aU = base.I32_rotl(aC+aQ+(aS^aR^aT)-155497632, ax) + aT
	aV = base.I32_rotl(aR+aF+(aS^aT^aU)-1094730640, ch) + aU
	aW = base.I32_rotl(aS+aI+(aV^(aT^aU))+681279174, as) + aV
	aX = base.I32_rotl(aT+ar+(aV^aU^aW)-358537222, cg) + aW
	aY = base.I32_rotl(aw+aU+(aW^aV^aX)-722521979, ax) + aX
	aZ = base.I32_rotl(aV+aB+(aW^aX^aY)+76029189, ch) + aY
	a0 = base.I32_rotl(aW+aE+(aZ^(aX^aY))-640364487, as) + aZ
	a1 = base.I32_rotl(aX+aH+(aZ^aY^a0)-421815835, cg) + a0
	a2 = base.I32_rotl(aK+aY+(a0^aZ^a1)+530742520, ax) + a1
	a3 = base.I32_rotl(aZ+au+(a0^a1^a2)-995338651, ch) + a2
	d = -1
	ci = 6
	a4 = base.I32_rotl(a0+ar+(a3|(a1^d)^a2)-198630844, ci) + a3
	cj = 10
	a5 = base.I32_rotl(a1+aC+(a4|(a2^d)^a3)+1126891415, cj) + a4
	ck = 15
	a6 = base.I32_rotl(aJ+a2+(a5|(a3^d)^a4)-1416354905, ck) + a5
	cl = 21
	a7 = base.I32_rotl(a3+aA+(a6|(a4^d)^a5)-57434055, cl) + a6
	a8 = base.I32_rotl(a4+aH+(a7|(a5^d)^a6)+1700485571, ci) + a7
	a9 = base.I32_rotl(a5+aw+(a8|(a6^d)^a7)-1894986606, cj) + a8
	ba = base.I32_rotl(aF+a6+(a9|(a7^d)^a8)-1051523, ck) + a9
	bb = base.I32_rotl(a7+at+(ba|(a8^d)^a9)-2054922799, cl) + ba
	bc = base.I32_rotl(a8+aD+(bb|(a9^d)^ba)+1873313359, ci) + bb
	bd = base.I32_rotl(a9+aK+(bc|(ba^d)^bb)-30611744, cj) + bc
	be = base.I32_rotl(aB+ba+(bd|(bb^d)^bc)-1560198380, ck) + bd
	bf = base.I32_rotl(bb+aI+(be|(bc^d)^bd)+1309151649, cl) + be
	bg = base.I32_rotl(bc+ay+(bf|(bd^d)^be)-145523070, ci) + bf
	cm = base.I32_rotl(bd+aG+(bg|(be^d)^bf)-1120210379, cj) + bg
	cE = base.I32_rotl(au+be+(cm|(bf^d)^bg)+718787259, ck) + cm
	cO = f + cE + base.I32_rotl(bf+aE+(cE|(bg^d)^cm)-343485551, cl)
	cP = cE + h
	cQ = cm + aq
	cR = bg + cD
	cS = -64
	cT = cM + cS
	if cT != 0 {
		b = b - cS
		cM = cT
		f = cO
		h = cP
		aq = cQ
		cD = cR
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cQ
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cR
	cF = l1 + ap
	bh = l2 - ap
	goto c
g:
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, cL, l1, l2)
	return
h:
	base.MemoryCopy(m, cL, l1, ap)
	goto i
d:
	c3 = cF
	cI = bh
	goto f
}
func Fn7808(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, k, o, 0, n, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return
a:
	p = *(*int32)(unsafe.Add(a, _consts[80]))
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
	Fn9529(m, 0, f)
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
	q = Fn9271(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = q
	c = q
	goto h
i:
	w = Fn7801(m, c, b)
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
func Fn7854(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn9559(m, b, 1)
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
	Fn9535(m, 1, 4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = b
f:
	Fn11805(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	i = Fn11713(m, f)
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
func Fn7856(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn9559(m, b, 1)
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
	Fn9535(m, 1, 4, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = b
f:
	Fn11805(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	i = Fn11712(m, f, 0)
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
func Fn7874(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9547(m, d, o)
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
	r = Fn9547(m, f, q)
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
	Fn9530(m, x, v, 0, w, u)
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
	Fn9529(m, n, n)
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
func Fn7890(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn9553(m, c, b+12, h)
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
	Fn9530(m, k, i, l, l, j)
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
	z = *(*int32)(unsafe.Add(a, uint32(o&255<<2)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto g
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = w
	goto b
c:
	f = 1
	Fn9529(m, f, f)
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
	Fn8929(m, n, 8192, 9173485, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	o = y
	goto i
}
func Fn8240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	f = l1
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k != 47 {
		goto g
	}
	d = f + 1
	b = Fn8267(m, l0, d, l2, l3)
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
	Fn8272(m, r, l3)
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
func Fn8388(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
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
func Fn8534(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, c, d, n, o, e, p, q, r, s int32
	var t, u, f int32
	var v int64
	g = m.G0
	b = g - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	i = Fn9565(m, h, 8580701, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r = Fn27730(m, d, q, 0, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto h
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+24))
	t = Fn27597(m, d, v)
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
	Fn11878(m, e, 8917025, e)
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
func Fn8535(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, c, e, p, q, f, r, s int32
	var t, u, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	j = Fn9565(m, i, 8533332, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(o-32)))
	if c != 0 {
		goto e
	}
f:
	Fn11882(m, 8491047, 0)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9543(m, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if q == 1 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = Fn27638(m, e, base.I64_extend_i32_u(d), s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto i
	}
	g = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto g
	}
	goto f
h:
	f = 0
	Fn11878(m, f, 8917025, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
i:
	g = 2
	goto j
}
func Fn8538(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9565(m, h, 8580701, b)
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
	Fn11882(m, 8491047, 0)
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
	r = Fn27730(m, d, q, 0, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto h
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	t = Fn27742(m, d, v)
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
	Fn11878(m, e, 8917025, e)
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
func Fn8611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, n, c, o, p, q, r, s, t int32
	var u, v, w, d, e, x int32
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if l3 != 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	n = Fn28022(m, l1)
	a = m.M
	c = n
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	d = 0
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l1 != e {
		goto h
	}
c:
	m.G0 = b + 48
	return d
d:
	if l2 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	i = Fn11852(m, b+44, 0, l1, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	g = Fn11852(m, b+44, 0, l1, b+32)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto b
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	k = Fn11852(m, b+44, 0, l1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	u = *(*int32)(unsafe.Add(a, uint32(t)+28))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto g
h:
	Fn9443(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn8790(m *base.Module, l0 int32) {
	a := m.M
	var f, o, p, b, g, h, c, i, j, q, k, r, s, t, d, l int32
	var u, n, v, w, x, e, y, z, A, B, C, D int32
	_ = z
	f = 0
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < f {
		goto c
	}
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != 0 {
		goto f
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11524(m, B+524)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = m.G0
	m.G0 = D + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h != 0 {
		goto h
	}
	n = g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+140))
	m.T0[w].(func(*base.Module, int32, int32))(m, l0, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto e
h:
	c = 0
	i = h
	j = f
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = q + c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if r == 1 {
		goto k
	}
	d = i
l:
	l = j + 1
	if uint32(l) < uint32(d) {
		c = c + 24
		i = d
		j = l
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	n = u
	goto i
k:
	Fn11805(m, k)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+20))
		d = t
		goto l
	}
a:
	return
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)+108))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, e, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto g
}
func Fn8846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, c, k, l, e, n, o, f, p, q, r, s, d int32
	var g, t, u, v, w, x, y, z int32
	_, _, _ = n, t, w
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+80))
	c = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if e != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	if p^980444020|(q^12079) == 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = z | 256
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(e)
	n = Fn9243(m, c, 4, 0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = 4
	t = Fn12023(m, s, 6, d, b, g)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	w = Fn12023(m, v, 2147483647, 9, b, g)
	a = m.M
	goto g
}
func Fn9006(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9050(m *base.Module) int32 {
	a := m.M
	var n, c, f, o, p, y, z, A, B, C, D, g, h, q, i, E int32
	var j, r, k, l, F, s, G, t, d, b, H, u, v, I, w, J int32
	var K, L, N, e, x int32
	n = *(*int32)(unsafe.Add(a, _consts[83]))
	if n == 0 {
		goto f
	}
	x = n
g:
	return x
f:
	c = *(*int32)(unsafe.Add(a, _consts[84]))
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
	C = Fn9500(m, c+16, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	e = C
d:
	*(*int32)(unsafe.Add(a, _consts[83])) = e
	x = e
	goto g
b:
	g = 9058822
	h = 0
	Fn27800(m)
	a = m.M
	q = Fn28014(m, g, 61)
	a = m.M
	if g == q {
		goto j
	}
	i = q - g
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[85]))))
	if E != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[86]))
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
	F = Fn28025(m, g, k, i)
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
	u = Fn28022(m, b)
	a = m.M
	v = u - 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+v))))
	if I == 47 {
		goto o
	}
	w = u
p:
	J = Fn9500(m, b, w)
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
	z = Fn9500(m, o, p)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		e = z
		goto d
	}
c:
	return 0
e:
	L = Fn9499(m, 9357320)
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
func Fn9176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, k, f, g, l, n, h, o, c, p, i, q, j, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, e, F, G int32
	_, _, _ = t, w, C
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 23127532 {
		e = d
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l2+f) < uint32(l) {
		e = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = Fn9188(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	t = Fn9245(m, c, h+16, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = Fn9234(m, v, 3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	z = y | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = A | 128
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = Fn9253(m, B, f, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	e = E
b:
	F = Fn9245(m, e, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F
c:
	return -1
a:
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if i != 0 {
		goto e
	}
	j = 0
f:
	Fn9220(m, 0, j, 8, 2, 1, 17, 9216837, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = q
	goto f
}
func Fn9191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn27978(m, l1, 1, l2, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
b:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if u != 1 {
		g = d
		goto c
	}
	f = 0
	Fn7456(m, f, f, f)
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
	c = Fn12027(m, i, l1, l2)
	a = m.M
	if 0 <= c {
		d = c
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[12]))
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
	o = Fn8977(m, e, b+16, 256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	j = 0
	Fn9221(m, l0, j, 8, j, 4, 8568955, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = c
		goto b
	}
a:
	return 0
}
func Fn9219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, c, d, j, e, k, b, l, n, o, f, p, q, g, h, r int32
	i = l5
	c = *(*int32)(unsafe.Add(a, _consts[88]))
	if c == 0 {
		goto c
	}
	b = Fn9465(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	if l1 != 0 {
		goto d
	}
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l3 != 0 {
		goto f
	}
	g = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
b:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d&64 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = j - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	if e != 0 {
		goto b
	}
	if d&128 != 0 {
		goto j
	}
	Fn9443(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
j:
	Fn28045(m, l2)
	a = m.M
	return
a:
	return
d:
	n = Fn9499(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
	goto e
f:
	p = Fn9499(m, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b
	goto i
}
func Fn9260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, f, g, i, h, j, k, l, p, c, q, r, s, d, t int32
	var u, n, e int32
	o = m.G0
	b = o - 16
	m.G0 = b
	f = Fn28022(m, l0)
	a = m.M
	if f != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, _consts[89]))
	c = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	r = Fn11291(m, 25636976, c, b)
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
	Fn28045(m, c)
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
func Fn9321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, u, v, G, H, n, o, I, w, p, x, i, j, J, y, K int32
	var L, z, q, A, r, k, l, B, N, s, O, C, D, P, E, F int32
	var b, t, f, Q, R, S, T, U, V, W, X, g, Y, Z, aa, ab int32
	var ac, c, h, ad, d int32
	var ae int64
	_ = G
	e = 0
	u = *(*int32)(unsafe.Add(a, _consts[90]))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == e {
		goto i
	}
	n = v
j:
	o = *(*int32)(unsafe.Add(a, uint32(u)+16))
	I = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(o+(I|n)<<2)))
	if w == -1 {
		goto k
	}
	p = w + o
	x = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if x == l0 {
		r = p
		goto d
	}
	i = p
	j = x
l:
	J = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if J != n {
		goto c
	}
	if j == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y != K {
		goto c
	}
	L = Fn28009(m, j+16, l0+16, y)
	a = m.M
	if L == 0 {
		r = i
		goto d
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z == -1 {
		goto m
	}
	q = z + o
	A = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if A != l0 {
		i = q
		j = A
		goto l
	}
	r = q
d:
	k = r
e:
	if k != 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F&-2 != 4 {
		d = e
		goto b
	}
	b = l0 + 16
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if F == 4 {
		goto o
	}
	g = 0
	if t|32 != 102 {
		c = g
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Y|32 != 97 {
		c = g
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Z|32 != 108 {
		c = g
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aa|32 != 115 {
		c = g
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ab|32 != 101 {
		c = g
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[91]))
	c = ac
a:
	h = c
f:
	if h == 0 {
		d = e
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l1))) = ae
	d = 1
b:
	return d
i:
	G = Fn11774(m, l0)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = H
	goto j
k:
	k = 0
	goto e
m:
	k = 0
	goto e
n:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	B = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if B&5 != 1 {
		d = e
		goto b
	}
	if B&2 != 0 {
		goto p
	}
q:
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	D = 1
	if l2 == 0 {
		d = D
		goto b
	}
	if C&65280 == 0 {
		d = D
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = P + E
	return E
p:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if N&16 != 0 {
		d = e
		goto b
	}
	goto q
o:
	f = 0
	switch t - 78 {
	case 0, 32:
		goto r
	default:
		c = f
		goto a
	case 6, 38:
	}
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if U|32 != 114 {
		c = f
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if V|32 != 117 {
		c = f
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if W|32 != 101 {
		c = f
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[93]))
	h = X
	goto f
r:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Q|32 != 117 {
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if R|32 != 108 {
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if S|32 == 108 {
		T = *(*int32)(unsafe.Add(a, _consts[94]))
		h = T
		goto f
	}
h:
	if t != 84 {
		c = f
		goto a
	}
	goto g
	goto g
}
func Fn9405(m *base.Module, l0 int32, l1 int32) {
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
	Fn11804(m, r)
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
func Fn9470(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[95]))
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
	u = Fn9452(m, b, 8)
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
	Fn9440(m, 8904480)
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
	b = *(*int32)(unsafe.Add(a, _consts[95]))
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
	u = Fn9452(m, b, 9)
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
	Fn9440(m, 8904480)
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
	b = *(*int32)(unsafe.Add(a, _consts[95]))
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
	u = Fn9452(m, b, 10)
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
	Fn9440(m, 8904480)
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
func Fn9474(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[95]))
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
	u = Fn9452(m, b, 12)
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
	Fn9440(m, 8904480)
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
func Fn9475(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[95]))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = r + 192
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(h) {
		goto f
	}
	i = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c != 0 {
		goto h
	}
	u = Fn9452(m, b, 13)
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
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 192)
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
	Fn9440(m, 8904480)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	g = c
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+188))
	f = s ^ (t ^ (c + 188))
	j = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f, j) {
		goto i
	}
	goto c
	goto c
}
func Fn9476(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[95]))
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
	u = Fn9452(m, b, 14)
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
	Fn9440(m, 8904480)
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
func Fn9477(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[95]))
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
	u = Fn9452(m, b, 15)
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
	Fn9440(m, 8904480)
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
func Fn9526(m *base.Module, l0 int32) int32 {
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
		f = 8710982
	}
p:
	return f
c:
	f = 8705109
	goto p
j:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	return 8493992
n:
	return 8896023
m:
	return 8891287
g:
	return 8414685
l:
	return 8839066
k:
	return 8839331
i:
	return 8869551
f:
	return 8758555
e:
	return 8494133
d:
	return 8459864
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
func Fn9555(m *base.Module, l0 int32, l1 int32) float64 {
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
	e = Fn11703(m, h, c+12, c)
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
	k = Fn9549(m, 8494133, l1)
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
func Fn9672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, h, f, i, j, g, b, n, c, k, o, e, p int32
	l = l0
	d = *(*int32)(unsafe.Add(a, _consts[96]))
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
	b = Fn9490(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[96])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	c = b + 16
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	if l1 == k {
		e = 25637640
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
func Fn9798(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[97]))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+27)))
	if k&2 != 0 {
		goto d
	}
	f = Fn10057(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f == 0 {
		goto e
	}
	s = Fn11286(m, f)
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
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto a
	}
b:
	return
d:
	b = Fn10026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	Fn11878(m, 0, 8403329, c)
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
	Fn9443(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
f:
	Fn28045(m, b)
	a = m.M
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto a
}
func Fn9822(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, d, e, f, i, g, j, k, l int32
	var n, o, p, q, r, s, t int64
	b = Fn9474(m)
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
	j = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, _consts[99]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	return b
}
func Fn9864(m *base.Module, l0 int32) int32 {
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
func Fn9994(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[100]))
	if d != b {
		goto e
	}
	u = l
	v = b
f:
	E = *(*int32)(unsafe.Add(a, _consts[99]))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	k = Fn9659(m, v, u, F, 0, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if H == 6 {
		goto g
	}
	K = Fn11655(m, k)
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
	Fn9528(m)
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
	t = 25640016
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
	t = 25639892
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
func Fn9996(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[100]))
	if d != b {
		goto e
	}
	u = l
	v = b
f:
	E = *(*int32)(unsafe.Add(a, _consts[99]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+112))
	k = Fn9659(m, v, u, F, 0, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if H == 6 {
		goto g
	}
	K = Fn11655(m, k)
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
	Fn9528(m)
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
	t = 25640016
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
	t = 25639892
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
func Fn10085(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, d, o, p, q, c, e, f, r, g, s int32
	var h, t int32
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = Fn10083(m, j, k, b+28)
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
	e = 8470589
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if o == 1 {
		goto e
	}
	f = 16384
f:
	Fn11872(m, f, 9031750, b)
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
	Fn9443(m, c)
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
	e = 8801833
	goto d
e:
	f = 8192
	goto f
g:
	Fn28045(m, c)
	a = m.M
	goto a
}
func Fn10558(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11317(m, j, i)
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
	Fn9443(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B + 28
j:
	f = Fn11650(m, e)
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
	Fn10099(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
		e = 25638056
		g = o
		goto l
	}
a:
	return 0
g:
	j = 25638224
	goto i
h:
	u = Fn10057(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10612(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10613(m, g, o, 1, l1, l0)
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
	Fn11804(m, d)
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
func Fn10615(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10613(m, g, h, h, l1, l0)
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
	Fn11804(m, d)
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
func Fn10616(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10613(m, g, l0+o, 8, l1, l0)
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
	Fn11804(m, d)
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
func Fn10633(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10634(m, g, o, 1, l1, l0)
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
	Fn11804(m, d)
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
func Fn10636(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10634(m, g, h, h, l1, l0)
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
	Fn11804(m, d)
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
func Fn10637(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10634(m, g, l0+o, 8, l1, l0)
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
	Fn11804(m, d)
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
func Fn10714(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10715(m, g, o, 1, l1, l0)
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
	Fn11804(m, d)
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
func Fn10717(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10715(m, g, l0+o, 8, l1, l0)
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
	Fn11804(m, d)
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
func Fn10863(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10860(m, c, f, d, l1, l0)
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
	Fn10434(m, b, g, l1, l0)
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
	Fn10434(m, b, 0, l1, l0)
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
func Fn10889(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn9465(m)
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
func Fn10938(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11805(m, b+56)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11805(m, b+72)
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
	g = Fn10932(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	Fn11872(m, 8, 8871852, 0)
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
func Fn11003(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = Fn28009(m, d+16, b+16, q)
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
	I = 25493620
	J = *(*int32)(unsafe.Add(a, _consts[102]))
	v = J - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = v
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if v == 0 {
		goto j
	}
k:
	w = l1 + K
	L = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if L != 1 {
		j = w
		goto d
	}
	x = w
l:
	N = Fn10127(m, l0, x)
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
	F = 25493620
	G = *(*int32)(unsafe.Add(a, _consts[102]))
	t = G - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = t
	if t == 0 {
		goto n
	}
o:
	u = l1 + E
	H = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if H == 1 {
		x = u
		goto l
	}
	j = u
	goto d
n:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
j:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
m:
	return 0
}
func Fn11014(m *base.Module, l0 int32, l1 int32) int32 {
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
		n = 8710982
	}
z:
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11880(m, 8679792, d)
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
	Fn10099(m, l0)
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
	n = 8705109
	goto z
l:
	b = 8780740
	goto a
k:
	b = 8800673
	goto a
s:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b = 8493992
	goto a
w:
	b = 8896023
	goto a
v:
	b = 8891287
	goto a
p:
	b = 8414685
	goto a
u:
	b = 8839066
	goto a
t:
	b = 8839331
	goto a
r:
	b = 8869551
	goto a
o:
	b = 8758555
	goto a
n:
	b = 8494133
	goto a
m:
	b = 8459864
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
func Fn11185(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn11872(m, 2, 8534849, 0)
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
	Fn11878(m, f, 8534807, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	Fn11878(m, e, 8534826, e)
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
func Fn11212(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	d = Fn11606(m, 25640372)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	k = j | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(k)
	e = *(*int32)(unsafe.Add(a, _consts[104]))
	if e != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[104])) = l0
	n = *(*int32)(unsafe.Add(a, _consts[105]))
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
	Fn11196(m, b)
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
	l = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = l
	goto c
}
func Fn11244(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn11261(m)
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
	x = *(*int32)(unsafe.Add(a, _consts[99]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = Fn11293(m, w, y, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	Fn9528(m)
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
	s = Fn11788(m, f+g, q, 9159636, 2, h+g, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	goto e
}
func Fn11272(m *base.Module, l0 int32) {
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
	o = Fn9490(m, d<<5)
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
	j = Fn9441(m, d<<5)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		f = j
		goto d
	}
a:
	return
c:
	b = Fn9477(m)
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
func Fn11338(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11341(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11402(m *base.Module, l0 int32) {
	a := m.M
	var g, b, e, c, h, i, f, j, k, l, n, o, p, d, q, r int32
	var s, t, u, v int32
	_, _ = l, s
	g = m.G0
	b = g - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[106]))
	if e != 0 {
		goto c
	}
	c = 8641338
d:
	if c != 0 {
		goto e
	}
	o = Fn9499(m, 9319745)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
f:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if q == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn11872(m, 2, 8580673, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	Fn9443(m, d)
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
	h = Fn28022(m, l0)
	a = m.M
	i = Fn28022(m, c)
	a = m.M
	f = Fn9490(m, h+i+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	l = Fn27985(m, f, 9304554, b+32)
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
	r = *(*int32)(unsafe.Add(a, _consts[109]))
	s = Fn27967(m, r, 8580442, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, d, e, n, o, f, p, g int32
	_ = l
	h = l1
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, _consts[110])) = b + 8
	if 3 <= uint32(l2) {
		goto b
	}
	k = Fn28022(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[111])) = l2
	*(*int64)(unsafe.Add(a, _consts[106])) = 4294967296
	c = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = c
	l = 25642216
	*(*int32)(unsafe.Add(a, _consts[113])) = c
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = 4
	*(*int32)(unsafe.Add(a, _consts[116])) = l0
	d = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = d
	*(*int32)(unsafe.Add(a, _consts[118])) = l0 + k
	*(*int32)(unsafe.Add(a, _consts[119])) = l0
	e = d
c:
	if e != -1 {
		goto d
	}
	g = -1
e:
	m.G0 = b + 16
	return g
b:
	Fn11872(m, 2, 8854118, 0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = -1
		goto c
	}
a:
	return 0
d:
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(h)
	n = Fn11397(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto f
	}
	f = 0
g:
	Fn11405(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = f
	goto e
f:
	f = -1
	goto g
}
func Fn11520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, c, b, h, e, i, d, j, k, l, n, o, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	b = Fn9441(m, l1&-8+24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 644245094401
	e = b + 16
	if l1 != 0 {
		goto c
	}
d:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+e))) = uint8(i)
	d = Fn28044(m, 20)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(d))) = 657129996289
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	j = Fn11293(m, 25638516, b, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	Fn28045(m, b)
	a = m.M
b:
	m.G0 = c + 16
	return l
a:
	return 0
c:
	base.MemoryCopy(m, e, l0, l1)
	goto d
}
func Fn11550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, o, d, p, q, w, x, h, i, y, r, j, s, e, f, z int32
	var t, A, B, u, k, v, l, g, n, C, D, b int32
	_ = w
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	if l0 == l1 {
		b = c
		goto a
	}
	o = l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if d != 0 {
		goto g
	}
h:
	if d == 0 {
		b = c
		goto a
	}
	p = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto i
	}
	h = q
j:
	i = *(*int32)(unsafe.Add(a, uint32(p)+16))
	y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, uint32(i+(y|h)<<2)))
	if r == -1 {
		goto k
	}
	j = r + i
	s = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if s == l2 {
		l = j
		goto c
	}
	e = j
	f = s
l:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if z != h {
		goto b
	}
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if t != A {
		goto b
	}
	B = Fn28009(m, f+16, l2+16, t)
	a = m.M
	if B == 0 {
		l = e
		goto c
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == -1 {
		goto m
	}
	k = u + i
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v != l2 {
		e = k
		f = v
		goto l
	}
	l = k
c:
	g = l
d:
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if C&4 == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if D == l0 {
		b = n
		goto a
	}
e:
	b = 0
a:
	return b
g:
	if l0 != d {
		o = d
		goto f
	}
	goto h
i:
	w = Fn11774(m, l2)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = x
	goto j
k:
	g = 0
	goto d
m:
	g = 0
	goto d
}
func Fn11686(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn11348(m, l0, l1, 8576, 0)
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
	Fn11215(m, l0)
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
	Fn11215(m, l1)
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
	Fn11804(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
j:
	Fn11804(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return b
}
func Fn11691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, u, c, v, w, x, y, d, e, f, z, n, g, h, i, o int32
	var p, q, j, r, k, s, t, A, B, C, D, b int32
	var E, F float64
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != u {
		b = 0
		goto a
	}
	c = 1
	switch l - c {
	case 0, 1, 2:
		b = c
		goto a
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
	}
	b = 0
a:
	return b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(C == D)
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == t {
		b = c
		goto a
	}
	A = Fn11348(m, s, t, 8577, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto i
	}
	return base.B2i32(A == 0)
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == e {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != z {
		b = 0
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
j:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if p == q {
		goto k
	}
	k = p - q
b:
	return base.B2i32(k == 0)
d:
	E = *(*float64)(unsafe.Add(a, uint32(l0)))
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	return base.F64_eq(E, F)
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(x == y)
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(v == w)
k:
	j = 1
	r = o - j
	if r != 0 {
		h = h + j
		i = i + j
		o = r
		goto j
	}
	k = g
	goto b
i:
	return 0
}
func Fn11818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, c, i, j, d, k, l, e, n, f, o, p, q, r int32
	var s int32
	_, _, _ = k, p, r
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h | 128
	c = Fn11312(m, 25639232, int32(uint32(l0)>>3))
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
	e = Fn9467(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn11260(m, e, f, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	p = Fn11307(m, e, d, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	r = Fn11307(m, e, l1, b)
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
	k = Fn11307(m, d&-4, l1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11819(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, q, b, r, s, t, i, u, j, v, k, l, d, w, x, n int32
	var f, e, y, g, c, o, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, p, N, O int32
	_, _, _, _, _, _ = q, z, C, E, K, N
	h = 0
	q = 25639232
	b = int32(uint32(l0) >> 3)
	r = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if r&4 != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, _consts[121]))
	v = *(*int32)(unsafe.Add(a, _consts[122]))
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
	E = Fn11319(m, c, l1)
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
	N = Fn11319(m, p, b)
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
	s = *(*int32)(unsafe.Add(a, _consts[123]))
	if uint32(b) < uint32(s) {
		goto n
	}
o:
	e = 0
	goto d
n:
	t = *(*int32)(unsafe.Add(a, _consts[121]))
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
	z = Fn11319(m, 25639232, b)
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
	C = Fn11319(m, c, b)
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
	Fn11320(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn9487(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn11319(m, 25639232, b)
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
func Fn11844(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, s, t, b, u, k, v, l, w, x, n, y, o, c, z, A int32
	var B, C, d, g, D, h, E, p, F, i, j, q, r int32
	var e int64
	f = *(*int32)(unsafe.Add(a, _consts[124]))
	s = *(*int32)(unsafe.Add(a, uint32(f)+24))
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = Fn9490(m, (s-int32(uint32(t^-1)>>30)&1)<<4+96)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	k = b + 48
	Fn11602(m, k, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	Fn11260(m, b, l, 1104, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11328(m, b, l0-48, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n != 0 {
		goto d
	}
e:
	return k
a:
	return 0
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = n * 24
	c = y
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if z != 0 {
		goto g
	}
h:
	q = 24
	r = o - q
	if r != 0 {
		o = r
		c = c + q
		goto f
	}
	goto e
g:
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Fn11818(m, A<<3, b|1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if C == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 10 {
		goto i
	}
	if g != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if p&65280 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	i = F
	j = h
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = i + 1
b:
	goto h
i:
	i = g
	j = d
	goto c
j:
	i = g
	j = d
	goto c
}
func Fn11878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, c, j, k, l, d, n, o, e, p, f, q, r int32
	_ = n
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[63]))
	if h == -1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	c = Fn11853(m, 0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[97]))
	if k == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if l&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l0 != 0 {
		goto d
	}
	d = i
e:
	n = Fn10008(m, d, 0, 9038149, b+16)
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
	Fn28045(m, c)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	return
f:
	Fn9443(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn11874(m, 1, 9038149, b)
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
func Fn11879(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, e, n, o, J, p, q, K, L, N, r, b, O, P, f, g int32
	var Q, s, h, i, j, t, u, v, k, w, l, x, R, y, z, S int32
	var A, B, T, U, V, C, c, W, D, E, X, F, G, Y, Z, aa int32
	var H, d, ab int32
	I = m.G0
	e = I - 48
	m.G0 = e
	switch l2 - 3 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D == 10 {
		goto j
	}
	F = l1
	G = D
k:
	switch G&255 - 2 {
	case 0, 1, 16:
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
	case 17:
		goto x
	default:
		H = 8710982
	}
y:
	d = H
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	Fn11880(m, 9035400, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
e:
	m.G0 = e + 48
	return
i:
	P = *(*int32)(unsafe.Add(a, _consts[99]))
	f = *(*int32)(unsafe.Add(a, uint32(P)+120))
	if f != l0 {
		goto z
	}
A:
	x = 0
	Fn11878(m, x, 8508176, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	goto e
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n == 10 {
		goto B
	}
	p = l1
	q = n
C:
	switch q&255 - 2 {
	case 0, 1, 16:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8, 9, 13, 15:
		goto K
	case 10:
		goto L
	case 11:
		goto M
	case 12:
		goto N
	case 14:
		goto O
	case 17:
		goto P
	default:
		r = 8710982
	}
Q:
	b = r
b:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	Fn11880(m, 8391336, e+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	goto e
D:
	r = 8705109
	goto Q
K:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b = 8493992
	goto b
O:
	b = 8896023
	goto b
N:
	b = 8891287
	goto b
H:
	b = 8414685
	goto b
M:
	b = 8839066
	goto b
L:
	b = 8839331
	goto b
J:
	b = 8869551
	goto b
G:
	b = 8758555
	goto b
F:
	b = 8494133
	goto b
E:
	b = 8459864
	goto b
I:
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b = N + 16
	goto b
B:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = J
	goto C
d:
	return
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 10 {
		goto R
	}
	A = l1
	B = y
S:
	switch B&255 - 2 {
	case 0, 1, 16:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	case 8, 9, 13, 15:
		goto aa
	case 10:
		goto ab
	case 11:
		goto ac
	case 12:
		goto ad
	case 14:
		goto ae
	case 17:
		goto af
	default:
		C = 8710982
	}
ag:
	c = C
c:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	Fn11880(m, 9035362, e+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	goto e
z:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != Q {
		goto f
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto g
	}
	i = l0 + s
	j = f + s
	t = g
ah:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto ai
	}
	l = u - v
g:
	if l != 0 {
		goto f
	}
	goto A
ai:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto ah
	}
	l = h
	goto g
T:
	C = 8705109
	goto ag
aa:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	c = 8493992
	goto c
ae:
	c = 8896023
	goto c
ad:
	c = 8891287
	goto c
X:
	c = 8414685
	goto c
ac:
	c = 8839066
	goto c
ab:
	c = 8839331
	goto c
Z:
	c = 8869551
	goto c
W:
	c = 8758555
	goto c
V:
	c = 8494133
	goto c
U:
	c = 8459864
	goto c
Y:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c = V + 16
	goto c
R:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	B = S
	goto S
l:
	H = 8705109
	goto y
s:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d = 8493992
	goto a
w:
	d = 8896023
	goto a
v:
	d = 8891287
	goto a
p:
	d = 8414685
	goto a
u:
	d = 8839066
	goto a
t:
	d = 8839331
	goto a
r:
	d = 8869551
	goto a
o:
	d = 8758555
	goto a
n:
	d = 8494133
	goto a
m:
	d = 8459864
	goto a
q:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d = aa + 16
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	F = E + 8
	G = X
	goto k
}
func Fn12010(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, n, g, b, h, o, c, i, j, k, d, f, l int32
	e = *(*int32)(unsafe.Add(a, _consts[127]))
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
	o = *(*int32)(unsafe.Add(a, _consts[128]))
	c = Fn28047(m, o, b*12)
	a = m.M
	if c == h {
		l = h
		goto e
	}
	i = *(*int32)(unsafe.Add(a, _consts[127]))
	j = (b - i) * 12
	if j != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[127])) = b
	*(*int32)(unsafe.Add(a, _consts[128])) = c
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
	n = *(*int32)(unsafe.Add(a, _consts[128]))
	k = n
	goto h
b:
	g = e
	goto c
f:
	base.MemoryFill(m, c+i*12, int32(0), j)
	goto g
}
func Fn12058(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, c, l, f, d, n, e, i, o, p, q, r, g, h, s int32
	var j int32
	_ = q
	k = m.G0
	b = k - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[129]))
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 == l {
		e = c
		i = 25667132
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
	Fn28045(m, e)
	a = m.M
	q = Fn27952(m, l0)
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
	*(*int32)(unsafe.Add(a, _consts[12])) = 0 - h
	if h == -27 {
		goto e
	}
g:
	j = -1
h:
	m.G0 = b + 16
	return j
a:
	*(*int32)(unsafe.Add(a, _consts[12])) = 12
	goto g
d:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = s
	goto h
}
func Fn12243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, b, d, g, h, i, j, k, l, n, o, p, e, q, c int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l4 != 0 {
		goto c
	}
b:
	d = -1
	if l2 == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	c = d
a:
	m.G0 = b + 16
	return c
c:
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = Fn27878(m, i, b+4, b+12, b, b+8)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = k - l
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n - o
	if j != -1 {
		c = 0
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	e = p - 1
	if 27 < uint32(e) {
		c = -1
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[130])))
	c = q
	goto a
}
func Fn12469(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = Fn12326(m, D, E)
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
	H = Fn12706(m, g, c+12)
	a = m.M
	if H < 0 {
		b = g
		goto a
	}
	I = H
n:
	Z = Fn12325(m, I, E)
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
	B = Fn12706(m, e, c+12)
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
	ac = Fn12326(m, P, Q)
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
	T = Fn12706(m, i, d+12)
	a = m.M
	if T < 0 {
		f = i
		goto b
	}
	U = T
w:
	ad = Fn12325(m, U, Q)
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
	N = Fn12706(m, h, d+12)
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
func Fn12487(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn12213(m, l0, C)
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
	Fn12488(m, l0, b, 0)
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
	s = Fn12213(m, l0, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return
g:
	Fn12488(m, l0, l1, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return
f:
	Fn12488(m, l0, l1, 0)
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
	i = Fn12297(m, h, e)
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
	l = Fn12297(m, k, e)
	a = m.M
	if l != 0 {
		d = l
		goto e
	}
c:
	v = Fn12234(m, e)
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
	y = Fn12213(m, l0, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	return
}
func Fn12502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, b, k, d, e, l, n, o, p, q, r, f, g, s int32
	var c int64
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[131]))
	b = m.T0[j].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	f = 0
f:
	g = f
g:
	s = m.G0
	m.G0 = s + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23249744
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	if l1 == d {
		goto b
	}
	e = Fn12688(m, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e != 0 {
		goto b
	}
	Fn12477(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	goto g
b:
	o = *(*int32)(unsafe.Add(a, _consts[132]))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[133]))
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	f = b
	goto f
}
func Fn12707(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = *(*int32)(unsafe.Add(c, _consts[131]))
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
func Fn12724(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, c, k, d, l, n, e, o, p, f, q, r, g int32
	var s, t, u, v int32
	h = m.G0
	b = h - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[134]))
	if j == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto f
	}
	Fn12725(m, 9303142, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto k
	}
d:
	u = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn12725(m, 9310532, b+16)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn12725(m, 9310532, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[o].(func(*base.Module, int32))(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
i:
	q = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[q].(func(*base.Module, int32))(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto j
k:
	s = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[s].(func(*base.Module, int32))(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12768(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, f, k, l, c, g, d, e, h, n, i, b, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	_, _, _, _, _, _ = q, t, w, y, A, E
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l2 != 0 {
		goto f
	}
g:
	f = 3
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 18 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = 8709409
	if c == g {
		goto i
	}
	if c == 0 {
		goto j
	}
	d = c
	e = g
k:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != n {
		goto l
	}
	i = 1
	if h != 0 {
		d = d + i
		e = e + i
		goto k
	}
	b = 1
c:
	if b != 0 {
		goto b
	}
	if l2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if o != 2 {
		goto d
	}
	Fn12769(m, l2, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != 0 {
		goto n
	}
	y = Fn12653(m, l0, 5, 8527647)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	A = Fn12653(m, l0, 2, 9285711)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn12652(m, l0, C, -1, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn12653(m, l0, 1, 9287909)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j != 0 {
		f = 1
		goto h
	}
	goto g
i:
	b = 1
	goto c
j:
	b = 0
	goto c
l:
	b = 0
	goto c
d:
	q = Fn12653(m, l0, 1, 9300121)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto m
	}
a:
	return
n:
	t = Fn12653(m, l0, 6, 9158602)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = Fn12685(m, l0, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12830(m *base.Module, l0 int32) int32 {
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
	n = Fn12538(m, 0, g, b+12)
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
	j = Fn12225(m, r, i, -1)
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
	w = *(*int32)(unsafe.Add(a, _consts[135]))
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
	Fn12269(m, d, d, d, 1, d)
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
	Fn12391(m, h)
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
	Fn12269(m, e, e, e, 1, e)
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
	Fn12391(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, k, b, d, f, l, n, o, p, q, r, g, s, t, h, u int32
	var i, v, w, x, j, c int32
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	d = -1
	if l1 == e {
		c = d
		goto a
	}
	if l2 == 0 {
		c = d
		goto a
	}
	if l5 == 0 {
		c = d
		goto a
	}
	f = Fn13162(m, l1, 9003429)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if f == 0 {
		c = d
		goto a
	}
	if l4 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
d:
	q = Fn13165(m, f, l5, b+8, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = Fn13175(m, g, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l4 != i {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn13161(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if h == -2 {
		goto h
	}
	j = base.B2i32(h == 0)
i:
	c = j
a:
	m.G0 = b + 16
	return c
b:
	return 0
c:
	n = Fn13165(m, f, l2, b+12, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto d
	}
	c = d
	goto a
e:
	if g == l4 {
		c = d
		goto a
	}
	Fn13161(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = d
	goto a
f:
	Fn13161(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto g
h:
	j = -1
	goto i
}
func Fn12941(m *base.Module, l0 int32) {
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
	y = Fn12939(m, l0, 1)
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
func Fn13399(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, b, l, n, d, o, p, f, q, r, g, s, t, u, h int32
	var v, i, j, w, x, y, c int32
	_ = q
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	if l0 == e {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 0
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+316)))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(n)
	d = Fn13761(m, l0, 21, b+14, 2, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if d <= 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = 0
	q = Fn14304(m, p, 11, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if g != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1960))
	if h == 0 {
		goto f
	}
	j = h
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+317)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+316)))
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, l0, 16392, w|x<<8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = d
a:
	m.G0 = b + 16
	return c
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 1
	c = d
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+948))
	m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 1, s, 21, l0+316, 2, l0, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(v)+176))
	if i == 0 {
		c = d
		goto a
	}
	j = i
	goto g
}
func Fn13681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	u = Fn13679(m, l0, 8483621, 13, l0+260, f, g, g, l0+228, f, l2, l3, l1, 48, 1)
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
	k = Fn13426(m, l0, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	n = Fn13597(m, l0, b+16, 128, b+12)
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
	q = Fn13679(m, l0, 8483612, 22, b+16, p, c, c, c, c, l2, l3, l1, 48, 1)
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
	Fn15911(m, b+16, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto e
	}
a:
	return 0
}
func Fn13716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Q = Fn13489(m, l0, l2, P, 0, l1)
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
func Fn13771(m *base.Module, l0 int32) int32 {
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
func Fn13788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	n = Fn15941(m, l4, d, l)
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
	s = Fn15934(m, l4, e, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = f
		goto b
	}
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8984129, 600, 8508548)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
b:
	g = c * 28
	x = Fn13819(m, l0, l1, l2, 0, l4+g, l5+g, l6)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return x
	}
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8984129, 595, 8508548)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
}
func Fn13947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	l = Fn28008(m, d, c, b)
	a = m.M
	if l == c {
		goto c
	}
b:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8979220, 234, 8626041)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 50, 110, i, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2656))
	Fn15908(m, q, 8745505, 516)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = Fn15920(m, d, b, 8745505, 519)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8979220, 239, 8626041)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	Fn13998(m, l0, 80, 786691, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = e
	goto e
}
func Fn13988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	Fn15027(m, 8979220, f, 8745229)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	h = 0
	Fn13998(m, l0, g, 110, h, h)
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
func Fn14296(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, c, d, k, l, e, n, o, p, q, f, r, s int32
	var t, u, g, v int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto e
	}
	b = Fn15906(m, 80, 8988591, 83)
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
	k = Fn15876(m, 12, b, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto j
	}
d:
	Fn15908(m, b, 8988591, 110)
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
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8988591, 99, 8419207)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 32, 786693, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15879(m, 12, b, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn14425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, e, c, s, b, j, k, l, t, u, f, g, n, o, p int32
	var q, r, d int32
	if l1 != 0 {
		goto c
	}
	h = 0
d:
	if h == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto f
	}
	c = 1
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != s {
		d = c
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j < b {
		d = c
		goto a
	}
	if e != 0 {
		goto h
	}
	k = -1
i:
	if b < j {
		goto b
	}
	if b <= 0 {
		goto j
	}
	l = b<<2 - 4
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = l + t
	g = u + l
	n = b + 1
k:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(p) < uint32(o) {
		d = c
		goto a
	}
	if uint32(o) < uint32(p) {
		goto b
	}
	q = 4
	r = n - 1
	if 2 <= r {
		f = f - q
		g = g - q
		n = r
		goto k
	}
	return 0
c:
	h = l0
	goto d
e:
	if l0 != 0 {
		goto l
	}
	i = base.B2i32(l1 != 0)
m:
	return i
l:
	i = -1
	goto m
f:
	c = -1
	goto g
a:
	return d
h:
	k = 1
	goto i
b:
	d = k
	goto a
j:
	return 0
}
func Fn14702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, t, u, v, w, b, e, x, y, l, f, n, z, A, B int32
	var C, o, i, D, p, j, q, r, g, E, k, s, F, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	switch l1 + 1 {
	case 0:
		goto e
	default:
		b = l1
	case 4:
		goto f
	}
b:
	e = -588
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	if x == b {
		goto h
	}
i:
	r = e + 12
	if r != 0 {
		e = r
		goto g
	}
	d = c
a:
	return d
c:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F | s
	d = 1
	goto a
e:
	w = Fn28022(m, l0)
	a = m.M
	b = w
	goto b
f:
	h = 3
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t != 68 {
		b = h
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if u != 73 {
		b = h
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if v != 82 {
		b = h
		goto b
	}
	s = 10502
	goto c
j:
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	if g == 0 {
		d = c
		goto a
	}
	if g&65536 != 0 {
		d = c
		goto a
	}
	if uint32(g) <= 30 {
		goto k
	}
	k = 0
l:
	if k == 0 {
		d = c
		goto a
	}
	s = k
	goto c
h:
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	l = 0
	if b == l {
		goto m
	}
	f = l
n:
	n = y + f
	z = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	A = Fn15868(m, z)
	a = m.M
	B = int32(*(*int8)(unsafe.Add(a, uint32(l0+f))))
	C = Fn15868(m, B)
	a = m.M
	o = A - C
	if o != 0 {
		j = o
		goto d
	}
	i = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if D == i {
		j = i
		goto d
	}
	p = f + 1
	if uint32(p) < uint32(b) {
		f = p
		goto n
	}
	j = i
d:
	q = j
o:
	if q == 0 {
		goto j
	}
	goto i
m:
	q = 0
	goto o
k:
	E = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[139])))
	k = E
	goto l
}
func Fn14805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn15906(m, 8, 8990280, 1204)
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
	s = Fn15817(m, e, f, l1, l2)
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
	Fn14404(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14404(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15908(m, b, 8990280, 1215)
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
	j = Fn14407(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	k = j
	goto j
k:
	n = Fn14407(m)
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
func Fn14919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	a3 = Fn14379(m, fD)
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
	Fn14384(m, b)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = 23369648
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
	U = *(*int32)(unsafe.Add(a, _consts[140]))
	fI = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if fI&4 == 0 {
		goto t
	}
u:
	s = *(*int32)(unsafe.Add(a, _consts[142]))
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
		S = 9625
		goto g
	}
	fR = 23369668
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
	ag = *(*int32)(unsafe.Add(a, _consts[143]))
	fT = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if fT&4 == 0 {
		goto R
	}
S:
	u = *(*int32)(unsafe.Add(a, _consts[145]))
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
		S = 9626
		goto g
	}
	f2 = 23369688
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
	as = *(*int32)(unsafe.Add(a, _consts[146]))
	f4 = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if f4&4 == 0 {
		goto ap
	}
aq:
	w = *(*int32)(unsafe.Add(a, _consts[148]))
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
		S = 9627
		goto g
	}
	gd = 23369708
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
	aE = *(*int32)(unsafe.Add(a, _consts[149]))
	gf = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if gf&4 == 0 {
		goto aN
	}
aO:
	y = *(*int32)(unsafe.Add(a, _consts[151]))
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
		S = 9628
		goto g
	}
	gp = 23369728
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
	aQ = *(*int32)(unsafe.Add(a, _consts[152]))
	gr = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if gr&4 == 0 {
		goto bb
	}
bc:
	A = *(*int32)(unsafe.Add(a, _consts[154]))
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
	S = 9629
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = S
	gA = Fn14926(m, l0, l1, l2, l3, b)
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
	Fn14383(m, ca)
	a = m.M
	gN = m.ExcPending
	if gN == 0 {
		return fu
	}
a:
	return 0
bw:
	Fn15026(m)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	Fn15027(m, 8976571, 116, 8775525)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	b2 = 0
	Fn15028(m, 16, 135, b2, b2)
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
	V = *(*int32)(unsafe.Add(a, _consts[142]))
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
	ah = *(*int32)(unsafe.Add(a, _consts[145]))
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
	at = *(*int32)(unsafe.Add(a, _consts[148]))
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
	aF = *(*int32)(unsafe.Add(a, _consts[151]))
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
	aR = *(*int32)(unsafe.Add(a, _consts[154]))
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
func Fn14947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = Fn14304(m, j, 10, l2, l3)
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
	l = Fn14304(m, g, 2, l2, l3)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
g:
	return 0
}
func Fn15171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, n, b, d, o, h, f, i, p, j, q, r, s, k, g, l int32
	var t, u, v, w, x, y, c int32
	e = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	if l0 == e {
		c = e
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		c = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if o == 0 {
		c = e
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == h {
		c = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if i != 0 {
		goto c
	}
	if f != 1 {
		goto d
	}
	g = 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if l2 != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+60))
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, l1, b+12, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = x
a:
	m.G0 = b + 16
	return c
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if f != 1 {
		goto g
	}
	j = 0
h:
	q = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, p, l1, b+12, j+l3, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != 0 {
		goto i
	}
	k = -1
j:
	c = k
	goto a
g:
	j = f
	goto h
b:
	return 0
i:
	k = s
	goto j
d:
	g = f
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+56))
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l, l1, b+12, l3+g, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = u
	goto a
}
func Fn15236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn14416(m, l1, l2, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	F = 0
	Fn15759(m, l0+8, f+12, F, F)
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
	an = Fn15232(m, l0, b, f+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto z
	}
	ap = Fn15252(m, l0, b, 0)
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
	Fn15026(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15027(m, 8974406, 413, 8407681)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ag = 0
	Fn15028(m, 5, e, ag, ag)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14406(m, d)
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
func Fn15280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, c, n, o, p, d, e, q, f, g, r, s int32
	var h, t, u, v int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if i != 25510280 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b = Fn15242(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	if l1&4 != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	if l1&3 != 0 {
		goto b
	}
c:
	h = 88
	t = Fn15877(m, 6, b+h, l0+h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	return b
d:
	return 0
a:
	return 0
b:
	Fn15243(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
f:
	c = 8
	n = Fn15766(m, b+c, l0+c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	if l1&2 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d == 0 {
		goto e
	}
	e = Fn14410(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	if e == 0 {
		goto b
	}
e:
	if l1&1 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if f == 0 {
		goto c
	}
	g = Fn14410(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	if g == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn15311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn15906(m, 8, 8981149, 36)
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
	s = Fn15817(m, e, f, l1, l2)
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
	Fn14404(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14404(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15908(m, b, 8981149, 47)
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
	j = Fn14407(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	k = j
	goto j
k:
	n = Fn14407(m)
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
func Fn15465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn15438(m, v, c, 0, w)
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
	y = Fn28015(m, 8991905, h)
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
	z = Fn28015(m, 8426841, n)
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
	D = Fn15443(m, b, k, q, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto q
	}
e:
	Fn15439(m, b)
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
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8983828, 395, 8695014)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 5, 524304, r, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
q:
	F = Fn15670(m, u, l2, b)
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
func Fn15683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn28022(m, l1)
	a = m.M
	f = s
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8624902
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
	i = Fn15684(m, l0, b+32)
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
func Fn15825(m *base.Module, l0 int32) {
	a := m.M
	var c, k, l, n, o, p, e, q, f, b, r, g, h, s, d, t int32
	var u, v, w, i, j, x, y, z, A, B, C, D int32
	c = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < c {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	n = Fn16111(m, 25698644, 10089)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		b = c
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	if p == 0 {
		b = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[156]))
	if uint32(e) <= 255 {
		goto e
	}
	f = 0
f:
	b = f
c:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if r&1 != 0 {
		goto g
	}
	g = b
h:
	if b != 0 {
		goto i
	}
	h = g
j:
	if l0 == h {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if s != 0 {
		goto k
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if i != 0 {
		goto m
	}
n:
	Fn15903(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15823(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15871(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16110(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Fn15908(m, l0, 8976374, 545)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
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
	q = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[157])))
	f = q
	goto f
g:
	g = 25698476
	goto h
i:
	h = b
	goto j
k:
	d = Fn15829(m, l0, 18)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto o
	}
p:
	goto l
o:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.T0[v].(func(*base.Module, int32))(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto p
m:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	goto n
}
func Fn15965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, d, h, b, i, e, j, k, l, n, o int32
	c = 0
	if l0 == c {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
b:
	Fn15026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8987332, 369, 8755204)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 15, 786690, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
c:
	b = Fn15906(m, 40, 8987332, 55)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	e = int32(uint32(l3+7) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn16524(m, k, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	return 1
a:
	return 0
d:
	return 0
e:
	Fn15908(m, b, 8987332, 68)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn15971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, y, b, g, c, z, h, A, B, C, d, D, E, F, o, p int32
	var i, e, G, j, H, I, J, f, q, r, l, s, K, t, u, n int32
	var L, N, v, w, x int32
	k = 0
	if l3 == k {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = y
i:
	if l0 != 0 {
		goto j
	}
	if 0 < b {
		goto k
	}
	return 1
h:
	b = -1
	goto i
e:
	return x
k:
	i = l2
	e = k
l:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G == 0 {
		goto m
	}
	j = 0
	if l3 == j {
		f = j
		goto a
	}
	if e < 0 {
		f = j
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if H <= e {
		f = j
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I+e<<2)))
	f = J
a:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if l1 == 0 {
		goto b
	}
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		goto b
	}
	l = l1
	s = r
n:
	K = Fn28015(m, q, s)
	a = m.M
	if K == 0 {
		goto o
	}
	t = l + 20
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		l = t
		s = u
		goto n
	}
b:
	n = 0
p:
	if n == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	L = Fn15989(m, n, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	if L != 0 {
		goto c
	}
	return 0
q:
	g = l2
	c = k
r:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z == 0 {
		goto s
	}
	h = 0
	if l3 == h {
		d = h
		goto d
	}
	if c < 0 {
		d = h
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if A <= c {
		d = h
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+c<<2)))
	d = C
d:
	if d == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = Fn15961(m, l0, D, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	if E != 0 {
		goto g
	}
	return 0
j:
	if 0 < b {
		goto q
	}
	return 1
t:
	x = o
	goto e
s:
	return 1
g:
	o = 1
	p = c + o
	if b != p {
		g = g + 4
		c = p
		goto r
	}
	goto t
f:
	return 0
u:
	x = v
	goto e
m:
	return 1
c:
	v = 1
	w = e + v
	if b != w {
		i = i + 4
		e = w
		goto l
	}
	goto u
o:
	n = l
	goto p
}
func Fn16027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, d, l, n, o, p, h, q, f, r, s, t, u, b int32
	var v, i, w, x, y, z, A, B, C, D, E, e, g, F int32
	_ = C
	c = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < c {
		goto f
	}
	d = Fn15829(m, l1, 18)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		g = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o == 1) == 0 {
		g = c
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	f = Fn16044(m, l1, h, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 0 {
		goto g
	}
	b = Fn16046(m, l1, h, 10139)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		e = c
		goto b
	}
	i = 0
	w = Fn16052(m, b, i, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
d:
	Fn16042(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = c
b:
	g = e
c:
	F = m.G0
	m.G0 = F + 32
	return g
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	e = 1
	goto b
g:
	Fn16042(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn16052(m, f, 0, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		e = c
		goto b
	}
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	z = y | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(z)
	A = Fn16050(m, b, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto e
	}
	C = Fn16051(m, b, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16112(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, f, g, k, l, n, o, h, i, e, d, j int32
	a = -2048
	c = 3
	f = 0
b:
	g = f << 3
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))))
	if k == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))))
	if l == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))))
	if n == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))))
	if o == 0 {
		goto f
	}
	h = 4
	i = a + 32
	if i != 0 {
		a = i
		c = c + h
		f = f + h
		goto b
	}
	return 0
a:
	j = 1
	*(*uint8)(unsafe.Add(b, uint32(d)+4)) = uint8(j)
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	return j
f:
	e = c
	d = a + 25701656
	goto a
e:
	e = c - 1
	d = g + 25699600
	goto a
d:
	e = c - 2
	d = g + 25699592
	goto a
c:
	e = c - 3
	d = g + 25699584
	goto a
}
func Fn16349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, c, u, v, w, i, x, y, b, j, g, z, f, A, k, l int32
	var n, B, d, C, D, E, F, G, H, o, I, h, J int32
	var p, q, r, K, L, N, s, O, P, t int64
	_ = C
	e = 0
	c = Fn16370(m, e, e, l1, l2)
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
	A = *(*int32)(unsafe.Add(a, _consts[163]))
	k = Fn27780(m, A, 1, f+8)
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
	C = Fn27780(m, 0, s, d+8)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	P = base.I64_div_u_s(O, s)
	m.G0 = d + 16
	t = P
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	D = Fn16376(m, c, b, 16)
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
	Fn16371(m, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return h
	}
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8987513, 84, 8869945)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 36, 524324, i, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
e:
	*(*int32)(unsafe.Add(a, _consts[12])) = k
	n = -1
	goto f
g:
	L = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	t = L + N<<32
	goto h
i:
	F = Fn16376(m, c, l3, l4)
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
func Fn16351(m *base.Module) {
	a := m.M
	var i, j, c, k, b, l, n, o, d, p, q, r, s, t, u, e int32
	var v, f, w, x, g, y, h, z, A, B, C int32
	_, _, _ = s, w, A
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto f
	}
	c = Fn16352(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if c != 25510424 {
		goto g
	}
	e = Fn16352(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	w = m.T0[f].(func(*base.Module, int32, int32) int32)(m, 23545632, 8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	C = m.G0
	m.G0 = C + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto d
a:
	return
g:
	b = Fn16370(m, 256, 1, 32, 12288)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	n = Fn19296(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = m.T0[d].(func(*base.Module, int32, int32, float64) int32)(m, p, q, base.F64_mul(base.F64_convert_i32_u(r), float64(0.125)))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	Fn16371(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
c:
	g = Fn15829(m, 0, 5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = Fn16353(m, 0, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	A = Fn16345(m, h, 23545632, 8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16668(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, p, c, f, q, b, g, r, h, s, t, d, u, i, v, j int32
	var k, w, x, l, y, n, z, o int32
	e = Fn14105(m, l1)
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
	s = Fn15919(m, h, 8981394, 50)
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
	d = Fn14103(m, l1, 0, 10)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	i = Fn16857(m, d)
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
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8982278, j, 9123748)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 34, k, l, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
i:
	Fn14406(m, d)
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
func Fn16800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn16801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn16905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var h, c, d, i, j, e, k, l, f, n, g, o, a int32
	h = m.G0
	c = h - 96
	m.G0 = c
	d = 57
	if l0 == 0 {
		a = d
		goto a
	}
	i = Fn15679(m, l0, 9129200)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		a = d
		goto a
	}
	e = 58
	k = Fn15683(m, l0, c+16, 80, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		a = e
		goto a
	}
	f = Fn16145(m, c+16)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 415 {
		goto e
	}
	if l1 == 794 {
		goto c
	}
	if l1 == -1 {
		goto c
	}
	a = 59
a:
	m.G0 = c + 96
	return a
b:
	return 0
d:
	a = 0
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = g & -65537
	goto d
e:
	if f != 715 {
		a = e
		goto a
	}
	if l1 == 795 {
		goto g
	}
	if l1 != -1 {
		a = 59
		goto a
	}
g:
	g = *(*int32)(unsafe.Add(b, uint32(l2)))
	if g&131072 != 0 {
		goto f
	}
	a = 60
	goto a
c:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+2)))
	if o&1 != 0 {
		goto d
	}
	a = 60
	goto a
}
func Fn17011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, g, n, o, p, c, q, r, h, b, d, s, t, u, e int32
	var f, v, w, x, y, i, z, j, A, B int32
	if l0 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn16527(m, o, 10515)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	c = Fn16511(m)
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
	f = Fn16151(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = Fn16524(m, w, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto m
	}
	Fn14113(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8981416, 613, 8550863)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 11, 786690, g, g)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10745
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
func Fn17134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, v, d, h, w, i, x, l, n, y, o, e, c, z, A, B int32
	var C, D, E, p, f, g, j, F, k, G, q, r, H, s, I, J int32
	var K, L, N, O, P, Q, b, t, R int32
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto c
	}
	d = l1
	h = 9064895
d:
	w = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	i = Fn15868(m, w)
	a = m.M
	x = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = Fn15868(m, x)
	a = m.M
	if i != l {
		o = l
		goto e
	}
	n = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y != 0 {
		d = d + n
		h = h + n
		goto d
	}
	o = i
e:
	if i-o == 0 {
		goto f
	}
	f = 0
	g = l1
	j = 9099326
g:
	F = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	k = Fn15868(m, F)
	a = m.M
	G = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	q = Fn15868(m, G)
	a = m.M
	if k != q {
		s = q
		goto h
	}
	r = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if H != 0 {
		g = g + r
		j = j + r
		goto g
	}
	s = k
h:
	if k-s != 0 {
		b = f
		goto a
	}
	I = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 23593088, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		b = f
		goto a
	}
	K = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 23593288, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		b = f
		goto a
	}
	N = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 23593488, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		b = f
		goto a
	}
	P = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 23593688, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	b = base.B2i32(P != 0)
a:
	t = b
i:
	R = m.G0
	m.G0 = R + 32
	return t
c:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = 0
	c = e
j:
	z = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, c+23585840, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		b = e
		goto a
	}
	B = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, c+23586060, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		b = e
		goto a
	}
	D = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, c+23586280, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		b = e
		goto a
	}
	p = c + 660
	if p != 5940 {
		c = p
		goto j
	}
	t = 1
	goto i
b:
	return 0
}
func Fn17167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, c, i, d, g, h, j, r, k, e, l, n, o, s, t int32
	var p, u, v, w, x, y, f int32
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
	r = Fn28015(m, 8445663, g)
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
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o != 0 {
		goto h
	}
	p = 9357320
i:
	u = Fn15994(m, e, p)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto a
	}
	f = 0
c:
	m.G0 = c + 16
	return f
f:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn15027(m, 8968564, 38, 8614540)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn15028(m, 57, 252, 8909657, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
	s = Fn15176(m, o)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		p = s
		goto i
	}
b:
	return 0
}
func Fn17297(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, f, g, d, c, h, n, o, e, p, i, q, j, r, k int32
	var s int32
	b = Fn15905(m, 848, 8989056, 339)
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
	e = Fn15810(m, o, 16, 8989451, 203)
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
	Fn15908(m, b, 8989056, 344)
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
func Fn17665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			Fn17666(m, l0, j, 128)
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
			Fn17666(m, l0, f, l)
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
func Fn17682(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, j, c, k, l, n, d, o, e, p, q, r, s, g, h int32
	var t, i, u, v, w, x, y int32
	f = 0
	b = Fn15905(m, 556, 8975451, 234)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	i = f
e:
	return i
b:
	Fn15908(m, 0, 8975451, 225)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15079(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15083(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15910(m, b, 556, 8975451, 228)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 0
	}
a:
	return 0
d:
	base.MemoryCopy(m, b, l0, int32(556))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto f
	}
	d = f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto j
	}
c:
	i = b
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k == 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = n
	goto g
k:
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l + 1
	goto l
h:
	e = Fn15082(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = Fn15097(m, e, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	goto i
j:
	h = Fn15919(m, g, 8975451, 254)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if h == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn17741(m *base.Module, l0 int32) {
	a := m.M
	var c, d, g, h, i, j, k, l, n, o, e, p, q, r, f, s int32
	var b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if c != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn15908(m, j, 8745561, 53)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = 0
	Fn15911(m, l0+112, 32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Fn15908(m, n, 8974479, 167)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if f != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+28))
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn15915(m, c, g<<10+h<<11, 8745561, 60)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+184)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+168)) = b
		goto d
	}
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+48))
	Fn15915(m, e, q, 8974479, 170)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
g:
	Fn15915(m, f, 32, 8974479, 173)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17758(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, k, c, l, n, f, g, o, d, p, q, r, s, h, i int32
	var t, j, u, v, w, x, y int32
	e = 0
	b = Fn15905(m, 360, 8975264, 92)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	j = e
e:
	return j
b:
	Fn15908(m, 0, 8975264, 83)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15079(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15083(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15910(m, b, 360, 8975264, 86)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 0
	}
a:
	return 0
d:
	base.MemoryCopy(m, b, l0, int32(360))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto f
	}
	g = e
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto j
	}
c:
	j = b
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = f
	goto g
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n + 1
	goto l
h:
	d = Fn15082(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = Fn15097(m, d, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	goto i
j:
	i = Fn15919(m, h, 8975264, 112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if i == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn17828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn17952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	o = Fn17779(m, b, l1, c)
	a = m.M
	p = Fn17779(m, b, l2, c)
	a = m.M
	q = Fn17779(m, b, l3, c)
	a = m.M
	r = Fn17779(m, b, l4, l5)
	a = m.M
	i = c << 1
	s = Fn17781(m, d+i, b)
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
	Fn15911(m, d, 96)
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
	w = Fn16473(m, l6, n, d, i+32, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = base.B2i32(w == 0)
	goto g
}
func Fn17958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	o = Fn17788(m, b, l1, c)
	a = m.M
	p = Fn17788(m, b, l2, c)
	a = m.M
	q = Fn17788(m, b, l3, c)
	a = m.M
	r = Fn17788(m, b, l4, l5)
	a = m.M
	h = c << 1
	s = Fn17786(m, d+h, b)
	a = m.M
	if s != 0 {
		goto e
	}
	i = 0
f:
	Fn15911(m, d, 128)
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
	v = Fn16473(m, l6, n, d, h - -64, u)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		i = base.B2i32(v == 0)
		goto f
	}
g:
	return 0
}
func Fn18007(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn28015(m, 8549627, g)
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
	q = Fn15991(m, e, b+12, 256)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn15027(m, 8964977, 38, 8611283)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn15028(m, 57, 252, 8909657, b)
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
func Fn18114(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn28015(m, 8549627, g)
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
	q = Fn15991(m, e, b+12, 256)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn15027(m, 8967266, 38, 8612093)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn15028(m, 57, 252, 8909657, b)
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
func Fn18145(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn28015(m, 8549627, g)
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
	q = Fn15991(m, e, b+12, 256)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn15027(m, 8965036, 38, 8611314)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn15028(m, 57, 252, 8909657, b)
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
func Fn18152(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn28015(m, 8549627, g)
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
	q = Fn15991(m, e, b+12, 256)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn15027(m, 8967201, 38, 8612056)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn15028(m, 57, 252, 8909657, b)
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
func Fn18164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	b = Fn17133(m, p, l1)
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
	v = Fn14297(m, b)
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
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 786690, e, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = 0
		goto e
	}
a:
	return 0
b:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1259, 8855668)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 524550, g, g)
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
	r = Fn16019(m, l0+16, l7, l8)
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
func Fn18206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	d = Fn18459(m, l1, l2, i, h, l5, l6)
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
	Fn17069(m, d)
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
	t = Fn16200(m, 10259, 9013095, l0, d, e, e, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto b
g:
	Fn14151(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = f
	goto b
f:
	Fn14113(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = f
	goto b
}
func Fn18393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn15905(m, i, 8979108, 421)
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
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8979108, 424, 8406681)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	Fn15028(m, 59, 786691, 8409747, c+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn15908(m, T, 8979108, 427)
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
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8979108, 413, 8406681)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	Fn15028(m, 57, 220, 8840297, c)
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
func Fn18652(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn28015(m, 8774738, g)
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
	t = Fn15981(m, e, p)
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
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	Fn15027(m, 8968244, 124, 8613976)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn15028(m, 57, 252, 8909657, c)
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
func Fn18941(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn28015(m, 8426841, h)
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
	r = Fn18942(m, l0, b+4)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn15027(m, 8965821, 273, 8615036)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn15028(m, 57, 252, 8909657, b)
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
func Fn19131(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn19305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	A = Fn15313(m, l3, l4, l1, l2, z)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8804236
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
	r = Fn19306(m, l0, b+32)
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
	u = Fn15090(m, t, l3, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u <= 0 {
		d = e
		goto a
	}
	w = Fn19307(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		d = w
		goto a
	}
b:
	return 0
d:
	i = Fn15178(m, h)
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
func Fn19471(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, o, f, p, g, c, q, h, d, r, s, i, j, k, t int32
	var l, n, u, v, w, x, y, z int32
	e = 0
	b = Fn15906(m, 16, 8984768, 212)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	l = e
f:
	return l
b:
	Fn15908(m, n, 8984768, 198)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15554(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn18937(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15908(m, b, 8984768, 201)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return 0
	}
a:
	return 0
e:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == f {
		h = e
		goto c
	}
	c = Fn15919(m, g, 8984768, 221)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c != 0 {
		h = c
		goto c
	}
	n = 0
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto g
	}
	i = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto i
	}
d:
	l = b
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = s
	goto h
i:
	k = Fn15555(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if k == 0 {
		n = h
		goto b
	}
	goto d
	goto d
}
func Fn19507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	w = Fn19509(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
b:
	return c
c:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8984821, 903, 8677376)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 239, e, e)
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
	s = Fn15090(m, f, l4, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = b
		goto b
	}
	u = Fn19508(m, l0, l1, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
e:
	l = Fn19508(m, l0, 0, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
f:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8984821, 847, 8792959)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 240, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
}
func Fn19841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn15911(m, q, 64)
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
func Fn19916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, q, d, e, f, h, r, s, t, i, c, j, k, l, n int32
	var o, g, u, v, w, x, y int32
	p = m.G0
	b = p - 16
	m.G0 = b
	if 1073741824 <= uint32(l3) {
		goto b
	}
	n = l1
	o = l2
	g = l3
c:
	if g != 0 {
		goto d
	}
e:
	m.G0 = b + 16
	return 1
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	d = l1
	e = l2
	f = l3
	h = q
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn19828(m, e, d, 1073741824, r, l0+32, b+8, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = i
	c = 1073741824
	j = d + c
	k = e + c
	l = f - c
	if f < c {
		d = j
		e = k
		f = l
		h = i
		goto f
	}
	n = j
	o = k
	g = l
	goto c
a:
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn19828(m, o, n, g, v, l0+32, b+12, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = y
	goto e
}
func Fn19980(m *base.Module, l0 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[164]))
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
	q = Fn19988(m, h, p, -1, 1, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
i:
	i = *(*int32)(unsafe.Add(a, _consts[165]))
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
	d = Fn19999(m, b)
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
	Fn19989(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn20013(m, b)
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
	y = Fn20015(m, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		e = y
		goto d
	}
c:
	return 0
f:
	w = Fn20014(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	e = w
	goto d
}
func Fn20026(m *base.Module, l0 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[166]))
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
func Fn20060(m *base.Module, l0 int32) int32 {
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
	n = Fn19985(m, l0, g, 1)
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
	j = Fn20061(m, l0)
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
func Fn20064(m *base.Module, l0 int32) {
	a := m.M
	var d, k, l, n, o, e, b, p, q, r, s, f, t, g, u, h int32
	var i, c, v, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if k&144 != 0 {
		goto b
	}
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(o)
	e = d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	b = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if q != 0 {
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < s {
		goto d
	}
e:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(f)
	t = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = t + 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if g == f {
		goto a
	}
	Fn19984(m, g, 8397351, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 7
	i = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if i == 0 {
		goto a
	}
	c = i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v + 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if j != 0 {
		c = j
		goto g
	}
a:
	return
b:
	Fn19989(m, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = n
		goto c
	}
f:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto e
}
func Fn20573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, d, e, l, n int32
	var c int64
	_ = l
	f = m.G0
	b = f - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
		h = *(*int32)(unsafe.Add(a, uint32(l1)+60))
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = *(*int32)(unsafe.Add(a, uint32(i)+16))
		k = *(*int32)(unsafe.Add(a, uint32(j)+28))
		if h == k {
			d = l2
		} else {
			d = l2 | 262144
		}
		e = d
	} else {
		e = l2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e | 65536
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b
	l = Fn20556(m, b+60, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn20907(m *base.Module, l0 int32) {
	a := m.M
	var d, i, j, k, l, b, n, o, p, q, r, c, s, e, t, f int32
	var u, v, w, x, g, h, y int32
	_ = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	if 0 <= i {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = l
d:
	if b != 0 {
		goto e
	}
f:
	return
c:
	j = Fn20083(m, l0, 0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
a:
	return
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	switch n - 7 {
	case 0:
		goto g
	default:
	case 11:
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < s {
		goto i
	}
	if c != 0 {
		goto b
	}
	f = 0
	g = f
	h = f
j:
	Fn20062(m, l0, h, g, 1, -1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	Fn20064(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn19988(m, o, 8766842, -1, 1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(u+c))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = w
	h = x
	goto j
i:
	if c != 0 {
		goto b
	}
	e = 1
	Fn20062(m, l0, 9357320, e, e, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
}
func Fn21048(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, f, i, l, p, s, v, y, B, E, H, K, R, T
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = Fn19978(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = Fn19978(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = Fn19978(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = Fn19978(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = Fn19978(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = Fn19978(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = Fn19978(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	y = Fn19978(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = Fn19978(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	E = Fn19978(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	H = Fn19978(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = Fn19978(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[167]))
	if N != 0 {
		goto d
	}
e:
	V = *(*int32)(unsafe.Add(a, _consts[168]))
	m.T0[V].(func(*base.Module, int32))(m, l0)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto c
	}
a:
	return
d:
	O = *(*int32)(unsafe.Add(a, _consts[169]))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 25704416
	S = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = S - P
	T = 25704452
	U = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = U - 1
	goto e
}
func Fn21078(m *base.Module, l0 int32) int32 {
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
	Fn21080(m, d)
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
	x = Fn20134(m, h)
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
	g = Fn21092(m, c)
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
func Fn21420(m *base.Module, l0 int32, l1 int32) {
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
	Fn21754(m, l0+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn21754(m, l0+36)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn21754(m, l0+40)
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
	Fn21754(m, b+4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn21754(m, b+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn21754(m, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[172]))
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
	Fn21361(m, b+80, l1)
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
	Fn21754(m, c+4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn21754(m, c+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn21754(m, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[t].(func(*base.Module, int32))(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
l:
	Fn21361(m, c+80, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn21519(m, l1, l0, 8533991, d)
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
	r = Fn21391(m, q, l1, l2)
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
func Fn21479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn22200(m, b)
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
	Fn21711(m, l1, l2, 0)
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
	Fn21473(m, l0, l1, l2, 0)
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
func Fn21550(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, e, j, k, l, n, c, b, f, o, p, q, r, s, t int32
	var d, g, u, v, w, x, y, z, A int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = e + l<<2
e:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	f = b + 16
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, o, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = b
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t - 1
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = m.G0
	m.G0 = A + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[w].(func(*base.Module, int32))(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, f, u, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21661(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, c, j, f, d, k, l, n, o, g, p, q, r int32
	var e int64
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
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
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j & -5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b
	goto f
g:
	d = f
i:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	Fn21638(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[n].(func(*base.Module, int32))(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		d = g
		goto i
	}
	goto h
a:
	return
}
func Fn21999(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, t, u, v, d, l, c, w, h, n, o, x, i, p, f int32
	var y, z, A, B, C, g, D, j, E, F, G, H, I, J int32
	var q, e, k, r int64
	s = *(*int32)(unsafe.Add(a, _consts[173]))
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
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 14788
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 14624
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 14623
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
	Fn21546(m, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		i = b + 1956
		p = 0
		*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
		*(*int64)(unsafe.Add(a, uint32(i))) = 0
		f = b + 2028
		Fn22166(m, f, 131072)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
		y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
		z = y & 254
		*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(z)
		A = *(*int32)(unsafe.Add(a, _consts[174]))
		*(*int32)(unsafe.Add(a, uint32(b)+296)) = A
		B = *(*int32)(unsafe.Add(a, _consts[175]))
		*(*int32)(unsafe.Add(a, uint32(b)+292)) = B
		C = *(*int32)(unsafe.Add(a, _consts[109]))
		*(*int32)(unsafe.Add(a, uint32(b)+280)) = C
		Fn21979(m, b+780)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+348)) = 14646
		*(*int32)(unsafe.Add(a, uint32(b)+336)) = 14780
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
		Fn22146(m, b+520)
		a = m.M
		Fn22146(m, b+616)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+308)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+716)) = 83886080
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = 15
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+876)) = 420
		F = *(*int32)(unsafe.Add(a, uint32(b)+1033))
		*(*int32)(unsafe.Add(a, uint32(b)+1033)) = F | 196608
		Fn21926(m, b, 32)
		a = m.M
		Fn21926(m, b, 250)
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
func Fn22005(m *base.Module, l0 int32) int32 {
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
	Fn21517(m, c, 8482778, 0)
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
	Fn21711(m, j, e, 1)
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
func Fn22074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, p, b, q, r, j, s, t, k, l, u, f, d, n, v, g int32
	var e, w, o, h, x, y, c, z int32
	i = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l5))) = i
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+36))
	j = Fn21751(m, l0, r, l2, l3, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if j != 0 {
		c = j
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = 0
	l = Fn22075(m, l0, l1, t, l4, k, 0, k, b+8, l5)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if l != 81 {
		c = l
		goto a
	}
	f = 6
	d = *(*int32)(unsafe.Add(a, uint32(l0)+1704))
	if d == 0 {
		c = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if n == v {
		goto c
	}
	g = d
d:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		c = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if w != n {
		g = e
		goto d
	}
	o = g
	h = e
e:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	Fn22068(m, l0, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = f
a:
	Fn21754(m, b+12)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 16
		return c
	}
b:
	return 0
c:
	o = l0 + 1704
	h = d
	goto e
}
func Fn22141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, v, w, x, y, b, z, c, l, g, d, n, h, i, o, A int32
	var B, C, p, q, r, s, D, j, t, u, E, F, e, G, H, I int32
	var J, K, L, k, N int32
	f = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < f {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	if x != 23810788 {
		k = f
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[176]))
	if y == 0 {
		k = f
		goto c
	}
	b = Fn21744(m, 9120993)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[176]))
	if b == 0 {
		e = c
		goto b
	}
	if c == 0 {
		e = c
		goto b
	}
	l = c
	g = 25521172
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
	j = base.B2i32(D == 0)
e:
	if j == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	e = E
b:
	*(*int32)(unsafe.Add(a, _consts[11])) = e
	G = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+48))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = K
c:
	N = m.G0
	m.G0 = N + 32
	return k
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	F = *(*int32)(unsafe.Add(a, _consts[176]))
	e = F
	goto b
d:
	j = base.B2i32(b|d == 0)
	goto e
i:
	h = b + 1
	i = d
	o = n
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[177]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[177]))))
	if A != C {
		goto m
	}
	p = 1
	q = i + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		h = h + p
		i = q
		o = r
		goto l
	}
	s = q
	goto j
m:
	j = 0
	goto e
k:
	t = g + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		l = u
		g = t
		goto h
	}
	goto f
	goto f
}
func Fn22142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, v, w, x, y, b, z, c, l, g, d, n, h, i, o, A int32
	var B, C, p, q, r, s, D, j, t, u, E, F, e, G, H, I int32
	var J, K, L, k, N int32
	f = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < f {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	if x != 23810788 {
		k = f
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[176]))
	if y == 0 {
		k = f
		goto c
	}
	b = Fn21744(m, 9120993)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[176]))
	if b == 0 {
		e = c
		goto b
	}
	if c == 0 {
		e = c
		goto b
	}
	l = c
	g = 25521172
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
	j = base.B2i32(D == 0)
e:
	if j == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	e = E
b:
	*(*int32)(unsafe.Add(a, _consts[11])) = e
	G = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+52))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = K
c:
	N = m.G0
	m.G0 = N + 32
	return k
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	F = *(*int32)(unsafe.Add(a, _consts[176]))
	e = F
	goto b
d:
	j = base.B2i32(b|d == 0)
	goto e
i:
	h = b + 1
	i = d
	o = n
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[177]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[177]))))
	if A != C {
		goto m
	}
	p = 1
	q = i + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		h = h + p
		i = q
		o = r
		goto l
	}
	s = q
	goto j
m:
	j = 0
	goto e
k:
	t = g + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		l = u
		g = t
		goto h
	}
	goto f
	goto f
}
func Fn22143(m *base.Module, l0 int32, l1 int32) {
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
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	if v != 23810788 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[176]))
	if w == 0 {
		goto c
	}
	b = Fn21744(m, 9120993)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[176]))
	if b == 0 {
		e = c
		goto b
	}
	if c == 0 {
		e = c
		goto b
	}
	j = c
	f = 25521172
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
	*(*int32)(unsafe.Add(a, _consts[11])) = e
	E = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[E].(func(*base.Module, int32))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[11]))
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
	D = *(*int32)(unsafe.Add(a, _consts[176]))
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[177]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[177]))))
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
func Fn22156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, o, p, b, q, r, s, e, i, t, j, f, k, u, g int32
	var v, h, l int32
	var c int64
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	n = *(*int32)(unsafe.Add(a, _consts[173]))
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
	p = *(*int32)(unsafe.Add(a, _consts[173]))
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
	r = *(*int32)(unsafe.Add(a, _consts[172]))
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 14867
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
func Fn22183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(o)
	c = Fn27826(m, l0)
	a = m.M
	i = Fn28022(m, c)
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
	r = Fn21683(m, l1, l2, 8956117, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto k
	}
a:
	t = Fn28022(m, l1)
	a = m.M
	e = Fn28010(m, l1, 10, t+1)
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
	v = Fn28022(m, l1)
	a = m.M
	f = Fn28010(m, l1, 13, v+1)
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
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	if x == h {
		g = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = h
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
func Fn22267(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn22281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = Fn22261(m, l0, d, d)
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
	Fn22254(m, l0, b+g, g)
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
	v = Fn13342(m, u, b+h, h)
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
	Fn22243(m, l0, 8475959)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn22359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, p, e, f, g, q, r, h, k, b, s, i, c, t int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			p = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				k = j
				b = r
				for {
					s = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
					i = 4095
					c = 2
					t = *(*int32)(unsafe.Add(a, uint32(d+s&i<<(uint(c)%32))+uint32(_consts[178])))
					u = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u&i<<(uint(c)%32))+uint32(_consts[179])))
					w = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w&i<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(y)
					l = k - 1
					if l != 0 {
						h = h + c
						k = l
						b = b + 6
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
func Fn22362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, p, e, f, g, q, r, h, k, b, s, i, c, t int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			p = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				k = j
				b = r
				for {
					s = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
					i = 4095
					c = 2
					t = *(*int32)(unsafe.Add(a, uint32(d+s&i<<(uint(c)%32))+uint32(_consts[178])))
					u = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u&i<<(uint(c)%32))+uint32(_consts[179])))
					w = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w&i<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(y)
					l = k - 1
					if l != 0 {
						h = h + c
						k = l
						b = b + 8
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
func Fn22363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, p, e, f, g, q, r, h, k, b, s, i, c, t int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			p = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				k = j
				b = r
				for {
					s = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
					i = 4095
					c = 2
					t = *(*int32)(unsafe.Add(a, uint32(d+s&i<<(uint(c)%32))+uint32(_consts[178])))
					u = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u&i<<(uint(c)%32))+uint32(_consts[179])))
					w = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w&i<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(y)
					l = k - 1
					if l != 0 {
						h = h + c
						k = l
						b = b + 6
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
func Fn22364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, p, e, f, g, q, r, h, k, b, s, i, c, t int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			p = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				k = j
				b = r
				for {
					s = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
					i = 4095
					c = 2
					t = *(*int32)(unsafe.Add(a, uint32(d+s&i<<(uint(c)%32))+uint32(_consts[178])))
					u = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u&i<<(uint(c)%32))+uint32(_consts[179])))
					w = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w&i<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(y)
					l = k - 1
					if l != 0 {
						h = h + c
						k = l
						b = b + 8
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
func Fn22418(m *base.Module, l0 int32) {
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
	Fn22402(m, l0, o, x)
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
	n = Fn22476(m, l0)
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
func Fn22420(m *base.Module, l0 int32) {
	a := m.M
	var i, j, k, l, c, d, n, o, e, p, q, r, s, t, u, b int32
	var f, v, g, w, x, y, h, z, A int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if l != 0 {
		goto c
	}
	c = 15032
d:
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	o = base.I32_rem_u_s(d, n)
	if o != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < u {
		goto g
	}
a:
	A = m.G0
	m.G0 = A + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = 15031
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 129
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto f
	}
	return
g:
	b = 52
	f = 0
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	g = v + b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	y = base.I32_div_u_s(w, x)
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g-40))) = 15033
	h = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h < z {
		b = b + 4
		f = h
		goto h
	}
	goto a
	goto a
}
func Fn22431(m *base.Module, l0 int32) {
	a := m.M
	var i, j, k, l, c, d, n, o, e, p, q, r, s, t, u, b int32
	var f, v, g, w, x, y, h, z, A int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if l != 0 {
		goto c
	}
	c = 15043
d:
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	o = base.I32_rem_u_s(d, n)
	if o != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < u {
		goto g
	}
a:
	A = m.G0
	m.G0 = A + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = 15042
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 127
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto f
	}
	return
g:
	b = 52
	f = 0
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	g = v + b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	y = base.I32_div_u_s(w, x)
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g-40))) = 15044
	h = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h < z {
		b = b + 4
		f = h
		goto h
	}
	goto a
	goto a
}
func Fn22442(m *base.Module, l0 int32) {
	a := m.M
	var i, j, k, l, c, d, n, o, e, p, q, r, s, t, u, b int32
	var f, v, g, w, x, y, h, z, A int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if l != 0 {
		goto c
	}
	c = 15054
d:
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	o = base.I32_rem_u_s(d, n)
	if o != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < u {
		goto g
	}
a:
	A = m.G0
	m.G0 = A + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = 15053
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 127
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto f
	}
	return
g:
	b = 52
	f = 0
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	g = v + b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	y = base.I32_div_u_s(w, x)
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g-40))) = 15055
	h = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h < z {
		b = b + 4
		f = h
		goto h
	}
	goto a
	goto a
}
func Fn22461(m *base.Module, l0 int32) {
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
func Fn23084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, c, d, i, j, b, k, l, n, o, p, q, r, s, t int32
	var u, v, w, f, x, y, z, g int32
	_, _ = o, q
	e = 0
	h = m.G0
	c = h + -64
	m.G0 = c
	d = Fn23190(m, l0+12, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < j {
		goto c
	}
	b = Fn25472(m, 80)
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
	Fn23207(m, c, d, l0+48, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23892884
	o = Fn26707(m, b+16, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26714(m, c)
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
func Fn23285(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, b, e, o, p, f, g, h, i, q, r, s, d, t, j int32
	var k, u, v, l, w, x int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < n {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if b != 0 {
		goto b
	}
	if c <= 0 {
		goto b
	}
	e = c - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = e
	h = e
	i = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = i
	d = h
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j != 0 {
		goto e
	}
	k = l0 + 4
f:
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(d<<1+k))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if j != 0 {
		goto g
	}
	l = l0 + 84
h:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = x - 1
a:
	return
i:
	q = Fn23280(m, l0, b, 1, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < s {
		goto a
	}
	d = q
	goto d
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p != 0 {
		goto k
	}
	f = 40
l:
	g = c + b
	if f-g <= 0 {
		goto i
	}
	h = g
	i = b + 1
	goto c
k:
	f = o
	goto l
j:
	return
e:
	k = t
	goto f
g:
	l = v
	goto h
}
func Fn23454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn22890(m, l0, i, l2)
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
	c = *(*int32)(unsafe.Add(a, _consts[180]))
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
	g = *(*int32)(unsafe.Add(a, _consts[180]))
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
	w = Fn23335(m, l0, l1, l2)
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
func Fn23521(m *base.Module, l0 int32, l1 int32) {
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
	i = 9357320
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
	C = Fn28015(m, c, d)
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
	k = 9357320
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
	n = 9357320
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
	Fn25597(m, b, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch K {
	case 0:
		q = 9357320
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
		u = 9357320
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
	p = 9357320
F:
	r = p
	goto e
E:
	p = o
	goto F
g:
	Fn23271(m, l0, r, v)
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
	t = 9357320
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
func Fn24329(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23929720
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
	f = Fn25472(m, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = Fn24329(m, f, s)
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
	e = Fn25472(m, 36)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = Fn24326(m, e, n)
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
func Fn24650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, c, d, e, f, l, n, g, o, p, h, q, b, r, i, s int32
	var t, u, v, j, w, x, y, z, A, B, C, D, E, F int32
	_, _, _, _ = x, z, C, E
	k = m.G0
	c = k - 144
	m.G0 = c
	d = l0 + l1<<6
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if e&1 != 0 {
		goto c
	}
	f = e & 30
d:
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(f)
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l <= 0 {
		goto e
	}
f:
	m.G0 = c + 144
	return
c:
	f = 2
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = Fn26705(m, c+80, n, -1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	h = Fn26443(m, p, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
b:
	E = Fn26714(m, g)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto f
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23938696
	b = c + 16
	r = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		goto h
	}
	t = 136
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	j = Fn26443(m, v, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	Fn26696(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26714(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(s)
	goto i
j:
	x = Fn26721(m, d, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26714(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24758(m *base.Module) int32 {
	a := m.M
	var j, b, k, l, n, o, g, c, p, e, q, r, s, t, u, v int32
	var w, x, y, h, d, i, f, z, A, B, C, D, E, F, G, H int32
	var I, J int32
	_, _, _, _ = u, w, D, F
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[181]))
	if k == 2 {
		goto b
	}
	l = Fn26563(m, 25707200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	Fn24990(m, 20, 16947)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23940652
	g = 0
	c = b + 16
	p = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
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
	u = Fn24623(m, 25707036, g, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26714(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23940576
	h = 0
	d = b + 16
	i = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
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
	D = Fn24623(m, 25706900, h, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn26714(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = 1
	*(*uint8)(unsafe.Add(a, _consts[182])) = uint8(I)
	Fn26564(m, 25707200)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return 25706900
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
func Fn24760(m *base.Module) int32 {
	a := m.M
	var j, b, k, l, n, o, g, c, p, e, q, r, s, t, u, v int32
	var w, x, y, h, d, i, f, z, A, B, C, D, E, F, G, H int32
	var I, J int32
	_, _, _, _ = u, w, D, F
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[181]))
	if k == 2 {
		goto b
	}
	l = Fn26563(m, 25707200)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	Fn24990(m, 20, 16947)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23940652
	g = 0
	c = b + 16
	p = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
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
	u = Fn24623(m, 25707036, g, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26714(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23940576
	h = 0
	d = b + 16
	i = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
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
	D = Fn24623(m, 25706900, h, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn26714(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = 1
	*(*uint8)(unsafe.Add(a, _consts[182])) = uint8(I)
	Fn26564(m, 25707200)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return 25707036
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
func Fn24777(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, c, l, n, o, b, p, q, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[183]))
	if f == 2 {
		goto c
	}
	g = Fn26563(m, 25707276)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	Fn24778(m, 0, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[184])) = j
	Fn26564(m, 25707276)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[185]))
	o = *(*int32)(unsafe.Add(a, _consts[186]))
	b = Fn25472(m, 124)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
b:
	return 0
c:
	c = *(*int32)(unsafe.Add(a, _consts[184]))
	if c <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return 0
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b))) = 24330032
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 23940608
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	return b
}
func Fn25233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn25234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn25399(m *base.Module, l0 int32) int32 {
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
	d = Fn26872(m, A, 23949968, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn26859(m, d, 23949980, d, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn26859(m, d, 23949988, d, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn26861(m, d, b+16, 0, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn26834(m, d)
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
	D = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[187])))
	if int32(uint32(D)>>(uint(e)%32))&1 != 0 {
		p = e
		goto q
	}
	goto p
g:
	E = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[187])))
	if int32(uint32(E)>>(uint(h)%32))&1 != 0 {
		u = h
		goto i
	}
	goto h
j:
	F = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[187])))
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
func Fn25737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, L, v, i, N, j, d, w, O, P, x, Q, r, R, s, g int32
	var S, y, z, b, A, T, e, U, V, W, X, Y, Z, aa, k, B int32
	var C, D, l, E, t, n, ab, u, h, ac, F, G, c, H, ad, f int32
	var ae, af, ag, ah, ai, aj, ak, o, I, J, K, p, al int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	i = Fn26718(m, q, l1)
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
							Z = Fn26383(m, e, b)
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
									aj = Fn26383(m, f, c)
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
func Fn25854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, p, w, x, y, z, A, c, q, B, C, D, E, F, G, H int32
	var I, d, e, f, g, h, J, i, j, k, r, s, t, l, u, n int32
	var o, b int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 4
	w = *(*int32)(unsafe.Add(a, uint32(v-p)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y-p)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if x != A {
		goto a
	}
	c = 1
	if l0 == l1 {
		b = c
		goto b
	}
	q = 112
	B = Fn26991(m, l0+q, l1+q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	if B == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	if D != E {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	if F != G {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+288)))
	if H != I {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if d == e {
		b = c
		goto b
	}
	if d == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == g {
		o = 1
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h != J {
		o = 0
		goto c
	}
	i = 0
	if h == i {
		n = i
		goto d
	}
	j = f
	k = g
	r = h
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto g
	}
	n = s - t
d:
	o = base.B2i32(n == 0)
c:
	if o != 0 {
		b = c
		goto b
	}
a:
	b = 0
b:
	return b
e:
	return 0
g:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto f
	}
	n = i
	goto d
}
func Fn25869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, e, I, J, K, L, l, N, O, n, c, b, f, d, u, v int32
	var g, w, x, h, i, y, z, A, B, C, o, P, j, p, D, E int32
	var q, Q, r, R, S, T, k, U, s, t, V, W, X, Y, Z, aa int32
	var ab, ac, F int32
	var G, ad int64
	_, _, _ = K, P, ab
	H = m.G0
	e = H - 16
	m.G0 = e
	if l1 < 0 {
		goto g
	}
	l = l0 + 112
	G = base.I64_extend_i32_u(l1)
	Fn26986(m, l, G)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ad = Fn26985(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	b = base.I32_wrap_i64(ad)
	f = c + 24
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = f + d<<2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if b < v {
		r = n
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = f + g<<2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x < b {
		r = n
		goto b
	}
	if b == v {
		goto h
	}
	if b != x {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	q = w
c:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	r = 1
b:
	if r == 0 {
		goto j
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	U = 0
	s = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+232)) = t
	*(*uint8)(unsafe.Add(a, uint32(s)+288)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(k)+20))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(k+V<<1+536))))
	*(*int32)(unsafe.Add(a, uint32(s)+236)) = W
	if l1 <= b {
		goto e
	}
	if l1 != t {
		goto e
	}
	X = Fn26989(m, l, G)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto f
	}
e:
	if l1 == t {
		F = 1
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	F = 0
k:
	m.G0 = e + 16
	return F
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+40))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto f
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	q = u
	goto c
i:
	if d != g {
		goto m
	}
	D = d
n:
	E = (D - 1) & 127
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	q = f + E<<2
	goto c
m:
	h = d
	i = g
o:
	if i < h {
		goto p
	}
	y = 0
q:
	z = 2
	A = base.I32_div_s(h+i+y, z)
	B = 127
	C = A & B
	o = *(*int32)(unsafe.Add(a, uint32(f+C<<(uint(z)%32))))
	P = base.B2i32(b < o)
	if b < o {
		goto r
	}
	j = (A + 1) & B
s:
	if b < o {
		goto t
	}
	p = i
u:
	if j != p {
		h = j
		i = p
		goto o
	}
	D = j
	goto n
p:
	y = 128
	goto q
r:
	j = h
	goto s
t:
	p = C
	goto u
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	S = Fn25886(m, R, b, e+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto l
	}
	goto d
	goto d
}
func Fn26024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn26023(m, f, e, b+8, l3, 0, 1, l4)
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
func Fn26304(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, h, b, i, d, c, e int32
	var j, f, k float32
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g <= 0 {
		goto b
	}
c:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	h = 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+48)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 1056964608
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 127
	b = Fn25472(m, 1524)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 0 < d {
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	j = *(*float32)(unsafe.Add(a, uint32(l0)+44))
	f = base.F32_convert_i32_s(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = base.I32_trunc_sat_f32_s(base.F32_mul(j, f))
	k = *(*float32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(k, f))
	goto c
d:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	return
f:
	c = b
g:
	*(*int64)(unsafe.Add(a, uint32(c))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	e = c + 12
	if uint32(e) < uint32(b+d*12) {
		c = e
		goto g
	}
	goto a
	goto a
}
func Fn26453(m *base.Module, l0 int32) {
	a := m.M
	var e, p, f, g, c, q, b, d, r, h, s, i, j, k, t, l int32
	var u, n, o int32
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == e {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f <= 0 {
		goto a
	}
	g = f
	c = e
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = q + c*12
	d = c
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r < 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s - 1
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if k == 0 {
		goto b
	}
	m.T0[j].(func(*base.Module, int32))(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto d
	}
	if i == 0 {
		goto d
	}
	m.T0[l].(func(*base.Module, int32))(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483648
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	n = d + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n < o {
		g = o
		c = n
		goto e
	}
a:
	return
g:
	h = d + 1
	if h < g {
		b = b + 12
		d = h
		goto f
	}
	goto a
c:
	return
}
func Fn26523(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, n, c, e, o, i, f, j, k, p, q, r, s, t, d int32
	var u, l, v, g int32
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == n {
		goto d
	}
e:
	d = Fn25472(m, 4)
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(v+l<<2))) = d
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
	e = Fn25472(m, c<<2)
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
	Fn25474(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto g
}
func Fn26674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, b, n, o, p, g, e, q, c, h, r, i, s, t, u int32
	var j, k int32
	var f int64
	d = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309032
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23990908
	Fn26675(m, l0, l1, b+4, d, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < o {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
		e = base.I32_extend16_s(g)
		if g&17 != 0 {
			c = 0
		} else {
			if e&2 != 0 {
				c = l1 + 6
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				c = q
			}
		}
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		if e < 0 {
			i = r
		} else {
			i = e >> 5
		}
		s = Fn25774(m, c+h<<1, i-h)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b))) = (s - c) >> 1
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		j = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
		if j < 0 {
			k = u
		} else {
			k = j >> 5
		}
		if t == k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		}
	}
	m.G0 = b + 16
	return l0
}
func Fn26703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, i, j, k, e, f, l, n, b, d, g int32
	h = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == 0 {
		goto d
	}
	if l3 < -1 {
		goto a
	}
	if base.B2i32(l1 == 0)&base.B2i32(l3 == -1) != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if l3 == -1 {
		goto b
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c+l3<<1))))
	if j != 0 {
		goto a
	}
	b = l3
	d = 8
c:
	if b <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	g = d | -32
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + base.B2i32(l1 != 0)
	return l0
d:
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i)
	return l0
b:
	if l3 != -1 {
		b = l3
		d = 8
		goto c
	}
	e = 0
g:
	f = e + 2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c+e))))
	if l != 0 {
		e = f
		goto g
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	b = (f - 2) >> 1
	d = n
	goto c
a:
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	return l0
e:
	g = d&31 | b<<5
	goto f
}
func Fn26802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, u, c, v, w, x, j, b, y, z, A, B, C, e, D, k int32
	var E, l, n, h, o, p, F, i, q, r, G, s, H, t, I, f int32
	var J, g int32
	d = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	v = Fn26658(m, c+12)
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
			j = int32(*(*int8)(unsafe.Add(a, uint32(l2)+uint32(_consts[188]))))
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
func Fn26876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, d, b, q, r, s, t, u, i, g, n, o, k, p, v, w int32
	var c, h, x, y, z, A, B, l, C, e, f, D, E, F, G, H int32
	var I, J, K, L int32
	_ = r
	j = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l3)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(j)
	if l1 != 0 {
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if G != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Fn26505(m, d+-60, l0, d+-4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn25459(m, l3, d+-60)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if J == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25474(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
e:
	r = Fn26859(m, l1, 8463142, l2, d+-4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 0 < t {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = u + 20
	g = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	n = d + -60
	o = 0
	if g&-268435456 == 1610612736 {
		goto g
	}
	if 268435455 < uint32(g) {
		e = o
		f = o
		goto b
	}
	if g != 0 {
		goto h
	}
	l = 24327680
i:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	e = l + 4
	f = C
b:
	if n != 0 {
		goto j
	}
k:
	if e == 0 {
		goto l
	}
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25471(m, l3, e, D, d+-4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 0 < F {
		goto d
	}
	goto f
a:
	return
g:
	k = g & 268435455
	p = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if k < p {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = w + (k-p)<<1
o:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if h&64512 != 56320 {
		goto p
	}
	if uint32(h) <= 57326 {
		goto q
	}
	if uint32(h) <= 57342 {
		goto r
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	e = c + 6
	f = z | A<<16
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(i)+24))
	c = v + k<<1
	goto o
p:
	x = Fn26959(m, c)
	a = m.M
	e = c
	f = x
	goto b
q:
	e = c + 2
	f = h & 1023
	goto b
r:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	e = c + 4
	f = y | h<<16 + 537985024
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	l = B + g<<2
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 17
	goto m
}
func Fn26919(m *base.Module, l0 int32) int32 {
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
func Fn26968(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, h, d, i, j, k, l, u, n, f, o, e, g, p, v, w int32
	var q, r, s, t, b int32
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	if l1 < -1 {
		b = a
		goto a
	}
	if l1 < 0 {
		goto c
	}
	if l1 == 0 {
		b = a
		goto a
	}
	e = l0
	g = l1
	p = a
d:
	if g == 1 {
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(c, uint32(e))))
	if v&-1024 != 55296 {
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(c, uint32(e)+2)))
	if w&64512 != 56320 {
		goto b
	}
	q = 4
	r = -2
e:
	s = p + 1
	t = g + r
	if t != 0 {
		e = e + q
		g = t
		p = s
		goto d
	}
	b = s
a:
	return b
c:
	h = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if h == 0 {
		b = a
		goto a
	}
	d = l0
	i = h
	j = a
f:
	k = d + 2
	l = j + 1
	if i&64512 != 55296 {
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(c, uint32(d)+2)))
	if u&64512 == 56320 {
		goto h
	}
	n = k
i:
	f = n
j:
	o = int32(*(*uint16)(unsafe.Add(c, uint32(f))))
	if o != 0 {
		d = f
		i = o
		j = l
		goto f
	}
	b = l
	goto a
g:
	f = k
	goto j
h:
	n = d + 4
	goto i
b:
	q = 2
	r = -1
	goto e
}
func Fn26982(m *base.Module, l0 int32) int32 {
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
func Fn26983(m *base.Module, l0 int32) int32 {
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
func Fn27071(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = Fn25473(m, o, c<<2)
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
func Fn27091(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn25473(m, l, d<<2)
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
func Fn27214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, p, i, q, g, j, c, r, k, d, l, f, s, t int32
	var u, v, n, w, x, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+656))
	if uint32(e) < uint32(l0) {
		goto c
	}
	o = 0
d:
	return o
c:
	h = e
e:
	b = h << 1
	if 0 < b {
		goto f
	}
g:
	if uint32(b) < uint32(l0) {
		g = e
		goto a
	}
	if b <= 0 {
		g = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+652))
	i = Fn28047(m, p, b)
	a = m.M
	if i == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+656)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+652)) = i
	return 0
f:
	if uint32(b) < uint32(l0) {
		h = b
		goto e
	}
	goto g
a:
	j = g
i:
	c = j - -8192
	if 0 < c {
		goto j
	}
k:
	if uint32(c) < uint32(l0) {
		goto b
	}
	if c <= 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+652))
	k = Fn28047(m, r, c)
	a = m.M
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+656)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+652)) = k
	return 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+656))
	g = q
	goto a
j:
	if uint32(c) < uint32(l0) {
		j = c
		goto i
	}
	goto k
b:
	d = l1 + 724
	l = 9315853
	f = Fn28022(m, l)
	a = m.M
	s = Fn27257(m, d, f)
	a = m.M
	if s != 0 {
		goto l
	}
m:
	o = -1
	goto d
l:
	if f != 0 {
		goto n
	}
o:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = v + f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(w+n))) = uint8(x)
	goto m
n:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, t+u, l, f)
	goto o
}
func Fn27265(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, p, b, ad, ae, c, af, z, J, K, A, L, q, N, O, B int32
	var P, r, Q, C, D, R, s, S, T, e, d, f, k, ag, t, u int32
	var E, F, U, G, V, W, H, l, n, o, g, h, i, v, w, X int32
	var Y, I, Z, aa, ab, x, y, ah, ai, aj, ak, al, am, an, ao, j int32
	_, _, _, _, _ = ad, ai, aj, al, an
	ac = m.G0
	p = ac - 16
	m.G0 = p
	b = Fn28044(m, 128)
	a = m.M
	if b == 0 {
		goto h
	}
	if l0 == 0 {
		goto i
	}
	c = Fn15021(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if c != 0 {
		goto j
	}
	if l0&-8388608 == 167772160 {
		goto k
	}
	if 0 <= l0 {
		goto g
	}
	al = Fn27384(m, l0&2147483647, b, 128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	j = b
a:
	m.G0 = p + 16
	return j
h:
	j = 25523776
	goto a
i:
	ad = Fn27381(m, b, 128, 8903888, 0)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		j = b
		goto a
	}
c:
	return 0
j:
	z = 127
	if (b^c)&3 != 0 {
		goto l
	}
	if c&3 == 0 {
		goto m
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(J)
	if J == 0 {
		goto n
	}
	K = 1
	A = b + K
	L = 126
	q = c + K
	if q&3 == 0 {
		e = A
		d = q
		f = L
		k = 1
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(N)
	if N == 0 {
		g = A
		h = q
		i = L
		goto b
	}
	O = 2
	B = b + O
	P = 125
	r = c + O
	if r&3 == 0 {
		e = B
		d = r
		f = P
		k = 1
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Q)
	if Q == 0 {
		g = B
		h = r
		i = P
		goto b
	}
	C = 3
	D = b + C
	R = 124
	s = c + C
	if s&C == 0 {
		e = D
		d = s
		f = R
		k = 1
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(S)
	if S == 0 {
		g = D
		h = s
		i = R
		goto b
	}
	T = 4
	e = b + T
	d = c + T
	f = 123
	k = 1
d:
	if k == 0 {
		x = e
		y = d
		goto e
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ag == 0 {
		l = e
		n = d
		o = f
		goto f
	}
	if uint32(f) < 4 {
		l = e
		n = d
		o = f
		goto f
	}
	t = e
	u = d
	E = f
o:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	U = -2139062144
	if (16843008-F|F)&U != U {
		g = t
		h = u
		i = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	G = 4
	V = t + G
	W = u + G
	H = E - G
	if 3 < uint32(H) {
		t = V
		u = W
		E = H
		goto o
	}
	l = V
	n = W
	o = H
f:
	if o == 0 {
		x = l
		y = n
		goto e
	}
	g = l
	h = n
	i = o
b:
	v = g
	w = h
	X = i
p:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(Y)
	if Y == 0 {
		x = v
		y = w
		goto e
	}
	I = 1
	Z = v + I
	aa = w + I
	ab = X - I
	if ab != 0 {
		v = Z
		w = aa
		X = ab
		goto p
	}
	x = Z
	y = aa
e:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ah)
	ai = Fn28022(m, y)
	a = m.M
	j = b
	goto a
l:
	l = b
	n = c
	o = z
	goto f
m:
	e = b
	d = c
	f = z
	k = 1
	goto d
n:
	g = b
	h = c
	i = z
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = l0
	an = Fn27381(m, b, 128, 8429457, p)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	j = b
	goto a
k:
	if l0&8388607 != 1120 {
		goto g
	}
	aj = Fn27381(m, b, 128, 8705331, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	j = b
	goto a
}
func Fn27365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = Fn15778(m, w, l1, l2, 23440892)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = x
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = Fn15778(m, t, l1, l2, 23440780)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = u
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn15778(m, q, l1, l2, 23440444)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = r
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = Fn15778(m, n, l1, l2, 23440332)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = o
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn15778(m, j, l1, l2, 23440220)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = k
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn15778(m, g, l1, l2, 23471716)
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
func Fn27505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, b, o, p, q, n, r, s, t int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, u, e, v, f, w, c, x int64
	var g, aX, y, z, A, B, h, C, aY, D, E, aZ, F, G, H, I int64
	var J, K, L, N, a0, a1, O, P, Q, R, a2, S, T, a3, a4, U int64
	var V, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, W, i, X, j int64
	var Y, d, Z, k, bw, aa, ab, ac, ad, l, ae, bx, af, ag, by, ah int64
	var ai, aj, ak, al, am, an, ao, bz, bA, ap, aq, ar, as, bB, at, au int64
	var bC, bD, av, aw, bE, bF int64
	ax = m.G0
	b = ax - 896
	m.G0 = b
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(l1+31))))
	az = int64(*(*uint8)(unsafe.Add(a, uint32(l1+30))))
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(l1+29))))
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(l1+9))))
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(l1+11))))
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(l1+10))))
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(l1+28))))
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(l1+27))))
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(l1+26))))
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(l1+25))))
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(l1+24))))
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(l1+23))))
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(l1+21))))
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(l1+22))))
	u = int64(*(*uint32)(unsafe.Add(a, uint32(l1+16))))
	e = 16777216
	v = u + e
	f = 25
	w = aU<<15 | aV<<7 | aW<<23 + int64(uint64(v)>>(uint(f)%64))
	c = 33554432
	x = w + c
	g = 4227858432
	aX = w - x&g
	*(*uint32)(unsafe.Add(a, uint32(b+872))) = uint32(aX)
	y = 13
	z = 5
	A = 21
	B = aR<<(uint(y)%64) | aS<<(uint(z)%64) | aQ<<(uint(A)%64)
	h = 26
	C = B + e
	aY = B + int64(uint64(x)>>(uint(h)%64)) - C&1040187392
	*(*uint32)(unsafe.Add(a, uint32(b+876))) = uint32(aY)
	D = aO<<12 | aP<<4 | aN<<20 + int64(uint64(C)>>(uint(f)%64))
	E = D + c
	aZ = D - E&g
	*(*uint32)(unsafe.Add(a, uint32(b+880))) = uint32(aZ)
	F = 10
	G = 2
	H = 18
	I = 19
	J = aI<<11 | aJ<<3 | aH<<(uint(I)%64)
	K = J + e
	L = aL<<(uint(F)%64) | aM<<(uint(G)%64) | aK<<(uint(H)%64) + int64(uint64(K)>>(uint(f)%64))
	N = L + c
	a0 = u - v&4261412864 + int64(uint64(N)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+868))) = uint32(a0)
	a1 = L - N&g
	*(*uint32)(unsafe.Add(a, uint32(b+864))) = uint32(a1)
	O = aC<<14 | aD<<6 | aB<<22
	P = O + e
	Q = aF<<(uint(y)%64) | aG<<(uint(z)%64) | aE<<(uint(A)%64) + int64(uint64(P)>>(uint(f)%64))
	R = Q + c
	a2 = Q - R&g
	*(*uint32)(unsafe.Add(a, uint32(b+856))) = uint32(a2)
	S = ay<<(uint(H)%64)&33292288 | (az<<(uint(F)%64) | aA<<(uint(G)%64))
	T = S + e
	a3 = S + int64(uint64(E)>>(uint(h)%64)) - T&c
	*(*uint32)(unsafe.Add(a, uint32(b+884))) = uint32(a3)
	a4 = int64(uint64(R)>>(uint(h)%64)) + J - K&234881024
	*(*uint32)(unsafe.Add(a, uint32(b+860))) = uint32(a4)
	U = aT + int64(uint64(T)>>(uint(f)%64))*I
	V = U + c
	a5 = O - P&2113929216 + int64(uint64(V)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+852))) = uint32(a5)
	a6 = U - V&g
	*(*uint32)(unsafe.Add(a, uint32(b+848))) = uint32(a6)
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+63))))
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+62))))
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+61))))
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(l1+38))))
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(l1+37))))
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(l1+36))))
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(l1+41))))
	be = int64(*(*uint8)(unsafe.Add(a, uint32(l1+40))))
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(l1+39))))
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(l1+44))))
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(l1+43))))
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(l1+42))))
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(l1+47))))
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(l1+46))))
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(l1+45))))
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(l1+60))))
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(l1+59))))
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(l1+58))))
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(l1+57))))
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(l1+56))))
	br = int64(*(*uint8)(unsafe.Add(a, uint32(l1+55))))
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(l1+32))))
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(l1+53))))
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(l1+52))))
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(l1+54))))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l1+48))))
	i = 16777216
	X = W + i
	j = 25
	Y = bt<<15 | bu<<7 | bv<<23 + int64(uint64(X)>>(uint(j)%64))
	d = 33554432
	Z = Y + d
	k = 4227858432
	bw = Y - Z&k
	*(*uint32)(unsafe.Add(a, uint32(b+824))) = uint32(bw)
	aa = 13
	ab = 5
	ac = 21
	ad = bq<<(uint(aa)%64) | br<<(uint(ab)%64) | bp<<(uint(ac)%64)
	l = 26
	ae = ad + i
	bx = ad + int64(uint64(Z)>>(uint(l)%64)) - ae&1040187392
	*(*uint32)(unsafe.Add(a, uint32(b+828))) = uint32(bx)
	af = bn<<12 | bo<<4 | bm<<20 + int64(uint64(ae)>>(uint(j)%64))
	ag = af + d
	by = af - ag&k
	*(*uint32)(unsafe.Add(a, uint32(b+832))) = uint32(by)
	ah = 10
	ai = 2
	aj = 18
	ak = 19
	al = bh<<11 | bi<<3 | bg<<(uint(ak)%64)
	am = al + i
	an = bk<<(uint(ah)%64) | bl<<(uint(ai)%64) | bj<<(uint(aj)%64) + int64(uint64(am)>>(uint(j)%64))
	ao = an + d
	bz = W - X&4261412864 + int64(uint64(ao)>>(uint(l)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+820))) = uint32(bz)
	bA = an - ao&k
	*(*uint32)(unsafe.Add(a, uint32(b+816))) = uint32(bA)
	ap = bb<<14 | bc<<6 | ba<<22
	aq = ap + i
	ar = be<<(uint(aa)%64) | bf<<(uint(ab)%64) | bd<<(uint(ac)%64) + int64(uint64(aq)>>(uint(j)%64))
	as = ar + d
	bB = ar - as&k
	*(*uint32)(unsafe.Add(a, uint32(b+808))) = uint32(bB)
	at = a7<<(uint(aj)%64)&33292288 | (a8<<(uint(ah)%64) | a9<<(uint(ai)%64))
	au = at + i
	bC = at + int64(uint64(ag)>>(uint(l)%64)) - au&d
	*(*uint32)(unsafe.Add(a, uint32(b+836))) = uint32(bC)
	bD = int64(uint64(as)>>(uint(l)%64)) + al - am&234881024
	*(*uint32)(unsafe.Add(a, uint32(b+812))) = uint32(bD)
	av = bs + int64(uint64(au)>>(uint(j)%64))*ak
	aw = av + d
	bE = ap - aq&2113929216 + int64(uint64(aw)>>(uint(l)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+804))) = uint32(bE)
	bF = av - aw&k
	*(*uint32)(unsafe.Add(a, uint32(b+800))) = uint32(bF)
	o = b + 320
	Fn27506(m, o, b+848)
	a = m.M
	p = b + 160
	Fn27506(m, p, b+800)
	a = m.M
	q = b + 640
	Fn27488(m, q, p)
	a = m.M
	n = b + 480
	Fn27484(m, n, o, q)
	a = m.M
	r = b + 600
	Fn27483(m, b, n, r)
	a = m.M
	s = b + 520
	t = b + 560
	Fn27483(m, b+40, s, t)
	a = m.M
	Fn27483(m, b+80, t, r)
	a = m.M
	Fn27483(m, b+120, n, s)
	a = m.M
	Fn27504(m, l0, b)
	a = m.M
	m.G0 = b + 896
	return
}
func Fn27551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, b, d, l, n, g, o, p, h, q, r, s, i, t, u int32
	var v, e, f, w, x, y, z, A, B, C, j int32
	c = 0
	k = m.G0
	b = k - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(c)
	if l2 == c {
		goto a
	}
	if l2 != 1 {
		goto b
	}
	f = c
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+f))))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+f))))
	B = w | (y ^ A)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(B)
a:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	j = 1
	return int32(uint32(C-j)>>31) - j
b:
	d = c
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = n + d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = p + d
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = l | (o ^ q)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	i = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g+i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	v = s | (t ^ u)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(v)
	e = d + 2
	if l2&-2 != e {
		d = e
		goto d
	}
	if l2&1 == 0 {
		goto a
	}
	f = e
	goto c
}
func Fn27552(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, j, d, k, e, l, f, n, g, b, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c = Fn28008(m, 8389332, i, 65)
	a = m.M
	if c == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	d = Fn28008(m, 8389332, j, 65)
	a = m.M
	if d == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	e = Fn28008(m, 8389332, k, 65)
	a = m.M
	if e == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	f = Fn28008(m, 8389332, l, 65)
	a = m.M
	if f == 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	g = Fn28008(m, 8389332, n, 65)
	a = m.M
	if g != 0 {
		b = 8389332
		*(*int32)(unsafe.Add(a, uint32(l0))) = (g-b)<<24 | (c - b | (d-b)<<6 | (e-b)<<12 | (f-b)<<18)
		return l1 + 5
	}
a:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	return h
}
func Fn27582(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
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
func Fn27627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, b, f, n, w, c, x, d, y, o, z, g, h, i, p int32
	var q, r, j, s, k, t, A, B, u, v int32
	if l0 != 0 {
		goto d
	}
	v = l1
e:
	return v
d:
	e = l0
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		e = l
		goto f
	}
	if l1 != 0 {
		goto g
	}
h:
	v = l0
	goto e
g:
	b = l1
	f = e
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	c = l0
j:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if x != w {
		goto a
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if d != y {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = 0
	if d == g {
		k = g
		goto c
	}
	h = z
	i = o
	p = d
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q == r {
		goto l
	}
	k = q - r
c:
	if k == 0 {
		goto b
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		c = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	u = b
m:
	if n != 0 {
		b = n
		f = u
		goto i
	}
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A | B&768
	Fn28045(m, o)
	a = m.M
	Fn28045(m, b)
	a = m.M
	u = f
	goto m
l:
	j = 1
	s = p - j
	if s != 0 {
		h = h + j
		i = i + j
		p = s
		goto k
	}
	k = g
	goto c
}
func Fn27662(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, f, g, e int32
	var h, c int64
	b = Fn28044(m, 112)
	a = m.M
	if b == 0 {
		if l0 != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
			*(*int32)(unsafe.Add(a, uint32(l0))) = 14
		} else {
		}
		return 0
	}
	d = Fn28044(m, 24)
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
		Fn28045(m, b)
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
func Fn27667(m *base.Module, l0 int32, l1 float64) int32 {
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
func Fn27698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, h, o, p, c, q, r, s, i, d, j, t, u, k, l int32
	var v, e, w, f, g int32
	var x, y int64
	n = m.G0
	b = n - 144
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if q < 0 {
		goto d
	}
	s = Fn27949(m, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if s == 0 {
		d = i
		goto a
	}
	Fn27950(m, c)
	a = m.M
	d = i
a:
	if d < 0 {
		goto e
	}
	j = d
f:
	t = Fn12044(m, j, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	k = t
h:
	if k < 0 {
		goto i
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = y
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(e)
	w = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 9
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(base.B2i32(f&61440 == 32768))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = int32(uint32(f)>>7)&e | f<<16 ^ e
	g = e
b:
	m.G0 = b + 144
	return g
c:
	o = Fn12073(m, h, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		k = o
		goto h
	}
g:
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d = r
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[12])) = 8
	j = -1
	goto f
i:
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	if l == 44 {
		goto j
	}
	if l0 != 0 {
		goto k
	}
l:
	g = 0
	goto b
j:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(v)
	g = 1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	goto l
}
func Fn27812(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, d, g, h, i, e, f, j, o, p, k, l, b int32
	n = m.G0
	c = n - 16
	m.G0 = c
	d = Fn27799(m, l0, c+12, 25711556, 25711560, 1)
	a = m.M
	g = -1
	if d == g {
		goto c
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[189]))
	e = Fn27795(m, d, i)
	a = m.M
	if e == h {
		b = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[12]))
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
	j = Fn27796(m, d, i)
	a = m.M
	o = 25711524
	p = *(*int32)(unsafe.Add(a, _consts[12]))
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
	l = 25711524
	goto d
}
func Fn27897(m *base.Module, l0 float64) float64 {
	k := m.M
	var A, i, j, B int32
	var l, b, n, o, p, h, a, q, c, r, s, t, e, u, v, d float64
	var w, x, y, f, z, g float64
	A = m.G0
	i = A - 16
	m.G0 = i
	j = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if uint32(j) <= 1072243195 {
		if uint32(j) < 1044816030 {
			g = float64(1)
		} else {
			l = float64(1)
			b = base.F64_mul(l0, l0)
			n = base.F64_mul(b, float64(0.5))
			o = base.F64_sub(l, n)
			p = base.F64_mul(b, b)
			g = base.F64_add(o, base.F64_add(base.F64_sub(base.F64_sub(l, o), n), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(p, p), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, float64(0)))))
		}
	} else {
		if 2146435072 <= uint32(j) {
			g = base.F64_sub(l0, l0)
		} else {
			B = Fn27895(m, l0, i)
			k = m.M
			h = *(*float64)(unsafe.Add(k, uint32(i)+8))
			a = *(*float64)(unsafe.Add(k, uint32(i)))
			switch B&3 - 1 {
			case 0:
				e = base.F64_mul(a, a)
				u = base.F64_mul(a, e)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(u, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(u, float64(0.16666666666666632)))))
			case 1:
				v = float64(1)
				d = base.F64_mul(a, a)
				w = base.F64_mul(d, float64(0.5))
				x = base.F64_sub(v, w)
				y = base.F64_mul(d, d)
				g = base.F64_neg(base.F64_add(x, base.F64_add(base.F64_sub(base.F64_sub(v, x), w), base.F64_sub(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(y, y), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			case 2:
				f = base.F64_mul(a, a)
				z = base.F64_mul(a, f)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(z, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(z, float64(0.16666666666666632))))
			default:
				q = float64(1)
				c = base.F64_mul(a, a)
				r = base.F64_mul(c, float64(0.5))
				s = base.F64_sub(q, r)
				t = base.F64_mul(c, c)
				g = base.F64_add(s, base.F64_add(base.F64_sub(base.F64_sub(q, s), r), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(t, t), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			}
		}
	}
	m.G0 = i + 16
	return g
}
func Fn27977(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, k, g, p, l, q, n, d, r, s, t, u, c, v, o int32
	var h, w, x, y, z, e, b, f, A int32
	_ = s
	i = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = j - 1 | j
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k&8 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = g + p
	l = 0
e:
	if l != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = q
f:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(n-d) < uint32(l1) {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if u < 0 {
		e = l0
		b = l1
		f = d
		goto a
	}
	if l1 == 0 {
		e = l0
		b = l1
		f = d
		goto a
	}
	c = 0
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+(l0+l1)-1))))
	if v == 10 {
		goto i
	}
	o = c - 1
	if l1+o != 0 {
		c = o
		goto h
	}
	e = l0
	b = l1
	f = d
a:
	if b != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = A + b
b:
	return
c:
	n = i
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k | 32
	l = -1
	goto e
g:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
l:
	return
i:
	h = l1 + c
	w = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto l
	}
	if uint32(x) < uint32(h) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	e = l0 + h
	b = 0 - c
	f = z
	goto a
j:
	base.MemoryCopy(m, f, e, b)
	goto k
}
func Fn27980(m *base.Module, l0 int32) {
	a := m.M
	var l, n, o, p, q, D, E, r, F, G, H, I, i, J, j, s int32
	var t, f, u, v, c, w, k, x, b, K, d, y, L, N, O, P int32
	var z, Q, R, S, g, A, h, B, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, e, C int32
	_, _, _, _, _, _, _ = R, X, Z, ab, ae, ag, ai
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = *(*int32)(unsafe.Add(a, _consts[75]))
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
	D = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[76]))))
	E = *(*int32)(unsafe.Add(a, uint32(p)+20))
	r = Fn27883(m, D+24459168, E)
	a = m.M
	F = *(*int32)(unsafe.Add(a, _consts[190]))
	if F < 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, _consts[190]))
	H = 25711912
	I = *(*int32)(unsafe.Add(a, _consts[191]))
	if I != H {
		goto j
	}
k:
	i = *(*int32)(unsafe.Add(a, _consts[192]))
	if G&-1073741825 == i {
		h = 0
		goto c
	}
	J = 25527292
	j = *(*int32)(unsafe.Add(a, _consts[190]))
	if j != 0 {
		goto l
	}
	s = i
m:
	*(*int32)(unsafe.Add(a, _consts[190])) = s
	t = 1
	if j == 0 {
		h = t
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[190]))
	u = i | 1073741824
	if f != 0 {
		goto n
	}
	v = u
o:
	*(*int32)(unsafe.Add(a, _consts[190])) = v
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
	L = *(*int32)(unsafe.Add(a, _consts[190]))
	if L != b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	N = *(*int32)(unsafe.Add(a, _consts[190]))
	if N != b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	O = *(*int32)(unsafe.Add(a, _consts[190]))
	if O != b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	P = *(*int32)(unsafe.Add(a, _consts[190]))
	if P != b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	z = y + 4
	if z != 0 {
		y = z
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, _consts[190]))
	if Q != b {
		goto a
	}
t:
	R = Fn28033(m, J, b, 0)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[190]))
	if S == b {
		goto t
	}
a:
	m.G0 = d + 16
u:
	g = *(*int32)(unsafe.Add(a, _consts[190]))
	if g != 0 {
		goto v
	}
	A = u
w:
	*(*int32)(unsafe.Add(a, _consts[190])) = A
	if g != 0 {
		c = g
		goto p
	}
	h = 1
c:
	B = base.B2i32(h == 0)
x:
	T = *(*int32)(unsafe.Add(a, _consts[193]))
	U = *(*int32)(unsafe.Add(a, _consts[194]))
	if l0 == 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if V == 0 {
		goto d
	}
	W = Fn28022(m, l0)
	a = m.M
	X = Fn27978(m, l0, W, 1, 25527224)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = Fn27970(m, 58, 25527224)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = Fn27970(m, 32, 25527224)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
d:
	ad = Fn28022(m, r)
	a = m.M
	ae = Fn27978(m, r, ad, 1, 25527224)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = Fn27970(m, 10, 25527224)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[194])) = U
	*(*int32)(unsafe.Add(a, _consts[193])) = T
	if B == 0 {
		goto y
	}
z:
	return
e:
	o = 25711880
	*(*int32)(unsafe.Add(a, _consts[75])) = o
	p = o
	goto f
g:
	q = l
	goto h
i:
	B = 1
	goto x
j:
	Fn27835(m)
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
	k = *(*int32)(unsafe.Add(a, _consts[190]))
	if c == k {
		goto A
	}
	x = k
B:
	*(*int32)(unsafe.Add(a, _consts[190])) = x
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
	ai = 25527292
C:
	e = *(*int32)(unsafe.Add(a, _consts[190]))
	if e != e {
		goto D
	}
	C = 0
E:
	*(*int32)(unsafe.Add(a, _consts[190])) = C
	if e != e {
		goto C
	}
	goto z
D:
	C = e
	goto E
}
func Fn28022(m *base.Module, l0 int32) int32 {
	b := m.M
	var u, d, v, e, w, j, f, x, g, a, k, l, n, o, h, p int32
	var q, r, i, s, t, y, c int32
	if l0&3 == 0 {
		a = l0
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if u == 0 {
		goto c
	}
	d = l0 + 1
	if d&3 == 0 {
		a = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if v == 0 {
		c = d
		goto b
	}
	e = l0 + 2
	if e&3 == 0 {
		a = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if w == 0 {
		c = e
		goto b
	}
	j = 3
	f = l0 + j
	if f&j == 0 {
		a = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if x == 0 {
		c = f
		goto b
	}
	g = l0 + 4
	if g&3 != 0 {
		c = g
		goto b
	}
	a = g
a:
	k = a - 5
	l = a - 4
d:
	n = 4
	o = k + n
	h = l + n
	p = *(*int32)(unsafe.Add(b, uint32(h)))
	q = -2139062144
	if (16843008-p|p)&q == q {
		k = o
		l = h
		goto d
	}
	r = o
	i = h
e:
	s = 1
	t = r + s
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if y != 0 {
		r = t
		i = i + s
		goto e
	}
	c = t
b:
	return c - l0
c:
	return 0
}
